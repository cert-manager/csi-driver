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
	"strconv"
	"testing"

	cmapi "github.com/cert-manager/cert-manager/pkg/apis/certmanager/v1"
	"github.com/cert-manager/cert-manager/pkg/util/pki"
	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/util/validation/field"

	csiapi "github.com/cert-manager/csi-driver/pkg/apis/v1alpha1"
)

func Test_ValidateAttributes(t *testing.T) {
	var literalSubject = "CN=${POD_NAME}.${POD_NAMESPACE}.svc.cluster.local,OU=0:${POD_NAME}\\;1:${POD_NAMESPACE}\\;2:my-region\\;4:unittest,O=foo.bar.com"

	tests := map[string]struct {
		attr   map[string]string
		expErr field.ErrorList
	}{
		"attributes with no issuer name but DNS names should error": {
			attr: map[string]string{
				csiapi.CAFileKey:       "ca.crt",
				csiapi.CertFileKey:     "crt.tls",
				csiapi.KeyFileKey:      "key.tls",
				csiapi.DNSNamesKey:     "foo.bar.com,car.bar.com",
				csiapi.KeyEncodingKey:  "PKCS1",
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
			},
			expErr: field.ErrorList{
				field.Required(field.NewPath("volumeAttributes", "csi.cert-manager.io/issuer-name"), "issuer-name is a required field"),
			},
		},
		"attributes with common name but no issuer name or DNS names should error": {
			attr: map[string]string{
				csiapi.CAFileKey:       "ca.crt",
				csiapi.CertFileKey:     "crt.tls",
				csiapi.KeyFileKey:      "key.tls",
				csiapi.CommonNameKey:   "foo.bar",
				csiapi.KeyEncodingKey:  "PKCS1",
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
			},
			expErr: field.ErrorList{
				field.Required(field.NewPath("volumeAttributes", "csi.cert-manager.io/issuer-name"), "issuer-name is a required field"),
			},
		},
		"valid attributes with common name should return no error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:   "test-issuer",
				csiapi.CAFileKey:       "ca.crt",
				csiapi.CertFileKey:     "crt.tls",
				csiapi.KeyFileKey:      "key.tls",
				csiapi.CommonNameKey:   "foo.bar",
				csiapi.KeyEncodingKey:  "PKCS1",
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
			},
			expErr: nil,
		},
		"valid attributes with DNS names should return no error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:   "test-issuer",
				csiapi.CAFileKey:       "ca.crt",
				csiapi.CertFileKey:     "crt.tls",
				csiapi.KeyFileKey:      "key.tls",
				csiapi.DNSNamesKey:     "foo.bar.com,car.bar.com",
				csiapi.KeyEncodingKey:  "PKCS1",
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
			},
			expErr: nil,
		},
		"valid attributes with one key usages should return no error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:   "test-issuer",
				csiapi.CAFileKey:       "ca.crt",
				csiapi.CertFileKey:     "crt.tls",
				csiapi.KeyFileKey:      "key.tls",
				csiapi.DNSNamesKey:     "foo.bar.com,car.bar.com",
				csiapi.KeyUsagesKey:    "client auth",
				csiapi.KeyEncodingKey:  "PKCS1",
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
			},
			expErr: nil,
		},
		"valid attributes with key usages extended key usages should return no error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:   "test-issuer",
				csiapi.CAFileKey:       "ca.crt",
				csiapi.CertFileKey:     "crt.tls",
				csiapi.KeyFileKey:      "key.tls",
				csiapi.DNSNamesKey:     "foo.bar.com,car.bar.com",
				csiapi.KeyUsagesKey:    "code signing  ,      email protection,    s/mime,ipsec end system",
				csiapi.KeyEncodingKey:  "PKCS1",
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
			},
			expErr: nil,
		},
		"attributes with wrong key usages should error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:   "test-issuer",
				csiapi.CAFileKey:       "ca.crt",
				csiapi.CertFileKey:     "crt.tls",
				csiapi.KeyFileKey:      "key.tls",
				csiapi.DNSNamesKey:     "foo.bar.com,car.bar.com",
				csiapi.KeyUsagesKey:    "foo,bar,hello world",
				csiapi.KeyEncodingKey:  "PKCS1",
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
			},
			expErr: field.ErrorList{
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/key-usages"), "foo", "not a valid key usage"),
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/key-usages"), "bar", "not a valid key usage"),
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/key-usages"), "hello world", "not a valid key usage"),
			},
		},
		"bad duration and a bad bool value should error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:   "test-issuer",
				csiapi.CAFileKey:       "ca.crt",
				csiapi.CertFileKey:     "crt.tls",
				csiapi.KeyFileKey:      "key.tls",
				csiapi.DurationKey:     "bad-duration",
				csiapi.ReusePrivateKey: "FOO",
				csiapi.KeyEncodingKey:  "PKCS1",
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
			},
			expErr: field.ErrorList{
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/duration"), "bad-duration", `must be a valid duration string: time: invalid duration "bad-duration"`),
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/reuse-private-key"), "FOO", `may only accept values of "true" or "false"`),
			},
		},
		"invalid PKCS12 options should error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:             "test-issuer",
				csiapi.KeyEncodingKey:            "PKCS1",
				csiapi.CAFileKey:                 "ca.crt",
				csiapi.CertFileKey:               "crt.tls",
				csiapi.KeyFileKey:                "key.tls",
				csiapi.KeyStorePKCS12FileKey:     "../crt.p12",
				csiapi.KeyStorePKCS12PasswordKey: "password",
				csiapi.KeyAlgorithmKey:           "RSA",
				csiapi.KeySizeKey:                "2048",
			},
			expErr: field.ErrorList{
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/pkcs12-filename"), "../crt.p12",
					`filename must not start with '..'`),
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/pkcs12-filename"), "../crt.p12",
					`filename must not include '/'`),
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/pkcs12-filename"), "../crt.p12",
					"cannot use attribute without \"csi.cert-manager.io/pkcs12-enable\" set to \"true\" or \"false\""),
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/pkcs12-password"), "password",
					"cannot use attribute without \"csi.cert-manager.io/pkcs12-enable\" set to \"true\" or \"false\""),
			},
		},
		"setting output filenames which are duplicated should error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:             "test-issuer",
				csiapi.KeyEncodingKey:            "PKCS1",
				csiapi.CAFileKey:                 "ca.crt",
				csiapi.CertFileKey:               "crt.tls",
				csiapi.KeyFileKey:                "ca.crt",
				csiapi.KeyStorePKCS12FileKey:     "crt.tls",
				csiapi.KeyStorePKCS12EnableKey:   "true",
				csiapi.KeyStorePKCS12PasswordKey: "password",
				csiapi.KeyAlgorithmKey:           "RSA",
				csiapi.KeySizeKey:                "2048",
			},
			expErr: field.ErrorList{
				field.Duplicate(field.NewPath("volumeAttributes", "csi.cert-manager.io/ca-file"), "ca.crt"),
				field.Duplicate(field.NewPath("volumeAttributes", "csi.cert-manager.io/certificate-file"), "crt.tls"),
				field.Duplicate(field.NewPath("volumeAttributes", "csi.cert-manager.io/pkcs12-filename"), "crt.tls"),
				field.Duplicate(field.NewPath("volumeAttributes", "csi.cert-manager.io/privatekey-file"), "ca.crt"),
			},
		},
		"correct PKCS12 options should not error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:             "test-issuer",
				csiapi.KeyEncodingKey:            "PKCS1",
				csiapi.CAFileKey:                 "ca.crt",
				csiapi.CertFileKey:               "crt.tls",
				csiapi.KeyFileKey:                "key.tls",
				csiapi.KeyStorePKCS12EnableKey:   "true",
				csiapi.KeyStorePKCS12FileKey:     "crt.p12",
				csiapi.KeyStorePKCS12PasswordKey: "password",
				csiapi.KeyAlgorithmKey:           "RSA",
				csiapi.KeySizeKey:                "2048",
			},
			expErr: nil,
		},
		"bad filenames for the certificate, key, and ca files should error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:   "test-issuer",
				csiapi.DNSNamesKey:     "foo.bar.com,car.bar.com",
				csiapi.CAFileKey:       "../foo/../bar",
				csiapi.KeyEncodingKey:  "PKCS8",
				csiapi.CertFileKey:     "foofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoo",
				csiapi.KeyFileKey:      "/foobar",
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
			},
			expErr: field.ErrorList{
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/ca-file"), "../foo/../bar", "filename must not start with '..'"),
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/ca-file"), "../foo/../bar", "filename must not include '/'"),
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/certificate-file"), "foofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoo", "filename must be no longer than 255 characters"),
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/privatekey-file"), "/foobar", "filename must not be an absolute path"),
				field.Invalid(field.NewPath("volumeAttributes", "csi.cert-manager.io/privatekey-file"), "/foobar", "filename must not include '/'"),
			},
		},
		"correct literal-subject should not error": {
			attr: map[string]string{
				csiapi.IssuerNameKey:     "test-issuer",
				csiapi.LiteralSubjectKey: literalSubject,
				csiapi.CAFileKey:         "ca.crt",
				csiapi.CertFileKey:       "crt.tls",
				csiapi.KeyFileKey:        "key.tls",
				csiapi.DNSNamesKey:       "foo.bar.com",
				csiapi.KeyEncodingKey:    "PKCS8",
				csiapi.KeyAlgorithmKey:   "RSA",
				csiapi.KeySizeKey:        "2048",
			},
			expErr: nil,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.EqualValues(t, test.expErr, ValidateAttributes(test.attr))
		})
	}
}

