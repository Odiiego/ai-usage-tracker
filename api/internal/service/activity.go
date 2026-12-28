package service

import (
	"context"
	"slices"
	"strings"

	"ai-usage-tracker/api/internal/domain"
)

type DayActivity struct {
	Date       string // AAAA-MM-DD, em UTC
	Events     int
	CostMicros int64
}

// GroupByDay soma os eventos de cada dia, em ordem crescente de data.
func GroupByDay(events []domain.Event) []DayActivity {
	byDate := map[string]DayActivity{}
	for _, e := range events {
		date := e.Timestamp.UTC().Format("2006-01-02")
		day := byDate[date]
		day.Date = date
		day.Events++
		day.CostMicros += e.CostMicros
		byDate[date] = day
	}

	days := make([]DayActivity, 0, len(byDate))
	for _, day := range byDate {
		days = append(days, day)
	}
	slices.SortFunc(days, func(a, b DayActivity) int { return strings.Compare(a.Date, b.Date) })
	return days
}

// Activity devolve os dias com consumo no ano. found é false quando o
// developer não tem nenhum evento, em ano nenhum.
func (s *Events) Activity(ctx context.Context, developerID, year string) (days []DayActivity, found bool, err error) {
	events, err := s.store.ListByPeriod(ctx, developerID, year)
	if err != nil {
		return nil, false, err
	}
	if len(events) == 0 {
		existing, _, err := s.store.ListByDeveloper(ctx, developerID, 1, "")
		if err != nil || len(existing) == 0 {
			return nil, false, err
		}
	}
	return GroupByDay(events), true, nil
}
