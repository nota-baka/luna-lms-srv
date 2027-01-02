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

type AccountsWrapper struct {
	dbPool *pgxpool.Pool
}

func (w *AccountsWrapper) Add(c context.Context, acc entities.Account) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		INSERT INTO accounts (id, role, name, email_address, password_hash)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := q.Exec(c, "INSERT INTO accounts (id, role, name, email_address, password_hash) VALUES ($1, $2, $3, $4, $5)",
		acc.Id, acc.Role, acc.Name, acc.Email, acc.PasswordHash)
	if err != nil {
		return fmt.Errorf("failed to add account: %w", err)
	}
	return nil
}

func (w *AccountsWrapper) GetById(c context.Context, id string) (entities.Account, error) {
	q := tx.Q(c, w.dbPool)

	const query = `
		SELECT id, role, name, email_address, password_hash
		FROM accounts
		WHERE id = $1 AND NOT is_deleted
	`

	rows, err := q.Query(c, query, id)
	if err != nil {
		return entities.Account{}, fmt.Errorf("failed to get account by id: %w,", err)
	}

	acc, err := pgx.CollectOneRow(rows, pgx.RowToStructByNameLax[entities.Account])
	if err != nil {
		return entities.Account{}, fmt.Errorf("failed to get account by id: %w,", err)
	}

	return acc, nil
}

func (w *AccountsWrapper) GetByDeviceId(c context.Context, id string) (entities.Account, error) {
	q := tx.Q(c, w.dbPool)

	const query = `
		SELECT a.id, a.role, a.name, a.email_address, a.password_hash
		FROM accounts AS a
		JOIN devices AS d ON a.id = d.account_id
		WHERE d.id = $1 AND NOT a.is_deleted
	`

	rows, err := q.Query(c, query, id)
	if err != nil {
		return entities.Account{}, fmt.Errorf("failed to get account by device id: %w", err)
	}

	acc, err := pgx.CollectOneRow(rows, pgx.RowToStructByNameLax[entities.Account])
	if err != nil {
		return entities.Account{}, fmt.Errorf("failed to get account device id: %w,", err)
	}
	return acc, nil
}

func (w *AccountsWrapper) GetByEmail(c context.Context, email string) (entities.Account, error) {
	q := tx.Q(c, w.dbPool)

	const query = `
		SELECT id, role, name, email_address, password_hash
		FROM accounts
		WHERE email_address = $1 AND NOT is_deleted
	`

	rows, err := q.Query(c, query, email)
	if err != nil {
		return entities.Account{}, fmt.Errorf("failed to get account by email: %w,", err)
	}

	acc, err := pgx.CollectOneRow(rows, pgx.RowToStructByNameLax[entities.Account])
	if err != nil {
		return entities.Account{}, fmt.Errorf("failed to get account by email: %w,", err)
	}

	return acc, nil
}

