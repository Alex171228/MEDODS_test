package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:        normalized.Title,
		Description:  normalized.Description,
		Status:       normalized.Status,
		ScheduledFor: *normalized.ScheduledFor,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	if input.ScheduledFor == nil {
		existing, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}

		scheduledFor := truncateDate(existing.ScheduledFor)
		input.ScheduledFor = &scheduledFor
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:           id,
		Title:        normalized.Title,
		Description:  normalized.Description,
		Status:       normalized.Status,
		ScheduledFor: *normalized.ScheduledFor,
		UpdatedAt:    s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context, input ListInput) (ListResult, error) {
	normalized, err := validateListInput(input)
	if err != nil {
		return ListResult{}, err
	}

	return s.repo.List(ctx, normalized)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if input.ScheduledFor == nil || input.ScheduledFor.IsZero() {
		scheduledFor := truncateDate(time.Now().UTC())
		input.ScheduledFor = &scheduledFor
	} else {
		scheduledFor := truncateDate(*input.ScheduledFor)
		input.ScheduledFor = &scheduledFor
	}

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if input.ScheduledFor != nil && !input.ScheduledFor.IsZero() {
		scheduledFor := truncateDate(*input.ScheduledFor)
		input.ScheduledFor = &scheduledFor
	} else {
		return UpdateInput{}, fmt.Errorf("%w: scheduled_for is required", ErrInvalidInput)
	}

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

func validateListInput(input ListInput) (ListInput, error) {
	if input.Limit <= 0 {
		input.Limit = 100
	}
	if input.Limit > 500 {
		return ListInput{}, fmt.Errorf("%w: limit must be between 1 and 500", ErrInvalidInput)
	}
	if input.Offset < 0 {
		return ListInput{}, fmt.Errorf("%w: offset must be non-negative", ErrInvalidInput)
	}
	if input.Status != nil && !input.Status.Valid() {
		return ListInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}
	if input.DateFrom != nil {
		date := truncateDate(*input.DateFrom)
		input.DateFrom = &date
	}
	if input.DateTo != nil {
		date := truncateDate(*input.DateTo)
		input.DateTo = &date
	}
	if input.DateFrom != nil && input.DateTo != nil && input.DateTo.Before(*input.DateFrom) {
		return ListInput{}, fmt.Errorf("%w: date_to must be greater than or equal to date_from", ErrInvalidInput)
	}
	if input.SourceTemplateID != nil && *input.SourceTemplateID <= 0 {
		return ListInput{}, fmt.Errorf("%w: source_template_id must be positive", ErrInvalidInput)
	}
	if input.SortBy == "" {
		input.SortBy = "scheduled_for"
	}
	switch input.SortBy {
	case "scheduled_for", "created_at", "updated_at", "status", "id":
	default:
		return ListInput{}, fmt.Errorf("%w: invalid sort_by", ErrInvalidInput)
	}
	if input.SortOrder == "" {
		input.SortOrder = "asc"
	}
	switch input.SortOrder {
	case "asc", "desc":
	default:
		return ListInput{}, fmt.Errorf("%w: invalid sort_order", ErrInvalidInput)
	}

	return input, nil
}

func truncateDate(value time.Time) time.Time {
	return time.Date(value.UTC().Year(), value.UTC().Month(), value.UTC().Day(), 0, 0, 0, 0, time.UTC)
}
