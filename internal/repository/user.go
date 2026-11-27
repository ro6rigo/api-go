package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"api-go/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("user not found")

type ConflictError struct {
	Field string
}

func (e *ConflictError) Error() string {
	return e.Field + " already registered"
}

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

const userColumns = `
	id, name, email, phone, username, role, status, "mustChangePassword", cpf, "createdAt", "updatedAt"
`

func (r *UserRepository) Create(ctx context.Context, input model.UserCreate) (model.User, error) {
	const query = `
		INSERT INTO "User" (
			id, name, email, phone, username, "passwordHash", role, status, "mustChangePassword", "updatedAt", cpf
		)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, NOW(), $9)
		RETURNING ` + userColumns

	user, err := scanUser(r.pool.QueryRow(
		ctx,
		query,
		input.Name,
		input.Email,
		input.Phone,
		input.Username,
		input.PasswordHash,
		input.Role,
		input.Status,
		input.MustChangePassword,
		input.CPF,
	))
	if err != nil {
		if conflict := conflictError(err); conflict != nil {
			return model.User{}, conflict
		}
		return model.User{}, fmt.Errorf("insert user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) List(ctx context.Context) ([]model.User, error) {
	query := `SELECT ` + userColumns + ` FROM "User" ORDER BY "createdAt" DESC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (model.User, error) {
	query := `SELECT ` + userColumns + ` FROM "User" WHERE id = $1`

	user, err := scanUser(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, ErrNotFound
		}
		return model.User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) Update(ctx context.Context, id string, input model.UserUpdate) (model.User, error) {
	set := []string{`"updatedAt" = NOW()`}
	args := []any{id}
	add := func(column string, value any) {
		args = append(args, value)
		set = append(set, fmt.Sprintf(`%s = $%d`, column, len(args)))
	}

	if input.Name != nil {
		add("name", *input.Name)
	}
	if input.Email != nil {
		add("email", *input.Email)
	}
	if input.PasswordHash != nil {
		add(`"passwordHash"`, *input.PasswordHash)
	}
	if input.PhoneSet {
		add("phone", input.Phone)
	}
	if input.UsernameSet {
		add("username", input.Username)
	}
	if input.Role != nil {
		add("role", *input.Role)
	}
	if input.Status != nil {
		add("status", *input.Status)
	}
	if input.MustChangePassword != nil {
		add(`"mustChangePassword"`, *input.MustChangePassword)
	}
	if input.CPFSet {
		add("cpf", input.CPF)
	}

	if len(set) == 1 {
		return r.GetByID(ctx, id)
	}

	query := fmt.Sprintf(
		`UPDATE "User" SET %s WHERE id = $1 RETURNING %s`,
		strings.Join(set, ", "),
		userColumns,
	)

	user, err := scanUser(r.pool.QueryRow(ctx, query, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, ErrNotFound
		}
		if conflict := conflictError(err); conflict != nil {
			return model.User{}, conflict
		}
		return model.User{}, fmt.Errorf("update user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM "User" WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type scannable interface {
	Scan(dest ...any) error
}

func scanUser(row scannable) (model.User, error) {
	var user model.User
	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Phone,
		&user.Username,
		&user.Role,
		&user.Status,
		&user.MustChangePassword,
		&user.CPF,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	return user, err
}

func conflictError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return nil
	}
	switch pgErr.ConstraintName {
	case "User_email_key":
		return &ConflictError{Field: "email"}
	case "User_username_key":
		return &ConflictError{Field: "username"}
	case "User_cpf_key":
		return &ConflictError{Field: "cpf"}
	default:
		return &ConflictError{Field: "user"}
	}
}
