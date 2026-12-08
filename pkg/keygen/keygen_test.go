/*
Copyright 2026 The cert-manager Authors.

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

package keygen

import (
	"crypto/mldsa"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"testing"

	"github.com/cert-manager/cert-manager/pkg/util/pki"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cert-manager/csi-driver/pkg/apis/defaults"
	csiapi "github.com/cert-manager/csi-driver/pkg/apis/v1alpha1"
)

func Test_newKey_MLDSA(t *testing.T) {
	tests := map[string]struct {
		size      string
		expParams mldsa.Parameters
		expSigAlg x509.SignatureAlgorithm
	}{
		"if no size is given, expect ML-DSA-44": {
			size:      "",
			expParams: mldsa.MLDSA44(),
			expSigAlg: x509.MLDSA44,
		},
		"if size is 65, expect ML-DSA-65": {
			size:      "65",
			expParams: mldsa.MLDSA65(),
			expSigAlg: x509.MLDSA65,
		},
		"if size is 87, expect ML-DSA-87": {
			size:      "87",
			expParams: mldsa.MLDSA87(),
			expSigAlg: x509.MLDSA87,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			attrs, err := defaults.SetDefaultAttributes(map[string]string{
				csiapi.KeyAlgorithmKey: "mldsa",
				csiapi.KeySizeKey:      test.size,
			})
			require.NoError(t, err)

			key, err := newKey(attrs)
			require.NoError(t, err)

			sk, ok := key.(*mldsa.PrivateKey)
			require.True(t, ok, "expected *mldsa.PrivateKey, got %T", key)
			assert.Equal(t, test.expParams, sk.PublicKey().Parameters())

			// The key must be usable to sign the CertificateRequest sent to
			// cert-manager.
			csrDER, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{
				Subject: pkix.Name{CommonName: "test"},
			}, key)
			require.NoError(t, err)
			csr, err := x509.ParseCertificateRequest(csrDER)
			require.NoError(t, err)
			require.NoError(t, csr.CheckSignature())
			assert.Equal(t, test.expSigAlg, csr.SignatureAlgorithm)

			// The key must survive the PKCS#8 encoding written to the volume,
			// so that it can be reused on renewal.
			der, err := x509.MarshalPKCS8PrivateKey(key)
			require.NoError(t, err)
			decoded, err := pki.DecodePrivateKeyBytes(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
			require.NoError(t, err)
			assert.True(t, sk.Equal(decoded), "decoded private key does not match")
		})
	}
}

func Test_newKey_MLDSAInvalidSize(t *testing.T) {
	_, err := newKey(map[string]string{
		csiapi.KeyAlgorithmKey: "MLDSA",
		csiapi.KeySizeKey:      "256",
	})
	assert.Error(t, err)
}
