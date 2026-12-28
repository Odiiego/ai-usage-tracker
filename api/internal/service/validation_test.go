package service

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func input(t *testing.T, field, raw string) EventInput {
	t.Helper()
	fields := map[string]json.RawMessage{
		"event_id":     json.RawMessage(`"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c"`),
		"developer_id": json.RawMessage(`"dev-123"`),
		"tool":         json.RawMessage(`"devin"`),
		"quantity":     json.RawMessage(`12.5`),
		"cost_usd":     json.RawMessage(`28.13`),
		"timestamp":    json.RawMessage(`"2026-12-15T10:30:00Z"`),
	}
	if raw == "" {
		delete(fields, field)
	} else {
		fields[field] = json.RawMessage(raw)
	}

	body, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	var in EventInput
	if err := json.Unmarshal(body, &in); err != nil {
		t.Fatal(err)
	}
	return in
}

func TestValidateFields(t *testing.T) {
	tests := []struct {
		name  string
		field string
		raw   string
		valid bool
	}{
		{"id ausente", "event_id", "", false},
		{"id que não é UUID", "event_id", `"abc"`, false},
		{"developer só com espaços", "developer_id", `"  "`, false},
		{"ferramenta desconhecida", "tool", `"cursor"`, false},
		{"developer no limite", "developer_id", `"` + strings.Repeat("a", 128) + `"`, true},
		{"developer longo demais", "developer_id", `"` + strings.Repeat("a", 129) + `"`, false},
		{"developer com barra", "developer_id", `"time/ana"`, false},
		{"developer só com pontos", "developer_id", `".."`, false},
		{"developer com espaço", "developer_id", `"ana lima"`, false},
		{"developer com e-mail", "developer_id", `"ana.lima@exemplo.com"`, true},
		{"data mínima", "timestamp", `"2020-01-01T00:00:00Z"`, true},
		{"data antes da mínima", "timestamp", `"2019-12-31T23:59:59Z"`, false},
		{"ano negativo em UTC", "timestamp", `"0000-01-01T00:00:00+14:00"`, false},
		{"quantidade zero", "quantity", `0`, false},
		{"quantidade mínima", "quantity", `0.000001`, true},
		{"quantidade pequena demais", "quantity", `1e-200`, false},
		{"quantidade máxima", "quantity", `1e12`, true},
		{"quantidade grande demais", "quantity", `1e200`, false},
		{"quantidade como texto", "quantity", `"10"`, false},
		{"custo zero", "cost_usd", `0`, true},
		{"custo negativo", "cost_usd", `-1`, false},
		{"custo null", "cost_usd", `null`, false},
		{"data em formato errado", "timestamp", `"15/12/2026"`, false},
		{"data no futuro", "timestamp", `"2026-12-21T00:00:00Z"`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errs := Validate(input(t, tt.field, tt.raw), now)

			if tt.valid {
				if len(errs) != 0 {
					t.Fatalf("esperava evento válido, recebeu %v", errs)
				}
				return
			}
			if len(errs) != 1 || errs[0].Field != tt.field {
				t.Fatalf("esperava um erro em %s, recebeu %v", tt.field, errs)
			}
		})
	}
}

func TestValidateReturnsAllErrors(t *testing.T) {
	_, errs := Validate(EventInput{}, now)

	if len(errs) != 6 {
		t.Fatalf("esperava 6 erros, recebeu %d: %v", len(errs), errs)
	}
}

func TestValidateNormalizes(t *testing.T) {
	in := input(t, "timestamp", `"2026-12-15T07:30:00-03:00"`)

	event, errs := Validate(in, now)

	if len(errs) != 0 {
		t.Fatalf("erros inesperados: %v", errs)
	}
	if got := event.Timestamp.Format(time.RFC3339); got != "2026-12-15T10:30:00Z" {
		t.Errorf("timestamp em UTC: recebeu %s", got)
	}
	if event.CostMicros != 28_130_000 {
		t.Errorf("custo: recebeu %d", event.CostMicros)
	}
}
