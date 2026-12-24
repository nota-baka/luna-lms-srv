package apiv1

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"Luna.LMS/server/db"
	"Luna.LMS/server/entities"
	"github.com/gin-gonic/gin"
)

type CourseWrapper struct {
	dbw       db.DB
	debugMode bool
}

type RequestCourseAdd struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description" binding:"required"`
	Keywords    []string   `json:"keywords" binding:"required"`
	StartsAt    time.Time  `json:"starts_at" binding:"required"`
	EndsAt      *time.Time `json:"ends_at"`
	Managers    []string   `json:"course_managers"`
}

type ResponseCourseAdd struct {
	CourseId string `json:"course_id"`
}

func (w *CourseWrapper) Add(g *gin.Context) {
	actorRole, ok := g.Request.Context().Value("account_role").(entities.AccountRole)
	if !ok {
		g.Error(fmt.Errorf("failed to extract actor role from request context"))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	// TODO: Make minimal required role be passed from separate middleware
	if !authenticateRole(actorRole, entities.AccountRoleCourseManager, entities.AccountRoleModerator) {
		g.Error(fmt.Errorf("actor is not authorised for account addtion: actor role is %q, target role is %q, minimal role is %q",
			actorRole, entities.AccountRoleCourseManager, entities.AccountRoleModerator))
		g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
		return
	}

	// Process request body
	var body RequestCourseAdd
	if err := g.ShouldBindJSON(&body); err != nil {
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}

	// Check if start and end time make sense
	if body.StartsAt.Before(time.Now()) || (body.EndsAt != nil && body.EndsAt.Before(body.StartsAt.Add(time.Minute*5))) {
		g.Error(fmt.Errorf("invalid time range: %q - %q", body.StartsAt, body.EndsAt))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidTimeRange.Pretty())
		return
	}

	// Check if all provided course managers exist
	if err := w.dbw.Accounts().Exist(g.Request.Context(), body.Managers, entities.AccountRoleCourseManager); err != nil {
		g.Error(fmt.Errorf("Not all provided accounts are managers or exist: %q", body.Managers))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrNotAllManagers.Pretty())
		return
	}

	crs := entities.Course{
		Id:          uuid.NewV7().String(),
		Title:       body.Title,
		Description: body.Description,
		Keywords:    body.Keywords,
		StartsAt:    body.StartsAt,
		EndsAt:      body.EndsAt,
		Managers:    body.Managers,
	}

	if err := w.dbw.Courses().Add(g.Request.Context(), crs); err != nil {
		g.Error(fmt.Errorf("failed to add course: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.JSON(http.StatusOK, ResponseCourseAdd{CourseId: crs.Id})
}

type ResponseCourseGetById struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Keywords    []string   `json:"keywords"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	Managers    []string   `json:"course_managers"`
}

func (w *CourseWrapper) GetById(g *gin.Context) {
	actorId, ok := g.Request.Context().Value("account_id").(string)
	if !ok {
		g.Error(fmt.Errorf("failed to extract actor id from context"))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure)
		return
	}

	actorRole, ok := g.Request.Context().Value("account_role").(entities.AccountRole)
	if !ok {
		g.Error(fmt.Errorf("failed to extract actor role from context"))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure)
		return
	}

	crsId := g.Param("id")

	// Check if actor is allowed to get course details. Administrators and moderators skip status check
	if !authenticateRole(actorRole, entities.AccountRoleUndefined, entities.AccountRoleModerator) {
		_, err := w.dbw.Courses().AccountStatus(g.Request.Context(), crsId, actorId)
		if err != nil { // Actor is neither course participant nor manager
			g.Error(fmt.Errorf("failed to authorise account %q: %w", actorId, err))
			g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
			return
		}
	}

	crs, err := w.dbw.Courses().GetById(g.Request.Context(), crsId)
	if err != nil {
		g.Error(fmt.Errorf("failed to get course by id: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	g.JSON(http.StatusOK, ResponseCourseGetById{
		Title:       crs.Title,
		Description: crs.Description,
		Keywords:    crs.Keywords,
		StartsAt:    &crs.StartsAt,
		EndsAt:      crs.EndsAt,
		Managers:    crs.Managers,
	})
}

type ResponseCourseGetPaged struct {
	Courses     []entities.Course `json:"courses"`
	CurrentPage int               `json:"current_page"`
	TotalPages  int               `json:"total_pages"`
}

func (w *CourseWrapper) GetPaged(g *gin.Context) {
	actorId, ok := g.Request.Context().Value("account_id").(string)
	if !ok {
		g.Error(fmt.Errorf("failed to extract actor id from context"))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure)
		return
	}

	// Validation of query params is handled in middleware
	pnStr := g.DefaultQuery("page_number", "1")
	pageNumber, _ := strconv.Atoi(pnStr)

	pgStr := g.DefaultQuery("page_limit", "100")
	pageLimit, _ := strconv.Atoi(pgStr)

	crss, totalPages, err := w.dbw.Courses().GetPaged(g.Request.Context(), actorId, pageNumber, pageLimit)
	if err != nil {
		g.Error(fmt.Errorf("failed to get courses: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	if pageNumber > totalPages {
		pageNumber = totalPages
	}

	g.JSON(http.StatusOK, ResponseCourseGetPaged{
		Courses:     crss,
		CurrentPage: pageNumber,
		TotalPages:  totalPages,
	})
}

type RequestCourseAddStudents struct {
	AccountsIds []string `json:"accounts_ids" binding:"required"`
}

func (w *CourseWrapper) AddParticipants(g *gin.Context) {
	actorRole, ok := g.Request.Context().Value("account_role").(entities.AccountRole)
	if !ok {
		g.Error(fmt.Errorf("failed to extract actor role from context"))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure)
		return
	}

	crsId := g.Param("id")

	if !authenticateRole(actorRole, entities.AccountRoleUndefined, entities.AccountRoleModerator) {
		g.Error(fmt.Errorf("actor is not authorised for account addtion: actor role is %q, target role is %q, minimal role is %q",
			actorRole, entities.AccountRoleUndefined, entities.AccountRoleModerator))
		g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
		return
	}

	var body RequestCourseAddStudents
	if err := g.ShouldBindJSON(&body); err != nil {
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}

	if err := w.dbw.Accounts().Exist(g.Request.Context(), body.AccountsIds, entities.AccountRoleStudent); err != nil {
		g.Error(fmt.Errorf("failed to verify accounts existence and student role: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrAccountNotFound.Pretty())
		return
	}

	if _, err := w.dbw.Courses().GetById(g.Request.Context(), crsId); err != nil {
		g.Error(fmt.Errorf("failed to verify course %q existence: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	if err := w.dbw.Courses().AddParticipants(g.Request.Context(), crsId, body.AccountsIds); err != nil {
		g.Error(fmt.Errorf("failed to add participants to course %q: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}

type ResponseCourseParticipantsGetPaged struct {
	Accounts []struct {
		Id           string `json:"id"`
		Name         string `json:"name"`
		EmailAddress string `json:"email"`
	} `json:"accounts"`
	CurrentPage int `json:"current_page"`
	TotalPages  int `json:"total_pages"`
}

func (w *CourseWrapper) GetParticipantsPaged(g *gin.Context) {
	actorId, ok := g.Request.Context().Value("account_id").(string)
	if !ok {
		g.Error(fmt.Errorf("failed to extract actor id from context"))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure)
		return
	}

	actorRole, ok := g.Request.Context().Value("account_role").(entities.AccountRole)
	if !ok {
		g.Error(fmt.Errorf("failed to extract actor role from context"))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure)
		return
	}

	crsId := g.Param("id")

	// Check if actor is allowed to get course details. Administrators and moderators skip status check
	if !authenticateRole(actorRole, entities.AccountRoleUndefined, entities.AccountRoleModerator) {
		_, err := w.dbw.Courses().AccountStatus(g.Request.Context(), crsId, actorId)
		if err != nil { // Actor is neither course participant nor manager
			g.Error(fmt.Errorf("failed to authorise account %q: %w", actorId, err))
			g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
			return
		}
	}

	// Validation of query params is handled in middleware
	pnStr := g.DefaultQuery("page_number", "1")
	pageNumber, _ := strconv.Atoi(pnStr)

	// Validation of query params is handled in middleware
	pgStr := g.DefaultQuery("page_limit", "100")
	pageLimit, _ := strconv.Atoi(pgStr)

	if _, err := w.dbw.Courses().GetById(g.Request.Context(), crsId); err != nil {
		g.Error(fmt.Errorf("failed to verify course %q existence: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	accs, totalPages, err := w.dbw.Courses().GetParticipantsPaged(g.Request.Context(), crsId, pageNumber, pageLimit)
	if err != nil {
		g.Error(fmt.Errorf("failed to get course participants: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	if pageNumber > totalPages {
		pageNumber = totalPages
	}

	// TODO: Temporary using anonymous struct, later replace with proper type
	miniAccs := make([]struct {
		Id           string `json:"id"`
		Name         string `json:"name"`
		EmailAddress string `json:"email"`
	}, 0, len(accs))

	for _, a := range accs {
		miniAccs = append(miniAccs, struct {
			Id           string "json:\"id\""
			Name         string "json:\"name\""
			EmailAddress string "json:\"email\""
		}{
			Id:           a.Id,
			Name:         a.Name,
			EmailAddress: a.Email,
		})
	}

	g.JSON(http.StatusOK, ResponseCourseParticipantsGetPaged{
		Accounts:    miniAccs,
		CurrentPage: pageNumber,
		TotalPages:  totalPages,
	})
}
