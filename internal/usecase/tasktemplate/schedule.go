package tasktemplate

import (
	"sort"
	"time"

	tasktemplatedomain "example.com/taskservice/internal/domain/tasktemplate"
)

func buildOccurrences(startDate time.Time, recurrence tasktemplatedomain.Recurrence, until time.Time) []time.Time {
	startDate = truncateDate(startDate)
	until = truncateDate(until)
	if until.Before(startDate) {
		return nil
	}

	switch recurrence.Type {
	case tasktemplatedomain.RecurrenceDaily:
		return buildDailyOccurrences(startDate, until, recurrence.EveryNDays)
	case tasktemplatedomain.RecurrenceMonthlyDay:
		return buildMonthlyDayOccurrences(startDate, until, recurrence.DayOfMonth)
	case tasktemplatedomain.RecurrenceSpecificDates:
		return buildSpecificDateOccurrences(startDate, until, recurrence.SpecificDates)
	case tasktemplatedomain.RecurrenceMonthlyParity:
		return buildParityOccurrences(startDate, until, recurrence.Parity)
	default:
		return nil
	}
}

func limitOccurrences(dates []time.Time, maxOccurrences int) []time.Time {
	if maxOccurrences <= 0 || len(dates) <= maxOccurrences {
		return dates
	}

	return dates[:maxOccurrences]
}

func buildDailyOccurrences(startDate, until time.Time, everyNDays int) []time.Time {
	var result []time.Time
	for current := startDate; !current.After(until); current = current.AddDate(0, 0, everyNDays) {
		result = append(result, current)
	}

	return result
}

func buildMonthlyDayOccurrences(startDate, until time.Time, dayOfMonth int) []time.Time {
	var result []time.Time
	current := time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	for !current.After(until) {
		candidate := time.Date(current.Year(), current.Month(), dayOfMonth, 0, 0, 0, 0, time.UTC)
		if candidate.Month() == current.Month() && !candidate.Before(startDate) && !candidate.After(until) {
			result = append(result, candidate)
		}

		current = current.AddDate(0, 1, 0)
	}

	return result
}

func buildSpecificDateOccurrences(startDate, until time.Time, dates []time.Time) []time.Time {
	result := make([]time.Time, 0, len(dates))
	for _, date := range dates {
		date = truncateDate(date)
		if date.Before(startDate) || date.After(until) {
			continue
		}

		result = append(result, date)
	}

	return result
}

func buildParityOccurrences(startDate, until time.Time, parity tasktemplatedomain.DayParity) []time.Time {
	var result []time.Time
	for current := startDate; !current.After(until); current = current.AddDate(0, 0, 1) {
		day := current.Day()
		if parity == tasktemplatedomain.DayParityEven && day%2 == 0 {
			result = append(result, current)
		}
		if parity == tasktemplatedomain.DayParityOdd && day%2 != 0 {
			result = append(result, current)
		}
	}

	return result
}

func normalizeSpecificDates(dates []time.Time) ([]time.Time, error) {
	normalizedDates := make([]time.Time, 0, len(dates))
	unique := make(map[string]struct{}, len(dates))
	for _, date := range dates {
		date = truncateDate(date)
		if date.IsZero() {
			return nil, errInvalidSpecificDate
		}

		key := date.Format(time.DateOnly)
		if _, exists := unique[key]; exists {
			continue
		}

		unique[key] = struct{}{}
		normalizedDates = append(normalizedDates, date)
	}

	sort.Slice(normalizedDates, func(i, j int) bool {
		return normalizedDates[i].Before(normalizedDates[j])
	})

	return normalizedDates, nil
}
