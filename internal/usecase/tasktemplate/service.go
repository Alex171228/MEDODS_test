package tasktemplate

import (
	"context"
	"fmt"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	tasktemplatedomain "example.com/taskservice/internal/domain/tasktemplate"
)

const generationHorizonDays = 365
const previewLimit = 20

type Service struct {
	templates TemplateRepository
	tasks     TaskRepository
	tx        Transactor
	now       func() time.Time
}

func NewService(templates TemplateRepository, tasks TaskRepository, tx Transactor) *Service {
	return &Service{
		templates: templates,
		tasks:     tasks,
		tx:        tx,
		now:       func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*tasktemplatedomain.Template, error) {
	normalized, err := validateInput(input)
	if err != nil {
		return nil, err
	}

	model := newTemplateModel(0, normalized, time.Time{})

	var created *tasktemplatedomain.Template
	if err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		var txErr error
		created, txErr = s.templates.Create(txCtx, model)
		if txErr != nil {
			return txErr
		}
		if txErr := s.templates.AddHistoryEvent(txCtx, created.ID, tasktemplatedomain.HistoryEventCreated, map[string]any{
			"title":   created.Title,
			"version": created.Version,
		}); txErr != nil {
			return txErr
		}

		return s.regenerateFutureTasks(txCtx, created, ApplyModeAll)
	}); err != nil {
		return nil, err
	}

	return s.enrichTemplate(created), nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*tasktemplatedomain.Template, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	template, err := s.templates.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.enrichTemplate(template), nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*tasktemplatedomain.Template, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := newTemplateModel(id, CreateInput{
		Title:          normalized.Title,
		Description:    normalized.Description,
		InitialStatus:  normalized.InitialStatus,
		StartDate:      normalized.StartDate,
		EndDate:        normalized.EndDate,
		MaxOccurrences: normalized.MaxOccurrences,
		IsInactive:     normalized.IsInactive,
		IsPaused:       normalized.IsPaused,
		PausedUntil:    normalized.PausedUntil,
		Recurrence:     normalized.Recurrence,
	}, s.now())
	model.Version = normalized.Version

	var updated *tasktemplatedomain.Template
	if err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		var txErr error
		updated, txErr = s.templates.Update(txCtx, model)
		if txErr != nil {
			return txErr
		}
		if txErr := s.templates.AddHistoryEvent(txCtx, updated.ID, tasktemplatedomain.HistoryEventUpdated, map[string]any{
			"apply_mode": normalized.ApplyMode,
			"version":    updated.Version,
		}); txErr != nil {
			return txErr
		}

		return s.regenerateFutureTasks(txCtx, updated, normalized.ApplyMode)
	}); err != nil {
		return nil, err
	}

	return s.enrichTemplate(updated), nil
}

func (s *Service) Delete(ctx context.Context, id int64, version int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if err := validateVersion(version); err != nil {
		return err
	}

	return s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		from := nextDay(s.now())
		if err := s.tasks.DeleteFutureByTemplateID(txCtx, id, from, nil); err != nil {
			return err
		}
		if err := s.templates.Delete(txCtx, id, version); err != nil {
			return err
		}
		return s.templates.AddHistoryEvent(txCtx, id, tasktemplatedomain.HistoryEventDeleted, map[string]any{
			"version": version,
		})
	})
}

func (s *Service) Resume(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if err := validateVersion(version); err != nil {
		return nil, err
	}

	resumed, err := s.runVersionedTemplateMutation(ctx, id, version, func(txCtx context.Context) (*tasktemplatedomain.Template, error) {
		return s.templates.Resume(txCtx, id, version)
	}, func(txCtx context.Context, template *tasktemplatedomain.Template) error {
		if err := s.templates.AddHistoryEvent(txCtx, id, tasktemplatedomain.HistoryEventResumed, map[string]any{
			"version": template.Version,
		}); err != nil {
			return err
		}

		return s.regenerateFutureTasks(txCtx, template, ApplyModeAll)
	})
	if err != nil {
		return nil, err
	}

	return s.enrichTemplate(resumed), nil
}

func (s *Service) Pause(ctx context.Context, id int64, input PauseInput) (*tasktemplatedomain.Template, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validatePauseInput(input)
	if err != nil {
		return nil, err
	}

	paused, err := s.runVersionedTemplateMutation(ctx, id, normalized.Version, func(txCtx context.Context) (*tasktemplatedomain.Template, error) {
		return s.templates.Pause(txCtx, id, normalized.Version, normalized.PausedUntil)
	}, func(txCtx context.Context, template *tasktemplatedomain.Template) error {
		if err := s.tasks.DeleteFutureByTemplateID(txCtx, id, nextDay(s.now()), nil); err != nil {
			return err
		}

		payload := map[string]any{"version": template.Version}
		if normalized.PausedUntil != nil {
			payload["paused_until"] = normalized.PausedUntil.Format(time.DateOnly)
		}
		return s.templates.AddHistoryEvent(txCtx, id, tasktemplatedomain.HistoryEventPaused, payload)
	})
	if err != nil {
		return nil, err
	}

	return s.enrichTemplate(paused), nil
}

