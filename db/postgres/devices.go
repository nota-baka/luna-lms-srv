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

type DevicesWrapper struct {
	dbPool *pgxpool.Pool
}

func (w *DevicesWrapper) Add(c context.Context, dev entities.Device) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		INSERT INTO devices (id, account_id, last_online_at, session_token_hash, session_expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := q.Exec(c, query, dev.Id, dev.AccountId, dev.LastOnlineAt, dev.TokenHash, dev.TokenExpiresAt)
	if err != nil {
		return fmt.Errorf("failed to add device: %w", err)
	}

	return nil
}

func (w *DevicesWrapper) GetById(c context.Context, id string) (entities.Device, error) {
	q := tx.Q(c, w.dbPool)

	const query = `
		SELECT id, account_id, last_online_at, session_token_hash, session_expires_at
		FROM devices
		WHERE id = $1
	`

	rows, err := q.Query(c, query, id)
	if err != nil {
		return entities.Device{}, fmt.Errorf("failed to get device by id: %w", err)
	}

	dev, err := pgx.CollectOneRow(rows, pgx.RowToStructByNameLax[entities.Device])
	if err != nil {
		return entities.Device{}, fmt.Errorf("failed to get device by id: %w", err)
	}

	return dev, nil
}

func (w *DevicesWrapper) GetByAccountId(c context.Context, id string) ([]entities.Device, error) {
	q := tx.Q(c, w.dbPool)

	const query = `
		SELECT d.id, d.account_id, d.last_online_at, d.session_token_hash, d.session_expires_at
		FROM devices AS d
		JOIN accounts AS a ON a.id = d.account_id
		WHERE a.id = $1
	`

	rows, err := q.Query(c, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get devices by account id: %w", err)
	}

	devs, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[entities.Device])
	if err != nil {
		return nil, fmt.Errorf("failed to get devices by account id: %w", err)
	}

	return devs, nil
}

func (w *DevicesWrapper) Modify(c context.Context, dev entities.Device, flags entities.DeviceFlag) error {
	var (
		clauses []string
		args    []any
	)

	args = append(args, dev.Id)
	addClause := func(col string, val any) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf("%s = $%d", col, len(args)))
	}

	if !flags.LastOnlineAt {
		addClause("last_online_at", dev.LastOnlineAt)
	}
	if !flags.TokenHash {
		addClause("session_token_hash", dev.TokenHash)
	}
	if !flags.TokenExpiresAt {
		addClause("session_expires_at", dev.TokenExpiresAt)
	}

	// Nothing to update
	if len(clauses) == 0 {
		return nil
	}

	query := fmt.Sprintf(
		`UPDATE devices
		SET %s
		WHERE id = $1`,
		strings.Join(clauses, ", "),
	)

	q := tx.Q(c, w.dbPool)
	_, err := q.Exec(c, query, args...)
	if err != nil {
		return fmt.Errorf("failed to modify device: %w", err)
	}

	return nil
}

func (w *DevicesWrapper) RemoveById(c context.Context, id string) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		DELETE
		FROM devices
		WHERE id = $1
	`

	_, err := q.Exec(c, query, id)
	if err != nil {
		return fmt.Errorf("failed to remove device by id: %w", err)
	}

	return nil
}
