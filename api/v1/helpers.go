package apiv1

import "Luna.LMS/server/entities"

func authenticateRole(actorRole entities.AccountRole, targetRole entities.AccountRole, minRole entities.AccountRole) bool {
	getRolePrio := func(role entities.AccountRole) int {
		switch role {
		case entities.AccountRoleAdministrator:
			return -100
		case entities.AccountRoleModerator:
			return 0
		case entities.AccountRoleCourseManager:
			return 100
		case entities.AccountRoleStudent:
			return 200
		default:
			return 1000
		}
	}

	return getRolePrio(actorRole) < getRolePrio(targetRole) &&
		getRolePrio(actorRole) <= getRolePrio(minRole)
}
