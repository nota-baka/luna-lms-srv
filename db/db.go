package db

import (
	"context"

	"Luna.LMS/server/entities"
	"github.com/gin-gonic/gin"
)

type Accounts interface {
	Add(c context.Context, acc entities.Account) error
	GetPaged(c context.Context, opts entities.AccountOrderFilterOpts, page int, pageSize int) ([]entities.AccountSafe, int, int, error)
	GetById(c context.Context, id string) (entities.Account, error)
	GetByDeviceId(c context.Context, id string) (entities.Account, error)
	GetByEmail(c context.Context, email string) (entities.Account, error)
	Modify(c context.Context, acc entities.Account, flags entities.AccountFlag) error
	RemoveById(c context.Context, id string) error
	RestoreById(c context.Context, id string) error

	Exist(c context.Context, ids []string, role entities.AccountRole) error
}

type TOTPs interface {
	Add(c context.Context, totp entities.TOTP) error
	GetByAccountId(c context.Context, id string) (entities.TOTP, error)
	Modify(c context.Context, totp entities.TOTP, flags entities.TOTPFlag) error
	RemoveById(c context.Context, id string) error
}

type TOTPsAttempts interface {
	Add(c context.Context, attempt entities.TOTPAttempt) error
	GetById(c context.Context, id string) (entities.TOTPAttempt, error)
	Modify(c context.Context, attempt entities.TOTPAttempt, flags entities.TOTPAttemptFlag) error
	RemoveById(c context.Context, id string) error
}

type Devices interface {
	Add(c context.Context, dev entities.Device) error
	GetById(c context.Context, id string) (entities.Device, error)
	GetByAccountId(c context.Context, id string) ([]entities.Device, error)
	Modify(c context.Context, dev entities.Device, flags entities.DeviceFlag) error
	RemoveById(c context.Context, id string) error
}

type Courses interface {
	Add(c context.Context, crs entities.Course) error
	GetById(c context.Context, id string) (entities.Course, error)
	GetPaged(c context.Context, acc entities.Account, page int, pageSize int) ([]entities.CourseSafe, int, error)
	Modify(c context.Context, crs entities.Course, flags entities.CourseFlag) error
	Remove(c context.Context, id string) error
	Restore(c context.Context, id string) error

	AddParticipants(c context.Context, crsId string, accIds []string) error
	GetParticipantsPaged(c context.Context, crsId string, page int, pageSize int) ([]entities.Account, int, error)
	RemoveParticipants(c context.Context, crsId string, accIds []string) error

	AddManagers(c context.Context, crsId string, accIds []string) error
	GetManagersPaged(c context.Context, crsId string, page int, pageSize int) ([]entities.Account, int, error)
	RemoveManagers(c context.Context, crsId string, accIds []string) error

	AccountStatus(c context.Context, crsId string, accId string) (entities.AccountRole, error)
	AreParticipants(c context.Context, crsId string, accIds []string) error
	AreManagers(c context.Context, crsId string, accIds []string) error
}

type Tasks interface {
	Add(c context.Context, task entities.Task, crsId string) error
	GetPaged(c context.Context, crsId string, onlyVisible bool, page int, pageSize int) ([]entities.Task, int, error)
	Modify(c context.Context, task entities.Task, flags entities.TaskFlag) error
	Remove(c context.Context, id string) error

	// GetScore(c context.Context, taskId string) (int, int, error)
}

type DB interface {
	Accounts() Accounts
	TOTPs() TOTPs
	TOTPsAttempts() TOTPsAttempts
	Devices() Devices
	Courses() Courses
	Tasks() Tasks
	Close() error
	TxMiddleware() gin.HandlerFunc
}
