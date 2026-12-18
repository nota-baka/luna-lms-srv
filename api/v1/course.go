package apiv1

import (
	"fmt"
	"net/http"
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
	StartsAt    *time.Time `json:"starts_at" binding:"required"`
	EndsAt      *time.Time `json:"ends_at"`
	Managers    []string   `json:"course_managers"`
}

type ResponseCourseAdd struct {
	CourseId string `json:"course_id"`
}

func (w *CourseWrapper) Add(g *gin.Context) {
	actorRole, ok := g.Request.Context().Value("account_role").(entities.AccountRole)
	if !ok {
		g.AbortWithError(http.StatusInternalServerError, fmt.Errorf("failed to extract role from context"))
		return
	}

	// TODO: Make minimal required role be passed from separate middleware
	if !authenticateRole(actorRole, entities.AccountRoleCourseManager, entities.AccountRoleModerator) {
		g.AbortWithStatus(http.StatusForbidden)
		return
	}

	// Process request body
	var body RequestCourseAdd
	if err := g.ShouldBindJSON(&body); err != nil {
		g.AbortWithError(http.StatusBadRequest, err)
		return
	}

	// Check if start and end time make sense
	if body.StartsAt.Before(time.Now()) || (body.EndsAt != nil && body.EndsAt.Before(body.StartsAt.Add(time.Minute*5))) {
		g.AbortWithError(http.StatusBadRequest, fmt.Errorf("invalid time range: %q - %q", body.StartsAt, body.EndsAt))
		return
	}

	// Check if all provided course managers exist
	if err := w.dbw.Accounts().Exist(g.Request.Context(), body.Managers, entities.AccountRoleCourseManager); err != nil {
		g.AbortWithError(http.StatusNotFound, err)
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

	if err := w.dbw.Courses().Add(g.Request.Context(), &crs); err != nil {
		g.AbortWithError(http.StatusInternalServerError, err)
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
		g.AbortWithError(http.StatusInternalServerError, fmt.Errorf("failed to extract actor id from context"))
		return
	}

	actorRole, ok := g.Request.Context().Value("account_role").(entities.AccountRole)
	if !ok {
		g.AbortWithError(http.StatusInternalServerError, fmt.Errorf("failed to extract actor role from context"))
		return
	}

	crsId := g.Param("id")

	// Check if actor is allowed to get course details. Administrators and moderators skip status check
	if !authenticateRole(actorRole, entities.AccountRoleUndefined, entities.AccountRoleModerator) {
		_, err := w.dbw.Courses().AccountStatus(g.Request.Context(), crsId, actorId)
		if err != nil { // Actor is neither course participant nor manager
			g.AbortWithError(http.StatusForbidden, err)
			return
		}
	}

	crs, err := w.dbw.Courses().GetById(g.Request.Context(), crsId)
	if err != nil {
		g.AbortWithError(http.StatusNotFound, err)
		return
	}

	g.JSON(http.StatusOK, ResponseCourseGetById{
		Title:       crs.Title,
		Description: crs.Description,
		Keywords:    crs.Keywords,
		StartsAt:    crs.StartsAt,
		EndsAt:      crs.EndsAt,
		Managers:    crs.Managers,
	})
}
