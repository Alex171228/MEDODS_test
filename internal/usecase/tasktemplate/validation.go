package tasktemplate

import (
	"errors"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	tasktemplatedomain "example.com/taskservice/internal/domain/tasktemplate"
)

var errInvalidSpecificDate = errors.New("specific_dates contain invalid value")

func validateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.StartDate = truncateDate(input.StartDate)
	if input.EndDate != nil {
		date := truncateDate(*input.EndDate)
		input.EndDate = &date
	}
	if input.PausedUntil != nil {
		date := truncateDate(*input.PausedUntil)
		input.PausedUntil = &date
	}

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.InitialStatus == "" {
		input.InitialStatus = taskdomain.StatusNew
	}

	if !input.InitialStatus.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid initial_status", ErrInvalidInput)
	}

	if input.StartDate.IsZero() {
		return CreateInput{}, fmt.Errorf("%w: start_date is required", ErrInvalidInput)
	}
	if input.EndDate != nil && input.EndDate.Before(input.StartDate) {
		return CreateInput{}, fmt.Errorf("%w: end_date must be greater than or equal to start_date", ErrInvalidInput)
	}
	if input.MaxOccurrences < 0 {
		return CreateInput{}, fmt.Errorf("%w: max_occurrences must be non-negative", ErrInvalidInput)
	}
	if input.IsPaused && input.PausedUntil != nil {
		return CreateInput{}, fmt.Errorf("%w: use either is_paused or paused_until", ErrInvalidInput)
	}

	if !input.Recurrence.Type.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	switch input.Recurrence.Type {
	case tasktemplatedomain.RecurrenceDaily:
		if input.Recurrence.EveryNDays <= 0 {
			return CreateInput{}, fmt.Errorf("%w: every_n_days must be positive", ErrInvalidInput)
		}
	case tasktemplatedomain.RecurrenceMonthlyDay:
		if input.Recurrence.DayOfMonth < 1 || input.Recurrence.DayOfMonth > 30 {
			return CreateInput{}, fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}
	case tasktemplatedomain.RecurrenceSpecificDates:
		if len(input.Recurrence.SpecificDates) == 0 {
			return CreateInput{}, fmt.Errorf("%w: specific_dates are required", ErrInvalidInput)
		}

		normalizedDates, err := normalizeSpecificDates(input.Recurrence.SpecificDates)
		if err != nil {
			return CreateInput{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
		input.Recurrence.SpecificDates = normalizedDates
	case tasktemplatedomain.RecurrenceMonthlyParity:
		if !input.Recurrence.Parity.Valid() {
			return CreateInput{}, fmt.Errorf("%w: parity must be even or odd", ErrInvalidInput)
		}
	default:
		return CreateInput{}, fmt.Errorf("%w: unsupported recurrence type", ErrInvalidInput)
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	if input.Version <= 0 {
		return UpdateInput{}, fmt.Errorf("%w: version is required", ErrInvalidInput)
	}
	if input.ApplyMode == "" {
		input.ApplyMode = ApplyModeAll
	}
	if !input.ApplyMode.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid apply_mode", ErrInvalidInput)
	}

	normalized, err := validateInput(CreateInput{
		Title:          input.Title,
		Description:    input.Description,
		InitialStatus:  input.InitialStatus,
		StartDate:      input.StartDate,
		EndDate:        input.EndDate,
		MaxOccurrences: input.MaxOccurrences,
		IsPaused:       input.IsPaused,
		PausedUntil:    input.PausedUntil,
		Recurrence:     input.Recurrence,
	})
	if err != nil {
		return UpdateInput{}, err
	}

	return UpdateInput{
		Title:          normalized.Title,
		Description:    normalized.Description,
		InitialStatus:  normalized.InitialStatus,
		StartDate:      normalized.StartDate,
		EndDate:        normalized.EndDate,
		MaxOccurrences: normalized.MaxOccurrences,
		IsInactive:     input.IsInactive,
		IsPaused:       normalized.IsPaused,
		PausedUntil:    normalized.PausedUntil,
		Version:        input.Version,
		ApplyMode:      input.ApplyMode,
		Recurrence:     normalized.Recurrence,
	}, nil
}

func validateListFilter(filter ListFilter) (ListFilter, error) {
	if filter.Limit <= 0 {
		filter.Limit = 100
	}
	if filter.Limit > 500 {
		return ListFilter{}, fmt.Errorf("%w: limit must be between 1 and 500", ErrInvalidInput)
	}
	if filter.Offset < 0 {
		return ListFilter{}, fmt.Errorf("%w: offset must be non-negative", ErrInvalidInput)
	}
	if filter.Recurrence != nil && !filter.Recurrence.Valid() {
		return ListFilter{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}
	if filter.SortBy == "" {
		filter.SortBy = "created_at"
	}
	switch filter.SortBy {
	case "created_at", "updated_at", "start_date", "title", "id":
	default:
		return ListFilter{}, fmt.Errorf("%w: invalid sort_by", ErrInvalidInput)
	}
	if filter.SortOrder == "" {
		filter.SortOrder = "desc"
	}
	switch filter.SortOrder {
	case "asc", "desc":
	default:
		return ListFilter{}, fmt.Errorf("%w: invalid sort_order", ErrInvalidInput)
	}

	return filter, nil
}

func validateVersion(version int64) error {
	if version <= 0 {
		return fmt.Errorf("%w: version is required", ErrInvalidInput)
	}

	return nil
}

func validatePauseInput(input PauseInput) (PauseInput, error) {
	if err := validateVersion(input.Version); err != nil {
		return PauseInput{}, err
	}
	if input.PausedUntil != nil {
		date := truncateDate(*input.PausedUntil)
		input.PausedUntil = &date
	}

	return input, nil
}

func truncateDate(value time.Time) time.Time {
	if value.IsZero() {
		return value
	}

	return time.Date(value.UTC().Year(), value.UTC().Month(), value.UTC().Day(), 0, 0, 0, 0, time.UTC)
}