func Test_durationParse(t *testing.T) {
	for name, test := range map[string]struct {
		s      string
		expErr field.ErrorList
	}{
		"no duration should not error": {
			s:      "",
			expErr: nil,
		},
		"a good duation should parse": {
			s:      "30h",
			expErr: nil,
		},
		"a bad duration should error": {
			s:      "20days",
			expErr: field.ErrorList{field.Invalid(field.NewPath("my-duration"), "20days", `must be a valid duration string: time: unknown unit "days" in duration "20days"`)},
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.expErr, durationParse(field.NewPath("my-duration"), test.s))
		})
	}
}

func Test_boolValue(t *testing.T) {
	for name, test := range map[string]struct {
		s      string
		expErr field.ErrorList
	}{
		"no value should not error": {
			s:      "",
			expErr: nil,
		},
		"a 'true' value should not error": {
			s:      "true",
			expErr: nil,
		},
		"a 'false' value should not error": {
			s:      "false",
			expErr: nil,
		},
		"a camel case True should error": {
			s:      "True",
			expErr: field.ErrorList{field.Invalid(field.NewPath("my-bool"), "True", `may only accept values of "true" or "false"`)},
		},
		"an uppercase FALSE should error": {
			s:      "FALSE",
			expErr: field.ErrorList{field.Invalid(field.NewPath("my-bool"), "FALSE", `may only accept values of "true" or "false"`)},
		},
		"a bad string should error": {
			s:      "foo",
			expErr: field.ErrorList{field.Invalid(field.NewPath("my-bool"), "foo", `may only accept values of "true" or "false"`)},
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.expErr, boolValue(field.NewPath("my-bool"), test.s))
		})
	}
}

