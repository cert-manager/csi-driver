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

package pkcs12

import (
	"bytes"
	"crypto"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"

	"github.com/cert-manager/cert-manager/pkg/util/pki"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"software.sslmate.com/src/go-pkcs12"

	"github.com/cert-manager/csi-driver/test/unit"
)

func Test_Handle(t *testing.T) {
	root := unit.MustCreateBundle(t, nil, "root")

	tests := map[string]struct {
		attributes map[string]string
		pk         crypto.PrivateKey
		chainPEM   []byte
		expFiles   []string
		expErr     bool
	}{
		"if no PKCS12 attributes provided, expect no files written": {
			attributes: map[string]string{},
			pk:         root.PK,
			chainPEM:   root.PEM,
			expFiles:   []string{},
			expErr:     false,
		},
		"if PKCS12 enabled with options, expect file written": {
			attributes: map[string]string{
				"csi.cert-manager.io/pkcs12-enable":   "true",
				"csi.cert-manager.io/pkcs12-password": "my-password",
				"csi.cert-manager.io/pkcs12-filename": "crt.p12",
			},
			pk:       root.PK,
			chainPEM: root.PEM,
			expFiles: []string{"crt.p12"},
			expErr:   false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			files := make(map[string][]byte)
			err := Handle(test.attributes, files, test.pk, test.chainPEM)
			assert.NoError(t, err)

			var gotFiles []string
			for k := range files {
				gotFiles = append(gotFiles, k)
			}
			assert.ElementsMatch(t, test.expFiles, gotFiles)
		})
	}
}

func Test_create(t *testing.T) {
	root := unit.MustCreateBundle(t, nil, "root")
	int1 := unit.MustCreateBundle(t, root, "int1")
	int2 := unit.MustCreateBundle(t, int1, "int2")
	mldsaLeaf := mustCreateMLDSALeaf(t, int1)

	tests := map[string]struct {
		pk       crypto.PrivateKey
		chainPEM []byte
		expPK    crypto.PrivateKey
		expCert  *x509.Certificate
		expCAs   []*x509.Certificate
		expErr   bool
	}{
		"if chain is empty, then expect error": {
			pk:       int2.PK,
			chainPEM: []byte{},
			expPK:    nil,
			expCert:  nil,
			expCAs:   nil,
			expErr:   true,
		},
		"if chain contains single certificate, expect it is encoded": {
			pk:       int2.PK,
			chainPEM: int2.PEM,
			expPK:    int2.PK,
			expCert:  int2.Cert,
			expCAs:   nil,
			expErr:   false,
		},
		"if chain contains multiple certificates, expect it is encoded and splits cas from leaf": {
			pk:       int2.PK,
			chainPEM: bytes.Join([][]byte{int2.PEM, int1.PEM, root.PEM}, []byte("\n")),
			expPK:    int2.PK,
			expCert:  int2.Cert,
			expCAs:   []*x509.Certificate{int1.Cert, root.Cert},
			expErr:   false,
		},
		"if leaf has an ML-DSA key, expect it is encoded": {
			pk:       mldsaLeaf.PK,
			chainPEM: bytes.Join([][]byte{mldsaLeaf.PEM, int1.PEM}, []byte("\n")),
			expPK:    mldsaLeaf.PK,
			expCert:  mldsaLeaf.Cert,
			expCAs:   []*x509.Certificate{int1.Cert},
			expErr:   false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			resp, err := create("test-password", test.pk, test.chainPEM)
			require.Equal(t, test.expErr, err != nil, "%v", err)

			if !test.expErr {
				pk, cert, cas, err := pkcs12.DecodeChain(resp, "test-password")
				require.NoError(t, err)

				// Compare with Equal, not assert.Equal. See the comment in
				// pkg/filestore/writer_test.go for why reflect.DeepEqual is
				// flaky for rsa.PrivateKey.
				assert.True(t, test.expPK.(interface{ Equal(crypto.PrivateKey) bool }).Equal(pk), "decoded private key does not match")
				assert.Equal(t, test.expCert, cert)
				assert.Equal(t, test.expCAs, cas)
			}
		})
	}
}

// mustCreateMLDSALeaf creates an ML-DSA-65 leaf certificate signed by issuer.
func mustCreateMLDSALeaf(t *testing.T, issuer *unit.CertBundle) *unit.CertBundle {
	pk, err := mldsa.GenerateKey(mldsa.MLDSA65())
	require.NoError(t, err)

	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	require.NoError(t, err)

	template := &x509.Certificate{
		Version:      3,
		SerialNumber: serialNumber,
		PublicKey:    pk.Public(),
		Subject:      pkix.Name{CommonName: "mldsa-leaf"},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(time.Minute),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}

	certPEM, cert, err := pki.SignCertificate(template, issuer.Cert, pk.Public(), issuer.PK)
	require.NoError(t, err)

	return &unit.CertBundle{PEM: certPEM, Cert: cert, PK: pk}
}
