package values

type SignatureType int

const (
	SignatureTypeUnknown SignatureType = iota
	SignatureTypeEd25519
	SignatureTypeP256
)

const (
	SignatureTypeUnknownName = "unknown"
	SignatureTypeEd25519Name = "ED25519"
	SignatureTypeP256Name    = "P256"
)

var signatureTypeNames = map[SignatureType]string{
	SignatureTypeUnknown: SignatureTypeUnknownName,
	SignatureTypeEd25519: SignatureTypeEd25519Name,
	SignatureTypeP256:    SignatureTypeP256Name,
}

var signatureTypeValues = map[string]SignatureType{
	SignatureTypeUnknownName: SignatureTypeUnknown,
	SignatureTypeEd25519Name: SignatureTypeEd25519,
	SignatureTypeP256Name:    SignatureTypeP256,
}

func (s SignatureType) IsUnknown() bool {
	return s == SignatureTypeUnknown
}

func (s SignatureType) String() string {
	if v, ok := signatureTypeNames[s]; ok {
		return v
	}
	return SignatureTypeUnknownName
}

func ParseSignatureType(s string) SignatureType {
	if v, ok := signatureTypeValues[s]; ok {
		return v
	}

	return SignatureTypeUnknown
}
