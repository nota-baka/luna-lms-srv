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
}

type ResponseCourseAdd struct {
	CourseId string `json:"course_id"`
}

func (w *CourseWrapper) Add(g *gin.Context) {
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

	crs := entities.Course{
		Id:          uuid.NewV7().String(),
		Title:       body.Title,
		Description: body.Description,
		Keywords:    body.Keywords,
		StartsAt:    body.StartsAt,
		EndsAt:      body.EndsAt,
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
}

func (w *CourseWrapper) GetById(g *gin.Context) {
	actorId, _ := g.Request.Context().Value("account_id").(string)
	actorRole, _ := g.Request.Context().Value("account_role").(entities.AccountRole)

	crsId := g.Param("id")

	// Check if actor is allowed to get course details. Administrators and moderators skip status check
	if actorRole.Compare(entities.AccountRoleModerator) > 0 {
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
	})
}

type ResponseCourseGetPaged struct {
	Courses     []entities.CourseSafe `json:"courses"`
	CurrentPage int                   `json:"current_page"`
	TotalPages  int                   `json:"total_pages"`
}

func (w *CourseWrapper) GetPaged(g *gin.Context) {
	actorId, _ := g.Request.Context().Value("account_id").(string)
	acc, err := w.dbw.Accounts().GetById(g.Request.Context(), actorId)
	if err != nil {
		g.Error(fmt.Errorf("failed to get account by id: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrAccountNotFound.Pretty())
	}

	// Validation of query params is handled in middleware
	pageNumber, _ := strconv.Atoi(g.DefaultQuery("page_number", "1"))

	pageLimit, _ := strconv.Atoi(g.DefaultQuery("page_limit", "100"))

	crss, totalPages, err := w.dbw.Courses().GetPaged(g.Request.Context(), acc, pageNumber, pageLimit)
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

type RequestCourseModify struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Keywords    []string   `json:"keywords"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
}

func (w *CourseWrapper) Modify(g *gin.Context) {
	targetId := g.Param("id")

	var body RequestCourseModify
	if err := g.ShouldBindJSON(&body); err != nil {
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}

	targetCrs, err := w.dbw.Courses().GetById(g.Request.Context(), targetId)
	if err != nil {
		g.Error(fmt.Errorf("failed to get course by id: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	// Check if new start date makes sense
	if body.StartsAt != nil &&
		(body.StartsAt.Before(time.Now()) ||
			(body.EndsAt != nil && !body.EndsAt.IsZero() && body.EndsAt.Before(body.StartsAt.Add(time.Minute*5))) ||
			(targetCrs.EndsAt != nil && body.StartsAt.After(targetCrs.EndsAt.Add(time.Minute*-5)))) {
		g.Error(fmt.Errorf("invalid time range: proposed is %q - %q, existing is %q - %q", body.StartsAt, body.EndsAt, targetCrs.StartsAt, targetCrs.EndsAt))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidTimeRange.Pretty())
		return
	}

	// Check if new end date makes sense
	if body.EndsAt != nil && !body.EndsAt.IsZero() && body.EndsAt.Before(targetCrs.StartsAt.Add(time.Minute*5)) {
		g.Error(fmt.Errorf("invalid time range: proposed is %q - %q, existing is %q - %q", body.StartsAt, body.EndsAt, targetCrs.StartsAt, targetCrs.EndsAt))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidTimeRange.Pretty())
		return
	}

	// TODO: Add checks for tasks

	crs := entities.Course{
		Id:          targetId,
		Title:       body.Title,
		Description: body.Description,
		Keywords:    body.Keywords,
		EndsAt:      body.EndsAt,
	}
	if body.StartsAt != nil {
		crs.StartsAt = *body.StartsAt
	}
	flags := entities.CourseFlag{
		Title:       body.Title == "",
		Description: body.Description == "",
		Keywords:    body.Keywords == nil,
		StartsAt:    body.StartsAt == nil,
		EndsAt:      body.EndsAt == nil,
	}

	err = w.dbw.Courses().Modify(g.Request.Context(), crs, flags)
	if err != nil {
		g.Error(fmt.Errorf("failed to modify course: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}

func (w *CourseWrapper) Remove(g *gin.Context) {
	targetId := g.Param("id")

	_, err := w.dbw.Courses().GetById(g.Request.Context(), targetId)
	if err != nil {
		g.Error(fmt.Errorf("failed to get course by id: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	if err := w.dbw.Courses().Remove(g.Request.Context(), targetId); err != nil {
		g.Error(fmt.Errorf("failed to remove course by id: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}

func (w *CourseWrapper) Restore(g *gin.Context) {
	targetId := g.Param("id")

	_, err := w.dbw.Courses().GetById(g.Request.Context(), targetId)
	if err != nil {
		g.Error(fmt.Errorf("failed to get course by id: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	if err := w.dbw.Courses().Restore(g.Request.Context(), targetId); err != nil {
		g.Error(fmt.Errorf("failed to restore course by id: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}

type RequestCourseAddParticipants struct {
	AccountsIds []string `json:"accounts_ids" binding:"required"`
}

func (w *CourseWrapper) AddParticipants(g *gin.Context) {
	crsId := g.Param("id")

	var body RequestCourseAddParticipants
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
	Accounts    []entities.AccountInfo `json:"accounts"`
	CurrentPage int                    `json:"current_page"`
	TotalPages  int                    `json:"total_pages"`
}

func (w *CourseWrapper) GetParticipantsPaged(g *gin.Context) {
	actorId, _ := g.Request.Context().Value("account_id").(string)
	actorRole, _ := g.Request.Context().Value("account_role").(entities.AccountRole)

	crsId := g.Param("id")

	// Check if actor is allowed to get course details. Administrators and moderators skip status check
	if actorRole.Compare(entities.AccountRoleModerator) > 0 {
		_, err := w.dbw.Courses().AccountStatus(g.Request.Context(), crsId, actorId)
		if err != nil { // Actor is neither course participant nor manager
			g.Error(fmt.Errorf("failed to authorise account %q: %w", actorId, err))
			g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
			return
		}
	}

	// Validation of query params is handled in middleware
	pageNumber, _ := strconv.Atoi(g.DefaultQuery("page_number", "1"))

	// Validation of query params is handled in middleware
	pageLimit, _ := strconv.Atoi(g.DefaultQuery("page_limit", "100"))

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

	accsInfo := make([]entities.AccountInfo, 0, len(accs))

	for _, a := range accs {
		accsInfo = append(accsInfo, entities.AccountInfo{
			Id:    a.Id,
			Name:  a.Name,
			Email: a.Email,
		})
	}

	g.JSON(http.StatusOK, ResponseCourseParticipantsGetPaged{
		Accounts:    accsInfo,
		CurrentPage: pageNumber,
		TotalPages:  totalPages,
	})
}

type RequestCourseRemoveStudents struct {
	AccountsIds []string `json:"accounts_ids" binding:"required"`
}

func (w *CourseWrapper) RemoveParticipants(g *gin.Context) {
	crsId := g.Param("id")

	var body RequestCourseRemoveStudents
	if err := g.ShouldBindJSON(&body); err != nil {
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}

	if _, err := w.dbw.Courses().GetById(g.Request.Context(), crsId); err != nil {
		g.Error(fmt.Errorf("failed to verify course %q existence: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	if err := w.dbw.Courses().AreParticipants(g.Request.Context(), crsId, body.AccountsIds); err != nil {
		g.Error(fmt.Errorf("failed to verify course participants: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrNotAllParticipants.Pretty())
		return
	}

	if err := w.dbw.Courses().RemoveParticipants(g.Request.Context(), crsId, body.AccountsIds); err != nil {
		g.Error(fmt.Errorf("failed to remove participants from course %q: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}

type RequestCourseAddManagers struct {
	AccountsIds []string `json:"accounts_ids" binding:"required"`
}

func (w *CourseWrapper) AddManagers(g *gin.Context) {
	crsId := g.Param("id")

	var body RequestCourseAddManagers
	if err := g.ShouldBindJSON(&body); err != nil {
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}

	if err := w.dbw.Accounts().Exist(g.Request.Context(), body.AccountsIds, entities.AccountRoleCourseManager); err != nil {
		g.Error(fmt.Errorf("failed to verify accounts existence and manager role: %w", err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrAccountNotFound.Pretty())
		return
	}

	if _, err := w.dbw.Courses().GetById(g.Request.Context(), crsId); err != nil {
		g.Error(fmt.Errorf("failed to verify course %q existence: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	if err := w.dbw.Courses().AddManagers(g.Request.Context(), crsId, body.AccountsIds); err != nil {
		g.Error(fmt.Errorf("failed to add participants to course %q: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}

type ResponseCourseManagersGetPaged struct {
	Accounts    []entities.AccountInfo `json:"accounts"`
	CurrentPage int                    `json:"current_page"`
	TotalPages  int                    `json:"total_pages"`
}

func (w *CourseWrapper) GetManagersPaged(g *gin.Context) {
	actorId, _ := g.Request.Context().Value("account_id").(string)
	actorRole, _ := g.Request.Context().Value("account_role").(entities.AccountRole)

	crsId := g.Param("id")

	// Check if actor is allowed to get course details. Administrators and moderators skip status check
	if actorRole.Compare(entities.AccountRoleModerator) > 0 {
		_, err := w.dbw.Courses().AccountStatus(g.Request.Context(), crsId, actorId)
		if err != nil { // Actor is neither course participant nor manager
			g.Error(fmt.Errorf("failed to authorise account %q: %w", actorId, err))
			g.AbortWithStatusJSON(http.StatusForbidden, RespErrUnauthorisedOperation.Pretty())
			return
		}
	}

	// Validation of query params is handled in middleware
	pageNumber, _ := strconv.Atoi(g.DefaultQuery("page_number", "1"))

	// Validation of query params is handled in middleware
	pageLimit, _ := strconv.Atoi(g.DefaultQuery("page_limit", "100"))

	if _, err := w.dbw.Courses().GetById(g.Request.Context(), crsId); err != nil {
		g.Error(fmt.Errorf("failed to verify course %q existence: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	accs, totalPages, err := w.dbw.Courses().GetManagersPaged(g.Request.Context(), crsId, pageNumber, pageLimit)
	if err != nil {
		g.Error(fmt.Errorf("failed to get course managers: %w", err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	if pageNumber > totalPages {
		pageNumber = totalPages
	}

	accsInfo := make([]entities.AccountInfo, 0, len(accs))

	for _, a := range accs {
		accsInfo = append(accsInfo, entities.AccountInfo{
			Id:    a.Id,
			Name:  a.Name,
			Email: a.Email,
		})
	}

	g.JSON(http.StatusOK, ResponseCourseManagersGetPaged{
		Accounts:    accsInfo,
		CurrentPage: pageNumber,
		TotalPages:  totalPages,
	})
}

func (w *CourseWrapper) RemoveManagers(g *gin.Context) {
	crsId := g.Param("id")

	var body RequestCourseRemoveStudents
	if err := g.ShouldBindJSON(&body); err != nil {
		g.Error(fmt.Errorf("failed to bind json: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrInvalidJSON.Pretty())
		return
	}

	if _, err := w.dbw.Courses().GetById(g.Request.Context(), crsId); err != nil {
		g.Error(fmt.Errorf("failed to verify course %q existence: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusNotFound, RespErrCourseNotFound.Pretty())
		return
	}

	if err := w.dbw.Courses().AreManagers(g.Request.Context(), crsId, body.AccountsIds); err != nil {
		g.Error(fmt.Errorf("failed to verify course managers: %w", err))
		g.AbortWithStatusJSON(http.StatusBadRequest, RespErrNotAllManagers.Pretty())
		return
	}

	if err := w.dbw.Courses().RemoveManagers(g.Request.Context(), crsId, body.AccountsIds); err != nil {
		g.Error(fmt.Errorf("failed to remove managers from course %q: %w", crsId, err))
		g.AbortWithStatusJSON(http.StatusInternalServerError, RespErrInternalFailure.Pretty())
		return
	}

	g.Status(http.StatusNoContent)
}
