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

func (w *CoursesWrapper) Add(c context.Context, crs *entities.Course) error {
	q := tx.Q(c, w.dbPool)
	_, err := q.Exec(c, "INSERT INTO courses (id, title, description, keywords, starts_at, ends_at) VALUES ($1, $2, $3, $4, $5, $6)",
		crs.Id, crs.Title, crs.Description, crs.Keywords, crs.Starts_at, crs.Ends_at)
	if err != nil {
		return fmt.Errorf("failed to add course: %w", err)
	}

	if len(crs.Managers) != 0 {
		_, err := q.CopyFrom(
			c,
			pgx.Identifier{"courses_managers"},
			[]string{"account_id", "course_id"},
			pgx.CopyFromSlice(len(crs.Managers), func(i int) ([]any, error) {
				return []any{crs.Managers[i], crs.Id}, nil
			}),
		)
		if err != nil {
			return fmt.Errorf("failed to add course managers: %w", err)
		}
	}

	return nil
}

func (w *CoursesWrapper) GetPaged(c context.Context, acc_id string, page int, pageSize int) ([]entities.Course, int, error) {
	q := tx.Q(c, w.dbPool)
	rows, err := q.Query(c, "SELECT c.id, c.title, c.description, c.keywords, c.starts_at, c.ends_at FROM courses AS c JOIN courses_participants AS p ON c.id = p.course_id WHERE p.account_id = $1 ORDER BY c.starts_at DESC LIMIT $2 OFFSET $3",
		acc_id, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get courses paged: %w", err)
	}

	courses, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[entities.Course])
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get courses paged: %w", err)
	}

	var totalCount int
	err = q.QueryRow(c, "SELECT COUNT(*) AS total_count FROM courses as c JOIN courses_participants AS p ON c.id = p.course_id WHERE p.account_id = $1", acc_id).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("Failed to count course number: %w", err)
	}

	// Calculating total page number
	totalPages := totalCount / pageSize
	if totalCount%pageSize != 0 {
		totalPages++
	}

	return courses, totalPages, nil
}

func (w *CoursesWrapper) Modify(c context.Context, crs *entities.Course) error {
	var (
		clauses []string
		args    []any
	)

	args = append(args, crs.Id)
	addClause := func(col string, val any) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf("%s = $%d", col, len(args)))
	}

	if crs.Title != "" {
		addClause("title", crs.Title)
	}
	if crs.Description != "" {
		addClause("description", crs.Description)
	}
	if len(crs.Keywords) != 0 {
		addClause("keywords", crs.Keywords)
	}
	if !crs.Starts_at.IsZero() {
		addClause("starts_at", crs.Starts_at)
	}
	if !crs.Ends_at.IsZero() {
		addClause("ends_at", crs.Ends_at)
	}

	q := tx.Q(c, w.dbPool)
	if len(clauses) != 0 {
		query := fmt.Sprintf(
			"UPDATE courses SET %s WHERE id = $1",
			strings.Join(clauses, ", "),
		)

		_, err := q.Exec(c, query, args...)
		if err != nil {
			return fmt.Errorf("failed to modify course: %w", err)
		}
	}

	if len(crs.Managers) != 0 {
		// TODO: optimise to now redelete and recopy overlapping managers
		_, err := q.Exec(c, "DELETE FROM courses_managers WHERE course_id = $1", crs.Id)
		if err != nil {
			return fmt.Errorf("failed to modify course managers: %w", err)
		}

		_, err = q.CopyFrom(
			c,
			pgx.Identifier{"courses_managers"},
			[]string{"account_id", "course_id"},
			pgx.CopyFromSlice(len(crs.Managers), func(i int) ([]any, error) {
				return []any{crs.Managers[i], crs.Id}, nil
			}),
		)
		if err != nil {
			return fmt.Errorf("failed to modify course managers: %w", err)
		}
	}

	return nil
}

func (w *CoursesWrapper) Remove(c context.Context, id string) error {
	q := tx.Q(c, w.dbPool)
	_, err := q.Exec(c, "DELETE FROM courses WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to remove course: %w", err)
	}

	return nil
}
