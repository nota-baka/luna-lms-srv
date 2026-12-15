package postgres

import (
	"context"
	"fmt"

	"Luna.LMS/server/config"
	"Luna.LMS/server/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresWrapper struct {
	dbPool               *pgxpool.Pool
	accountsWrapper      *AccountsWrapper
	totpsWrapper         *TOTPsWrapper
	totpsAttemptsWrapper *TOTPsAttemptsWrapper
	devicesWrapper       *DevicesWrapper
	coursesWrapper       *CoursesWrapper
}

func (w *PostgresWrapper) Close() error {
	w.dbPool.Close()
	return nil
}

func (w *PostgresWrapper) Accounts() db.Accounts {
	return w.accountsWrapper
}

func (w *PostgresWrapper) TOTPs() db.TOTPs {
	return w.totpsWrapper
}

func (w *PostgresWrapper) TOTPsAttempts() db.TOTPsAttempts {
	return w.totpsAttemptsWrapper
}

func (w *PostgresWrapper) Devices() db.Devices {
	return w.devicesWrapper
}

func (w *PostgresWrapper) Courses() db.Courses {
	return w.coursesWrapper
}

// NewPostgresWrapper creates new PostgreSQL handler based on configuration
func NewPostgresWrapper(c *config.DatabasePostgresConfig) (*PostgresWrapper, error) {
	connURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.DatabaseName,
	)
	pool, err := pgxpool.New(context.Background(), connURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create postgresql connection pool: %w", err)
	}
	if err = pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping postgresql database: %w", err)
	}

	return &PostgresWrapper{
		dbPool:               pool,
		accountsWrapper:      &AccountsWrapper{dbPool: pool},
		totpsWrapper:         &TOTPsWrapper{dbPool: pool},
		totpsAttemptsWrapper: &TOTPsAttemptsWrapper{dbPool: pool},
		devicesWrapper:       &DevicesWrapper{dbPool: pool},
		coursesWrapper:       &CoursesWrapper{dbPool: pool},
	}, nil
}

// Querier is used to abstract Conn and Tx
type Querier interface {
	CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error)
	Exec(ctx context.Context, sql string, arguments ...any) (commandTag pgconn.CommandTag, err error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}
