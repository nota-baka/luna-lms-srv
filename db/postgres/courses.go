package postgres

import (
	"context"
	"fmt"
	"strings"

	"Luna.LMS/server/db/postgres/tx"
	"Luna.LMS/server/entities"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CoursesWrapper struct {
	dbPool *pgxpool.Pool
}

func (w *CoursesWrapper) Add(c context.Context, crs entities.Course) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		INSERT INTO courses (id, title, description, keywords, starts_at, ends_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := q.Exec(c, query, crs.Id, crs.Title, crs.Description, crs.Keywords, crs.StartsAt, crs.EndsAt)
	if err != nil {
		return fmt.Errorf("failed to add course: %w", err)
	}

	return nil
}

func (w *CoursesWrapper) GetById(c context.Context, id string) (entities.Course, error) {
	q := tx.Q(c, w.dbPool)

	const query = `
		SELECT id, title, description, keywords, starts_at, ends_at
		FROM courses
		WHERE id = $1
	`

	rows, err := q.Query(c, query, id)
	if err != nil {
		return entities.Course{}, fmt.Errorf("failed to get course by id: %w", err)
	}

	crs, err := pgx.CollectOneRow(rows, pgx.RowToStructByNameLax[entities.Course])
	if err != nil {
		return entities.Course{}, fmt.Errorf("failed to collect course by id: %w", err)
	}

	return crs, nil
}

func (w *CoursesWrapper) GetPaged(c context.Context, acc entities.Account, page int, pageSize int) ([]entities.CourseSafe, int, error) {
	q := tx.Q(c, w.dbPool)

	var countArgs []any
	queryCount := "SELECT COUNT(*) AS total_count"
	switch acc.Role {
	case entities.AccountRoleStudent:
		queryCount = fmt.Sprintf(`
		%s
		FROM courses_participants AS p
		JOIN courses AS c ON p.course_id = c.id
		WHERE p.account_id = $1 AND NOT c.is_deleted`, queryCount)
		countArgs = append(countArgs, acc.Id)
	case entities.AccountRoleCourseManager:
		queryCount = fmt.Sprintf(`
			%s
			FROM courses_managers AS m
			JOIN courses AS c ON m.course_id = c.id
			WHERE account_id = $1 AND NOT c.is_deleted`, queryCount)
	default:
		queryCount = fmt.Sprintf("%s FROM courses", queryCount)
	}

	var totalCount int
	err := q.QueryRow(c, queryCount, countArgs...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count courses for account %q with role %q: %w", acc.Id, acc.Role, err)
	}

	// Calculating total pages number
	totalPages := totalCount / pageSize
	if totalCount%pageSize != 0 {
		totalPages++
	}

	if page > totalPages {
		page = totalPages
	}

	var args []any
	query := `
		SELECT
			c.id,
			c.title,
			c.description,
			c.keywords,
			c.starts_at,
			c.ends_at,
			c.is_deleted
		FROM courses AS c
		%s
		LIMIT $1 OFFSET $2
	`

	args = append(args, pageSize)
	args = append(args, (page-1)*pageSize)

	switch acc.Role {
	case entities.AccountRoleStudent:
		query = fmt.Sprintf(query,
			`JOIN courses_participants AS p ON c.id = p.course_id
			WHERE p.account_id = $3 AND NOT c.is_deleted`,
		)
		args = append(args, acc.Id)
	case entities.AccountRoleCourseManager:
		query = fmt.Sprintf(query,
			`JOIN courses_managers AS m ON c.id = m.course_id
			WHERE m.account_id = $3 AND NOT c.is_deleted`,
		)
		args = append(args, acc.Id)
	default:
		query = fmt.Sprintf(query, "")
	}

	rows, err := q.Query(c, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get courses: %w", err)
	}

	crss, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[entities.CourseSafe])
	if err != nil {
		return nil, 0, fmt.Errorf("failed to collect courses: %w", err)
	}

	return crss, totalPages, nil
}

