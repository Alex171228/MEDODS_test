package tasktemplate

import (
	"testing"
	"time"

	tasktemplatedomain "example.com/taskservice/internal/domain/tasktemplate"
)

func TestBuildOccurrencesDaily(t *testing.T) {
	startDate := mustParseDate(t, "2026-04-24")
	until := mustParseDate(t, "2026-04-30")

	got := buildOccurrences(startDate, tasktemplatedomain.Recurrence{
		Type:       tasktemplatedomain.RecurrenceDaily,
		EveryNDays: 2,
	}, until)

	assertDates(t, got, []string{"2026-04-24", "2026-04-26", "2026-04-28", "2026-04-30"})
}

func TestBuildOccurrencesMonthlyDaySkipsPastDayInStartMonth(t *testing.T) {
	startDate := mustParseDate(t, "2026-04-20")
	until := mustParseDate(t, "2026-06-30")

	got := buildOccurrences(startDate, tasktemplatedomain.Recurrence{
		Type:       tasktemplatedomain.RecurrenceMonthlyDay,
		DayOfMonth: 15,
	}, until)

	assertDates(t, got, []string{"2026-05-15", "2026-06-15"})
}

func TestBuildOccurrencesSpecificDatesFiltersRange(t *testing.T) {
	startDate := mustParseDate(t, "2026-04-24")
	until := mustParseDate(t, "2026-05-10")

	got := buildOccurrences(startDate, tasktemplatedomain.Recurrence{
		Type: tasktemplatedomain.RecurrenceSpecificDates,
		SpecificDates: []time.Time{
			mustParseDate(t, "2026-04-20"),
			mustParseDate(t, "2026-04-24"),
			mustParseDate(t, "2026-05-01"),
			mustParseDate(t, "2026-05-12"),
		},
	}, until)

	assertDates(t, got, []string{"2026-04-24", "2026-05-01"})
}

func TestBuildOccurrencesMonthlyParity(t *testing.T) {
	startDate := mustParseDate(t, "2026-04-29")
	until := mustParseDate(t, "2026-05-03")

	got := buildOccurrences(startDate, tasktemplatedomain.Recurrence{
		Type:   tasktemplatedomain.RecurrenceMonthlyParity,
		Parity: tasktemplatedomain.DayParityOdd,
	}, until)

	assertDates(t, got, []string{"2026-04-29", "2026-05-01", "2026-05-03"})
}

func TestValidateInputNormalizesSpecificDates(t *testing.T) {
	input := CreateInput{
		Title:         "  Weekly inventory  ",
		Description:   "  Check supplies  ",
		InitialStatus: "",
		StartDate:     mustParseDate(t, "2026-04-24"),
		Recurrence: tasktemplatedomain.Recurrence{
			Type: tasktemplatedomain.RecurrenceSpecificDates,
			SpecificDates: []time.Time{
				mustParseDate(t, "2026-05-10"),
				mustParseDate(t, "2026-04-24"),
				mustParseDate(t, "2026-05-10"),
			},
		},
	}

	got, err := validateInput(input)
	if err != nil {
		t.Fatalf("validateInput returned error: %v", err)
	}

	if got.Title != "Weekly inventory" {
		t.Fatalf("unexpected title: %q", got.Title)
	}
	if got.Description != "Check supplies" {
		t.Fatalf("unexpected description: %q", got.Description)
	}
	if got.InitialStatus != "new" {
		t.Fatalf("unexpected initial status: %q", got.InitialStatus)
	}

	assertDates(t, got.Recurrence.SpecificDates, []string{"2026-04-24", "2026-05-10"})
}

func TestNextDayStartsFromTomorrow(t *testing.T) {
	now := time.Date(2026, 4, 24, 15, 30, 0, 0, time.UTC)

	got := nextDay(now)

	if got.Format(time.DateOnly) != "2026-04-25" {
		t.Fatalf("unexpected next day: got %s want %s", got.Format(time.DateOnly), "2026-04-25")
	}
}

func TestBuildPreviewReturnsUpcomingDates(t *testing.T) {
	now := time.Date(2026, 4, 24, 10, 0, 0, 0, time.UTC)

	got := buildPreview(CreateInput{
		Title:         "Preview task",
		InitialStatus: "new",
		StartDate:     mustParseDate(t, "2026-04-23"),
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	}, now)

	if !got.Truncated {
		t.Fatalf("expected truncated preview for long daily schedule")
	}

	assertDates(t, got.Dates[:3], []string{"2026-04-24", "2026-04-25", "2026-04-26"})
}

func TestBuildPreviewForPausedTemplateReturnsNoDates(t *testing.T) {
	now := time.Date(2026, 4, 24, 10, 0, 0, 0, time.UTC)

	got := buildPreview(CreateInput{
		Title:         "Paused preview",
		InitialStatus: "new",
		StartDate:     mustParseDate(t, "2026-04-24"),
		IsPaused:      true,
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	}, now)

	if len(got.Dates) != 0 {
		t.Fatalf("expected no preview dates for paused template, got %d", len(got.Dates))
	}
	if got.Truncated {
		t.Fatalf("expected non-truncated preview for paused template")
	}
}

func TestTemplateOccurrencesRespectsEndDateAndMaxOccurrences(t *testing.T) {
	today := mustParseDate(t, "2026-04-24")
	endDate := mustParseDate(t, "2026-04-28")
	template := &tasktemplatedomain.Template{
		StartDate:      mustParseDate(t, "2026-04-23"),
		EndDate:        &endDate,
		MaxOccurrences: 3,
		Recurrence: tasktemplatedomain.Recurrence{
			Type:       tasktemplatedomain.RecurrenceDaily,
			EveryNDays: 1,
		},
	}

	allDates, futureDates := templateOccurrences(template, today)

	assertDates(t, allDates, []string{"2026-04-23", "2026-04-24", "2026-04-25"})
	assertDates(t, futureDates, []string{"2026-04-24", "2026-04-25"})
}

func TestIsTemplatePausedByPausedUntil(t *testing.T) {
	today := mustParseDate(t, "2026-04-24")
	pausedUntil := mustParseDate(t, "2026-04-25")
	template := &tasktemplatedomain.Template{
		PausedUntil: &pausedUntil,
	}

	if !isTemplatePaused(template, today) {
		t.Fatalf("expected template to be paused by paused_until")
	}
}

func mustParseDate(t *testing.T, value string) time.Time {
	t.Helper()

	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatalf("time.Parse: %v", err)
	}

	return date.UTC()
}

func assertDates(t *testing.T, got []time.Time, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("unexpected number of dates: got %d want %d", len(got), len(want))
	}

	for i := range want {
		if got[i].Format(time.DateOnly) != want[i] {
			t.Fatalf("unexpected date at index %d: got %s want %s", i, got[i].Format(time.DateOnly), want[i])
		}
	}
}
