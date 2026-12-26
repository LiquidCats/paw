package values

import (
	"github.com/rotisserie/eris"
)

var (
	ErrInvalidDigestType = eris.New("invalid digest type")
)

type DigestType int

const (
	DigestTypeUnknown DigestType = iota
	DigestTypeSHA256
	DigestTypeSHA512
)

const (
	DigestTypeNameUnknown = "UNKNOWN"
	DigestTypeNameSHA256  = "SHA256"
	DigestTypeNameSHA512  = "SHA512"
)

var digestTypeNames = map[DigestType]string{
	DigestTypeUnknown: DigestTypeNameUnknown,
	DigestTypeSHA256:  DigestTypeNameSHA256,
	DigestTypeSHA512:  DigestTypeNameSHA512,
}

var digestTypeValues = map[string]DigestType{
	DigestTypeNameUnknown: DigestTypeUnknown,
	DigestTypeNameSHA256:  DigestTypeSHA256,
	DigestTypeNameSHA512:  DigestTypeSHA512,
}

func (dt DigestType) IsUnknown() bool {
	return dt == DigestTypeUnknown
}

func (dt DigestType) String() string {
	return digestTypeNames[dt]
}

func ParseDigestType(s string) (DigestType, error) {
	if dt, ok := digestTypeValues[s]; ok {
		return dt, nil
	}

	return 0, ErrInvalidDigestType
}
