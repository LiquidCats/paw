package entities

import "github.com/LiquidCats/paw/internal/kernel/domain/values"

type Stamp struct {
	DigestType                   values.DigestType
	SignatureType                values.SignatureType
	Digest, Signature, PublicKey []byte
}
