package fingerprint

import (
	"crypto/sha512"
	"encoding/base64"
	"hash"

	"github.com/LiquidCats/paw/internal/kernel/ports"
)

var _ ports.Fingerprinter = (*Fingerprinter)(nil)

// Fingerprinter hashes data and returns "<name>:<encoded digest>", e.g. "sha512:3a81oZ...".
type Fingerprinter struct {
	name    string
	newHash func() hash.Hash
	encode  func([]byte) string
}

// New builds a Fingerprinter. name is the prefix and must describe newHash.
// encode is any func([]byte) string, e.g. base64.StdEncoding.EncodeToString or hex.EncodeToString.
func New(name string, newHash func() hash.Hash, encode func([]byte) string) *Fingerprinter {
	return &Fingerprinter{name: name, newHash: newHash, encode: encode}
}

// NewSHA512 is the default: SHA-512, unpadded URL-safe base64 (same as the stamp headers).
func NewSHA512() *Fingerprinter {
	return New("sha512", sha512.New, base64.RawURLEncoding.EncodeToString)
}

// Compute implements [ports.Fingerprinter]. Safe for concurrent use: a fresh hash per call.
func (f *Fingerprinter) Compute(data []byte) string {
	h := f.newHash()
	h.Write(data) // hash.Hash.Write never returns an error

	return f.name + ":" + f.encode(h.Sum(nil))
}
