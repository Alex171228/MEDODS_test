package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
	tasktemplatedomain "example.com/taskservice/internal/domain/tasktemplate"
	tasktemplateusecase "example.com/taskservice/internal/usecase/tasktemplate"
)

type TemplateRepository struct {
	pool *pgxpool.Pool
}

func NewTemplateRepository(pool *pgxpool.Pool) *TemplateRepository {
	return &TemplateRepository{pool: pool}
}

func (r *TemplateRepository) Create(ctx context.Context, template *tasktemplatedomain.Template) (*tasktemplatedomain.Template, error) {
	db := getQuerier(ctx, r.pool)

	const query = `
		INSERT INTO task_templates (
			title,
			description,
			initial_status,
			start_date,
			end_date,
			max_occurrences,
			is_inactive,
			is_paused,
			paused_until,
			recurrence_type,
			every_n_days,
			day_of_month,
			day_parity,
			specific_dates,
			version,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, 1, NOW(), NOW())
		RETURNING ` + templateColumns

	args, err := templateQueryArgs(template)
	if err != nil {
		return nil, err
	}

	return scanTemplate(db.QueryRow(ctx, query, args...))
}

func (r *TemplateRepository) GetByID(ctx context.Context, id int64) (*tasktemplatedomain.Template, error) {
	return r.getByID(ctx, id, false)
}

func (r *TemplateRepository) GetByIDIncludingDeleted(ctx context.Context, id int64) (*tasktemplatedomain.Template, error) {
	return r.getByID(ctx, id, true)
}

func (r *TemplateRepository) Update(ctx context.Context, template *tasktemplatedomain.Template) (*tasktemplatedomain.Template, error) {
	db := getQuerier(ctx, r.pool)

	const query = `
		UPDATE task_templates
		SET title = $1,
			description = $2,
			initial_status = $3,
			start_date = $4,
			end_date = $5,
			max_occurrences = $6,
			is_inactive = $7,
			is_paused = $8,
			paused_until = $9,
			recurrence_type = $10,
			every_n_days = $11,
			day_of_month = $12,
			day_parity = $13,
			specific_dates = $14,
			version = version + 1,
			updated_at = NOW()
		WHERE id = $15
		  AND version = $16
		  AND deleted_at IS NULL
		RETURNING ` + templateColumns

	args, err := templateQueryArgs(template)
	if err != nil {
		return nil, err
	}
	args = append(args, template.ID, template.Version)

	return scanTemplateWithConflict(ctx, db.QueryRow(ctx, query, args...), db, template.ID, template.Version)
}

func (r *TemplateRepository) Delete(ctx context.Context, id int64, version int64) error {
	db := getQuerier(ctx, r.pool)

	const query = `
		UPDATE task_templates
		SET deleted_at = NOW(),
			version = version + 1,
			updated_at = NOW()
		WHERE id = $1
		  AND version = $2
		  AND deleted_at IS NULL
	`

	result, err := db.Exec(ctx, query, id, version)
	if err != nil {
		return err
	}
	if result.RowsAffected() > 0 {
		return nil
	}

	return templateMutationError(ctx, db, id, version)
}

func (r *TemplateRepository) Resume(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error) {
	return r.updateFlags(ctx, id, version, `
		is_paused = FALSE,
		paused_until = NULL,
		version = version + 1,
		updated_at = NOW()
	`)
}

func (r *TemplateRepository) Pause(ctx context.Context, id int64, version int64, pausedUntil *time.Time) (*tasktemplatedomain.Template, error) {
	db := getQuerier(ctx, r.pool)

	const query = `
		UPDATE task_templates
		SET is_paused = $1,
			paused_until = $2,
			version = version + 1,
			updated_at = NOW()
		WHERE id = $3
		  AND version = $4
		  AND deleted_at IS NULL
		RETURNING ` + templateColumns

	isPaused := pausedUntil == nil
	return scanTemplateWithConflict(ctx, db.QueryRow(ctx, query, isPaused, pausedUntil, id, version), db, id, version)
}

func (r *TemplateRepository) Archive(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error) {
	return r.updateFlags(ctx, id, version, `
		is_inactive = TRUE,
		version = version + 1,
		updated_at = NOW()
	`)
}

func (r *TemplateRepository) Activate(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error) {
	return r.updateFlags(ctx, id, version, `
		is_inactive = FALSE,
		version = version + 1,
		updated_at = NOW()
	`)
}

