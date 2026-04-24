package tasktemplate

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type RecurrenceType string

const (
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthlyDay    RecurrenceType = "monthly_day"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceMonthlyParity RecurrenceType = "monthly_parity"
)

type DayParity string

const (
	DayParityEven DayParity = "even"
	DayParityOdd  DayParity = "odd"
)

type Recurrence struct {
	Type          RecurrenceType `json:"type"`
	EveryNDays    int            `json:"every_n_days,omitempty"`
	DayOfMonth    int            `json:"day_of_month,omitempty"`
	Parity        DayParity      `json:"parity,omitempty"`
	SpecificDates []time.Time    `json:"specific_dates,omitempty"`
}

type Template struct {
	ID                int64             `json:"id"`
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	InitialStatus     taskdomain.Status `json:"initial_status"`
	StartDate         time.Time         `json:"start_date"`
	EndDate           *time.Time        `json:"end_date,omitempty"`
	MaxOccurrences    int               `json:"max_occurrences,omitempty"`
	IsInactive        bool              `json:"is_inactive"`
	IsPaused          bool              `json:"is_paused"`
	PausedUntil       *time.Time        `json:"paused_until,omitempty"`
	Recurrence        Recurrence        `json:"recurrence"`
	IsCompleted       bool              `json:"is_completed"`
	NextScheduledDate *time.Time        `json:"next_scheduled_date,omitempty"`
	GeneratedUntil    *time.Time        `json:"generated_until,omitempty"`
	GeneratedCount    int               `json:"generated_count"`
	Version           int64             `json:"version"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

type HistoryEventType string

const (
	HistoryEventCreated   HistoryEventType = "created"
	HistoryEventUpdated   HistoryEventType = "updated"
	HistoryEventPaused    HistoryEventType = "paused"
	HistoryEventResumed   HistoryEventType = "resumed"
	HistoryEventArchived  HistoryEventType = "archived"
	HistoryEventActivated HistoryEventType = "activated"
	HistoryEventDeleted   HistoryEventType = "deleted"
)

type HistoryEvent struct {
	ID        int64            `json:"id"`
	TemplateID int64           `json:"template_id"`
	Type      HistoryEventType `json:"type"`
	Payload   map[string]any   `json:"payload,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
}

func (t RecurrenceType) Valid() bool {
	switch t {
	case RecurrenceDaily, RecurrenceMonthlyDay, RecurrenceSpecificDates, RecurrenceMonthlyParity:
		return true
	default:
		return false
	}
}

func (p DayParity) Valid() bool {
	switch p {
	case DayParityEven, DayParityOdd:
		return true
	default:
		return false
	}
}
