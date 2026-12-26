package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/model"
)

func (repo *EventRepository) Save(ctx context.Context, event model.Event) error {
	timestamp, err := time.Parse(time.RFC3339, event.Timestamp)

	if err != nil {
		return err
	}

	normalizedTimestamp := timestamp.UTC().Format(
		"2006-01-02T15:04:05.000000000Z",
	)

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

	_, err = repo.client.TransactWriteItems(
		ctx,
		&dynamodb.TransactWriteItemsInput{
			TransactItems: []types.TransactWriteItem{
				{
					Put: &types.Put{
						TableName: aws.String(repo.eventIDsTableName),
						Item: map[string]types.AttributeValue{
							"event_id": &types.AttributeValueMemberS{
								Value: strings.ToLower(event.EventID),
							},
						},
						ConditionExpression: aws.String(
							"attribute_not_exists(event_id)",
						),
					},
				},
				{
					Put: &types.Put{
						TableName: aws.String(repo.tableName),
						Item:      item,
						ConditionExpression: aws.String(
							"attribute_not_exists(event_key)",
						),
					},
				},
			},
		},
	)

	var transactionError *types.TransactionCanceledException

	if errors.As(err, &transactionError) {
		for _, reason := range transactionError.CancellationReasons {
			if aws.ToString(reason.Code) == "ConditionalCheckFailed" {
				return model.ErrDuplicateEvent
			}
		}
	}

	return err
}

func (repo *EventRepository) ListByDeveloper(
	ctx context.Context,
	developerID string,
	limit int32,
) ([]model.Event, error) {

	result, err := repo.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(repo.tableName),
		KeyConditionExpression: aws.String("#developer = :id"),
		ExpressionAttributeNames: map[string]string{
			"#developer": "developer_id",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":id": &types.AttributeValueMemberS{
				Value: developerID,
			},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(limit),
		ConsistentRead:   aws.Bool(true),
	})

	if err != nil {
		return nil, err
	}

	events := []model.Event{}

	err = attributevalue.UnmarshalListOfMapsWithOptions(
		result.Items,
		&events,
		func(options *attributevalue.DecoderOptions) {
			options.TagKey = "json"
		},
	)

	return events, err
}

func (repo *EventRepository) ListByMonth(
	ctx context.Context,
	developerID string,
	month string,
) ([]model.Event, error) {

	input := &dynamodb.QueryInput{
		TableName: aws.String(repo.tableName),
		KeyConditionExpression: aws.String(
			"#developer = :id AND begins_with(#eventKey, :month)",
		),
		ExpressionAttributeNames: map[string]string{
			"#developer": "developer_id",
			"#eventKey":  "event_key",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":id": &types.AttributeValueMemberS{
				Value: developerID,
			},
			":month": &types.AttributeValueMemberS{
				Value: month,
			},
		},
		ConsistentRead: aws.Bool(true),
	}

	paginator := dynamodb.NewQueryPaginator(repo.client, input)

	events := []model.Event{}

	for paginator.HasMorePages() {
		result, err := paginator.NextPage(ctx)

		if err != nil {
			return nil, err
		}

		var pageEvents []model.Event

		err = attributevalue.UnmarshalListOfMapsWithOptions(
			result.Items,
			&pageEvents,
			func(options *attributevalue.DecoderOptions) {
				options.TagKey = "json"
			},
		)

		if err != nil {
			return nil, err
		}

		events = append(events, pageEvents...)
	}

	return events, nil
}
