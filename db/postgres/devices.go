package postgres

import (
	"context"
	"fmt"

	"Luna.LMS/server/entities"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DevicesWrapper struct {
	dbPool *pgxpool.Pool
}

func (w *DevicesWrapper) Add(c context.Context, dev *entities.Device) error {
	_, err := w.dbPool.Exec(c, "INSERT INTO devices (id, account_id, last_online_at, session_token_hash, session_expires_at) VALUES ($1, $2, $3, $4, $5)",
		dev.Id, dev.AccountId, dev.LastOnlineAt, dev.TokenHash, dev.TokenExpiresAt)
	if err != nil {
		return fmt.Errorf("failed to add device: %w", err)
	}
	return nil
}

func (w *DevicesWrapper) GetById(c context.Context, id string) (*entities.Device, error) {
	var dev entities.Device
	err := w.dbPool.QueryRow(c, "SELECT id, account_id, last_online_at, session_token_hash, session_expires_at FROM devices WHERE id = $1", id).Scan(&dev.Id, &dev.AccountId, &dev.LastOnlineAt, &dev.TokenHash, &dev.TokenExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get device by id: %w", err)
	}
	return &dev, nil
}

func (w *DevicesWrapper) GetByAccountId(c context.Context, id string) ([]entities.Device, error) {
	var devs []entities.Device
	rows, err := w.dbPool.Query(c, "SELECT d.id, d.account_id, d.last_online_at, d.session_token_hash, d.session_expires_at FROM devices AS d JOIN accounts AS a ON a.id = d.account_id WHERE a.id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("failed to get devices by account id: %w", err)
	}
	for rows.Next() {
		var dev entities.Device
		err := rows.Scan(&dev.Id, &dev.AccountId, &dev.LastOnlineAt, &dev.TokenHash, &dev.TokenExpiresAt)
		if err != nil {
			return nil, fmt.Errorf("failed to read device from row: %w", err)
		}
		devs = append(devs, dev)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to prepare device row to read: %w", err)
	}
	return devs, nil
}

func (w *DevicesWrapper) Modify(c context.Context, dev *entities.Device) error {
	_, err := w.dbPool.Exec(c, "UPDATE devices SET last_online_at = $2, session_token_hash = $3, session_expires_at = $4 WHERE id = $1", dev.Id, dev.LastOnlineAt, dev.TokenHash, dev.TokenExpiresAt)
	if err != nil {
		return fmt.Errorf("failed to modify device: %w", err)
	}
	return nil
}

func (w *DevicesWrapper) RemoveById(c context.Context, id string) error {
	_, err := w.dbPool.Exec(c, "DELETE FROM devices WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to remove device by id: %w", err)
	}
	return nil
}
