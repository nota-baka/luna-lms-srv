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

type TOTPsWrapper struct {
	dbPool *pgxpool.Pool
}

func (w *TOTPsWrapper) Add(c context.Context, totp entities.TOTP) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		INSERT INTO accounts_totp (account_id, secret_enc, last_used_step, failed_attempts, locked_until, confirmed)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := q.Exec(c, query, totp.AccountId, totp.SecretEnc, totp.LastUsedStep, totp.FailedAttempts, totp.LockedUntil, totp.Confirmed)
	if err != nil {
		return fmt.Errorf("failed to add totp: %w", err)
	}

	return nil
}

func (w *TOTPsWrapper) GetByAccountId(c context.Context, id string) (entities.TOTP, error) {
	q := tx.Q(c, w.dbPool)

	const query = `
		SELECT account_id, secret_enc, last_used_step, failed_attempts, locked_until, confirmed
		FROM accounts_totp
		WHERE account_id = $1
	`

	rows, err := q.Query(c, query, id)
	if err != nil {
		return entities.TOTP{}, fmt.Errorf("failed to get totp by account id: %w", err)
	}

	totp, err := pgx.CollectOneRow(rows, pgx.RowToStructByNameLax[entities.TOTP])
	if err != nil {
		return entities.TOTP{}, fmt.Errorf("failed to get totp by account id: %w", err)
	}

	return totp, nil
}

func (w *TOTPsWrapper) Modify(c context.Context, totp entities.TOTP, flags entities.TOTPFlag) error {
	var (
		clauses []string
		args    []any
	)

	args = append(args, totp.AccountId)
	addClause := func(col string, val any) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf("%s = $%d", col, len(args)))
	}

	if !flags.LastUsedStep {
		addClause("last_used_step", totp.LastUsedStep)
		if !flags.FailedAttempts {
			addClause("failed_attempts", totp.FailedAttempts)
		}
	}
	if !flags.FailedAttempts {
		addClause("failed_attempts", totp.FailedAttempts)
	}
	if !flags.LockedUntil {
		addClause("locked_until", totp.LockedUntil)
	}
	if !flags.Confirmed {
		addClause("confirmed", totp.Confirmed)
	}

	// Nothing to update
	if len(clauses) == 0 {
		return nil
	}

	query := fmt.Sprintf(
		`UPDATE accounts_totp
		SET %s
		WHERE account_id = $1`,
		strings.Join(clauses, ", "),
	)

	q := tx.Q(c, w.dbPool)
	_, err := q.Exec(c, query, args...)
	if err != nil {
		return fmt.Errorf("failed to modify totp: %w", err)
	}

	return nil
}

func (w *TOTPsWrapper) RemoveById(c context.Context, id string) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		DELETE
		FROM accounts_totp
		WHERE account_id = $1
	`

	_, err := q.Exec(c, query, id)
	if err != nil {
		return fmt.Errorf("failed to remove totp by account id: %w", err)
	}

	return nil
}
