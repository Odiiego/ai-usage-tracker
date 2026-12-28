package service

import (
	"slices"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/domain"
)

func TestGroupByDay(t *testing.T) {
	at := func(day, hour int) time.Time { return time.Date(2026, 12, day, hour, 0, 0, 0, time.UTC) }
	got := GroupByDay([]domain.Event{
		{CostMicros: 200_000, Timestamp: at(20, 9)},
		{CostMicros: 100_000, Timestamp: at(15, 0)},
		{CostMicros: 300_000, Timestamp: at(15, 23)},
	})

	want := []DayActivity{
		{Date: "2026-12-15", Events: 2, CostMicros: 400_000},
		{Date: "2026-12-20", Events: 1, CostMicros: 200_000},
	}
	if !slices.Equal(got, want) {
		t.Errorf("esperava %+v, recebeu %+v", want, got)
	}
}
