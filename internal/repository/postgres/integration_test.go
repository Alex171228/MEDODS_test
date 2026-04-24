package postgres

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	tasktemplatedomain "example.com/taskservice/internal/domain/tasktemplate"
	taskusecase "example.com/taskservice/internal/usecase/task"
	tasktemplateusecase "example.com/taskservice/internal/usecase/tasktemplate"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSoftDeleteKeepsTodaysTaskAndHistory(t *testing.T) {
	pool := openIntegrationPool(t)
	defer pool.Close()
	resetDatabase(t, pool)

	service, _, taskRepo := newIntegrationService(pool)
	today := dateOnly(time.Now().UTC())

	created, err := service.Create(context.Background(), tasktemplateusecase.CreateInput{
		Title:         "daily call",
		Description:   "initial",
		InitialStatus: taskdomain.StatusNew,
		StartDate:     today,
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}

	if err := service.Delete(context.Background(), created.ID, created.Version); err != nil {
		t.Fatalf("delete template: %v", err)
	}

	tasks, err := taskRepo.ListByTemplateID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("list tasks by template: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected only one task after delete, got %d", len(tasks))
	}
	if !tasks[0].ScheduledFor.Equal(today) {
		t.Fatalf("expected today's task to remain, got %s", tasks[0].ScheduledFor.Format(time.DateOnly))
	}
	if tasks[0].SourceTemplateID == nil || *tasks[0].SourceTemplateID != created.ID {
		t.Fatal("expected historical task to keep source_template_id")
	}

	history, err := service.History(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history.Events) < 2 {
		t.Fatalf("expected history events, got %d", len(history.Events))
	}
	if history.Events[len(history.Events)-1].Type != tasktemplatedomain.HistoryEventDeleted {
		t.Fatalf("expected last event to be deleted, got %s", history.Events[len(history.Events)-1].Type)
	}
}

func TestResumeGeneratesTasksForPausedTemplate(t *testing.T) {
	pool := openIntegrationPool(t)
	defer pool.Close()
	resetDatabase(t, pool)

	service, _, taskRepo := newIntegrationService(pool)
	today := dateOnly(time.Now().UTC())

	created, err := service.Create(context.Background(), tasktemplateusecase.CreateInput{
		Title:         "paused",
		InitialStatus: taskdomain.StatusNew,
		StartDate:     today,
		IsPaused:      true,
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}

	tasksBefore, err := taskRepo.ListByTemplateID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("tasks before resume: %v", err)
	}
	if len(tasksBefore) != 0 {
		t.Fatalf("expected no generated tasks for paused template, got %d", len(tasksBefore))
	}

	resumed, err := service.Resume(context.Background(), created.ID, created.Version)
	if err != nil {
		t.Fatalf("resume template: %v", err)
	}
	if resumed.IsPaused {
		t.Fatal("expected resumed template to be active")
	}

	tasksAfter, err := taskRepo.ListByTemplateID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("tasks after resume: %v", err)
	}
	if len(tasksAfter) == 0 {
		t.Fatal("expected generated tasks after resume")
	}
}

