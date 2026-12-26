package values

type CredentialType int

const (
	CredentialTypeUnknown CredentialType = iota
	CredentialTypePasskey
	CredentialTypeApiKey
)

const (
	CredentialTypeNameUnknown = "unknown"
	CredentialTypeNamePasskey = "passkey"
	CredentialTypeNameApiKey  = "api_key"
)

var credentialTypeNames = map[CredentialType]string{
	CredentialTypeUnknown: CredentialTypeNameUnknown,
	CredentialTypePasskey: CredentialTypeNamePasskey,
	CredentialTypeApiKey:  CredentialTypeNameApiKey,
}

var credentialTypeValues = map[string]CredentialType{
	CredentialTypeNameUnknown: CredentialTypeUnknown,
	CredentialTypeNamePasskey: CredentialTypePasskey,
	CredentialTypeNameApiKey:  CredentialTypeApiKey,
}

func (c CredentialType) String() string {
	if s, ok := credentialTypeNames[c]; ok {
		return s
	}
	return CredentialTypeNameUnknown
}

func (c CredentialType) IsUnknown() bool {
	return c == CredentialTypeUnknown
}

func ParseCredentialType(s string) CredentialType {
	if c, ok := credentialTypeValues[s]; ok {
		return c
	}

	return CredentialTypeUnknown
}