func (w *CoursesWrapper) Modify(c context.Context, crs entities.Course, flags entities.CourseFlag) error {
	var (
		clauses []string
		args    []any
	)

	args = append(args, crs.Id)
	addClause := func(col string, val any) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf("%s = $%d", col, len(args)))
	}

	if !flags.Title {
		addClause("title", crs.Title)
	}
	if !flags.Description {
		addClause("description", crs.Description)
	}
	if !flags.Keywords {
		addClause("keywords", crs.Keywords)
	}
	if !flags.StartsAt {
		addClause("starts_at", crs.StartsAt)
	}
	if !flags.EndsAt {
		if crs.EndsAt.IsZero() {
			crs.EndsAt = nil
		}
		addClause("ends_at", crs.EndsAt)
	}

	q := tx.Q(c, w.dbPool)
	if len(clauses) != 0 {
		query := fmt.Sprintf(
			`UPDATE courses
			SET %s
			WHERE id = $1`,
			strings.Join(clauses, ", "),
		)

		_, err := q.Exec(c, query, args...)
		if err != nil {
			return fmt.Errorf("failed to modify course: %w", err)
		}
	}

	return nil
}

func (w *CoursesWrapper) Remove(c context.Context, id string) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		UPDATE courses
		SET is_deleted = true
		WHERE id = $1
	`

	_, err := q.Exec(c, query, id)
	if err != nil {
		return fmt.Errorf("failed to remove course: %w", err)
	}

	return nil
}

func (w *CoursesWrapper) Restore(c context.Context, id string) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		UPDATE courses
		SET is_deleted = false
		WHERE id = $1
	`

	_, err := q.Exec(c, query, id)
	if err != nil {
		return fmt.Errorf("failed to restore course: %w", err)
	}
	return nil
}

func (w *CoursesWrapper) AddParticipants(c context.Context, crsId string, accIds []string) error {
	if len(accIds) == 0 {
		return nil
	}

	q := tx.Q(c, w.dbPool)
	_, err := q.CopyFrom(c,
		pgx.Identifier{"courses_participants"},
		[]string{"account_id", "course_id"},
		pgx.CopyFromSlice(len(accIds), func(i int) ([]any, error) {
			return []any{accIds[i], crsId}, nil
		}),
	)
	if err != nil {
		return fmt.Errorf("failed to copy course participants: %w", err)
	}

	return nil
}

func (w *CoursesWrapper) GetParticipantsPaged(c context.Context, crsId string, page int, pageSize int) ([]entities.Account, int, error) {
	q := tx.Q(c, w.dbPool)

	const queryCount = `
		SELECT COUNT(*) AS total_count
		FROM courses_participants
		WHERE course_id = $1
	`

	var totalCount int
	err := q.QueryRow(c, queryCount, crsId).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("Failed to count course participants number: %w", err)
	}

	// Calculating total page number
	totalPages := totalCount / pageSize
	if totalCount%pageSize != 0 {
		totalPages++
	}

	if page > totalPages {
		page = totalPages
	}

	const query = `
		SELECT a.id, a.name, a.email_address
		FROM courses_participants AS p
		JOIN accounts AS a ON a.id = p.account_id
		WHERE p.course_id = $1
		LIMIT $2 OFFSET $3
	`

	rows, err := q.Query(c, query, crsId, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get course participants: %w", err)
	}

	accs, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[entities.Account])
	if err != nil {
		return nil, 0, fmt.Errorf("failed to collect course participants: %w", err)
	}

	return accs, totalPages, nil
}

func (w *CoursesWrapper) RemoveParticipants(c context.Context, crsId string, accIds []string) error {
	if len(accIds) == 0 {
		return nil
	}

	const query = `
		DELETE FROM courses_participants
		WHERE course_id = $1
		AND account_id = ANY ($2::uuid[])
	`

	q := tx.Q(c, w.dbPool)
	_, err := q.Exec(c, query, crsId, accIds)
	if err != nil {
		return fmt.Errorf("failed to remove course participants: %w", err)
	}

	return nil
}

func (w *CoursesWrapper) AddManagers(c context.Context, crsId string, accIds []string) error {
	if len(accIds) == 0 {
		return nil
	}

	q := tx.Q(c, w.dbPool)
	_, err := q.CopyFrom(c,
		pgx.Identifier{"courses_managers"},
		[]string{"account_id", "course_id"},
		pgx.CopyFromSlice(len(accIds), func(i int) ([]any, error) {
			return []any{accIds[i], crsId}, nil
		}),
	)
	if err != nil {
		return fmt.Errorf("failed to copy course managers: %w", err)
	}

	return nil
}

