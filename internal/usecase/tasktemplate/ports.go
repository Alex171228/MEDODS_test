package tasktemplate

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	tasktemplatedomain "example.com/taskservice/internal/domain/tasktemplate"
)

type TemplateRepository interface {
	Create(ctx context.Context, template *tasktemplatedomain.Template) (*tasktemplatedomain.Template, error)
	GetByID(ctx context.Context, id int64) (*tasktemplatedomain.Template, error)
	GetByIDIncludingDeleted(ctx context.Context, id int64) (*tasktemplatedomain.Template, error)
	Update(ctx context.Context, template *tasktemplatedomain.Template) (*tasktemplatedomain.Template, error)
	Delete(ctx context.Context, id int64, version int64) error
	Resume(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error)
	Pause(ctx context.Context, id int64, version int64, pausedUntil *time.Time) (*tasktemplatedomain.Template, error)
	Archive(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error)
	Activate(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error)
	List(ctx context.Context, filter ListFilter) (ListResult, error)
	AddHistoryEvent(ctx context.Context, templateID int64, eventType tasktemplatedomain.HistoryEventType, payload map[string]any) error
	History(ctx context.Context, id int64) ([]tasktemplatedomain.HistoryEvent, error)
}

type TaskRepository interface {
	CreateGenerated(ctx context.Context, tasks []taskdomain.Task) error
	DeleteFutureByTemplateID(ctx context.Context, templateID int64, from time.Time, status *taskdomain.Status) error
	ListByTemplateID(ctx context.Context, templateID int64) ([]taskdomain.Task, error)
}

type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*tasktemplatedomain.Template, error)
	GetByID(ctx context.Context, id int64) (*tasktemplatedomain.Template, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*tasktemplatedomain.Template, error)
	Delete(ctx context.Context, id int64, version int64) error
	Resume(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error)
	Pause(ctx context.Context, id int64, input PauseInput) (*tasktemplatedomain.Template, error)
	Archive(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error)
	Activate(ctx context.Context, id int64, version int64) (*tasktemplatedomain.Template, error)
	List(ctx context.Context, filter ListFilter) (ListResult, error)
	History(ctx context.Context, id int64) (HistoryOutput, error)
	Preview(ctx context.Context, input PreviewInput) (PreviewOutput, error)
}

type CreateInput struct {
	Title          string
	Description    string
	InitialStatus  taskdomain.Status
	StartDate      time.Time
	EndDate        *time.Time
	MaxOccurrences int
	IsInactive     bool
	IsPaused       bool
	PausedUntil    *time.Time
	Recurrence     tasktemplatedomain.Recurrence
}

type UpdateInput struct {
	Title          string
	Description    string
	InitialStatus  taskdomain.Status
	StartDate      time.Time
	EndDate        *time.Time
	MaxOccurrences int
	IsInactive     bool
	IsPaused       bool
	PausedUntil    *time.Time
	Version        int64
	ApplyMode      ApplyMode
	Recurrence     tasktemplatedomain.Recurrence
}

type PauseInput struct {
	Version     int64
	PausedUntil *time.Time
}

type ApplyMode string

const (
	ApplyModeAll     ApplyMode = "all"
	ApplyModeNewOnly ApplyMode = "new_only"
	ApplyModeNone    ApplyMode = "none"
)

func (m ApplyMode) Valid() bool {
	switch m {
	case ApplyModeAll, ApplyModeNewOnly, ApplyModeNone:
		return true
	default:
		return false
	}
}

type PreviewInput = CreateInput

type PreviewOutput struct {
	Dates     []time.Time
	Truncated bool
}

type ListFilter struct {
	Limit           int
	Offset          int
	Recurrence      *tasktemplatedomain.RecurrenceType
	IsPaused        *bool
	Completed       *bool
	IsInactive      *bool
	IncludeInactive bool
	SortBy          string
	SortOrder       string
}

type ListResult struct {
	Items []tasktemplatedomain.Template
	Total int
}

type HistoryOutput struct {
	Template *tasktemplatedomain.Template  `json:"template,omitempty"`
	Tasks    []taskdomain.Task             `json:"tasks"`
	Events   []tasktemplatedomain.HistoryEvent `json:"events"`
}
