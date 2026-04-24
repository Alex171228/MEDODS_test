package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	tasktemplatedomain "example.com/taskservice/internal/domain/tasktemplate"
	taskusecase "example.com/taskservice/internal/usecase/task"
	tasktemplateusecase "example.com/taskservice/internal/usecase/tasktemplate"
	"github.com/gorilla/mux"
)

func TestTaskHandlerListSmoke(t *testing.T) {
	handler := NewTaskHandler(taskUsecaseStub{})

	req := httptest.NewRequest(http.MethodGet, "/tasks?limit=10&offset=0&sort_by=created_at&sort_order=desc", nil)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); !bytes.Contains([]byte(body), []byte(`"total":1`)) {
		t.Fatalf("expected total in response, got %s", body)
	}
}

func TestTaskTemplatePauseSmoke(t *testing.T) {
	handler := NewTaskTemplateHandler(taskTemplateUsecaseStub{})

	req := httptest.NewRequest(http.MethodPost, "/task-templates/12/pause", bytes.NewBufferString(`{"version":2,"paused_until":"2026-05-01"}`))
	req = withID(req, "12")
	rec := httptest.NewRecorder()

	handler.Pause(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); !bytes.Contains([]byte(body), []byte(`"version":3`)) {
		t.Fatalf("expected incremented version in response, got %s", body)
	}
}

func TestTaskTemplateHistorySmoke(t *testing.T) {
	handler := NewTaskTemplateHandler(taskTemplateUsecaseStub{})

	req := httptest.NewRequest(http.MethodGet, "/task-templates/12/history", nil)
	req = withID(req, "12")
	rec := httptest.NewRecorder()

	handler.History(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); !bytes.Contains([]byte(body), []byte(`"events"`)) {
		t.Fatalf("expected history payload, got %s", body)
	}
}

func withID(req *http.Request, id string) *http.Request {
	return mux.SetURLVars(req, map[string]string{"id": id})
}

type taskUsecaseStub struct{}

func (taskUsecaseStub) Create(context.Context, taskusecase.CreateInput) (*taskdomain.Task, error) {
	return nil, nil
}
func (taskUsecaseStub) GetByID(context.Context, int64) (*taskdomain.Task, error) {
	return nil, nil
}
func (taskUsecaseStub) Update(context.Context, int64, taskusecase.UpdateInput) (*taskdomain.Task, error) {
	return nil, nil
}
func (taskUsecaseStub) Delete(context.Context, int64) error { return nil }
func (taskUsecaseStub) List(context.Context, taskusecase.ListInput) (taskusecase.ListResult, error) {
	now := time.Now().UTC()
	return taskusecase.ListResult{
		Items: []taskdomain.Task{{
			ID:           1,
			Title:        "task",
			Status:       taskdomain.StatusNew,
			ScheduledFor: now,
			CreatedAt:    now,
			UpdatedAt:    now,
		}},
		Total: 1,
	}, nil
}

type taskTemplateUsecaseStub struct{}

func (taskTemplateUsecaseStub) Create(context.Context, tasktemplateusecase.CreateInput) (*tasktemplatedomain.Template, error) {
	return stubTemplate(2), nil
}
func (taskTemplateUsecaseStub) GetByID(context.Context, int64) (*tasktemplatedomain.Template, error) {
	return stubTemplate(2), nil
}
func (taskTemplateUsecaseStub) Update(context.Context, int64, tasktemplateusecase.UpdateInput) (*tasktemplatedomain.Template, error) {
	return stubTemplate(3), nil
}
func (taskTemplateUsecaseStub) Delete(context.Context, int64, int64) error { return nil }
func (taskTemplateUsecaseStub) Resume(context.Context, int64, int64) (*tasktemplatedomain.Template, error) {
	return stubTemplate(3), nil
}
func (taskTemplateUsecaseStub) Pause(context.Context, int64, tasktemplateusecase.PauseInput) (*tasktemplatedomain.Template, error) {
	return stubTemplate(3), nil
}
func (taskTemplateUsecaseStub) Archive(context.Context, int64, int64) (*tasktemplatedomain.Template, error) {
	return stubTemplate(3), nil
}
func (taskTemplateUsecaseStub) Activate(context.Context, int64, int64) (*tasktemplatedomain.Template, error) {
	return stubTemplate(3), nil
}
func (taskTemplateUsecaseStub) List(context.Context, tasktemplateusecase.ListFilter) (tasktemplateusecase.ListResult, error) {
	return tasktemplateusecase.ListResult{Items: []tasktemplatedomain.Template{*stubTemplate(2)}, Total: 1}, nil
}
func (taskTemplateUsecaseStub) History(context.Context, int64) (tasktemplateusecase.HistoryOutput, error) {
	now := time.Now().UTC()
	return tasktemplateusecase.HistoryOutput{
		Template: stubTemplate(3),
		Tasks: []taskdomain.Task{{
			ID:           1,
			Title:        "task",
			Status:       taskdomain.StatusNew,
			ScheduledFor: now,
			CreatedAt:    now,
			UpdatedAt:    now,
		}},
		Events: []tasktemplatedomain.HistoryEvent{{
			ID:        1,
			TemplateID: 12,
			Type:      tasktemplatedomain.HistoryEventUpdated,
			CreatedAt: now,
		}},
	}, nil
}
func (taskTemplateUsecaseStub) Preview(context.Context, tasktemplateusecase.PreviewInput) (tasktemplateusecase.PreviewOutput, error) {
	return tasktemplateusecase.PreviewOutput{}, nil
}

func stubTemplate(version int64) *tasktemplatedomain.Template {
	now := time.Now().UTC()
	return &tasktemplatedomain.Template{
		ID:            12,
		Title:         "template",
		InitialStatus: taskdomain.StatusNew,
		StartDate:     now,
		Version:       version,
		CreatedAt:     now,
		UpdatedAt:     now,
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	}
}