func (s *Service) Archive(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if err := validateVersion(version); err != nil {
		return nil, err
	}

	archived, err := s.runVersionedTemplateMutation(ctx, id, version, func(txCtx context.Context) (*tasktemplatedomain.Template, error) {
		return s.templates.Archive(txCtx, id, version)
	}, func(txCtx context.Context, template *tasktemplatedomain.Template) error {
		if err := s.tasks.DeleteFutureByTemplateID(txCtx, id, nextDay(s.now()), nil); err != nil {
			return err
		}

		return s.templates.AddHistoryEvent(txCtx, id, tasktemplatedomain.HistoryEventArchived, map[string]any{
			"version": template.Version,
		})
	})
	if err != nil {
		return nil, err
	}

	return s.enrichTemplate(archived), nil
}

func (s *Service) Activate(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if err := validateVersion(version); err != nil {
		return nil, err
	}

	activated, err := s.runVersionedTemplateMutation(ctx, id, version, func(txCtx context.Context) (*tasktemplatedomain.Template, error) {
		return s.templates.Activate(txCtx, id, version)
	}, func(txCtx context.Context, template *tasktemplatedomain.Template) error {
		if err := s.templates.AddHistoryEvent(txCtx, id, tasktemplatedomain.HistoryEventActivated, map[string]any{
			"version": template.Version,
		}); err != nil {
			return err
		}

		return s.regenerateFutureTasks(txCtx, template, ApplyModeAll)
	})
	if err != nil {
		return nil, err
	}

	return s.enrichTemplate(activated), nil
}

func (s *Service) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	normalized, err := validateListFilter(filter)
	if err != nil {
		return ListResult{}, err
	}

	repoFilter := normalized
	needsComputedFiltering := normalized.Completed != nil || normalized.IsPaused != nil
	if needsComputedFiltering {
		repoFilter.Limit = 500
		repoFilter.Offset = 0
	}

	result, err := s.templates.List(ctx, repoFilter)
	if err != nil {
		return ListResult{}, err
	}

	enriched := make([]tasktemplatedomain.Template, 0, len(result.Items))
	for i := range result.Items {
		template := s.enrichTemplate(&result.Items[i])
		if normalized.Completed != nil && template.IsCompleted != *normalized.Completed {
			continue
		}
		if normalized.IsPaused != nil && template.IsPaused != *normalized.IsPaused {
			continue
		}
		if normalized.IsInactive != nil && template.IsInactive != *normalized.IsInactive {
			continue
		}

		enriched = append(enriched, *template)
	}

	if needsComputedFiltering {
		total := len(enriched)
		start := normalized.Offset
		if start > len(enriched) {
			start = len(enriched)
		}
		end := start + normalized.Limit
		if end > len(enriched) {
			end = len(enriched)
		}

		return ListResult{Items: enriched[start:end], Total: total}, nil
	}

	return ListResult{Items: enriched, Total: result.Total}, nil
}