func (w *AccountsWrapper) GetPaged(c context.Context, opts entities.AccountOrderFilterOpts, page int, pageSize int) ([]entities.AccountSafe, int, int, error) {
	q := tx.Q(c, w.dbPool)

	var (
		args    []any
		clauses []string
	)

	var filterColumn string
	switch opts.Filter {
	case entities.AccountFilterId:
		filterColumn = "id"
	case entities.AccountFilterRole:
		filterColumn = "role"
	case entities.AccountFilterName:
		filterColumn = "name"
	case entities.AccountFilterEmail:
		filterColumn = "email_address"
	}

	if filterColumn != "" && opts.FilterValue != "" {
		args = append(args, "%"+opts.FilterValue+"%")
		clauses = append(clauses, fmt.Sprintf("%s::text ILIKE $%d", filterColumn, len(args)))
	}

	var fullClause string
	if len(clauses) > 0 {
		fullClause = " WHERE " + strings.Join(clauses, " AND ")
	}

	queryCount := fmt.Sprintf(`
		SELECT COUNT(*) AS total_count
		FROM accounts
		%s`,
		fullClause,
	)

	var totalCount int
	err := q.QueryRow(c, queryCount, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("failed to count accounts: %w", err)
	}

	// Calculating total pages number
	totalPages := totalCount / pageSize
	if totalCount%pageSize != 0 {
		totalPages++
	}

	if page > totalPages {
		page = totalPages
	}

	var orderColumn string
	switch opts.Order {
	case entities.AccountOrderId:
		orderColumn = "id"
	case entities.AccountOrderRole:
		orderColumn = "role"
	case entities.AccountOrderName:
		orderColumn = "name"
	case entities.AccountOrderEmail:
		orderColumn = "email_address"
	}

	query := fmt.Sprintf(`
		SELECT id, role, name, email_address, is_deleted
		FROM accounts
		%s`,
		fullClause,
	)
	if orderColumn != "" {
		dir := "ASC"
		if opts.OrderDesc {
			dir = "DESC"
		}
		query += fmt.Sprintf(" ORDER BY %s %s", orderColumn, dir)
	}
	query += fmt.Sprintf(" LIMIT %d OFFSET %d", pageSize, (page-1)*pageSize)

	rows, err := q.Query(c, query, args...)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("failed to get accounts: %w", err)
	}

	accs, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[entities.AccountSafe])
	if err != nil {
		return nil, 0, 0, fmt.Errorf("failed to collect accounts: %w", err)
	}

	return accs, totalCount, totalPages, nil
}

func (w *AccountsWrapper) Modify(c context.Context, acc entities.Account, flags entities.AccountFlag) error {
	var (
		clauses []string
		args    []any
	)

	args = append(args, acc.Id)
	addClause := func(col string, val any) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf("%s = $%d", col, len(args)))
	}

	if !flags.Role {
		addClause("role", acc.Role)
	}
	if !flags.Name {
		addClause("name", acc.Name)
	}
	if !flags.Email {
		addClause("email_address", acc.Email)
	}
	if !flags.PasswordHash {
		addClause("password_hash", acc.PasswordHash)
	}

	// Nothing to update
	if len(clauses) == 0 {
		return nil
	}

	query := fmt.Sprintf(
		`UPDATE accounts
		SET %s
		WHERE id = $1`,
		strings.Join(clauses, ", "),
	)

	q := tx.Q(c, w.dbPool)
	_, err := q.Exec(c, query, args...)
	if err != nil {
		return fmt.Errorf("failed to modify account: %w", err)
	}

	return nil
}

func (w *AccountsWrapper) RemoveById(c context.Context, id string) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		UPDATE accounts
		SET is_deleted = true
		WHERE id = $1
	`

	_, err := q.Exec(c, query, id)
	if err != nil {
		return fmt.Errorf("failed to remove account by id: %w", err)
	}
	return nil
}

func (w *AccountsWrapper) RestoreById(c context.Context, id string) error {
	q := tx.Q(c, w.dbPool)

	const query = `
		UPDATE accounts
		SET is_deleted = false
		WHERE id = $1
	`

	_, err := q.Exec(c, query, id)
	if err != nil {
		return fmt.Errorf("failed to restore account by id: %w", err)
	}
	return nil
}

func (w *AccountsWrapper) Exist(c context.Context, ids []string, filterRole entities.AccountRole) error {
	q := tx.Q(c, w.dbPool)

	if len(ids) == 0 {
		return nil
	}

	const query = `
		WITH ids AS (
			SELECT DISTINCT x::uuid AS id
			FROM unnest($1::uuid[]) AS x
		)
		SELECT COUNT(*) = (SELECT COUNT(*) FROM ids)
		FROM accounts AS a
		JOIN ids AS i ON a.id = i.id
		WHERE NOT a.is_deleted AND ($2 = '' OR a.role = NULLIF($2, '')::account_role)
	`

	var allMatch bool
	if err := q.QueryRow(c, query, ids, filterRole).Scan(&allMatch); err != nil {
		return fmt.Errorf("failed to check account existence: %w", err)
	}

	if !allMatch {
		if filterRole != "" {
			return fmt.Errorf("one or more accounts do not exist or do not have role %q", filterRole)
		}
		return fmt.Errorf("one or more accounts do not exist")
	}

	return nil
}
