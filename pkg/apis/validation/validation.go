/*
Copyright 2021 The cert-manager Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package validation

import (
	"crypto/x509"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	cmapiutil "github.com/cert-manager/cert-manager/pkg/api/util"
	cmapi "github.com/cert-manager/cert-manager/pkg/apis/certmanager/v1"
	"github.com/cert-manager/cert-manager/pkg/util/pki"
	"k8s.io/apimachinery/pkg/util/validation/field"

	csiapi "github.com/cert-manager/csi-driver/pkg/apis/v1alpha1"
)

// ValidateAttributes validates that the attributes provided
func ValidateAttributes(attr map[string]string) field.ErrorList {
	var el field.ErrorList

	path := field.NewPath("volumeAttributes")

	if len(attr[csiapi.IssuerNameKey]) == 0 {
		el = append(el, field.Required(path.Child(csiapi.IssuerNameKey), "issuer-name is a required field"))
	}

	el = append(el, boolValue(path.Child(csiapi.IsCAKey), attr[csiapi.IsCAKey])...)

	el = append(el, durationParse(path.Child(csiapi.DurationKey), attr[csiapi.DurationKey])...)

	el = append(el, keyUsages(path.Child(csiapi.KeyUsagesKey), attr[csiapi.KeyUsagesKey])...)
	el = append(el, keyUsagesForKeyAlgorithm(path.Child(csiapi.KeyUsagesKey), attr[csiapi.KeyAlgorithmKey], attr[csiapi.KeyUsagesKey])...)

	el = append(el, filename(path.Child(csiapi.CAFileKey), attr[csiapi.CAFileKey])...)
	el = append(el, filename(path.Child(csiapi.CertFileKey), attr[csiapi.CertFileKey])...)
	el = append(el, filename(path.Child(csiapi.KeyFileKey), attr[csiapi.KeyFileKey])...)
	el = append(el, filename(path.Child(csiapi.KeyStorePKCS12FileKey), attr[csiapi.KeyStorePKCS12FileKey])...)

	el = append(el, durationParse(path.Child(csiapi.RenewBeforeKey), attr[csiapi.RenewBeforeKey])...)
	el = append(el, boolValue(path.Child(csiapi.ReusePrivateKey), attr[csiapi.ReusePrivateKey])...)

	el = append(el, keyValue(path, attr)...)

	el = append(el, pkcs12Values(path, attr)...)

	el = append(el, uniqueFilePaths(path, map[string]string{
		csiapi.CAFileKey:             attr[csiapi.CAFileKey],
		csiapi.CertFileKey:           attr[csiapi.CertFileKey],
		csiapi.KeyFileKey:            attr[csiapi.KeyFileKey],
		csiapi.KeyStorePKCS12FileKey: attr[csiapi.KeyStorePKCS12FileKey],
	})...)

	// If there are errors, then return not approved and the aggregated errors.
	if len(el) > 0 {
		return el
	}

	return nil
}

func keyUsages(path *field.Path, ss string) field.ErrorList {
	if len(ss) == 0 {
		return nil
	}

	usages := strings.Split(ss, ",")

	var el field.ErrorList
	for _, usage := range usages {
		trimedUsage := strings.TrimSpace(usage)
		if _, ok := cmapiutil.ExtKeyUsageType(cmapi.KeyUsage(trimedUsage)); !ok {
			if _, ok := cmapiutil.KeyUsageType(cmapi.KeyUsage(trimedUsage)); !ok {
				el = append(el, field.Invalid(path, trimedUsage, "not a valid key usage"))
			}
		}
	}

	return el
}

// keyUsagesForKeyAlgorithm ensures that no key usage is requested which is
// forbidden for the key algorithm. RFC 9881 Section 5 forbids the encipherment
// and key agreement usages for ML-DSA keys.
func keyUsagesForKeyAlgorithm(path *field.Path, alg, ss string) field.ErrorList {
	if alg != string(cmapi.MLDSAKeyAlgorithm) || len(ss) == 0 {
		return nil
	}

	var el field.ErrorList
	for usage := range strings.SplitSeq(ss, ",") {
		trimedUsage := strings.TrimSpace(usage)
		if !pki.KeyUsageAllowedForPublicKeyAlgorithm(cmapi.KeyUsage(trimedUsage), x509.MLDSA) {
			el = append(el, field.Invalid(path, trimedUsage, "key usage is not allowed when using the MLDSA key algorithm"))
		}
	}

	return el
}

func durationParse(path *field.Path, s string) field.ErrorList {
	if len(s) == 0 {
		return nil
	}
	if _, err := time.ParseDuration(s); err != nil {
		return field.ErrorList{field.Invalid(path, s, "must be a valid duration string: "+err.Error())}
	}
	return nil
}

func boolValue(path *field.Path, s string) field.ErrorList {
	if len(s) == 0 {
		return nil
	}
	if s != "false" && s != "true" {
		return field.ErrorList{field.Invalid(path, s, `may only accept values of "true" or "false"`)}
	}
	return nil
}

func keyValue(path *field.Path, attr map[string]string) field.ErrorList {
	algPath := path.Child(csiapi.KeyAlgorithmKey)
	encodingPath := path.Child(csiapi.KeyEncodingKey)
	sizePath := path.Child(csiapi.KeySizeKey)

	alg := attr[csiapi.KeyAlgorithmKey]
	encoding := attr[csiapi.KeyEncodingKey]
	size := attr[csiapi.KeySizeKey]

	switch alg {
	case string(cmapi.RSAKeyAlgorithm):
		s, err := strconv.Atoi(size)
		if err != nil {
			return field.ErrorList{field.Invalid(sizePath, size, err.Error())}
		}
		if s < pki.MinRSAKeySize {
			return field.ErrorList{field.Invalid(sizePath, size, fmt.Sprintf("key size must be at least %d when using the RSA key algorithm", pki.MinRSAKeySize))}
		}
		if s > pki.MaxRSAKeySize {
			return field.ErrorList{field.Invalid(sizePath, size, fmt.Sprintf("key size must not exceed %d when using the RSA key algorithm", pki.MaxRSAKeySize))}
		}
	case string(cmapi.ECDSAKeyAlgorithm):
		if encoding == string(cmapi.PKCS1) {
			return field.ErrorList{field.Invalid(encodingPath, encoding, "pkcs1 cannot be used with ecdsa. use pkcs8 or pkcs12 instead")}
		}
		s, err := strconv.Atoi(size)
		if err != nil {
			return field.ErrorList{field.Invalid(sizePath, size, err.Error())}
		}
		switch s {
		case pki.ECCurve256:
		case pki.ECCurve384:
		case pki.ECCurve521:
		default:
			return field.ErrorList{field.NotSupported(sizePath, size, []string{strconv.Itoa(pki.ECCurve256), strconv.Itoa(pki.ECCurve384), strconv.Itoa(pki.ECCurve521)})}
		}
	case string(cmapi.Ed25519KeyAlgorithm):
		if encoding == string(cmapi.PKCS1) {
			return field.ErrorList{field.Invalid(encodingPath, encoding, "pkcs1 cannot be used with ed25519. use pkcs8 or pkcs12 instead")}
		}
		if size != "" {
			return field.ErrorList{field.Invalid(sizePath, size, "size must be empty when using Ed25519 as the key algorithm")}
		}
	case string(cmapi.MLDSAKeyAlgorithm):
		if encoding == string(cmapi.PKCS1) {
			return field.ErrorList{field.Invalid(encodingPath, encoding, "pkcs1 cannot be used with mldsa. use pkcs8 or pkcs12 instead")}
		}
		s, err := strconv.Atoi(size)
		if err != nil {
			return field.ErrorList{field.Invalid(sizePath, size, err.Error())}
		}
		switch s {
		case pki.MLDSA44:
		case pki.MLDSA65:
		case pki.MLDSA87:
		default:
			return field.ErrorList{field.NotSupported(sizePath, size, []string{strconv.Itoa(pki.MLDSA44), strconv.Itoa(pki.MLDSA65), strconv.Itoa(pki.MLDSA87)})}
		}
	default:
		return field.ErrorList{field.NotSupported(algPath, alg, []cmapi.PrivateKeyAlgorithm{cmapi.RSAKeyAlgorithm, cmapi.ECDSAKeyAlgorithm, cmapi.Ed25519KeyAlgorithm, cmapi.MLDSAKeyAlgorithm})}
	}

	if encoding != string(cmapi.PKCS1) && encoding != string(cmapi.PKCS8) {
		return field.ErrorList{field.NotSupported(encodingPath, encoding, []string{string(cmapi.PKCS1), string(cmapi.PKCS8)})}
	}

	return nil
}

// filename ensures that a given filename, is indeed a valid filename. It does
// this by validating that the given filename is not:
// 1. absolute
// 2. starting with '..'
// 3. contain '/'
// 4. longer than 255 characters
// 4. include leading or trailing spaces
func filename(path *field.Path, filename string) field.ErrorList {
	var el field.ErrorList

	if filepath.IsAbs(filename) {
		el = append(el, field.Invalid(path, filename, "filename must not be an absolute path"))
	}

	if strings.HasPrefix(filename, "..") {
		el = append(el, field.Invalid(path, filename, "filename must not start with '..'"))
	}

	if strings.Contains(filename, "/") {
		el = append(el, field.Invalid(path, filename, "filename must not include '/'"))
	}

	if len(filename) > 255 {
		el = append(el, field.Invalid(path, filename, "filename must be no longer than 255 characters"))
	}

	if filename != strings.TrimSpace(filename) {
		el = append(el, field.Invalid(path, filename, "filename must not include leading or trailing spaces"))
	}

	if len(el) > 0 {
		return el
	}

	return nil
}

// uniqueFilePaths returns an error when the given attributes and corresponding
// file path values have a duplicate file path value.
func uniqueFilePaths(path *field.Path, paths map[string]string) field.ErrorList {
	var el field.ErrorList

	for k, v := range paths {
		unique := make(map[string]struct{})
		unique[v] = struct{}{}
		for k2, v2 := range paths {
			if k != k2 {
				if _, ok := unique[v2]; ok {
					el = append(el, field.Duplicate(path.Child(k2), v2))
				}
			}
		}
	}

	// Sort to get output consistency for unit testing.
	sort.SliceStable(el, func(i, j int) bool {
		return el[i].Error() < el[j].Error()
	})

	return el
}

// pkcs12Values validates the PKCS12 attributes are valid.
func pkcs12Values(path *field.Path, attr map[string]string) field.ErrorList {
	var el field.ErrorList

	if enable := attr[csiapi.KeyStorePKCS12EnableKey]; len(enable) > 0 {
		if file := attr[csiapi.KeyStorePKCS12FileKey]; len(file) == 0 {
			el = append(el, field.Required(path.Child(csiapi.KeyStorePKCS12FileKey), "required attribute when PKCS12 KeyStore is enabled"))
		}
		if password := attr[csiapi.KeyStorePKCS12PasswordKey]; len(password) == 0 {
			el = append(el, field.Required(path.Child(csiapi.KeyStorePKCS12PasswordKey), "required attribute when PKCS12 KeyStore is enabled"))
		}

		switch enable {
		case "false", "true":
		default:
			el = append(el, field.NotSupported(path.Child(csiapi.KeyStorePKCS12EnableKey), enable, []string{"true", "false"}))
		}

	} else {
		// No PKCS12 attributes should be defined when PKCS12 is not defined.

		if file, ok := attr[csiapi.KeyStorePKCS12FileKey]; ok {
			el = append(el, field.Invalid(path.Child(csiapi.KeyStorePKCS12FileKey), file,
				fmt.Sprintf("cannot use attribute without %q set to %q or %q", csiapi.KeyStorePKCS12EnableKey, "true", "false")))
		}

		if password, ok := attr[csiapi.KeyStorePKCS12PasswordKey]; ok {
			el = append(el, field.Invalid(path.Child(csiapi.KeyStorePKCS12PasswordKey), password,
				fmt.Sprintf("cannot use attribute without %q set to %q or %q", csiapi.KeyStorePKCS12EnableKey, "true", "false")))
		}
	}

	if len(el) > 0 {
		return el
	}

	return nil
}
