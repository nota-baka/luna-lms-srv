package entities

import "time"

type AccountRole string

const (
	AccountRoleUndefined     AccountRole = "undefined"
	AccountRoleStudent       AccountRole = "student"
	AccountRoleCourseManager AccountRole = "course_manager"
	AccountRoleModerator     AccountRole = "moderator"
	AccountRoleAdministrator AccountRole = "administrator"
)

type Account struct {
	Id           string      `db:"id"`
	Role         AccountRole `db:"role"`
	Name         string      `db:"name"`
	Email        string      `db:"email_address"`
	PasswordHash []byte      `db:"password_hash"`
	IsDeleted    bool        `db:"is_deleted"`
}

type AccountSafe struct {
	Id        string      `json:"id" db:"id"`
	Role      AccountRole `json:"role" db:"role"`
	Name      string      `json:"name" db:"name"`
	Email     string      `json:"email" db:"email_address"`
	IsDeleted bool        `json:"is_deleted" db:"is_deleted"`
}

type AccountInfo struct {
	Id    string `json:"id" db:"id"`
	Name  string `json:"name" db:"name"`
	Email string `json:"email" db:"email_address"`
}

type Device struct {
	Id             string    `db:"id"`
	AccountId      string    `db:"account_id"`
	LastOnlineAt   time.Time `db:"last_online_at"`
	TokenHash      []byte    `db:"session_token_hash"`
	TokenExpiresAt time.Time `db:"session_expires_at"`
}

type TOTP struct {
	AccountId      string    `db:"account_id"`
	SecretEnc      string    `db:"secret_enc"`
	LastUsedStep   int64     `db:"last_used_step"`
	FailedAttempts int       `db:"failed_attempts"`
	LockedUntil    time.Time `db:"locked_until"`
	Confirmed      bool      `db:"confirmed"`
}

type TOTPAttempt struct {
	Id        string    `db:"id"`
	AccountId string    `db:"account_id"`
	ExpiresAt time.Time `db:"expires_at"`
}

type Course struct {
	Id          string     `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description" db:"description"`
	Keywords    []string   `json:"keywords" db:"keywords"`
	StartsAt    time.Time  `json:"starts_at" db:"starts_at"`
	EndsAt      *time.Time `json:"ends_at" db:"ends_at"`
}

type CourseSafe struct {
	Id          string     `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description" db:"description"`
	Keywords    []string   `json:"keywords" db:"keywords"`
	StartsAt    time.Time  `json:"starts_at" db:"starts_at"`
	EndsAt      *time.Time `json:"ends_at" db:"ends_at"`
	IsDeleted   bool       `json:"is_deleted" db:"is_deleted"`
}

type Task struct {
	Id             string     `json:"id" db:"id"`
	Title          string     `json:"title" db:"title"`
	Visible        bool       `json:"visible" db:"visible"`
	StartsAt       time.Time  `json:"starts_at" db:"starts_at"`
	EndsAt         *time.Time `json:"ends_at" db:"ends_at"`
	MaxSessionTime int        `json:"max_session_time" db:"max_session_time"`
}