func (w *CoursesWrapper) GetManagersPaged(c context.Context, crsId string, page int, pageSize int) ([]entities.Account, int, error) {
	q := tx.Q(c, w.dbPool)

	const queryCount = `
		SELECT COUNT(*) AS total_count
		FROM courses_managers
		WHERE course_id = $1
	`

	var totalCount int
	err := q.QueryRow(c, queryCount, crsId).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count course managers number: %w", err)
	}

	// Calculating total page number
	totalPages := totalCount / pageSize
	if totalCount%pageSize != 0 {
		totalPages++
	}

	if page > totalPages {
		page = totalPages
	}

	const query = `
		SELECT a.id, a.name, a.email_address
		FROM courses_managers AS m
		JOIN accounts AS a ON a.id = m.account_id
		WHERE m.course_id = $1
		LIMIT $2 OFFSET $3
	`

	rows, err := q.Query(c, query, crsId, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get course managers: %w", err)
	}

	accs, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[entities.Account])
	if err != nil {
		return nil, 0, fmt.Errorf("failed to collect course managers: %w", err)
	}

	return accs, totalPages, nil
}

func (w *CoursesWrapper) RemoveManagers(c context.Context, crsId string, accIds []string) error {
	if len(accIds) == 0 {
		return nil
	}

	const query = `
		DELETE FROM courses_managers
		WHERE course_id = $1
		AND account_id = ANY ($2::uuid[])
	`

	q := tx.Q(c, w.dbPool)
	_, err := q.Exec(c, query, crsId, accIds)
	if err != nil {
		return fmt.Errorf("failed to remove course managers: %w", err)
	}

	return nil
}

func (w *CoursesWrapper) AccountStatus(c context.Context, crsId string, accId string) (entities.AccountRole, error) {
	q := tx.Q(c, w.dbPool)

	const query = `
		SELECT CASE
			WHEN EXISTS (
				SELECT 1
				FROM courses_participants
				WHERE course_id = $1 AND account_id = $2
			) THEN 1
			WHEN EXISTS (
				SELECT 1
				FROM courses_managers
				WHERE course_id = $1 AND account_id = $2
			) THEN 2
			ELSE 0
		END
	`

	var status int
	err := q.QueryRow(c, query, crsId, accId).Scan(&status)
	if err != nil {
		return entities.AccountRoleUndefined, fmt.Errorf("failed to find account in course relations: %w", err)
	}

	if status == 0 {
		return entities.AccountRoleUndefined, fmt.Errorf("account is neither student or manager of course")
	}

	if status == 1 {
		return entities.AccountRoleStudent, nil
	}

	return entities.AccountRoleCourseManager, nil
}

func (w *CoursesWrapper) AreParticipants(c context.Context, crsId string, accIds []string) error {
	if len(accIds) == 0 {
		return nil
	}

	q := tx.Q(c, w.dbPool)
	const query = `
		WITH ids AS (
			SELECT DISTINCT x::uuid AS id
			FROM unnest($1::uuid[]) AS x
		)
		SELECT COUNT(*) = (SELECT COUNT(*) FROM ids)
		FROM courses_participants AS p
		JOIN ids AS i ON p.account_id = i.id
		WHERE course_id = $2
	`

	var allMatch bool
	if err := q.QueryRow(c, query, accIds, crsId).Scan(&allMatch); err != nil {
		return fmt.Errorf("failed to verify course participants: %w", err)
	}

	if !allMatch {
		return fmt.Errorf("one or more accounts are not course participants")
	}

	return nil
}

func (w *CoursesWrapper) AreManagers(c context.Context, crsId string, accIds []string) error {
	if len(accIds) == 0 {
		return nil
	}

	q := tx.Q(c, w.dbPool)
	const query = `
	WITH ids AS (
		SELECT DISTINCT x::uuid AS id
		FROM unnest($1::uuid[]) AS x
	)
	SELECT COUNT(*) = (SELECT COUNT(*) FROM ids)
	FROM courses_managers AS m
	JOIN ids AS i ON m.account_id = i.id
	WHERE course_id = $2
	`

	var allMatch bool
	if err := q.QueryRow(c, query, accIds, crsId).Scan(&allMatch); err != nil {
		return fmt.Errorf("failed to verify course managers: %w", err)
	}

	if !allMatch {
		return fmt.Errorf("one or more accounts are not course managers")
	}

	return nil
}
