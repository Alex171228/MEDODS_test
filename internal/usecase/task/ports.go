package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter ListInput) (ListResult, error)
	CreateGenerated(ctx context.Context, tasks []taskdomain.Task) error
	DeleteFutureByTemplateID(ctx context.Context, templateID int64, from time.Time, status *taskdomain.Status) error
	ListByTemplateID(ctx context.Context, templateID int64) ([]taskdomain.Task, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, input ListInput) (ListResult, error)
}

type CreateInput struct {
	Title        string
	Description  string
	Status       taskdomain.Status
	ScheduledFor *time.Time
}

type UpdateInput struct {
	Title        string
	Description  string
	Status       taskdomain.Status
	ScheduledFor *time.Time
}

type ListInput struct {
	Limit            int
	Offset           int
	Status           *taskdomain.Status
	DateFrom         *time.Time
	DateTo           *time.Time
	SourceTemplateID *int64
	SortBy           string
	SortOrder        string
}

type ListResult struct {
	Items []taskdomain.Task
	Total int
}
