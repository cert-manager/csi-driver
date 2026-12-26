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

package defaults

import (
	"maps"
	"strconv"
	"strings"

	"github.com/cert-manager/cert-manager/pkg/apis/certmanager"
	cmapi "github.com/cert-manager/cert-manager/pkg/apis/certmanager/v1"
	"github.com/cert-manager/cert-manager/pkg/util/pki"

	csiapi "github.com/cert-manager/csi-driver/pkg/apis/v1alpha1"
)

// SetDefaultAttributes will set default values on the given attribute map.
// It will not modify the attributes in-place, and instead will return a copy.
func SetDefaultAttributes(attrOriginal map[string]string) (map[string]string, error) {
	attr := make(map[string]string)
	maps.Copy(attr, attrOriginal)

	setDefaultIfEmpty(attr, csiapi.IssuerKindKey, cmapi.IssuerKind)
	setDefaultIfEmpty(attr, csiapi.IssuerGroupKey, certmanager.GroupName)

	setDefaultIfEmpty(attr, csiapi.IsCAKey, "false")
	setDefaultIfEmpty(attr, csiapi.DurationKey, cmapi.DefaultCertificateDuration.String())

	setDefaultIfEmpty(attr, csiapi.CAFileKey, "ca.crt")
	setDefaultIfEmpty(attr, csiapi.CertFileKey, "tls.crt")
	setDefaultIfEmpty(attr, csiapi.KeyFileKey, "tls.key")

	if alg := attr[csiapi.KeyAlgorithmKey]; alg != "" {
		// If an algorithm was supplied by the user, normalize it's casing to
		// match the constants, no matter what form it was in.
		//
		// This allows users to use lower, upper, and mixed case values instead
		// of needing to match the constants (RSA, ECDSA, Ed25519, MLDSA) exactly.
		switch {
		case strings.EqualFold(alg, "rsa"):
			attr[csiapi.KeyAlgorithmKey] = string(cmapi.RSAKeyAlgorithm)
		case strings.EqualFold(alg, "ecdsa"):
			attr[csiapi.KeyAlgorithmKey] = string(cmapi.ECDSAKeyAlgorithm)
		case strings.EqualFold(alg, "ed25519"):
			attr[csiapi.KeyAlgorithmKey] = string(cmapi.Ed25519KeyAlgorithm)
		case strings.EqualFold(alg, "mldsa"):
			attr[csiapi.KeyAlgorithmKey] = string(cmapi.MLDSAKeyAlgorithm)
		}
	} else {
		// Default the algorithm since it is unset.
		attr[csiapi.KeyAlgorithmKey] = string(cmapi.RSAKeyAlgorithm)
	}

	if enc := attr[csiapi.KeyEncodingKey]; enc != "" {
		// If an encoding was supplied by the user, normalize it's casing to
		// match the constants, no matter what form it was in.
		//
		// This allows users to use lower, upper, and mixed case values instead
		// of needing to match the constants (PKCS1 and PKCS8) exactly.
		switch {
		case strings.EqualFold(enc, "pkcs1"):
			attr[csiapi.KeyEncodingKey] = string(cmapi.PKCS1)
		case strings.EqualFold(enc, "pkcs8"):
			attr[csiapi.KeyEncodingKey] = string(cmapi.PKCS8)
		}
	}

	// Set defaults for key encoding and size based off of the algorithm used.
	switch attr[csiapi.KeyAlgorithmKey] {
	case string(cmapi.RSAKeyAlgorithm):
		setDefaultIfEmpty(attr, csiapi.KeyEncodingKey, "PKCS1")
		setDefaultIfEmpty(attr, csiapi.KeySizeKey, "2048")
	case string(cmapi.ECDSAKeyAlgorithm):
		setDefaultIfEmpty(attr, csiapi.KeyEncodingKey, "PKCS8")
		setDefaultIfEmpty(attr, csiapi.KeySizeKey, "256")
	case string(cmapi.Ed25519KeyAlgorithm):
		setDefaultIfEmpty(attr, csiapi.KeyEncodingKey, "PKCS8")
		// No size is needed for Ed25519
	case string(cmapi.MLDSAKeyAlgorithm):
		setDefaultIfEmpty(attr, csiapi.KeyEncodingKey, "PKCS8")
		setDefaultIfEmpty(attr, csiapi.KeySizeKey, strconv.Itoa(pki.MLDSA44))
	}

	setDefaultIfEmpty(attr, csiapi.KeyUsagesKey, defaultKeyUsages(attr[csiapi.KeyAlgorithmKey]))

	setDefaultKeyStorePKCS12(attr)

	return attr, nil
}

// defaultKeyUsages returns the default key usages for the given key algorithm.
// RFC 9881 Section 5 forbids key encipherment for ML-DSA keys, so they default
// to digital signature only. Defaults for other algorithms are unchanged.
func defaultKeyUsages(alg string) string {
	if alg == string(cmapi.MLDSAKeyAlgorithm) {
		return string(cmapi.UsageDigitalSignature)
	}
	return strings.Join([]string{string(cmapi.UsageDigitalSignature), string(cmapi.UsageKeyEncipherment)}, ",")
}

func setDefaultIfEmpty(attr map[string]string, k, v string) {
	if len(attr[k]) == 0 {
		attr[k] = v
	}
}

// setDefaultKeystorePKCS12 sets the default values for the PKCS12 relevant
// attributes. If the csiapi.KeyStorePKCS12EnableKey key is not defined, omit
// setting defaults on the other PKCS12 keys, since they should not be present
// in the attributes at all. If the other attributes are present, then a
// validation error will be picked up by validation.
func setDefaultKeyStorePKCS12(attr map[string]string) {
	if _, ok := attr[csiapi.KeyStorePKCS12EnableKey]; ok {
		setDefaultIfEmpty(attr, csiapi.KeyStorePKCS12FileKey, "keystore.p12")
	}
}