func (r *TemplateRepository) List(ctx context.Context, filter tasktemplateusecase.ListFilter) (tasktemplateusecase.ListResult, error) {
	db := getQuerier(ctx, r.pool)

	baseQuery, args := buildTemplateListBaseQuery(filter)
	totalQuery := "SELECT COUNT(*) " + baseQuery

	var total int
	if err := db.QueryRow(ctx, totalQuery, args...).Scan(&total); err != nil {
		return tasktemplateusecase.ListResult{}, err
	}

	listQuery := "SELECT " + templateColumns + " " + baseQuery +
		" ORDER BY " + templateSortClause(filter.SortBy, filter.SortOrder) +
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := db.Query(ctx, listQuery, args...)
	if err != nil {
		return tasktemplateusecase.ListResult{}, err
	}
	defer rows.Close()

	items := make([]tasktemplatedomain.Template, 0)
	for rows.Next() {
		template, scanErr := scanTemplate(rows)
		if scanErr != nil {
			return tasktemplateusecase.ListResult{}, scanErr
		}

		items = append(items, *template)
	}

	if err := rows.Err(); err != nil {
		return tasktemplateusecase.ListResult{}, err
	}

	return tasktemplateusecase.ListResult{Items: items, Total: total}, nil
}

func (r *TemplateRepository) AddHistoryEvent(ctx context.Context, templateID int64, eventType tasktemplatedomain.HistoryEventType, payload map[string]any) error {
	db := getQuerier(ctx, r.pool)

	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	const query = `
		INSERT INTO task_template_history (template_id, event_type, payload, created_at)
		VALUES ($1, $2, $3, NOW())
	`

	_, err = db.Exec(ctx, query, templateID, eventType, rawPayload)
	return err
}

func (r *TemplateRepository) History(ctx context.Context, id int64) ([]tasktemplatedomain.HistoryEvent, error) {
	db := getQuerier(ctx, r.pool)

	const query = `
		SELECT id, template_id, event_type, payload, created_at
		FROM task_template_history
		WHERE template_id = $1
		ORDER BY created_at ASC, id ASC
	`

	rows, err := db.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]tasktemplatedomain.HistoryEvent, 0)
	for rows.Next() {
		var (
			event      tasktemplatedomain.HistoryEvent
			eventType  string
			rawPayload []byte
		)
		if scanErr := rows.Scan(&event.ID, &event.TemplateID, &eventType, &rawPayload, &event.CreatedAt); scanErr != nil {
			return nil, scanErr
		}
		event.Type = tasktemplatedomain.HistoryEventType(eventType)
		if len(rawPayload) > 0 {
			if err := json.Unmarshal(rawPayload, &event.Payload); err != nil {
				return nil, err
			}
		}
		events = append(events, event)
	}

	return events, rows.Err()
}

func (r *TemplateRepository) getByID(ctx context.Context, id int64, includeDeleted bool) (*tasktemplatedomain.Template, error) {
	db := getQuerier(ctx, r.pool)

	query := `
		SELECT ` + templateColumns + `
		FROM task_templates
		WHERE id = $1`
	if !includeDeleted {
		query += `
		  AND deleted_at IS NULL`
	}

	row := db.QueryRow(ctx, query, id)
	template, err := scanTemplate(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, tasktemplatedomain.ErrNotFound
		}
		return nil, err
	}

	return template, nil
}

func (r *TemplateRepository) updateFlags(ctx context.Context, id int64, version int64, setClause string) (*tasktemplatedomain.Template, error) {
	db := getQuerier(ctx, r.pool)

	query := `
		UPDATE task_templates
		SET ` + setClause + `
		WHERE id = $1
		  AND version = $2
		  AND deleted_at IS NULL
		RETURNING ` + templateColumns

	return scanTemplateWithConflict(ctx, db.QueryRow(ctx, query, id, version), db, id, version)
}

func templateMutationError(ctx context.Context, db querier, id int64, version int64) error {
	var exists bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM task_templates WHERE id = $1 AND deleted_at IS NULL)`, id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return tasktemplatedomain.ErrNotFound
	}
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM task_templates WHERE id = $1 AND version = $2 AND deleted_at IS NULL)`, id, version).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return tasktemplateusecase.ErrConflict
	}

	return tasktemplatedomain.ErrNotFound
}

func scanTemplateWithConflict(ctx context.Context, row pgx.Row, db querier, id int64, version int64) (*tasktemplatedomain.Template, error) {
	template, err := scanTemplate(row)
	if err == nil {
		return template, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, templateMutationError(ctx, db, id, version)
	}

	return nil, err
}

type templateScanner interface {
	Scan(dest ...any) error
}

const templateColumns = `id, title, description, initial_status, start_date, end_date, max_occurrences, is_inactive, is_paused, paused_until, recurrence_type, every_n_days, day_of_month, day_parity, specific_dates, version, created_at, updated_at`

