package repository

import (
	"context"
	"fmt"
	"hse-project/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool    *pgxpool.Pool
	builder squirrel.StatementBuilderType
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	builder := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	return &Repository{
		pool:    pool,
		builder: builder,
	}
}

func (r *Repository) DatabaseTest(ctx context.Context, cmd string) (string, error) {
	query, args, err := r.builder.
		Insert("test_data").
		Columns("value").
		Values(cmd).
		Suffix("RETURNING value").
		ToSql()

	if err != nil {
		return "", fmt.Errorf("build query: %v", err)
	}

	var resp string

	err = r.pool.QueryRow(ctx, query, args...).Scan(&resp)

	return resp, err
}

func (r *Repository) CreateUser(ctx context.Context, user models.User) (string, error) {
	var id string

	query, args, err := r.builder.
		Insert("users").
		Columns("login, pass_hash").
		Values(user.Login, user.PassHash).
		Suffix("RETURNING id").
		ToSql()

	if err != nil {
		return "", fmt.Errorf("build query: %v", err)
	}

	err = r.pool.QueryRow(ctx, query, args...).Scan(&id)

	return id, err
}

func (r *Repository) GetByLogin(ctx context.Context, login string) (models.User, error) {
	user := models.User{Login: login}

	query, args, err := r.builder.
		Select("id", "pass_hash").
		From("users").
		Where(squirrel.Eq{"login": login}).
		ToSql()

	err = r.pool.QueryRow(ctx, query, args...).Scan(&user.ID, &user.PassHash)

	return user, err
}
