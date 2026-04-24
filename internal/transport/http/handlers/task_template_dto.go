package handlers

import (
	"fmt"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	tasktemplatedomain "example.com/taskservice/internal/domain/tasktemplate"
	tasktemplateusecase "example.com/taskservice/internal/usecase/tasktemplate"
)

type recurrenceDTO struct {
	Type          tasktemplatedomain.RecurrenceType `json:"type"`
	EveryNDays    int                               `json:"every_n_days,omitempty"`
	DayOfMonth    int                               `json:"day_of_month,omitempty"`
	Parity        tasktemplatedomain.DayParity      `json:"parity,omitempty"`
	SpecificDates []string                          `json:"specific_dates,omitempty"`
}

type taskTemplateMutationDTO struct {
	Title          string            `json:"title"`
	Description    string            `json:"description"`
	InitialStatus  taskdomain.Status `json:"initial_status"`
	StartDate      string            `json:"start_date"`
	EndDate        string            `json:"end_date,omitempty"`
	MaxOccurrences int               `json:"max_occurrences,omitempty"`
	IsInactive     bool              `json:"is_inactive"`
	IsPaused       bool              `json:"is_paused"`
	PausedUntil    string            `json:"paused_until,omitempty"`
	Version        int64             `json:"version,omitempty"`
	ApplyMode      string            `json:"apply_mode,omitempty"`
	Recurrence     recurrenceDTO     `json:"recurrence"`
}

type versionedActionDTO struct {
	Version int64 `json:"version"`
}

type pauseTaskTemplateDTO struct {
	Version     int64  `json:"version"`
	PausedUntil string `json:"paused_until,omitempty"`
}