func scanTemplate(scanner templateScanner) (*tasktemplatedomain.Template, error) {
	var (
		template          tasktemplatedomain.Template
		initialStatus     string
		recurrenceType    string
		endDate           *time.Time
		maxOccurrences    *int32
		pausedUntil       *time.Time
		everyNDays        *int32
		dayOfMonth        *int32
		dayParity         *string
		specificDatesJSON []byte
	)

	if err := scanner.Scan(
		&template.ID,
		&template.Title,
		&template.Description,
		&initialStatus,
		&template.StartDate,
		&endDate,
		&maxOccurrences,
		&template.IsInactive,
		&template.IsPaused,
		&pausedUntil,
		&recurrenceType,
		&everyNDays,
		&dayOfMonth,
		&dayParity,
		&specificDatesJSON,
		&template.Version,
		&template.CreatedAt,
		&template.UpdatedAt,
	); err != nil {
		return nil, err
	}

	template.InitialStatus = taskdomain.Status(initialStatus)
	template.EndDate = endDate
	template.PausedUntil = pausedUntil
	template.Recurrence.Type = tasktemplatedomain.RecurrenceType(recurrenceType)
	if maxOccurrences != nil {
		template.MaxOccurrences = int(*maxOccurrences)
	}
	if everyNDays != nil {
		template.Recurrence.EveryNDays = int(*everyNDays)
	}
	if dayOfMonth != nil {
		template.Recurrence.DayOfMonth = int(*dayOfMonth)
	}
	if dayParity != nil {
		template.Recurrence.Parity = tasktemplatedomain.DayParity(*dayParity)
	}

	dates, err := unmarshalSpecificDates(specificDatesJSON)
	if err != nil {
		return nil, err
	}
	template.Recurrence.SpecificDates = dates

	return &template, nil
}

func marshalSpecificDates(dates []time.Time) ([]byte, error) {
	serialized := make([]string, 0, len(dates))
	for _, date := range dates {
		serialized = append(serialized, date.UTC().Format(time.DateOnly))
	}

	return json.Marshal(serialized)
}

func unmarshalSpecificDates(payload []byte) ([]time.Time, error) {
	if len(payload) == 0 {
		return nil, nil
	}

	var serialized []string
	if err := json.Unmarshal(payload, &serialized); err != nil {
		return nil, err
	}

	dates := make([]time.Time, 0, len(serialized))
	for _, value := range serialized {
		date, err := time.Parse(time.DateOnly, value)
		if err != nil {
			return nil, err
		}

		dates = append(dates, date.UTC())
	}

	return dates, nil
}

func nullIfZero(value int) any {
	if value == 0 {
		return nil
	}

	return value
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}

	return value
}

func templateQueryArgs(template *tasktemplatedomain.Template) ([]any, error) {
	payload, err := marshalSpecificDates(template.Recurrence.SpecificDates)
	if err != nil {
		return nil, err
	}

	return []any{
		template.Title,
		template.Description,
		template.InitialStatus,
		template.StartDate,
		template.EndDate,
		nullIfZero(template.MaxOccurrences),
		template.IsInactive,
		template.IsPaused,
		template.PausedUntil,
		template.Recurrence.Type,
		nullIfZero(template.Recurrence.EveryNDays),
		nullIfZero(template.Recurrence.DayOfMonth),
		nullIfEmpty(string(template.Recurrence.Parity)),
		payload,
	}, nil
}

func buildTemplateListBaseQuery(filter tasktemplateusecase.ListFilter) (string, []any) {
	query := strings.Builder{}
	query.WriteString("FROM task_templates WHERE deleted_at IS NULL")
	args := make([]any, 0, 4)
	argPos := 1

	if filter.Recurrence != nil {
		query.WriteString(fmt.Sprintf(" AND recurrence_type = $%d", argPos))
		args = append(args, *filter.Recurrence)
		argPos++
	}
	if !filter.IncludeInactive {
		query.WriteString(" AND is_inactive = FALSE")
	} else if filter.IsInactive != nil {
		query.WriteString(fmt.Sprintf(" AND is_inactive = $%d", argPos))
		args = append(args, *filter.IsInactive)
		argPos++
	}

	return query.String(), args
}

func templateSortClause(sortBy, sortOrder string) string {
	column := map[string]string{
		"created_at": "created_at",
		"updated_at": "updated_at",
		"start_date": "start_date",
		"title":      "title",
		"id":         "id",
	}[sortBy]
	if column == "" {
		column = "created_at"
	}
	if sortOrder != "asc" {
		sortOrder = "desc"
	}

	return fmt.Sprintf("%s %s, id DESC", column, strings.ToUpper(sortOrder))
}
