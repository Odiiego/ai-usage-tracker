package service

import (
	"encoding/json"
	"math"
	"regexp"
	"strings"
	"time"

	"ai-usage-tracker/api/internal/domain"

	"github.com/google/uuid"
)

// Limites que o DynamoDB ou o resumo não suportariam ultrapassar:
// a partition key vai até 2048 bytes, Number até ~1e125 e as somas
// do resumo são arredondadas em 6 casas.
const (
	MaxDeveloperIDLength = 128
	minQuantity          = 0.000001
	maxQuantity          = 1_000_000_000_000
	maxCostUSD           = 1_000_000_000
)

// minTimestamp evita datas que a sort key não consegue representar: com fuso,
// o ano 0 vira negativo em UTC e o evento não poderia ser lido de volta.
var minTimestamp = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

// Só caracteres que passam intactos pela URL e pelo proxy: uma barra, por
// exemplo, seria decodificada pelo nginx e a consulta daria 404.
var validDeveloperID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._@-]*$`)

// DeveloperIDError devolve o motivo pelo qual o id é inválido, ou "".
// Vale tanto para a gravação quanto para as consultas.
func DeveloperIDError(id string) string {
	switch {
	case len(id) > MaxDeveloperIDLength:
		return "deve ter no máximo 128 caracteres"
	case !validDeveloperID.MatchString(id):
		return "use letras sem acento, números, ponto, hífen, _ ou @, começando por letra ou número"
	}
	return ""
}

// EventInput guarda cada campo cru, para que um tipo errado
// não interrompa a validação dos demais.
type EventInput struct {
	EventID     json.RawMessage `json:"event_id"`
	DeveloperID json.RawMessage `json:"developer_id"`
	Tool        json.RawMessage `json:"tool"`
	Quantity    json.RawMessage `json:"quantity"`
	CostUSD     json.RawMessage `json:"cost_usd"`
	Timestamp   json.RawMessage `json:"timestamp"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func Validate(in EventInput, now time.Time) (domain.Event, []FieldError) {
	var event domain.Event
	var errs []FieldError
	fail := func(field, message string) {
		errs = append(errs, FieldError{Field: field, Message: message})
	}

	id, ok := value[string](in.EventID)
	parsed, err := uuid.Parse(id)
	if !ok || err != nil || len(id) != 36 {
		fail("event_id", "obrigatório, deve ser um UUID válido")
	} else {
		event.ID = parsed.String()
	}

	developer, ok := value[string](in.DeveloperID)
	event.DeveloperID = strings.TrimSpace(developer)
	switch {
	case !ok || event.DeveloperID == "":
		fail("developer_id", "obrigatório, não pode ser vazio")
	default:
		if message := DeveloperIDError(event.DeveloperID); message != "" {
			fail("developer_id", message)
		}
	}

	tool, _ := value[string](in.Tool)
	switch event.Tool = domain.Tool(tool); event.Tool {
	case domain.ToolDevin, domain.ToolCopilot, domain.ToolBedrock:
	default:
		fail("tool", "deve ser um de: devin, copilot, bedrock")
	}

	quantity, ok := value[float64](in.Quantity)
	if !ok || quantity < minQuantity || quantity > maxQuantity {
		fail("quantity", "deve ser um número entre 0,000001 e 1 trilhão")
	}
	event.Quantity = quantity

	cost, ok := value[float64](in.CostUSD)
	if !ok || cost < 0 || cost > maxCostUSD {
		fail("cost_usd", "obrigatório, deve ser um número entre 0 e 1 bilhão")
	} else {
		event.CostMicros = int64(math.Round(cost * 1_000_000))
	}

	raw, _ := value[string](in.Timestamp)
	timestamp, err := time.Parse(time.RFC3339, raw)
	switch {
	case err != nil:
		fail("timestamp", "obrigatório, use o formato 2026-12-15T10:30:00Z")
	case timestamp.After(now):
		fail("timestamp", "não pode estar no futuro")
	case timestamp.Before(minTimestamp):
		fail("timestamp", "não pode ser anterior a 2020")
	default:
		event.Timestamp = timestamp.UTC()
	}

	return event, errs
}

func value[T any](raw json.RawMessage) (T, bool) {
	var parsed *T
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed == nil {
		var zero T
		return zero, false
	}
	return *parsed, true
}