type taskTemplateDTO struct {
	ID                int64             `json:"id"`
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	InitialStatus     taskdomain.Status `json:"initial_status"`
	StartDate         string            `json:"start_date"`
	EndDate           string            `json:"end_date,omitempty"`
	MaxOccurrences    int               `json:"max_occurrences,omitempty"`
	IsInactive        bool              `json:"is_inactive"`
	IsPaused          bool              `json:"is_paused"`
	PausedUntil       string            `json:"paused_until,omitempty"`
	IsCompleted       bool              `json:"is_completed"`
	NextScheduledDate string            `json:"next_scheduled_date,omitempty"`
	GeneratedUntil    string            `json:"generated_until,omitempty"`
	GeneratedCount    int               `json:"generated_count"`
	Version           int64             `json:"version"`
	Recurrence        recurrenceDTO     `json:"recurrence"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

type previewTaskTemplateDTO struct {
	Dates     []string `json:"dates"`
	Truncated bool     `json:"truncated"`
}

type pagedTaskTemplatesDTO struct {
	Items []taskTemplateDTO `json:"items"`
	Total int               `json:"total"`
}

type taskTemplateHistoryEventDTO struct {
	ID        int64          `json:"id"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

type taskTemplateHistoryDTO struct {
	Template taskTemplateDTO             `json:"template"`
	Tasks    []taskDTO                   `json:"tasks"`
	Events   []taskTemplateHistoryEventDTO `json:"events"`
}

func (dto taskTemplateMutationDTO) toUsecaseInput() (tasktemplateusecase.CreateInput, error) {
	startDate, err := parseDateField("start_date", dto.StartDate)
	if err != nil {
		return tasktemplateusecase.CreateInput{}, err
	}
	endDate, err := parseOptionalDateField("end_date", dto.EndDate)
	if err != nil {
		return tasktemplateusecase.CreateInput{}, err
	}
	pausedUntil, err := parseOptionalDateField("paused_until", dto.PausedUntil)
	if err != nil {
		return tasktemplateusecase.CreateInput{}, err
	}

	recurrence, err := dto.Recurrence.toDomain()
	if err != nil {
		return tasktemplateusecase.CreateInput{}, err
	}

	return tasktemplateusecase.CreateInput{
		Title:          dto.Title,
		Description:    dto.Description,
		InitialStatus:  dto.InitialStatus,
		StartDate:      startDate,
		EndDate:        endDate,
		MaxOccurrences: dto.MaxOccurrences,
		IsInactive:     dto.IsInactive,
		IsPaused:       dto.IsPaused,
		PausedUntil:    pausedUntil,
		Recurrence:     recurrence,
	}, nil
}

func (dto taskTemplateMutationDTO) toCreateInput() (tasktemplateusecase.CreateInput, error) {
	return dto.toUsecaseInput()
}

func (dto taskTemplateMutationDTO) toUpdateInput() (tasktemplateusecase.UpdateInput, error) {
	createInput, err := dto.toUsecaseInput()
	if err != nil {
		return tasktemplateusecase.UpdateInput{}, err
	}

	return tasktemplateusecase.UpdateInput{
		Title:          createInput.Title,
		Description:    createInput.Description,
		InitialStatus:  createInput.InitialStatus,
		StartDate:      createInput.StartDate,
		EndDate:        createInput.EndDate,
		MaxOccurrences: createInput.MaxOccurrences,
		IsInactive:     createInput.IsInactive,
		IsPaused:       createInput.IsPaused,
		PausedUntil:    createInput.PausedUntil,
		Version:        dto.Version,
		ApplyMode:      tasktemplateusecase.ApplyMode(dto.ApplyMode),
		Recurrence:     createInput.Recurrence,
	}, nil
}

func (dto pauseTaskTemplateDTO) toPauseInput() (tasktemplateusecase.PauseInput, error) {
	pausedUntil, err := parseOptionalDateField("paused_until", dto.PausedUntil)
	if err != nil {
		return tasktemplateusecase.PauseInput{}, err
	}

	return tasktemplateusecase.PauseInput{
		Version:     dto.Version,
		PausedUntil: pausedUntil,
	}, nil
}

func (dto recurrenceDTO) toDomain() (tasktemplatedomain.Recurrence, error) {
	recurrence := tasktemplatedomain.Recurrence{
		Type:       dto.Type,
		EveryNDays: dto.EveryNDays,
		DayOfMonth: dto.DayOfMonth,
		Parity:     dto.Parity,
	}

	if len(dto.SpecificDates) == 0 {
		return recurrence, nil
	}

	recurrence.SpecificDates = make([]time.Time, 0, len(dto.SpecificDates))
	for _, rawDate := range dto.SpecificDates {
		date, err := parseDateField("recurrence.specific_dates", rawDate)
		if err != nil {
			return tasktemplatedomain.Recurrence{}, err
		}

		recurrence.SpecificDates = append(recurrence.SpecificDates, date)
	}

	return recurrence, nil
}

func newTaskTemplateDTO(template *tasktemplatedomain.Template) taskTemplateDTO {
	var endDate string
	if template.EndDate != nil {
		endDate = template.EndDate.UTC().Format(time.DateOnly)
	}
	var pausedUntil string
	if template.PausedUntil != nil {
		pausedUntil = template.PausedUntil.UTC().Format(time.DateOnly)
	}
	var nextScheduledDate string
	if template.NextScheduledDate != nil {
		nextScheduledDate = template.NextScheduledDate.UTC().Format(time.DateOnly)
	}
	var generatedUntil string
	if template.GeneratedUntil != nil {
		generatedUntil = template.GeneratedUntil.UTC().Format(time.DateOnly)
	}

	return taskTemplateDTO{
		ID:                template.ID,
		Title:             template.Title,
		Description:       template.Description,
		InitialStatus:     template.InitialStatus,
		StartDate:         template.StartDate.UTC().Format(time.DateOnly),
		EndDate:           endDate,
		MaxOccurrences:    template.MaxOccurrences,
		IsInactive:        template.IsInactive,
		IsPaused:          template.IsPaused,
		PausedUntil:       pausedUntil,
		IsCompleted:       template.IsCompleted,
		NextScheduledDate: nextScheduledDate,
		GeneratedUntil:    generatedUntil,
		GeneratedCount:    template.GeneratedCount,
		Version:           template.Version,
		Recurrence:        newRecurrenceDTO(template.Recurrence),
		CreatedAt:         template.CreatedAt,
		UpdatedAt:         template.UpdatedAt,
	}
}

func newPreviewTaskTemplateDTO(output tasktemplateusecase.PreviewOutput) previewTaskTemplateDTO {
	dates := make([]string, 0, len(output.Dates))
	for _, date := range output.Dates {
		dates = append(dates, date.UTC().Format(time.DateOnly))
	}

	return previewTaskTemplateDTO{
		Dates:     dates,
		Truncated: output.Truncated,
	}
}

func newTaskTemplateHistoryDTO(output tasktemplateusecase.HistoryOutput) taskTemplateHistoryDTO {
	tasks := make([]taskDTO, 0, len(output.Tasks))
	for i := range output.Tasks {
		tasks = append(tasks, newTaskDTO(&output.Tasks[i]))
	}
	events := make([]taskTemplateHistoryEventDTO, 0, len(output.Events))
	for i := range output.Events {
		events = append(events, taskTemplateHistoryEventDTO{
			ID:        output.Events[i].ID,
			Type:      string(output.Events[i].Type),
			Payload:   output.Events[i].Payload,
			CreatedAt: output.Events[i].CreatedAt,
		})
	}

	return taskTemplateHistoryDTO{
		Template: newTaskTemplateDTO(output.Template),
		Tasks:    tasks,
		Events:   events,
	}
}

func newRecurrenceDTO(recurrence tasktemplatedomain.Recurrence) recurrenceDTO {
	specificDates := make([]string, 0, len(recurrence.SpecificDates))
	for _, date := range recurrence.SpecificDates {
		specificDates = append(specificDates, date.UTC().Format(time.DateOnly))
	}

	return recurrenceDTO{
		Type:          recurrence.Type,
		EveryNDays:    recurrence.EveryNDays,
		DayOfMonth:    recurrence.DayOfMonth,
		Parity:        recurrence.Parity,
		SpecificDates: specificDates,
	}
}

func parseDateField(fieldName, value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, fmt.Errorf("%s is required", fieldName)
	}

	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid %s: expected YYYY-MM-DD", fieldName)
	}

	return date.UTC(), nil
}

func parseOptionalDateField(fieldName, value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	date, err := parseDateField(fieldName, value)
	if err != nil {
		return nil, err
	}

	return &date, nil
}