func Test_keyValue(t *testing.T) {
	for name, test := range map[string]struct {
		attrs  map[string]string
		expErr field.ErrorList
	}{
		"RSA with PKCS1 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.RSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS1),
				csiapi.KeySizeKey:      "2048",
			},
			expErr: nil,
		},
		"RSA with PKCS8 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.RSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "2048",
			},
			expErr: nil,
		},
		"RSA with key size of 1024 should error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.RSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS1),
				csiapi.KeySizeKey:      "1024",
			},
			expErr: field.ErrorList{field.Invalid(field.NewPath("my-pkcs.csi.cert-manager.io/key-size"), "1024", "key size must be at least 2048 when using the RSA key algorithm")},
		},
		"RSA with key size of 2048 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.RSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS1),
				csiapi.KeySizeKey:      "2048",
			},
			expErr: nil,
		},
		"RSA with key size of 8192 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.RSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS1),
				csiapi.KeySizeKey:      "8192",
			},
			expErr: nil,
		},
		"RSA with key size of 8193 should error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.RSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS1),
				csiapi.KeySizeKey:      "8193",
			},
			expErr: field.ErrorList{field.Invalid(field.NewPath("my-pkcs.csi.cert-manager.io/key-size"), "8193", "key size must not exceed 8192 when using the RSA key algorithm")},
		},

		"ECDSA with PKCS1 should error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.ECDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS1),
			},
			expErr: field.ErrorList{field.Invalid(field.NewPath("my-pkcs.csi.cert-manager.io/key-encoding"), "PKCS1", "pkcs1 cannot be used with ecdsa. use pkcs8 or pkcs12 instead")},
		},
		"ECDSA with PKCS8 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.ECDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "256",
			},
			expErr: nil,
		},
		"ECDSA with invalid key size should error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.ECDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "255",
			},
			expErr: field.ErrorList{field.NotSupported(field.NewPath("my-pkcs.csi.cert-manager.io/key-size"), "255", []string{strconv.Itoa(pki.ECCurve256), strconv.Itoa(pki.ECCurve384), strconv.Itoa(pki.ECCurve521)})},
		},
		"ECDSA with key size of 256 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.ECDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "256",
			},
			expErr: nil,
		},
		"ECDSA with key size of 384 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.ECDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "384",
			},
			expErr: nil,
		},
		"ECDSA with key size of 521 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.ECDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "521",
			},
			expErr: nil,
		},

		"Ed25519 with PKCS1 should error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.Ed25519KeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS1),
			},
			expErr: field.ErrorList{field.Invalid(field.NewPath("my-pkcs.csi.cert-manager.io/key-encoding"), "PKCS1", "pkcs1 cannot be used with ed25519. use pkcs8 or pkcs12 instead")},
		},
		"Ed25519 with PKCS8 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.Ed25519KeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "",
			},
			expErr: nil,
		},
		"Ed25519 with invalid key size should error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.Ed25519KeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "1", // Ed25519 doesn't take a key size, so this should be empty
			},
			expErr: field.ErrorList{field.Invalid(field.NewPath("my-pkcs.csi.cert-manager.io/key-size"), "1", "size must be empty when using Ed25519 as the key algorithm")},
		},

		"MLDSA with PKCS1 should error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.MLDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS1),
				csiapi.KeySizeKey:      "44",
			},
			expErr: field.ErrorList{field.Invalid(field.NewPath("my-pkcs.csi.cert-manager.io/key-encoding"), "PKCS1", "pkcs1 cannot be used with mldsa. use pkcs8 or pkcs12 instead")},
		},
		"MLDSA with PKCS8 and size 44 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.MLDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "44",
			},
			expErr: nil,
		},
		"MLDSA with PKCS8 and size 65 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.MLDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "65",
			},
			expErr: nil,
		},
		"MLDSA with PKCS8 and size 87 should not error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.MLDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "87",
			},
			expErr: nil,
		},
		"MLDSA with unsupported size should error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: string(cmapi.MLDSAKeyAlgorithm),
				csiapi.KeyEncodingKey:  string(cmapi.PKCS8),
				csiapi.KeySizeKey:      "256",
			},
			expErr: field.ErrorList{field.NotSupported(field.NewPath("my-pkcs.csi.cert-manager.io/key-size"), "256", []string{"44", "65", "87"})},
		},

		"missing encoding should error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
			},
			expErr: field.ErrorList{field.NotSupported(field.NewPath("my-pkcs.csi.cert-manager.io/key-encoding"), "", []cmapi.PrivateKeyEncoding{cmapi.PKCS1, cmapi.PKCS8})},
		},
		"invalid encoding should error": {
			attrs: map[string]string{
				csiapi.KeyAlgorithmKey: "RSA",
				csiapi.KeySizeKey:      "2048",
				csiapi.KeyEncodingKey:  "foo",
			},
			expErr: field.ErrorList{field.NotSupported(field.NewPath("my-pkcs.csi.cert-manager.io/key-encoding"), "foo", []cmapi.PrivateKeyEncoding{cmapi.PKCS1, cmapi.PKCS8})},
		},

		"missing algorithm should error": {
			attrs: map[string]string{
				csiapi.KeyEncodingKey: string(cmapi.PKCS1),
			},
			expErr: field.ErrorList{field.NotSupported(field.NewPath("my-pkcs.csi.cert-manager.io/key-algorithm"), "", []cmapi.PrivateKeyAlgorithm{cmapi.RSAKeyAlgorithm, cmapi.ECDSAKeyAlgorithm, cmapi.Ed25519KeyAlgorithm, cmapi.MLDSAKeyAlgorithm})},
		},
		"invalid algorithm should error": {
			attrs: map[string]string{
				csiapi.KeyEncodingKey:  string(cmapi.PKCS1),
				csiapi.KeyAlgorithmKey: "bar",
			},
			expErr: field.ErrorList{field.NotSupported(field.NewPath("my-pkcs.csi.cert-manager.io/key-algorithm"), "bar", []cmapi.PrivateKeyAlgorithm{cmapi.RSAKeyAlgorithm, cmapi.ECDSAKeyAlgorithm, cmapi.Ed25519KeyAlgorithm, cmapi.MLDSAKeyAlgorithm})},
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.expErr, keyValue(field.NewPath("my-pkcs"), test.attrs))
		})
	}
}

