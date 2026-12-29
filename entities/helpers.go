package entities

func getRolePrio(role AccountRole) int {
	switch role {
	case AccountRoleAdministrator:
		return 0
	case AccountRoleModerator:
		return 100
	case AccountRoleCourseManager:
		return 200
	case AccountRoleStudent:
		return 300
	default:
		return 400
	}
}

// Compare compares roles by their priority
// Returns negative number if current role is higher than other
// Returns positive number if current role is lower than other
// Returns zero if current role iis identical to other
func (r AccountRole) Compare(o AccountRole) int {
	return getRolePrio(r) - getRolePrio(o)
}
