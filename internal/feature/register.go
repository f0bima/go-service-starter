package feature

import (
	"context"
	"log"
	"time"

	"github.com/MicahParks/keyfunc/v2"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/f0bima/go-order-starter/internal/feature/order/delivery/http/handler"
	"github.com/f0bima/go-order-starter/internal/feature/order/delivery/http/route"
	orderMsg "github.com/f0bima/go-order-starter/internal/feature/order/delivery/messaging"
	"github.com/f0bima/go-order-starter/internal/feature/order/infrastructure/repository"
	"github.com/f0bima/go-order-starter/internal/feature/order/usecase"
	"github.com/f0bima/go-order-starter/internal/infrastructure/config"
	"github.com/f0bima/go-order-starter/internal/infrastructure/database"
	"github.com/f0bima/go-order-starter/internal/infrastructure/event"
	"github.com/gin-gonic/gin"
)

// Register wires up all order dependencies and registers routes.
func Register(router *gin.Engine) {
	// 1. Load config
	cfg := config.LoadConfig()

	// 2. Init JWKS from Auth Service
	jwks, err := keyfunc.Get(cfg.AuthJWKSURL, keyfunc.Options{
		RefreshInterval: time.Hour,
	})
	if err != nil {
		log.Printf("WARNING: Failed to get JWKS from %s. Error: %v", cfg.AuthJWKSURL, err)
		jwks = nil
	}

	// 3. Init Database
	db := database.NewPostgresDB(cfg)
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}

	// 4. Init Watermill Components
	logger := watermill.NewStdLogger(false, false)
	amqpURI := "amqp://guest:guest@localhost:5672/"

	amqpPublisher, err := event.NewAMQPPublisher(amqpURI, logger)
	if err != nil {
		log.Fatalf("failed to init AMQP publisher: %v", err)
	}

	amqpSubscriber, err := event.NewAMQPSubscriber(amqpURI, logger)
	if err != nil {
		log.Fatalf("failed to init AMQP subscriber: %v", err)
	}

	sqlPublisher, err := event.NewSQLOutboxPublisher(sqlDB, logger)
	if err != nil {
		log.Fatalf("failed to init SQL Outbox publisher: %v", err)
	}

	sqlSubscriber, err := event.NewSQLOutboxSubscriber(sqlDB, logger)
	if err != nil {
		log.Fatalf("failed to init SQL Outbox subscriber: %v", err)
	}

	outboxForwarder, err := event.NewOutboxForwarder(sqlSubscriber, amqpPublisher, logger)
	if err != nil {
		log.Fatalf("failed to init outbox forwarder: %v", err)
	}

	// 5. Initialize Repository Layer
	orderRepo := repository.NewPostgresOrderRepository(db, sqlPublisher)
	projRepo := repository.NewPostgresProjectionRepository(db)

	// 6. Initialize UseCase Layer
	orderUC := usecase.NewOrderUseCase(orderRepo)

	// 7. Initialize Delivery Layer
	orderHandler := handler.NewOrderHandler(orderUC)
	sagaHandler := orderMsg.NewSagaHandler(orderRepo)
	projHandler := orderMsg.NewCQRSHandler(db, projRepo)

	// 8. Setup Watermill Router for Saga and CQRS Consumers
	watermillRouter, err := message.NewRouter(message.RouterConfig{}, logger)
	if err != nil {
		log.Fatalf("failed to create watermill router: %v", err)
	}

	// Saga handler
	watermillRouter.AddNoPublisherHandler(
		"saga_payment_failed",
		"payment.failed",
		amqpSubscriber,
		sagaHandler.HandlePaymentFailed,
	)

	// Idempotent Consumer: AMQP -> CQRS Handler (Directly, bypassing SQL Inbox staging table)
	watermillRouter.AddNoPublisherHandler(
		"cqrs_user_created",
		"user.created", // From AMQP directly
		amqpSubscriber,
		projHandler.HandleUserCreated,
	)

	// 9. Register HTTP routes
	route.RegisterRoutes(router, jwks, orderHandler)

	// 10. Run background workers
	go func() {
		log.Println("Starting Outbox Forwarder...")
		if err := outboxForwarder.Run(context.Background()); err != nil {
			log.Fatalf("outbox forwarder error: %v", err)
		}
	}()

	go func() {
		log.Println("Starting Watermill Router (Saga & CQRS Consumers)...")
		if err := watermillRouter.Run(context.Background()); err != nil {
			log.Fatalf("watermill router error: %v", err)
		}
	}()
}