func Test_keyUsagesForKeyAlgorithm(t *testing.T) {
	path := field.NewPath("key-usages")
	for name, test := range map[string]struct {
		alg    string
		usages string
		expErr field.ErrorList
	}{
		"RSA with key encipherment should not error": {
			alg:    string(cmapi.RSAKeyAlgorithm),
			usages: "digital signature,key encipherment",
			expErr: nil,
		},
		"MLDSA with no usages should not error": {
			alg:    string(cmapi.MLDSAKeyAlgorithm),
			usages: "",
			expErr: nil,
		},
		"MLDSA with signature and extended usages should not error": {
			alg:    string(cmapi.MLDSAKeyAlgorithm),
			usages: "digital signature, server auth,client auth",
			expErr: nil,
		},
		"MLDSA with encipherment and key agreement usages should error": {
			alg:    string(cmapi.MLDSAKeyAlgorithm),
			usages: "digital signature,key encipherment, key agreement",
			expErr: field.ErrorList{
				field.Invalid(path, "key encipherment", "key usage is not allowed when using the MLDSA key algorithm"),
				field.Invalid(path, "key agreement", "key usage is not allowed when using the MLDSA key algorithm"),
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.expErr, keyUsagesForKeyAlgorithm(path, test.alg, test.usages))
		})
	}
}

