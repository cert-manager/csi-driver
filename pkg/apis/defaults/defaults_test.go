/*
Copyright 2022 The cert-manager Authors.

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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_SetDefaultAttributes_keyDefaults(t *testing.T) {
	tests := map[string]struct {
		input     map[string]string
		expOutput map[string]string
	}{
		"if no algorithm is given, expect RSA defaults with unchanged key usages": {
			input: map[string]string{},
			expOutput: map[string]string{
				"csi.cert-manager.io/key-algorithm": "RSA",
				"csi.cert-manager.io/key-encoding":  "PKCS1",
				"csi.cert-manager.io/key-size":      "2048",
				"csi.cert-manager.io/key-usages":    "digital signature,key encipherment",
			},
		},
		"if MLDSA algorithm is given in lower case, expect it normalized with ML-DSA-44, PKCS8 and digital signature only": {
			input: map[string]string{
				"csi.cert-manager.io/key-algorithm": "mldsa",
			},
			expOutput: map[string]string{
				"csi.cert-manager.io/key-algorithm": "MLDSA",
				"csi.cert-manager.io/key-encoding":  "PKCS8",
				"csi.cert-manager.io/key-size":      "44",
				"csi.cert-manager.io/key-usages":    "digital signature",
			},
		},
		"if MLDSA algorithm is given with a size and key usages, expect them to be kept": {
			input: map[string]string{
				"csi.cert-manager.io/key-algorithm": "MLDSA",
				"csi.cert-manager.io/key-size":      "87",
				"csi.cert-manager.io/key-usages":    "digital signature,client auth",
			},
			expOutput: map[string]string{
				"csi.cert-manager.io/key-algorithm": "MLDSA",
				"csi.cert-manager.io/key-encoding":  "PKCS8",
				"csi.cert-manager.io/key-size":      "87",
				"csi.cert-manager.io/key-usages":    "digital signature,client auth",
			},
		},
	}

	keys := []string{
		"csi.cert-manager.io/key-algorithm",
		"csi.cert-manager.io/key-encoding",
		"csi.cert-manager.io/key-size",
		"csi.cert-manager.io/key-usages",
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			out, err := SetDefaultAttributes(test.input)
			require.NoError(t, err)
			for _, k := range keys {
				assert.Equal(t, test.expOutput[k], out[k], k)
			}
		})
	}
}

func Test_pkcs12Values(t *testing.T) {
	tests := map[string]struct {
		input     map[string]string
		expOutput map[string]string
	}{
		"if attributes are empty, expect no PKCS12 attributes": {
			input:     map[string]string{},
			expOutput: map[string]string{},
		},
		"if PKCS12 enable attribute present, expect PKCS12 attributes present": {
			input: map[string]string{
				"csi.cert-manager.io/pkcs12-enable": "foo",
			},
			expOutput: map[string]string{
				"csi.cert-manager.io/pkcs12-enable":   "foo",
				"csi.cert-manager.io/pkcs12-filename": "keystore.p12",
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			out := test.input
			setDefaultKeyStorePKCS12(out)
			assert.Equal(t, test.expOutput, out)
		})
	}
}