func TestApplyModeNewOnlyPreservesDoneFutureTasks(t *testing.T) {
	pool := openIntegrationPool(t)
	defer pool.Close()
	resetDatabase(t, pool)

	service, _, taskRepo := newIntegrationService(pool)
	today := dateOnly(time.Now().UTC())

	created, err := service.Create(context.Background(), tasktemplateusecase.CreateInput{
		Title:         "checkups",
		Description:   "before",
		InitialStatus: taskdomain.StatusNew,
		StartDate:     today,
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}

	tasks, err := taskRepo.ListByTemplateID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(tasks) < 3 {
		t.Fatalf("expected at least three generated tasks, got %d", len(tasks))
	}

	tomorrow := today.AddDate(0, 0, 1)
	var target taskdomain.Task
	found := false
	for _, item := range tasks {
		if item.ScheduledFor.Equal(tomorrow) {
			target = item
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected task for %s", tomorrow.Format(time.DateOnly))
	}

	target.Status = taskdomain.StatusDone
	target.UpdatedAt = time.Now().UTC()
	if _, err := taskRepo.Update(context.Background(), &target); err != nil {
		t.Fatalf("update generated task: %v", err)
	}

	updated, err := service.Update(context.Background(), created.ID, tasktemplateusecase.UpdateInput{
		Title:         "checkups",
		Description:   "after",
		InitialStatus: taskdomain.StatusNew,
		StartDate:     today,
		Version:       created.Version,
		ApplyMode:     tasktemplateusecase.ApplyModeNewOnly,
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	})
	if err != nil {
		t.Fatalf("update template: %v", err)
	}

	tasksAfter, err := taskRepo.ListByTemplateID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("list tasks after update: %v", err)
	}

	var tomorrowTask taskdomain.Task
	var laterTask taskdomain.Task
	for _, item := range tasksAfter {
		if item.ScheduledFor.Equal(tomorrow) {
			tomorrowTask = item
		}
		if item.ScheduledFor.Equal(today.AddDate(0, 0, 2)) {
			laterTask = item
		}
	}
	if tomorrowTask.Status != taskdomain.StatusDone {
		t.Fatalf("expected done task to stay untouched, got %s", tomorrowTask.Status)
	}
	if tomorrowTask.Description != "before" {
		t.Fatalf("expected done task description to stay old, got %q", tomorrowTask.Description)
	}
	if laterTask.Description != "after" {
		t.Fatalf("expected later new tasks to be regenerated, got %q", laterTask.Description)
	}
	if updated.Version <= created.Version {
		t.Fatalf("expected version increment, got %d -> %d", created.Version, updated.Version)
	}
}

func TestListFilteringPaginationAndSorting(t *testing.T) {
	pool := openIntegrationPool(t)
	defer pool.Close()
	resetDatabase(t, pool)

	service, templateRepo, taskRepo := newIntegrationService(pool)
	today := dateOnly(time.Now().UTC())

	createTemplate := func(title string, inactive bool) *tasktemplatedomain.Template {
		tpl, err := service.Create(context.Background(), tasktemplateusecase.CreateInput{
			Title:         title,
			InitialStatus: taskdomain.StatusNew,
			StartDate:     today,
			IsInactive:    inactive,
			Recurrence: tasktemplatedomain.Recurrence{
				Type:       tasktemplatedomain.RecurrenceDaily,
				EveryNDays: 1,
			},
		})
		if err != nil {
			t.Fatalf("create template %s: %v", title, err)
		}
		return tpl
	}

	t1 := createTemplate("alpha", false)
	_ = createTemplate("beta", false)
	t3 := createTemplate("gamma", true)

	templateResult, err := templateRepo.List(context.Background(), tasktemplateusecase.ListFilter{
		Limit:           1,
		Offset:          0,
		IncludeInactive: true,
		SortBy:          "title",
		SortOrder:       "asc",
	})
	if err != nil {
		t.Fatalf("list templates: %v", err)
	}
	if templateResult.Total != 3 {
		t.Fatalf("expected total=3 templates, got %d", templateResult.Total)
	}
	if len(templateResult.Items) != 1 || templateResult.Items[0].Title != "alpha" {
		t.Fatalf("expected first page to contain alpha, got %+v", templateResult.Items)
	}

	activeOnly, err := templateRepo.List(context.Background(), tasktemplateusecase.ListFilter{
		Limit:     10,
		Offset:    0,
		SortBy:    "created_at",
		SortOrder: "desc",
	})
	if err != nil {
		t.Fatalf("list active templates: %v", err)
	}
	if activeOnly.Total != 2 {
		t.Fatalf("expected default list to hide inactive templates, got total=%d", activeOnly.Total)
	}

	taskResult, err := taskRepo.List(context.Background(), taskdomainListInputForTemplate(t1.ID))
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if taskResult.Total == 0 {
		t.Fatal("expected generated tasks for first template")
	}

	taskFiltered, err := taskRepo.List(context.Background(), taskdomainListInputForTemplate(t3.ID))
	if err != nil {
		t.Fatalf("list inactive template tasks: %v", err)
	}
	if taskFiltered.Total != 0 {
		t.Fatalf("expected inactive template to have no generated tasks, got %d", taskFiltered.Total)
	}
}

func TestConcurrentUpdateReturnsConflict(t *testing.T) {
	pool := openIntegrationPool(t)
	defer pool.Close()
	resetDatabase(t, pool)

	service, _, _ := newIntegrationService(pool)
	today := dateOnly(time.Now().UTC())

	created, err := service.Create(context.Background(), tasktemplateusecase.CreateInput{
		Title:         "concurrent",
		InitialStatus: taskdomain.StatusNew,
		StartDate:     today,
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}

	_, err = service.Update(context.Background(), created.ID, tasktemplateusecase.UpdateInput{
		Title:         "first",
		InitialStatus: taskdomain.StatusNew,
		StartDate:     today,
		Version:       created.Version,
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	})
	if err != nil {
		t.Fatalf("first update: %v", err)
	}

	_, err = service.Update(context.Background(), created.ID, tasktemplateusecase.UpdateInput{
		Title:         "second",
		InitialStatus: taskdomain.StatusNew,
		StartDate:     today,
		Version:       created.Version,
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	})
	if !errorsIsConflict(err) {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func taskdomainListInputForTemplate(id int64) taskusecase.ListInput {
	return taskusecase.ListInput{
		Limit:            1,
		Offset:           0,
		SourceTemplateID: &id,
		SortBy:           "scheduled_for",
		SortOrder:        "asc",
	}
}

func errorsIsConflict(err error) bool {
	return errors.Is(err, tasktemplateusecase.ErrConflict)
}

func openIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/taskservice?sslmode=disable"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Skipf("skip integration tests: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		t.Skipf("skip integration tests: %v", err)
	}

	applyMigrations(t, pool)
	return pool
}

func applyMigrations(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get wd: %v", err)
	}
	paths, err := filepath.Glob(filepath.Join(wd, "..", "..", "..", "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	slices.Sort(paths)

	for _, path := range paths {
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatalf("read migration %s: %v", path, readErr)
		}
		for _, statement := range strings.Split(string(content), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, execErr := pool.Exec(context.Background(), statement); execErr != nil {
				t.Fatalf("apply migration %s: %v", path, execErr)
			}
		}
	}
}

func resetDatabase(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	if _, err := pool.Exec(context.Background(), `TRUNCATE task_template_history, tasks, task_templates RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("reset database: %v", err)
	}
}

func newIntegrationService(pool *pgxpool.Pool) (*tasktemplateusecase.Service, *TemplateRepository, *Repository) {
	templateRepo := NewTemplateRepository(pool)
	taskRepo := New(pool)
	service := tasktemplateusecase.NewService(templateRepo, taskRepo, NewTransactor(pool))
	return service, templateRepo, taskRepo
}

func dateOnly(value time.Time) time.Time {
	return time.Date(value.UTC().Year(), value.UTC().Month(), value.UTC().Day(), 0, 0, 0, 0, time.UTC)
}