func Test_PKCS12Values(t *testing.T) {
	basePath := field.NewPath("root")

	tests := map[string]struct {
		attr   map[string]string
		expErr field.ErrorList
	}{
		"if no attributes, expect no error": {
			attr:   map[string]string{},
			expErr: nil,
		},
		"if key and password is defined, but enabled is not defined, expect error": {
			attr: map[string]string{
				"csi.cert-manager.io/pkcs12-filename": "my-file",
				"csi.cert-manager.io/pkcs12-password": "password",
			},
			expErr: field.ErrorList{
				field.Invalid(basePath.Child("csi.cert-manager.io/pkcs12-filename"), "my-file",
					"cannot use attribute without \"csi.cert-manager.io/pkcs12-enable\" set to \"true\" or \"false\""),
				field.Invalid(basePath.Child("csi.cert-manager.io/pkcs12-password"), "password",
					"cannot use attribute without \"csi.cert-manager.io/pkcs12-enable\" set to \"true\" or \"false\""),
			},
		},

		"if key and password is defined, and enabled is defined as false, expect no error": {
			attr: map[string]string{
				"csi.cert-manager.io/pkcs12-enable":   "false",
				"csi.cert-manager.io/pkcs12-filename": "my-file",
				"csi.cert-manager.io/pkcs12-password": "password",
			},
			expErr: nil,
		},
		"if key and password is defined, but enabled is defined as foo, expect error": {
			attr: map[string]string{
				"csi.cert-manager.io/pkcs12-enable":   "foo",
				"csi.cert-manager.io/pkcs12-filename": "my-file",
				"csi.cert-manager.io/pkcs12-password": "password",
			},
			expErr: field.ErrorList{
				field.NotSupported(basePath.Child("csi.cert-manager.io/pkcs12-enable"), "foo", []string{"true", "false"}),
			},
		},
		"if key and password is not defined, and enabled is defined as true, expect error": {
			attr: map[string]string{
				"csi.cert-manager.io/pkcs12-enable": "true",
			},
			expErr: field.ErrorList{
				field.Required(basePath.Child("csi.cert-manager.io/pkcs12-filename"), "required attribute when PKCS12 KeyStore is enabled"),
				field.Required(basePath.Child("csi.cert-manager.io/pkcs12-password"), "required attribute when PKCS12 KeyStore is enabled"),
			},
		},
		"if key and password is defined as empty string, and enabled is defined as true, expect error": {
			attr: map[string]string{
				"csi.cert-manager.io/pkcs12-enable":   "true",
				"csi.cert-manager.io/pkcs12-filename": "",
				"csi.cert-manager.io/pkcs12-password": "",
			},
			expErr: field.ErrorList{
				field.Required(basePath.Child("csi.cert-manager.io/pkcs12-filename"), "required attribute when PKCS12 KeyStore is enabled"),
				field.Required(basePath.Child("csi.cert-manager.io/pkcs12-password"), "required attribute when PKCS12 KeyStore is enabled"),
			},
		},
		"if key and password is defined, and enabled is defined as true, expect no error": {
			attr: map[string]string{
				"csi.cert-manager.io/pkcs12-enable":   "true",
				"csi.cert-manager.io/pkcs12-filename": "my-file",
				"csi.cert-manager.io/pkcs12-password": "password",
			},
			expErr: nil,
		},
		"if key and password is defined, and enabled is defined as true, expect no error foo": {
			attr: map[string]string{
				"csi.cert-manager.io/pkcs12-enable":   "true",
				"csi.cert-manager.io/pkcs12-filename": "/my-file",
				"csi.cert-manager.io/pkcs12-password": "password",
			},
			expErr: nil,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.EqualValues(t, test.expErr, pkcs12Values(basePath, test.attr))
		})
	}
}

