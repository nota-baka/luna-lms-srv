package apiv1

import (
	"errors"

	"Luna.LMS/server/api"
	"Luna.LMS/server/config"
	"Luna.LMS/server/db"
)

type APIv1Wrapper struct {
	dbw            db.DB
	srvWrapper     *SrvWrapper
	authWrapper    *AuthWrapper
	accountWrapper *AccountWrapper
	courseWrapper  *CourseWrapper
	taskWrapper    *TasksWrapper
	midwareWrapper *MiddlewareWrapper
}

func (w *APIv1Wrapper) Srv() api.Srv {
	return w.srvWrapper
}

func (w *APIv1Wrapper) Auth() api.Auth {
	return w.authWrapper
}

func (w *APIv1Wrapper) Account() api.Account {
	return w.accountWrapper
}

func (w *APIv1Wrapper) Course() api.Course {
	return w.courseWrapper
}

func (w *APIv1Wrapper) Task() api.Task {
	return w.taskWrapper
}

func (w *APIv1Wrapper) Middleware() api.Middleware {
	return w.midwareWrapper
}

// NewAPIv1Wrapper creates new APIv1 handler with provided database wrapper
func NewAPIv1Wrapper(dbw db.DB, serverMode config.ServerMode) (*APIv1Wrapper, error) {
	if dbw == nil {
		return nil, errors.New("failed to create apiv1 wrapper: provided with nil")
	}

	debugMode := serverMode == config.ServerModeDebug

	return &APIv1Wrapper{
		dbw:            dbw,
		srvWrapper:     &SrvWrapper{dbw: dbw, debugMode: debugMode},
		authWrapper:    &AuthWrapper{dbw: dbw, debugMode: debugMode},
		accountWrapper: &AccountWrapper{dbw: dbw, debugMode: debugMode},
		courseWrapper:  &CourseWrapper{dbw: dbw, debugMode: debugMode},
		taskWrapper:    &TasksWrapper{dbw: dbw, debugMode: debugMode},
		midwareWrapper: &MiddlewareWrapper{dbw: dbw, debugMode: debugMode}}, nil
}
