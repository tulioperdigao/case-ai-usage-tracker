#!/bin/bash

set -e

if awslocal dynamodb describe-table \
    --table-name "$DYNAMODB_TABLE" > /dev/null 2>&1; then

    echo "Tabela já existe: $DYNAMODB_TABLE"

else

    awslocal dynamodb create-table \
        --table-name "$DYNAMODB_TABLE" \
        --attribute-definitions \
            AttributeName=developer_id,AttributeType=S \
            AttributeName=event_key,AttributeType=S \
        --key-schema \
            AttributeName=developer_id,KeyType=HASH \
            AttributeName=event_key,KeyType=RANGE \
        --billing-mode PAY_PER_REQUEST

    echo "Tabela criada: $DYNAMODB_TABLE"
fi

if awslocal dynamodb describe-table \
    --table-name "$DYNAMODB_EVENT_IDS_TABLE" > /dev/null 2>&1; then

    echo "Tabela já existe: $DYNAMODB_EVENT_IDS_TABLE"

else

    awslocal dynamodb create-table \
        --table-name "$DYNAMODB_EVENT_IDS_TABLE" \
        --attribute-definitions \
            AttributeName=event_id,AttributeType=S \
        --key-schema \
            AttributeName=event_id,KeyType=HASH \
        --billing-mode PAY_PER_REQUEST

    echo "Tabela criada: $DYNAMODB_EVENT_IDS_TABLE"

fi