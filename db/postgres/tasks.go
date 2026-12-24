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

type TasksWrapper struct {
	dbPool *pgxpool.Pool
}

func (w *TasksWrapper) Add(c context.Context, task entities.Task, crsId string) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		INSERT INTO tasks (id, title, visible, starts_at, ends_at, course_id)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := q.Exec(c, query, task.Id, task.Title, task.Visible, task.StartsAt, task.EndsAt, crsId)
	if err != nil {
		return fmt.Errorf("failed to insert task: %w", err)
	}

	return nil
}

func (w *TasksWrapper) GetPaged(c context.Context, crsId string, onlyVisible bool, page int, pageSize int) ([]entities.Task, int, error) {
	q := tx.Q(c, w.dbPool)

	visClause := ""
	if onlyVisible {
		visClause = " AND visible"
	}

	queryCount := `
		SELECT COUNT(*) AS total_count
		FROM tasks
		WHERE course_id = $1%s
		`
	queryCount = fmt.Sprintf(queryCount, visClause)

	var totalCount int
	err := q.QueryRow(c, queryCount, crsId).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count tasks in course %q: %w", crsId, err)
	}

	// Calculating total pages number
	totalPages := totalCount / pageSize
	if totalCount%pageSize != 0 {
		totalPages++
	}
	if page > totalPages {
		page = totalPages
	}

	query := `
		SELECT
			id,
			title,
			visible,
			starts_at,
			ends_at
		FROM tasks
		WHERE course_id = $1%s
		LIMIT $2 OFFSET $3
	`
	query = fmt.Sprintf(query, visClause)

	rows, err := q.Query(c, query, crsId, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to select tasks in course %q: %w", crsId, err)
	}

	tasks, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[entities.Task])
	if err != nil {
		return nil, 0, fmt.Errorf("failed to collect tasks in course %q: %w", crsId, err)
	}

	return tasks, totalPages, nil
}

func (w *TasksWrapper) Modify(c context.Context, task entities.Task, flags entities.TaskFlag) error {
	var (
		clauses []string
		args    []any
	)

	args = append(args, task.Id)
	addClause := func(col string, val any) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf("%s = $%d", col, len(args)))
	}

	if !flags.Title {
		addClause("title", task.Title)
	}
	if !flags.Visible {
		addClause("visible", task.Visible)
	}
	if !flags.StartsAt {
		addClause("starts_at", task.StartsAt)
	}
	if !flags.EndsAt {
		addClause("ends_at", task.EndsAt)
	}
	if !flags.MaxSessionTime {
		addClause("max_session_time", task.MaxSessionTime)
	}

	q := tx.Q(c, w.dbPool)
	if len(clauses) != 0 {
		query := fmt.Sprintf(
			`UPDATE tasks
			SET %s
			WHERE id = $1`,
			strings.Join(clauses, ", "),
		)

		_, err := q.Exec(c, query, args...)
		if err != nil {
			return fmt.Errorf("failed to modify task: %w", err)
		}
	}

	return nil
}

func (w *TasksWrapper) Remove(c context.Context, id string) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		DELETE
		FROM tasks
		WHERE id = $1
	`

	_, err := q.Exec(c, query, id)
	if err != nil {
		return fmt.Errorf("failed to remove task: %w", err)
	}

	return nil
}
