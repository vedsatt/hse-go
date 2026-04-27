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

func (r *Repository) CreateOrder(ctx context.Context, userID string, status string) (string, error) {
	query, args, err := r.builder.
		Insert("orders").
		Columns("user_id", "status").
		Values(userID, status).
		Suffix("RETURNING id").
		ToSql()

	if err != nil {
		return "", fmt.Errorf("build query: %w", err)
	}

	var id string

	err = r.pool.QueryRow(ctx, query, args...).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("exec query: %w", err)
	}

	return id, nil
}

func (r *Repository) GetOrdersByUser(ctx context.Context, userID string) ([]models.Order, error) {
	query, args, err := r.builder.
		Select("id", "user_id", "status", "created_at").
		From("orders").
		Where(squirrel.Eq{"user_id": userID}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	var orders []models.Order

	for rows.Next() {
		var o models.Order

		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}

		orders = append(orders, o)
	}

	return orders, nil
}
