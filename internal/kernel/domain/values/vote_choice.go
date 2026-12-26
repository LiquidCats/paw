package values

type VoteChoice int

const (
	VoteChoiceUnknown VoteChoice = iota
	VoteChoiceApprove
	VoteChoiceDeny
)

const (
	VoteChoiceNameUnknown = "unknown"
	VoteChoiceNameApprove = "approve"
	VoteChoiceNameDeny    = "deny"
)

var voteChoiceNames = map[VoteChoice]string{
	VoteChoiceUnknown: VoteChoiceNameUnknown,
	VoteChoiceApprove: VoteChoiceNameApprove,
	VoteChoiceDeny:    VoteChoiceNameDeny,
}

var voteChoiceValues = map[string]VoteChoice{
	VoteChoiceNameUnknown: VoteChoiceUnknown,
	VoteChoiceNameApprove: VoteChoiceApprove,
	VoteChoiceNameDeny:    VoteChoiceDeny,
}

func (v VoteChoice) IsUnknown() bool {
	return v == VoteChoiceUnknown
}

func (v VoteChoice) String() string {
	s, ok := voteChoiceNames[v]
	if !ok {
		return VoteChoiceNameUnknown
	}

	return s
}

func ParseVoteChoice(s string) VoteChoice {
	if v, ok := voteChoiceValues[s]; ok {
		return v
	}

	return VoteChoiceUnknown
}
