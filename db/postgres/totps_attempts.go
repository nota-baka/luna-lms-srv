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

type TOTPsAttemptsWrapper struct {
	dbPool *pgxpool.Pool
}

func (w *TOTPsAttemptsWrapper) Add(c context.Context, attempt entities.TOTPAttempt) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		INSERT INTO accounts_totp_attempts (id, account_id, expires_at)
		VALUES ($1, $2, $3)
	`

	_, err := q.Exec(c, query, attempt.Id, attempt.AccountId, attempt.ExpiresAt)
	if err != nil {
		return fmt.Errorf("failed to add totp attempt: %w", err)
	}

	return nil
}

func (w *TOTPsAttemptsWrapper) GetById(c context.Context, id string) (entities.TOTPAttempt, error) {
	q := tx.Q(c, w.dbPool)

	const query = `
		SELECT id, account_id, expires_at
		FROM accounts_totp_attempts
		WHERE id = $1
	`

	rows, err := q.Query(c, query, id)
	if err != nil {
		return entities.TOTPAttempt{}, fmt.Errorf("failed to get totp attempt by id: %w", err)
	}

	attempt, err := pgx.CollectOneRow(rows, pgx.RowToStructByNameLax[entities.TOTPAttempt])
	if err != nil {
		return entities.TOTPAttempt{}, fmt.Errorf("failed to get totp attempt by id: %w", err)
	}

	return attempt, nil
}

// TODO: rewrite with querier and pgx functions
func (w *TOTPsAttemptsWrapper) Modify(c context.Context, attempt entities.TOTPAttempt, flags entities.TOTPAttemptFlag) error {
	var (
		clauses []string
		args    []any
	)

	args = append(args, attempt.Id)
	addClause := func(col string, val any) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf("%s = $%d", col, len(args)))
	}

	if !flags.ExpiresAt {
		addClause("expires_at", attempt.ExpiresAt)
	}

	// Nothing to update
	if len(clauses) == 0 {
		return nil
	}

	query := fmt.Sprintf(
		`UPDATE accounts_totp_attempts
		SET %s
		WHERE id = $1`,
		strings.Join(clauses, ", "),
	)

	q := tx.Q(c, w.dbPool)
	_, err := q.Exec(c, query, args...)
	if err != nil {
		return fmt.Errorf("failed to moditfy totp attempt: %w", err)
	}

	return nil
}

func (w *TOTPsAttemptsWrapper) RemoveById(c context.Context, id string) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		DELETE
		FROM accounts_totp_attempts
		WHERE id = $1
	`

	_, err := q.Exec(c, query, id)
	if err != nil {
		return fmt.Errorf("failed to remove totp attempt by id: %w", err)
	}

	return nil
}
