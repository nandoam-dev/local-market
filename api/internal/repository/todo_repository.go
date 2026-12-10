package repository

import (
	"context"
	"errors"
	"time"

	"local-market/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const queryTimeout = 5 * time.Second

// ErrNotFound is returned when a row doesn't exist.
// Handlers check for it with errors.Is, so they don't need to import pgx.
var ErrNotFound = errors.New("not found")

func CreateTodo(ctx context.Context, pool *pgxpool.Pool, title string, completed bool, userID string) (*models.Todo, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		INSERT INTO todos (title, completed, user_id)
		VALUES ($1, $2, $3)
		RETURNING id, title, completed, created_at, updated_at, user_id
	`

	rows, err := pool.Query(ctx, query, title, completed, userID)
	if err != nil {
		return nil, err
	}

	todo, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.Todo])
	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func GetAllTodos(ctx context.Context, pool *pgxpool.Pool, userID string) ([]models.Todo, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		SELECT id, title, completed, created_at, updated_at, user_id
		FROM todos
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}

	todos, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Todo])
	if err != nil {
		return nil, err
	}

	// CollectRows returns nil for zero rows; keep JSON as [] instead of null
	if todos == nil {
		todos = []models.Todo{}
	}

	return todos, nil
}

func GetTodoByID(ctx context.Context, pool *pgxpool.Pool, id int, userID string) (*models.Todo, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		SELECT id, title, completed, created_at, updated_at, user_id
		FROM todos
		WHERE id = $1 AND user_id = $2
	`

	rows, err := pool.Query(ctx, query, id, userID)
	if err != nil {
		return nil, err
	}

	todo, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.Todo])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &todo, nil
}

func UpdateTodo(ctx context.Context, pool *pgxpool.Pool, id int, title string, completed bool, userID string) (*models.Todo, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		UPDATE todos
		SET title = $1, completed = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3 AND user_id = $4
		RETURNING id, title, completed, created_at, updated_at, user_id
	`

	rows, err := pool.Query(ctx, query, title, completed, id, userID)
	if err != nil {
		return nil, err
	}

	todo, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.Todo])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &todo, nil
}

func DeleteTodo(ctx context.Context, pool *pgxpool.Pool, id int, userID string) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)

	defer cancel()

	query := `
		DELETE FROM todos
		WHERE id = $1 AND user_id = $2
	`

	commandTag, err := pool.Exec(ctx, query, id, userID)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
