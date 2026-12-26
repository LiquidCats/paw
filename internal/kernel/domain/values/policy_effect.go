package values

type PolicyEffect int

const (
	PolicyEffectUnknown PolicyEffect = iota
	PolicyEffectAllow
	PolicyEffectDeny
)

const (
	PolicyEffectNameUnknown = "unknown"
	PolicyEffectNameAllow   = "allow"
	PolicyEffectNameDeny    = "deny"
)

var policyEffectNames = map[PolicyEffect]string{
	PolicyEffectUnknown: PolicyEffectNameUnknown,
	PolicyEffectAllow:   PolicyEffectNameAllow,
	PolicyEffectDeny:    PolicyEffectNameDeny,
}

var policyEffectValues = map[string]PolicyEffect{
	PolicyEffectNameUnknown: PolicyEffectUnknown,
	PolicyEffectNameAllow:   PolicyEffectAllow,
	PolicyEffectNameDeny:    PolicyEffectDeny,
}

func (e PolicyEffect) String() string {
	if s, ok := policyEffectNames[e]; ok {
		return s
	}
	return PolicyEffectNameUnknown
}

func ParsePolicyEffect(s string) PolicyEffect {
	if e, ok := policyEffectValues[s]; ok {
		return e
	}

	return PolicyEffectUnknown
}
