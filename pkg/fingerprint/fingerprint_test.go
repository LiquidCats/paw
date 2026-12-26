package fingerprint_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/LiquidCats/paw/pkg/fingerprint"
)

func TestFingerprinter_Compute(t *testing.T) {
	tests := []struct {
		name string
		fp   *fingerprint.Fingerprinter
		data []byte
		want string
	}{
		{
			name: "default sha512 base64url",
			fp:   fingerprint.NewSHA512(),
			data: []byte("abc"),
			want: "sha512:3a81oZNherrMQXNJriBBMRLm-k6JqX6iCp7u5ktV05ohkpkqJ0_BqDa6PCOj_uu9RU1EI2Q86A4qmslPpUyknw",
		},
		{
			name: "custom hash and encoder",
			fp:   fingerprint.New("sha256", sha256.New, hex.EncodeToString),
			data: []byte("abc"),
			want: "sha256:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.fp.Compute(tt.data))
		})
	}
}

func TestFingerprinter_ComputeIsStable(t *testing.T) {
	fp := fingerprint.NewSHA512()

	assert.Equal(t, fp.Compute([]byte("abc")), fp.Compute([]byte("abc")))
	assert.NotEqual(t, fp.Compute([]byte("abc")), fp.Compute([]byte("abd")))
}
