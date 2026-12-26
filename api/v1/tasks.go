package apiv1

import (
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"time"
	"uuid"

	"Luna.LMS/server/db"
	"Luna.LMS/server/entities"
	"github.com/gin-gonic/gin"
)

type TasksWrapper struct {
	dbw       db.DB
	debugMode bool
}

type RequestTaskAdd struct {
	Title          string     `json:"title" binding:"required"`
	Visible        bool       `json:"visible"`
	StartsAt       time.Time  `json:"starts_at" binding:"required"`
	EndsAt         *time.Time `json:"ends_at"`
	MaxSessionTime int        `json:"max_session_time"`
}

type ResponseTaskAdd struct {
	TaskId string `json:"task_id"`
}

func (w *TasksWrapper) Add(g *gin.Context) {
	actorId, _ := g.Request.Context().Value("account_id").(string)
	actorRole, _ := g.Request.Context().Value("account_role").(entities.AccountRole)

	crsId := g.Param("id")

	// Check course existance
	crs, err := w.dbw.Courses().GetById(g.Request.Context(), crsId)
	if err != nil {
		g.Error(fmt.Errorf("failed to verify course %q existence: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	// Check if course is already past end date
	if crs.EndsAt != nil && crs.EndsAt.Before(time.Now()) {
		g.Error(fmt.Errorf("course %q already past its end time", crsId))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrCoursePastEndDate.Pretty())
		return
	}

	// Check if actor is allowed to modify course. Administrators and moderators skip status check
	if !authenticateRole(actorRole, entities.AccountRoleUndefined, entities.AccountRoleModerator) {
		if err != nil || !slices.Contains(crs.Managers, actorId) { // Actor is not the course manager
			g.Error(fmt.Errorf("failed to authorise account %q: %w", actorId, err))
			g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
			return
		}
	}

	var body RequestTaskAdd
	if err := g.ShouldBindJSON(&body); err != nil {
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}

	// Check if task time range is inside course time range and session time is inside task time range
	if body.StartsAt.Before(crs.StartsAt) ||
		(body.EndsAt != nil &&
			((crs.EndsAt != nil && body.EndsAt.After(*crs.EndsAt)) ||
				(body.MaxSessionTime != 0 && body.StartsAt.Add(time.Second*time.Duration(body.MaxSessionTime)).After(*body.EndsAt)))) {
		g.Error(fmt.Errorf(
			`invalid time or session range:
			course start is %q, course end is %q,
			task start is %q, task end is %q,
			task max session time is %d`,
			crs.StartsAt, crs.EndsAt,
			body.StartsAt, body.EndsAt,
			body.MaxSessionTime))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidTimeRange.Pretty())
		return
	}

	task := entities.Task{
		Id:             uuid.NewV7().String(),
		Title:          body.Title,
		Visible:        body.Visible,
		StartsAt:       body.StartsAt,
		EndsAt:         body.EndsAt,
		MaxSessionTime: body.MaxSessionTime,
	}

	log.Println(task)

	if err := w.dbw.Tasks().Add(g.Request.Context(), task, crsId); err != nil {
		g.Error(fmt.Errorf("failed to add task: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.JSON(http.StatusOK, ResponseTaskAdd{TaskId: task.Id})
}

type ResponseTaskGetPaged struct {
	Tasks       []entities.Task `json:"tasks"`
	CurrentPage int             `json:"current_page"`
	TotalPages  int             `json:"total_pages"`
}

func (w *TasksWrapper) GetPaged(g *gin.Context) {
	actorId, _ := g.Request.Context().Value("account_id").(string)

	crsId := g.Param("id")

	status, err := w.dbw.Courses().AccountStatus(g.Request.Context(), crsId, actorId)
	if err != nil {
		g.Error(fmt.Errorf("failed to validate account %q status for course %q: %w", actorId, crsId, err))
		g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
		return
	}

	onlyVisible := status == entities.AccountRoleStudent

	// Validation of query params is handled in middleware
	pageNumber, _ := strconv.Atoi(g.DefaultQuery("page_number", "1"))
	pageLimit, _ := strconv.Atoi(g.DefaultQuery("page_limit", "100"))

	tasks, totalPages, err := w.dbw.Tasks().GetPaged(g.Request.Context(), crsId, onlyVisible, pageNumber, pageLimit)

	if pageNumber > totalPages {
		pageNumber = totalPages
	}

	log.Println(tasks)

	g.JSON(http.StatusOK, ResponseTaskGetPaged{
		Tasks:       tasks,
		CurrentPage: pageNumber,
		TotalPages:  totalPages,
	})
}
