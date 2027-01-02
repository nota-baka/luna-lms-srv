package api

import (
	"Luna.LMS/server/entities"
	"github.com/gin-gonic/gin"
)

type Srv interface {
	Ping(g *gin.Context)
}

type Auth interface {
	Login(g *gin.Context)
	Logout(g *gin.Context)
	LoginWithTOTP(g *gin.Context)
	SetupTOTPInit(g *gin.Context)
	SetupTOTPConfirm(g *gin.Context)
}

type Account interface {
	Add(g *gin.Context)
	GetPaged(g *gin.Context)
	GetById(g *gin.Context)
	Modify(g *gin.Context)
	SelfModify(g *gin.Context)
	Remove(g *gin.Context)
	Restore(g *gin.Context)
}

type Course interface {
	Add(g *gin.Context)
	GetById(g *gin.Context)
	GetPaged(g *gin.Context)
	// Modify(g *gin.Context)
	// Remove(g *gin.Context)
	// Restore(g *gin.Context)
	AddParticipants(g *gin.Context)
	GetParticipantsPaged(g *gin.Context)
	RemoveParticipants(g *gin.Context)
	AddManagers(g *gin.Context)
	GetManagersPaged(g *gin.Context)
	RemoveManagers(g *gin.Context)
}

type Task interface {
	Add(g *gin.Context)
	GetPaged(g *gin.Context)
	//Modify(g *gin.Context)
	//Remove(g *gin.Context)

	//LiveStart(g *gin.Context)
	//LiveEnd(g *gin.Context)
}

type Middleware interface {
	Authenticator() gin.HandlerFunc
	PagedQueryParamsValidator() gin.HandlerFunc
	Authoriser(minRole entities.AccountRole) gin.HandlerFunc
}

type API interface {
	Srv() Srv
	Auth() Auth
	Account() Account
	Course() Course
	Task() Task
	Middleware() Middleware
}
