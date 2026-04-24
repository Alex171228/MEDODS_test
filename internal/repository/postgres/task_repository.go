package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	db := getQuerier(ctx, r.pool)

	const query = `
		INSERT INTO tasks (title, description, status, scheduled_for, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, title, description, status, scheduled_for, source_template_id, created_at, updated_at
	`

	row := db.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.ScheduledFor, task.CreatedAt, task.UpdatedAt)
	return scanTask(row)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	db := getQuerier(ctx, r.pool)

	const query = `
		SELECT id, title, description, status, scheduled_for, source_template_id, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := db.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	db := getQuerier(ctx, r.pool)

	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			scheduled_for = $4,
			updated_at = $5
		WHERE id = $6
		RETURNING id, title, description, status, scheduled_for, source_template_id, created_at, updated_at
	`

	row := db.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.ScheduledFor, task.UpdatedAt, task.ID)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	db := getQuerier(ctx, r.pool)

	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context, filter taskusecase.ListInput) (taskusecase.ListResult, error) {
	db := getQuerier(ctx, r.pool)

	baseQuery, args := buildTaskListBaseQuery(filter)
	totalQuery := "SELECT COUNT(*) " + baseQuery

	var total int
	if err := db.QueryRow(ctx, totalQuery, args...).Scan(&total); err != nil {
		return taskusecase.ListResult{}, err
	}

	listQuery := "SELECT id, title, description, status, scheduled_for, source_template_id, created_at, updated_at " +
		baseQuery +
		" ORDER BY " + taskSortClause(filter.SortBy, filter.SortOrder) +
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := db.Query(ctx, listQuery, args...)
	if err != nil {
		return taskusecase.ListResult{}, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, scanErr := scanTask(rows)
		if scanErr != nil {
			return taskusecase.ListResult{}, scanErr
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return taskusecase.ListResult{}, err
	}

	return taskusecase.ListResult{Items: tasks, Total: total}, nil
}

func (r *Repository) ListByTemplateID(ctx context.Context, templateID int64) ([]taskdomain.Task, error) {
	db := getQuerier(ctx, r.pool)

	const query = `
		SELECT id, title, description, status, scheduled_for, source_template_id, created_at, updated_at
		FROM tasks
		WHERE source_template_id = $1
		ORDER BY scheduled_for ASC, id ASC
	`

	rows, err := db.Query(ctx, query, templateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, scanErr := scanTask(rows)
		if scanErr != nil {
			return nil, scanErr
		}

		tasks = append(tasks, *task)
	}

	return tasks, rows.Err()
}

func (r *Repository) CreateGenerated(ctx context.Context, tasks []taskdomain.Task) error {
	if len(tasks) == 0 {
		return nil
	}
	db := getQuerier(ctx, r.pool)

	const query = `
		INSERT INTO tasks (title, description, status, scheduled_for, source_template_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (source_template_id, scheduled_for) WHERE source_template_id IS NOT NULL DO NOTHING
	`

	batch := &pgx.Batch{}
	for _, task := range tasks {
		if task.SourceTemplateID == nil {
			return fmt.Errorf("generated task requires source template id")
		}

		batch.Queue(query, task.Title, task.Description, task.Status, task.ScheduledFor, *task.SourceTemplateID, task.CreatedAt, task.UpdatedAt)
	}

	results := db.SendBatch(ctx, batch)
	defer results.Close()

	for range tasks {
		if _, err := results.Exec(); err != nil {
			return err
		}
	}

	return nil
}

func (r *Repository) DeleteFutureByTemplateID(ctx context.Context, templateID int64, from time.Time, status *taskdomain.Status) error {
	db := getQuerier(ctx, r.pool)

	query := strings.Builder{}
	query.WriteString(`
		DELETE FROM tasks
		WHERE source_template_id = $1
		  AND scheduled_for >= $2
	`)
	args := []any{templateID, from}
	if status != nil {
		query.WriteString(" AND status = $3")
		args = append(args, *status)
	}

	_, err := db.Exec(ctx, query.String(), args...)
	return err
}

func buildTaskListBaseQuery(filter taskusecase.ListInput) (string, []any) {
	query := strings.Builder{}
	query.WriteString("FROM tasks WHERE 1=1")
	args := make([]any, 0, 6)
	argPos := 1

	if filter.Status != nil {
		query.WriteString(fmt.Sprintf(" AND status = $%d", argPos))
		args = append(args, *filter.Status)
		argPos++
	}
	if filter.DateFrom != nil {
		query.WriteString(fmt.Sprintf(" AND scheduled_for >= $%d", argPos))
		args = append(args, *filter.DateFrom)
		argPos++
	}
	if filter.DateTo != nil {
		query.WriteString(fmt.Sprintf(" AND scheduled_for <= $%d", argPos))
		args = append(args, *filter.DateTo)
		argPos++
	}
	if filter.SourceTemplateID != nil {
		query.WriteString(fmt.Sprintf(" AND source_template_id = $%d", argPos))
		args = append(args, *filter.SourceTemplateID)
		argPos++
	}

	return query.String(), args
}

func taskSortClause(sortBy, sortOrder string) string {
	column := map[string]string{
		"scheduled_for": "scheduled_for",
		"created_at":    "created_at",
		"updated_at":    "updated_at",
		"status":        "status",
		"id":            "id",
	}[sortBy]
	if column == "" {
		column = "scheduled_for"
	}
	if sortOrder != "asc" {
		sortOrder = "desc"
	}

	if column == "scheduled_for" {
		return fmt.Sprintf("%s %s, id DESC", column, strings.ToUpper(sortOrder))
	}

	return fmt.Sprintf("%s %s, id DESC", column, strings.ToUpper(sortOrder))
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task             taskdomain.Task
		status           string
		sourceTemplateID *int64
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.ScheduledFor,
		&sourceTemplateID,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.SourceTemplateID = sourceTemplateID

	return &task, nil
}
