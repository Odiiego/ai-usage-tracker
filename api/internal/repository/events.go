package repository

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"ai-usage-tracker/api/internal/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const (
	timeLayout      = "2006-01-02T15:04:05.000000000Z"
	maxSaveAttempts = 5
)

type eventItem struct {
	PK          string  `dynamodbav:"PK"`
	SK          string  `dynamodbav:"SK"`
	EventID     string  `dynamodbav:"event_id"`
	DeveloperID string  `dynamodbav:"developer_id"`
	Tool        string  `dynamodbav:"tool"`
	Quantity    float64 `dynamodbav:"quantity"`
	CostMicros  int64   `dynamodbav:"cost_micros"`
	Timestamp   string  `dynamodbav:"timestamp"`
}

func newEventItem(e domain.Event) eventItem {
	timestamp := e.Timestamp.UTC().Format(timeLayout)
	return eventItem{
		PK:          "DEV#" + e.DeveloperID,
		SK:          "TS#" + timestamp + "#" + e.ID,
		EventID:     e.ID,
		DeveloperID: e.DeveloperID,
		Tool:        string(e.Tool),
		Quantity:    e.Quantity,
		CostMicros:  e.CostMicros,
		Timestamp:   timestamp,
	}
}

func (d *Dynamo) Save(ctx context.Context, event domain.Event) error {
	item, err := attributevalue.MarshalMap(newEventItem(event))
	if err != nil {
		return fmt.Errorf("converter evento %s: %w", event.ID, err)
	}
	lockKey := &types.AttributeValueMemberS{Value: "EVENT#" + event.ID}

	input := &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Put: &types.Put{
				TableName:           aws.String(d.table),
				Item:                map[string]types.AttributeValue{"PK": lockKey, "SK": lockKey},
				ConditionExpression: aws.String("attribute_not_exists(PK)"),
			}},
			{Put: &types.Put{
				TableName: aws.String(d.table),
				Item:      item,
			}},
		},
	}

	// Envios simultâneos do mesmo event_id podem colidir. Ao repetir, a trava
	// já existe e a resposta correta (duplicado) aparece.
	for attempt := 1; ; attempt++ {
		_, err = d.client.TransactWriteItems(ctx, input)
		if attempt == maxSaveAttempts || !isConflict(err) {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt) * 50 * time.Millisecond):
		}
	}
	if isDuplicate(err) {
		return domain.ErrDuplicateEvent
	}
	if err != nil {
		return fmt.Errorf("gravar evento %s: %w", event.ID, err)
	}
	return nil
}

func isDuplicate(err error) bool {
	var canceled *types.TransactionCanceledException
	if !errors.As(err, &canceled) || len(canceled.CancellationReasons) == 0 {
		return false
	}
	return aws.ToString(canceled.CancellationReasons[0].Code) == "ConditionalCheckFailed"
}

// isConflict diz se outra transação mexia nos mesmos itens.
func isConflict(err error) bool {
	var canceled *types.TransactionCanceledException
	if !errors.As(err, &canceled) {
		return false
	}
	return slices.ContainsFunc(canceled.CancellationReasons, func(reason types.CancellationReason) bool {
		return aws.ToString(reason.Code) == "TransactionConflict"
	})
}

// ListByDeveloper devolve uma página de eventos, do mais novo para o mais antigo,
// e o token da próxima página (vazio quando não há mais).
func (d *Dynamo) ListByDeveloper(ctx context.Context, developerID string, limit int32, token string) ([]domain.Event, string, error) {
	partition := &types.AttributeValueMemberS{Value: "DEV#" + developerID}
	input := &dynamodb.QueryInput{
		TableName:                 aws.String(d.table),
		KeyConditionExpression:    aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":pk": partition},
		ScanIndexForward:          aws.Bool(false),
		// Um item a mais revela se existe próxima página.
		Limit: aws.Int32(limit + 1),
	}
	if token != "" {
		sortKey, err := decodeToken(token)
		if err != nil {
			return nil, "", err
		}
		// A partição vem da URL, então um token não alcança outro developer.
		input.ExclusiveStartKey = map[string]types.AttributeValue{
			"PK": partition,
			"SK": &types.AttributeValueMemberS{Value: sortKey},
		}
	}

	out, err := d.client.Query(ctx, input)
	if err != nil {
		return nil, "", fmt.Errorf("listar eventos de %s: %w", developerID, err)
	}

	items, next := out.Items, ""
	if len(items) > int(limit) {
		items = items[:limit]
		next = tokenFrom(items[len(items)-1])
	} else if out.LastEvaluatedKey != nil { // página cortada pelo DynamoDB (1 MB)
		next = tokenFrom(out.LastEvaluatedKey)
	}

	events, err := toEvents(items)
	if err != nil {
		return nil, "", err
	}
	return events, next, nil
}

// tokenFrom codifica a sort key, para o cliente tratar o token como opaco.
func tokenFrom(key map[string]types.AttributeValue) string {
	sortKey, ok := key["SK"].(*types.AttributeValueMemberS)
	if !ok {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString([]byte(sortKey.Value))
}

func decodeToken(token string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || !strings.HasPrefix(string(raw), "TS#") {
		return "", domain.ErrInvalidToken
	}
	return string(raw), nil
}

// ListByPeriod devolve todos os eventos de um mês ("2026-12") ou de um ano ("2026").
func (d *Dynamo) ListByPeriod(ctx context.Context, developerID, period string) ([]domain.Event, error) {
	pages := dynamodb.NewQueryPaginator(d.client, &dynamodb.QueryInput{
		TableName:              aws.String(d.table),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :period)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":     &types.AttributeValueMemberS{Value: "DEV#" + developerID},
			":period": &types.AttributeValueMemberS{Value: "TS#" + period},
		},
	})

	var events []domain.Event
	for pages.HasMorePages() {
		out, err := pages.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("buscar período %s de %s: %w", period, developerID, err)
		}
		page, err := toEvents(out.Items)
		if err != nil {
			return nil, err
		}
		events = append(events, page...)
	}
	return events, nil
}

func toEvents(raw []map[string]types.AttributeValue) ([]domain.Event, error) {
	var items []eventItem
	if err := attributevalue.UnmarshalListOfMaps(raw, &items); err != nil {
		return nil, fmt.Errorf("ler eventos: %w", err)
	}

	events := make([]domain.Event, 0, len(items))
	for _, item := range items {
		event, err := item.toEvent()
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func (i eventItem) toEvent() (domain.Event, error) {
	timestamp, err := time.Parse(timeLayout, i.Timestamp)
	if err != nil {
		return domain.Event{}, fmt.Errorf("data do evento %s: %w", i.EventID, err)
	}
	return domain.Event{
		ID:          i.EventID,
		DeveloperID: i.DeveloperID,
		Tool:        domain.Tool(i.Tool),
		Quantity:    i.Quantity,
		CostMicros:  i.CostMicros,
		Timestamp:   timestamp,
	}, nil
}
