package repository

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/model"
)

func (repo *EventRepository) Save(ctx context.Context, event model.Event) error {

	timestamp, err := time.Parse(time.RFC3339, event.Timestamp)

	if err != nil {
		return err
	}

	normalizedTimestamp := timestamp.UTC().Format("2006-01-02T15:04:05.000000000Z")

	eventKey := normalizedTimestamp + "#" + event.EventID

	item, err := attributevalue.MarshalMap(map[string]any{
		"developer_id": event.DeveloperID,
		"event_key":    eventKey,
		"event_id":     event.EventID,
		"tool":         event.Tool,
		"quantity":     event.Quantity,
		"cost_usd":     event.CostUSD,
		"timestamp":    normalizedTimestamp,
	})

	if err != nil {
		return err
	}

	_, err = repo.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(repo.tableName),
		Item:      item,
	})

	return err
}
