package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"ai-usage-tracker/api/internal/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const timeLayout = "2006-01-02T15:04:05.000000000Z"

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

	_, err = d.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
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
	})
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

func (d *Dynamo) ListByDeveloper(ctx context.Context, developerID string, limit int32) ([]domain.Event, error) {
	out, err := d.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(d.table),
		KeyConditionExpression: aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: "DEV#" + developerID},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("listar eventos de %s: %w", developerID, err)
	}
	return toEvents(out.Items)
}

func (d *Dynamo) ListByMonth(ctx context.Context, developerID, month string) ([]domain.Event, error) {
	pages := dynamodb.NewQueryPaginator(d.client, &dynamodb.QueryInput{
		TableName:              aws.String(d.table),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :month)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":    &types.AttributeValueMemberS{Value: "DEV#" + developerID},
			":month": &types.AttributeValueMemberS{Value: "TS#" + month},
		},
	})

	var events []domain.Event
	for pages.HasMorePages() {
		out, err := pages.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("buscar mês %s de %s: %w", month, developerID, err)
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
