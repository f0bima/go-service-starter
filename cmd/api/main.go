package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/f0bima/go-core/config"
	"github.com/f0bima/go-core/database"
	"github.com/f0bima/go-core/event"
	"github.com/f0bima/go-core/middleware"
	orderHTTP "github.com/f0bima/go-order-starter/internal/feature/order/delivery/http"
	orderMsg "github.com/f0bima/go-order-starter/internal/feature/order/delivery/messaging"
	"github.com/f0bima/go-order-starter/internal/feature/order/infrastructure/repository"
	"github.com/f0bima/go-order-starter/internal/feature/order/usecase"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func main() {
	// 1. Load config
	cfg := config.LoadConfig()

	// 2. Init Database
	db := database.NewPostgresDB(cfg)
	// Database schemas are managed via golang-migrate in db/migrations
	
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}

	// 3. Init Watermill Components
	logger := watermill.NewStdLogger(true, true)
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

	// 4. Initialize Repository Layer
	orderRepo := repository.NewPostgresOrderRepository(db, sqlPublisher)
	projRepo := repository.NewPostgresProjectionRepository(db)
	
	// 5. Initialize UseCase Layer
	orderUC := usecase.NewOrderUseCase(orderRepo)

	// 6. Initialize Delivery Layer
	orderHandler := orderHTTP.NewOrderHandler(orderUC)
	sagaHandler := orderMsg.NewSagaHandler(orderRepo)
	projHandler := orderMsg.NewCQRSHandler(projRepo)

	// 7. Setup Watermill Router for Saga and CQRS Consumers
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

	// Projection CQRS handler
	watermillRouter.AddNoPublisherHandler(
		"cqrs_user_created",
		"user.created",
		amqpSubscriber,
		projHandler.HandleUserCreated,
	)

	// 8. Setup Auth Middleware
	pubKeyPath := "../auth/keys/public.pem"
	pubBytes, err := os.ReadFile(pubKeyPath)
	if err != nil {
		log.Printf("WARNING: could not read public key from %s, using dummy key for build. err: %v", pubKeyPath, err)
	}
	pubKey, _ := jwt.ParseRSAPublicKeyFromPEM(pubBytes)

	// 9. Setup HTTP Router
	router := gin.Default()
	
	authGroup := router.Group("/")
	if pubKey != nil {
		authGroup.Use(middleware.Auth(pubKey))
	} else {
		log.Println("WARNING: Running without actual JWT verification due to missing public.pem")
		authGroup.Use(func(c *gin.Context) {
			c.Set("user_id", "dummy-user-123")
			c.Next()
		})
	}
	
	authGroup.POST("/orders", orderHandler.CreateOrder)
	authGroup.GET("/orders", orderHandler.GetMyOrders)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// 10. Run everything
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

	go func() {
		log.Println("Starting HTTP Server on :8080...")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	watermillRouter.Close()
	log.Println("Server exiting")
}
