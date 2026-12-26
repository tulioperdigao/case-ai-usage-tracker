package repository

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

type EventRepository struct {
	client            *dynamodb.Client
	tableName         string
	eventIDsTableName string
}

func NewEventRepository(
	ctx context.Context,
	endpoint string,
	tableName string,
	eventIDsTableName string,
	region string,
) (*EventRepository, error) {

	cfg, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion(region),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider("test", "test", ""),
		),
	)

	if err != nil {
		return nil, err
	}

	client := dynamodb.NewFromConfig(cfg, func(options *dynamodb.Options) {
		options.BaseEndpoint = aws.String(endpoint)
	})

	return &EventRepository{
		client:            client,
		tableName:         tableName,
		eventIDsTableName: eventIDsTableName,
	}, nil
}

func (repo *EventRepository) Health(ctx context.Context) error {
	for _, tableName := range []string{
		repo.tableName,
		repo.eventIDsTableName,
	} {
		_, err := repo.client.DescribeTable(
			ctx,
			&dynamodb.DescribeTableInput{
				TableName: aws.String(tableName),
			},
		)

		if err != nil {
			return err
		}
	}

	return nil
}
