package event

import (
	"database/sql"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-amqp/v2/pkg/amqp"
	watermillsql "github.com/ThreeDotsLabs/watermill-sql/v3/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/components/forwarder"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/f0bima/go-core/telemetry"
)

// NewAMQPPublisher creates a new RabbitMQ Publisher
func NewAMQPPublisher(amqpURI string, logger watermill.LoggerAdapter) (message.Publisher, error) {
	amqpConfig := amqp.NewDurablePubSubConfig(
		amqpURI,
		amqp.GenerateQueueNameTopicNameWithSuffix("queue"),
	)
	
	publisher, err := amqp.NewPublisher(amqpConfig, logger)
	if err != nil {
		return nil, err
	}
	return telemetry.NewTracingPublisherDecorator(publisher, "amqp-publisher"), nil
}

// NewAMQPSubscriber creates a new RabbitMQ Subscriber
func NewAMQPSubscriber(amqpURI string, logger watermill.LoggerAdapter) (message.Subscriber, error) {
	amqpConfig := amqp.NewDurablePubSubConfig(
		amqpURI,
		amqp.GenerateQueueNameTopicNameWithSuffix("queue"),
	)
	
	subscriber, err := amqp.NewSubscriber(amqpConfig, logger)
	if err != nil {
		return nil, err
	}
	return telemetry.NewTracingSubscriberDecorator(subscriber, "amqp-subscriber"), nil
}

// NewSQLOutboxPublisher creates a publisher that writes to the outbox table in PostgreSQL
func NewSQLOutboxPublisher(db *sql.DB, logger watermill.LoggerAdapter) (message.Publisher, error) {
	sqlPublisher, err := watermillsql.NewPublisher(
		db,
		watermillsql.PublisherConfig{
			SchemaAdapter:        watermillsql.DefaultPostgreSQLSchema{},
			AutoInitializeSchema: false, // Prod-grade: disabled
		},
		logger,
	)
	if err != nil {
		return nil, err
	}
	return forwarder.NewPublisher(sqlPublisher, forwarder.PublisherConfig{
		ForwarderTopic: "events_to_forward",
	}), nil
}

// NewSQLInboxPublisher creates a publisher that writes to the inbox table in PostgreSQL
func NewSQLInboxPublisher(db *sql.DB, logger watermill.LoggerAdapter) (*watermillsql.Publisher, error) {
	return watermillsql.NewPublisher(
		db,
		watermillsql.PublisherConfig{
			SchemaAdapter:        watermillsql.DefaultPostgreSQLSchema{},
			AutoInitializeSchema: false, // Prod-grade: disabled
		},
		logger,
	)
}

// NewOutboxForwarder creates a forwarder that reads from the SQL outbox table and publishes to AMQP
func NewOutboxForwarder(
	sqlSubscriber *watermillsql.Subscriber,
	amqpPublisher message.Publisher,
	logger watermill.LoggerAdapter,
) (*forwarder.Forwarder, error) {
	return forwarder.NewForwarder(
		sqlSubscriber,
		amqpPublisher,
		logger,
		forwarder.Config{
			ForwarderTopic: "events_to_forward",
			Middlewares:    []message.HandlerMiddleware{},
		},
	)
}

// NewSQLOutboxSubscriber creates a subscriber that reads from the outbox table
func NewSQLOutboxSubscriber(db *sql.DB, logger watermill.LoggerAdapter) (*watermillsql.Subscriber, error) {
	return watermillsql.NewSubscriber(
		db,
		watermillsql.SubscriberConfig{
			SchemaAdapter:    watermillsql.DefaultPostgreSQLSchema{},
			OffsetsAdapter:   watermillsql.DefaultPostgreSQLOffsetsAdapter{},
			InitializeSchema: false, // Prod-grade: disabled
		},
		logger,
	)
}

// NewSQLInboxSubscriber creates a subscriber that reads from the inbox table
func NewSQLInboxSubscriber(db *sql.DB, logger watermill.LoggerAdapter) (*watermillsql.Subscriber, error) {
	return watermillsql.NewSubscriber(
		db,
		watermillsql.SubscriberConfig{
			SchemaAdapter:    watermillsql.DefaultPostgreSQLSchema{},
			OffsetsAdapter:   watermillsql.DefaultPostgreSQLOffsetsAdapter{},
			InitializeSchema: false, // Prod-grade: disabled
		},
		logger,
	)
}
