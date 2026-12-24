package entities

type AccountFlag struct {
	Id           bool
	Role         bool
	Name         bool
	Email        bool
	PasswordHash bool
}

type DeviceFlag struct {
	Id             bool
	AccountId      bool
	LastOnlineAt   bool
	TokenHash      bool
	TokenExpiresAt bool
}

type TOTPFlag struct {
	AccountId      bool
	SecretEnc      bool
	LastUsedStep   bool
	FailedAttempts bool
	LockedUntil    bool
	Confirmed      bool
}

type TOTPAttemptFlag struct {
	Id        bool
	AccountId bool
	ExpiresAt bool
}

type CourseFlag struct {
	Id          bool
	Title       bool
	Description bool
	Keywords    bool
	StartsAt    bool
	EndsAt      bool
	Managers    bool
}

type TaskFlag struct {
	Id             bool
	Title          bool
	Visible        bool
	StartsAt       bool
	EndsAt         bool
	MaxSessionTime bool
}
