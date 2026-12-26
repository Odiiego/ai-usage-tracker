package repository

import (
	"ai-usage-tracker/api/internal/domain"
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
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
