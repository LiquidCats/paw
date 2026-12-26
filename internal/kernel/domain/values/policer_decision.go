package values

type PolicerDecision int

const (
	PolicerDecisionUnknown PolicerDecision = iota
	PolicerDecisionAllow
	PolicerDecisionDeny
	PolicerDecisionConsensusRequired
)

const (
	PolicerDecisionNameUnknown = "unknown"
	PolicerDecisionNameAllow   = "allow"
	PolicerDecisionNameDeny    = "deny"
	PolicerDecisionNameCon     = "consensus_required"
)

var policerDecisionNames = map[PolicerDecision]string{
	PolicerDecisionUnknown:           PolicerDecisionNameUnknown,
	PolicerDecisionAllow:             PolicerDecisionNameAllow,
	PolicerDecisionDeny:              PolicerDecisionNameDeny,
	PolicerDecisionConsensusRequired: PolicerDecisionNameCon,
}

var policerDecisionValues = map[string]PolicerDecision{
	PolicerDecisionNameUnknown: PolicerDecisionUnknown,
	PolicerDecisionNameAllow:   PolicerDecisionAllow,
	PolicerDecisionNameDeny:    PolicerDecisionDeny,
	PolicerDecisionNameCon:     PolicerDecisionConsensusRequired,
}

func (d PolicerDecision) IsUnknown() bool {
	return d == PolicerDecisionUnknown
}

func (d PolicerDecision) String() string {
	if s, ok := policerDecisionNames[d]; ok {
		return s
	}
	return PolicerDecisionNameUnknown
}

func ParsePolicerDecision(s string) PolicerDecision {
	if d, ok := policerDecisionValues[s]; ok {
		return d
	}

	return PolicerDecisionUnknown
}
