package apiv1

import (
	"fmt"
	"net/http"
	"uuid"

	"Luna.LMS/server/cryptohelpers"
	"Luna.LMS/server/db"
	"Luna.LMS/server/entities"
	"github.com/gin-gonic/gin"
)

type AccountWrapper struct {
	dbw       db.DB
	debugMode bool
}

type RequestAccountAdd struct {
	Role         entities.AccountRole `json:"role" binding:"required"`
	Name         string               `json:"name" binding:"required"`
	EmailAddress string               `json:"email" binding:"required,email"`
	Password     string               `json:"password" binding:"required"`
}

type ResponseAccountAdd struct {
	AccountId string `json:"account_id"`
}

func (w *AccountWrapper) Add(g *gin.Context) {
	// Process request body
	var body RequestAccountAdd
	if err := g.ShouldBindJSON(&body); err != nil {
		g.AbortWithError(http.StatusBadRequest, err)
		return
	}

	// Check if actor is allowed to add account with specified role (or allowed to do that at all)
	actorRole, ok := g.Request.Context().Value("account_role").(entities.AccountRole)
	if !ok {
		g.AbortWithError(http.StatusInternalServerError, fmt.Errorf("failed to extract role from context"))
		return
	}

	// TODO: Make minimal required role be passed from separate middleware
	if !authenticateRole(actorRole, body.Role, entities.AccountRoleModerator) {
		g.AbortWithStatus(http.StatusForbidden)
		return
	}

	// Check if email is already taken
	if _, err := w.dbw.Accounts().GetByEmail(g.Request.Context(), body.EmailAddress); err == nil {
		g.AbortWithStatus(http.StatusConflict)
		return
	}

	// Hash password
	passhash, err := cryptohelpers.HashPassword(body.Password)
	if err != nil {
		g.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	// Create account entity
	acc := entities.Account{
		Id:           uuid.NewV7().String(),
		Role:         body.Role,
		Name:         body.Name,
		Email:        body.EmailAddress,
		PasswordHash: passhash,
	}

	// Try adding account to database
	if err := w.dbw.Accounts().Add(g.Request.Context(), &acc); err != nil {
		g.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	// Return OK status and account ID
	g.JSON(http.StatusOK, ResponseAccountAdd{AccountId: acc.Id})
}

type ResponseAccountGeyById struct {
	Role  entities.AccountRole `json:"role"`
	Name  string               `json:"name"`
	Email string               `json:"email"`
}

func (w *AccountWrapper) GetById(g *gin.Context) {
	accId := g.Param("id")

	acc, err := w.dbw.Accounts().GetById(g.Request.Context(), accId)
	if err != nil {
		g.AbortWithStatus(http.StatusNotFound)
		return
	}

	g.JSON(http.StatusOK, ResponseAccountGeyById{
		Role:  acc.Role,
		Name:  acc.Name,
		Email: acc.Email,
	})
}

type RequestAccountModify struct {
	Role         entities.AccountRole `json:"role"`
	Name         string               `json:"name"`
	EmailAddress string               `json:"email" binding:"omitempty,email"`
	Password     string               `json:"password"`
}

func (w *AccountWrapper) Modify(g *gin.Context) {
	actorId, ok := g.Request.Context().Value("account_id").(string)
	if !ok {
		g.AbortWithError(http.StatusInternalServerError, fmt.Errorf("failed to extract role from context"))
		return
	}

	actorRole, ok := g.Request.Context().Value("account_role").(entities.AccountRole)
	if !ok {
		g.AbortWithError(http.StatusInternalServerError, fmt.Errorf("failed to extract role from context"))
		return
	}

	targetId := g.Param("id")
	if targetId == "" {
		g.AbortWithStatus(http.StatusBadRequest)
		return
	}

	var body RequestAccountModify
	if err := g.ShouldBindBodyWithJSON(&body); err != nil {
		g.AbortWithError(http.StatusBadRequest, err)
		return
	}

	// Actor cannot modify their own role
	if actorId == targetId && body.Role != "" {
		g.AbortWithStatus(http.StatusForbidden)
		return
	} else {
		targetAcc, err := w.dbw.Accounts().GetById(g.Request.Context(), targetId)
		if err != nil {
			g.AbortWithStatus(http.StatusNotFound)
			return
		}

		if !authenticateRole(actorRole, targetAcc.Role, entities.AccountRoleStudent) {
			g.AbortWithStatus(http.StatusForbidden)
			return
		}

		// Checking if actor can set provided role
		if body.Role != "" && !authenticateRole(actorRole, body.Role, actorRole) {
			g.AbortWithStatus(http.StatusForbidden)
			return
		}
	}

	// Check if provided email is not already taken
	if body.EmailAddress != "" {
		if _, err := w.dbw.Accounts().GetByEmail(g.Request.Context(), body.EmailAddress); err == nil {
			g.AbortWithStatus(http.StatusConflict)
			return
		}
	}

	var passhash []byte

	// Hash password if it is presented
	if body.Password != "" {
		var err error
		passhash, err = cryptohelpers.HashPassword(body.Password)
		if err != nil {
			g.AbortWithError(http.StatusInternalServerError, err)
			return
		}
	}

	acc := entities.Account{
		Id:           targetId,
		Role:         body.Role,
		Name:         body.Name,
		Email:        body.EmailAddress,
		PasswordHash: passhash,
	}

	err := w.dbw.Accounts().Modify(g.Request.Context(), &acc)
	if err != nil {
		g.AbortWithError(http.StatusInternalServerError, err)
	}

	g.Status(http.StatusNoContent)
}

func (w *AccountWrapper) Remove(g *gin.Context) {
	actorRole, ok := g.Request.Context().Value("account_role").(entities.AccountRole)
	if !ok {
		g.AbortWithError(http.StatusInternalServerError, fmt.Errorf("failed to extract role from context"))
		return
	}

	targetId := g.Param("id")
	if targetId == "" {
		g.AbortWithStatus(http.StatusBadRequest)
		return
	}

	targetAcc, err := w.dbw.Accounts().GetById(g.Request.Context(), targetId)
	if err != nil {
		g.AbortWithError(http.StatusNotFound, err)
		return
	}

	if !authenticateRole(actorRole, targetAcc.Role, entities.AccountRoleModerator) {
		g.AbortWithStatus(http.StatusForbidden)
		return
	}

	if err := w.dbw.Accounts().RemoveById(g.Request.Context(), targetId); err != nil {
		g.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	g.Status(http.StatusNoContent)
}