func Test_filename(t *testing.T) {
	basePath := field.NewPath("root")

	tests := map[string]struct {
		filename string
		expErr   field.ErrorList
	}{
		"a filename which is absolute should error": {
			filename: "/foo/bar",
			expErr: field.ErrorList{
				field.Invalid(basePath, "/foo/bar", "filename must not be an absolute path"),
				field.Invalid(basePath, "/foo/bar", "filename must not include '/'"),
			},
		},
		"a filename which has a prefix of '..' should error": {
			filename: "...foobar",
			expErr: field.ErrorList{
				field.Invalid(basePath, "...foobar", "filename must not start with '..'"),
			},
		},
		"a filename which includes '/' should error": {
			filename: "foo/bar",
			expErr: field.ErrorList{
				field.Invalid(basePath, "foo/bar", "filename must not include '/'"),
			},
		},
		"a filename which includes ' ' at the beginning should error": {
			filename: "  foo",
			expErr: field.ErrorList{
				field.Invalid(basePath, "  foo", "filename must not include leading or trailing spaces"),
			},
		},
		"a filename which includes ' ' at the end should error": {
			filename: "foo  ",
			expErr: field.ErrorList{
				field.Invalid(basePath, "foo  ", "filename must not include leading or trailing spaces"),
			},
		},
		"a filename which includes ' ' at the end or beginning should error": {
			filename: " foo ",
			expErr: field.ErrorList{
				field.Invalid(basePath, " foo ", "filename must not include leading or trailing spaces"),
			},
		},
		"a filename which is too long should error": {
			filename: "foofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoo",
			expErr: field.ErrorList{
				field.Invalid(basePath, "foofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoofoo", "filename must be no longer than 255 characters"),
			},
		},
		"a valid filename should not error": {
			filename: "foo.bar",
			expErr:   nil,
		},
		"a filename which includes '..' in the middle should not error": {
			filename: "foo...bar",
			expErr:   nil,
		},
		"a filename which includes '..' at the end should not error": {
			filename: "foobar...",
			expErr:   nil,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.expErr, filename(basePath, test.filename))
		})
	}
}

func Test_uniqueFilePaths(t *testing.T) {
	basePath := field.NewPath("root")

	tests := map[string]struct {
		paths  map[string]string
		expErr field.ErrorList
	}{
		"if no paths, expect no error": {
			paths:  map[string]string{},
			expErr: nil,
		},
		"if all paths are unique, expect no error": {
			paths: map[string]string{
				"a": "1", "b": "2", "c": "3",
			},
			expErr: nil,
		},
		"if some paths have duplicates, expect error": {
			paths: map[string]string{
				"a": "1", "b": "2", "c": "2", "d": "4",
			},
			expErr: field.ErrorList{
				field.Duplicate(basePath.Child("b"), "2"),
				field.Duplicate(basePath.Child("c"), "2"),
			},
		},
		"if some other paths have duplicates, expect error": {
			paths: map[string]string{
				"a": "1", "b": "2", "c": "3", "d": "1",
			},
			expErr: field.ErrorList{
				field.Duplicate(basePath.Child("a"), "1"),
				field.Duplicate(basePath.Child("d"), "1"),
			},
		},
		"if all paths have duplicates, error": {
			paths: map[string]string{
				"a": "1", "b": "2", "c": "2", "d": "1",
			},
			expErr: field.ErrorList{
				field.Duplicate(basePath.Child("a"), "1"),
				field.Duplicate(basePath.Child("b"), "2"),
				field.Duplicate(basePath.Child("c"), "2"),
				field.Duplicate(basePath.Child("d"), "1"),
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.EqualValues(t, test.expErr, uniqueFilePaths(basePath, test.paths))
		})
	}
}
