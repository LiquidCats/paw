package values

type UserRole int

const (
	UserRoleUnknown UserRole = iota
	UserRoleAdmin
	UserRoleMember
)

const (
	UserRoleNameUnknown = "unknown"
	UserRoleNameAdmin   = "admin"
	UserRoleNameMember  = "member"
)

var userRoleNames = map[UserRole]string{
	UserRoleUnknown: UserRoleNameUnknown,
	UserRoleAdmin:   UserRoleNameAdmin,
	UserRoleMember:  UserRoleNameMember,
}

var userRoleValues = map[string]UserRole{
	UserRoleNameUnknown: UserRoleUnknown,
	UserRoleNameAdmin:   UserRoleAdmin,
	UserRoleNameMember:  UserRoleMember,
}

func (r UserRole) String() string {
	s, ok := userRoleNames[r]
	if !ok {
		return UserRoleNameUnknown
	}
	return s
}

func (r UserRole) IsUnknown() bool {
	return r == UserRoleUnknown
}

func (r UserRole) IsAdmin() bool {
	return r == UserRoleAdmin
}

func (r UserRole) IsMember() bool {
	return r == UserRoleMember
}

func ParseUserRole(s string) UserRole {
	if v, ok := userRoleValues[s]; ok {
		return v
	}
	return UserRoleUnknown
}
