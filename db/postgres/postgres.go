package postgres

import (
	"context"
	"fmt"

	"Luna.LMS/server/db"
	"Luna.LMS/server/db/postgres/middleware"
	"github.com/gin-gonic/gin"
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
	tasksWrapper         *TasksWrapper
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

func (w *PostgresWrapper) Tasks() db.Tasks {
	return w.tasksWrapper
}

func (w *PostgresWrapper) TxMiddleware() gin.HandlerFunc {
	return middleware.WrapTx(w.dbPool)
}

// NewPostgresWrapperFromCfg creates new PostgreSQL handler based on configuration
func NewPostgresWrapper(pool *pgxpool.Pool) (*PostgresWrapper, error) {
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping postgresql database: %w", err)
	}

	return &PostgresWrapper{
		dbPool:               pool,
		accountsWrapper:      &AccountsWrapper{dbPool: pool},
		totpsWrapper:         &TOTPsWrapper{dbPool: pool},
		totpsAttemptsWrapper: &TOTPsAttemptsWrapper{dbPool: pool},
		devicesWrapper:       &DevicesWrapper{dbPool: pool},
		coursesWrapper:       &CoursesWrapper{dbPool: pool},
		tasksWrapper:         &TasksWrapper{dbPool: pool},
	}, nil
}
