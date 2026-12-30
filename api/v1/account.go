package apiv1

import (
	"fmt"
	"net/http"
	"strconv"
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
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}

	actorRole, _ := g.Request.Context().Value("account_role").(entities.AccountRole)

	// Check if actor is allowed to add account with specified role (or allowed to do that at all)
	if actorRole.Compare(body.Role) >= 0 {
		g.Error(fmt.Errorf(
			`actor is not authorised to perform account addition:
			actor role is %q
			target role is %q`, actorRole, body.Role))
		g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
		return
	}

	// Check if email is already taken
	if _, err := w.dbw.Accounts().GetByEmail(g.Request.Context(), body.EmailAddress); err == nil {
		g.Error(fmt.Errorf("email %q is already taken", body.EmailAddress))
		g.AbortWithStatusJSON(http.StatusConflict, RespErrEamilTaken.Pretty())
		return
	}

	// Hash password
	passhash, err := cryptohelpers.HashPassword(body.Password)
	if err != nil {
		g.Error(fmt.Errorf("failed to hash password: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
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
	if err := w.dbw.Accounts().Add(g.Request.Context(), acc); err != nil {
		g.Error(fmt.Errorf("failed to add account: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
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
		g.Error(fmt.Errorf("failed to get account by id: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrAccountNotFound.Pretty())
		return
	}

	g.JSON(http.StatusOK, ResponseAccountGeyById{
		Role:  acc.Role,
		Name:  acc.Name,
		Email: acc.Email,
	})
}

type ResponseAccountGetPaged struct {
	Accounts    []entities.AccountSafe `json:"accounts"`
	CurrentPage int                    `json:"current_page"`
	TotalPages  int                    `json:"total_pages"`
	TotalCount  int                    `json:"total_count"`
}

func (w *AccountWrapper) GetPaged(g *gin.Context) {
	pageNumber, _ := strconv.Atoi(g.DefaultQuery("page_number", "1"))
	pageLimit, _ := strconv.Atoi(g.DefaultQuery("page_limit", "100"))

	orderBy := entities.StringToAccountOrder(g.DefaultQuery("order_by", ""))

	var orderDesc bool
	if g.DefaultQuery("order_desc", "false") == "false" {
		orderDesc = false
	} else {
		orderDesc = true
	}

	filterBy := entities.StringToAccountFilter(g.DefaultQuery("filter_by", ""))
	filterValue := g.DefaultQuery("filter_value", "")

	opts := entities.AccountOrderFilterOpts{
		Order:       orderBy,
		OrderDesc:   orderDesc,
		Filter:      filterBy,
		FilterValue: filterValue,
	}

	accs, totalCount, totalPages, err := w.dbw.Accounts().GetPaged(g.Request.Context(), opts, pageNumber, pageLimit)
	if err != nil {
		g.Error(fmt.Errorf("failed to get accounts paged: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	if pageNumber > totalPages {
		pageNumber = totalPages
	}

	g.JSON(http.StatusOK, ResponseAccountGetPaged{
		Accounts:    accs,
		CurrentPage: pageNumber,
		TotalPages:  totalPages,
		TotalCount:  totalCount,
	})
}

type RequestAccountModify struct {
	Role         entities.AccountRole `json:"role"`
	Name         string               `json:"name"`
	EmailAddress string               `json:"email" binding:"omitempty,email"`
	Password     string               `json:"password"`
}

func (w *AccountWrapper) Modify(g *gin.Context) {
	actorId, _ := g.Request.Context().Value("account_id").(string)
	actorRole, _ := g.Request.Context().Value("account_role").(entities.AccountRole)

	targetId := g.Param("id")

	var body RequestAccountModify
	if err := g.ShouldBindBodyWithJSON(&body); err != nil {
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}

	// Actor cannot modify themselves with this API
	if actorId == targetId {
		g.Error(fmt.Errorf("actor cannot modify themselves with this API"))
		g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
		return
	}

	targetAcc, err := w.dbw.Accounts().GetById(g.Request.Context(), targetId)
	if err != nil {
		g.Error(fmt.Errorf("failed to get account by id: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrAccountNotFound.Pretty())
		return
	}

	if actorRole.Compare(targetAcc.Role) >= 0 {
		g.Error(fmt.Errorf(`
		actor is not authorised for account modification:
		actor role is %q
		target account role is %q`, actorRole, body.Role))
		g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
		return
	}

	// Checking if actor can set provided role
	if body.Role != "" && actorRole.Compare(body.Role) >= 0 {
		g.Error(fmt.Errorf(`
		actor is not authorised for account role modification:
		actor role is %q
		modified target role is %q`, actorRole, body.Role))
		g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
		return
	}

	// Check if provided email is not already taken
	if body.EmailAddress != "" {
		if _, err := w.dbw.Accounts().GetByEmail(g.Request.Context(), body.EmailAddress); err == nil {
			g.Error(fmt.Errorf("email %q is already taken", body.EmailAddress))
			g.AbortWithStatusJSON(http.StatusConflict, RespErrEamilTaken.Pretty())
			return
		}
	}

	var passhash []byte
	// Hash password if it is presented
	if body.Password != "" {
		var err error
		passhash, err = cryptohelpers.HashPassword(body.Password)
		if err != nil {
			g.Error(fmt.Errorf("failed to hash password: %w", err))
			g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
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
	flags := entities.AccountFlag{
		Role:         body.Role == "",
		Name:         body.Name == "",
		Email:        body.EmailAddress == "",
		PasswordHash: body.Password == "",
	}

	err = w.dbw.Accounts().Modify(g.Request.Context(), acc, flags)
	if err != nil {
		g.Error(fmt.Errorf("failed to modify account: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}

type RequestAccountSelfModify struct {
	Name         string `json:"name"`
	EmailAddress string `json:"email" binding:"omitempty,email"`
	Password     string `json:"password"`
}

func (w *AccountWrapper) SelfModify(g *gin.Context) {
	actorId, _ := g.Request.Context().Value("account_id").(string)

	var body RequestAccountSelfModify
	if err := g.ShouldBindBodyWithJSON(&body); err != nil {
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}

	// Check if provided email is not already taken
	if body.EmailAddress != "" {
		if _, err := w.dbw.Accounts().GetByEmail(g.Request.Context(), body.EmailAddress); err == nil {
			g.Error(fmt.Errorf("email %q is already taken", body.EmailAddress))
			g.AbortWithStatusJSON(http.StatusConflict, RespErrEamilTaken.Pretty())
			return
		}
	}

	var passhash []byte
	// Hash password if it is presented
	if body.Password != "" {
		var err error
		passhash, err = cryptohelpers.HashPassword(body.Password)
		if err != nil {
			g.Error(fmt.Errorf("failed to hash password: %w", err))
			g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
			return
		}
	}

	acc := entities.Account{
		Id:           actorId,
		Name:         body.Name,
		Email:        body.EmailAddress,
		PasswordHash: passhash,
	}
	flags := entities.AccountFlag{
		Role:         true,
		Name:         body.Name == "",
		Email:        body.EmailAddress == "",
		PasswordHash: body.Password == "",
	}

	err := w.dbw.Accounts().Modify(g.Request.Context(), acc, flags)
	if err != nil {
		g.Error(fmt.Errorf("failed to modify account: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}

func (w *AccountWrapper) Remove(g *gin.Context) {
	actorRole, _ := g.Request.Context().Value("account_role").(entities.AccountRole)

	targetId := g.Param("id")

	targetAcc, err := w.dbw.Accounts().GetById(g.Request.Context(), targetId)
	if err != nil {
		g.Error(fmt.Errorf("failed to get account by id: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrAccountNotFound.Pretty())
		return
	}

	if actorRole.Compare(targetAcc.Role) >= 0 {
		g.Error(fmt.Errorf(`actor is not authorised for account removal:
		actor role is %q
		target role is %q`, actorRole, targetAcc.Role))
		g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
		return
	}

	if err := w.dbw.Accounts().RemoveById(g.Request.Context(), targetId); err != nil {
		g.Error(fmt.Errorf("failed to remove account by id: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}

func (w *AccountWrapper) Restore(g *gin.Context) {
	actorRole, _ := g.Request.Context().Value("account_role").(entities.AccountRole)

	targetId := g.Param("id")

	targetAcc, err := w.dbw.Accounts().GetById(g.Request.Context(), targetId)
	if err != nil {
		g.Error(fmt.Errorf("failed to get account by id: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrAccountNotFound.Pretty())
		return
	}

	if actorRole.Compare(targetAcc.Role) >= 0 {
		g.Error(fmt.Errorf(`actor is not authorised for account restoration:
		actor role is %q
		target role is %q`, actorRole, targetAcc.Role))
		g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
		return
	}

	if err := w.dbw.Accounts().RestoreById(g.Request.Context(), targetId); err != nil {
		g.Error(fmt.Errorf("failed to restore account by id: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}
