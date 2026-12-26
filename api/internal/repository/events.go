package repository

import (
	"ai-usage-tracker/api/internal/domain"
	"context"
	"fmt"
	"time"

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

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.table),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("gravar evento %s: %w", event.ID, err)
	}
	return nil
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

	var items []eventItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &items); err != nil {
		return nil, fmt.Errorf("ler eventos de %s: %w", developerID, err)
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