func (s *Service) History(ctx context.Context, id int64) (HistoryOutput, error) {
	if id <= 0 {
		return HistoryOutput{}, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	template, err := s.templates.GetByIDIncludingDeleted(ctx, id)
	if err != nil {
		return HistoryOutput{}, err
	}
	tasks, err := s.tasks.ListByTemplateID(ctx, id)
	if err != nil {
		return HistoryOutput{}, err
	}
	events, err := s.templates.History(ctx, id)
	if err != nil {
		return HistoryOutput{}, err
	}

	return HistoryOutput{
		Template: s.enrichTemplate(template),
		Tasks:    tasks,
		Events:   events,
	}, nil
}

func (s *Service) Preview(ctx context.Context, input PreviewInput) (PreviewOutput, error) {
	_ = ctx

	normalized, err := validateInput(CreateInput(input))
	if err != nil {
		return PreviewOutput{}, err
	}

	return buildPreview(normalized, s.now()), nil
}

func (s *Service) regenerateFutureTasks(ctx context.Context, template *tasktemplatedomain.Template, applyMode ApplyMode) error {
	today := truncateDate(s.now())
	from := nextDay(s.now())

	switch applyMode {
	case ApplyModeAll:
		if err := s.tasks.DeleteFutureByTemplateID(ctx, template.ID, from, nil); err != nil {
			return err
		}
	case ApplyModeNewOnly:
		status := taskdomain.StatusNew
		if err := s.tasks.DeleteFutureByTemplateID(ctx, template.ID, from, &status); err != nil {
			return err
		}
	case ApplyModeNone:
		return nil
	}

	_, futureDates := templateOccurrences(template, today)
	if template.IsInactive || isTemplatePaused(template, today) || len(futureDates) == 0 {
		return nil
	}

	generated := make([]taskdomain.Task, 0, len(futureDates))
	templateID := template.ID
	for _, scheduledFor := range futureDates {
		generated = append(generated, newGeneratedTask(template, templateID, scheduledFor, s.now()))
	}

	return s.tasks.CreateGenerated(ctx, generated)
}

func (s *Service) enrichTemplate(template *tasktemplatedomain.Template) *tasktemplatedomain.Template {
	if template == nil {
		return nil
	}

	cloned := *template
	today := truncateDate(s.now())
	allDates, futureDates := templateOccurrences(&cloned, today)
	cloned.GeneratedCount = len(futureDates)
	cloned.IsCompleted = len(futureDates) == 0 && len(allDates) > 0
	cloned.IsPaused = isTemplatePaused(&cloned, today)
	cloned.NextScheduledDate = nil
	cloned.GeneratedUntil = nil
	if len(futureDates) > 0 {
		next := futureDates[0]
		until := futureDates[len(futureDates)-1]
		cloned.NextScheduledDate = &next
		cloned.GeneratedUntil = &until
	}

	return &cloned
}

func templateOccurrences(template *tasktemplatedomain.Template, today time.Time) ([]time.Time, []time.Time) {
	until := today.AddDate(0, 0, generationHorizonDays)
	if template.EndDate != nil && template.EndDate.Before(until) {
		until = *template.EndDate
	}

	allDates := buildOccurrences(template.StartDate, template.Recurrence, until)
	allDates = limitOccurrences(allDates, template.MaxOccurrences)
	futureDates := make([]time.Time, 0, len(allDates))
	for _, date := range allDates {
		if date.Before(today) {
			continue
		}

		futureDates = append(futureDates, date)
	}

	return allDates, futureDates
}

func newTemplateModel(id int64, input CreateInput, updatedAt time.Time) *tasktemplatedomain.Template {
	return &tasktemplatedomain.Template{
		ID:             id,
		Title:          input.Title,
		Description:    input.Description,
		InitialStatus:  input.InitialStatus,
		StartDate:      input.StartDate,
		EndDate:        input.EndDate,
		MaxOccurrences: input.MaxOccurrences,
		IsInactive:     input.IsInactive,
		IsPaused:       input.IsPaused,
		PausedUntil:    input.PausedUntil,
		Recurrence:     input.Recurrence,
		Version:        1,
		UpdatedAt:      updatedAt,
	}
}

func newGeneratedTask(template *tasktemplatedomain.Template, templateID int64, scheduledFor time.Time, now time.Time) taskdomain.Task {
	return taskdomain.Task{
		Title:            template.Title,
		Description:      template.Description,
		Status:           template.InitialStatus,
		ScheduledFor:     scheduledFor,
		SourceTemplateID: &templateID,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
}

func nextDay(now time.Time) time.Time {
	return truncateDate(now).AddDate(0, 0, 1)
}

func buildPreview(input CreateInput, now time.Time) PreviewOutput {
	template := newTemplateModel(0, input, time.Time{})
	today := truncateDate(now)
	if template.IsInactive || isTemplatePaused(template, today) {
		return PreviewOutput{Dates: []time.Time{}}
	}

	_, futureDates := templateOccurrences(template, today)
	if len(futureDates) <= previewLimit {
		return PreviewOutput{Dates: futureDates}
	}

	return PreviewOutput{
		Dates:     futureDates[:previewLimit],
		Truncated: true,
	}
}

func isTemplatePaused(template *tasktemplatedomain.Template, today time.Time) bool {
	if template.IsPaused {
		return true
	}
	if template.PausedUntil != nil && !template.PausedUntil.Before(today) {
		return true
	}

	return false
}

func (s *Service) runVersionedTemplateMutation(
	ctx context.Context,
	id int64,
	version int64,
	mutate func(ctx context.Context) (*tasktemplatedomain.Template, error),
	after func(ctx context.Context, template *tasktemplatedomain.Template) error,
) (*tasktemplatedomain.Template, error) {
	var template *tasktemplatedomain.Template
	if err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		var txErr error
		template, txErr = mutate(txCtx)
		if txErr != nil {
			return txErr
		}

		return after(txCtx, template)
	}); err != nil {
		return nil, err
	}

	return template, nil
}
