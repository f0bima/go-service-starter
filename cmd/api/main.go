package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	openapiui "github.com/PeterTakahashi/gin-openapi/openapiui"
	"github.com/f0bima/go-order-starter/internal/feature"
	"github.com/f0bima/go-order-starter/internal/feature/order/delivery/http/middleware"
	"github.com/f0bima/go-order-starter/internal/infrastructure/config"
	"github.com/f0bima/go-order-starter/internal/infrastructure/telemetry"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

// @title           Order API
// @version         1.0
// @description     This is an order service API.
// @host      localhost:8081
// @BasePath  /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	cfg := config.LoadConfig()

	// Initialize Telemetry and Logger
	telemetry.InitLogger(cfg.ServiceName)
	ctx := context.Background()
	shutdownTelemetry, err := telemetry.InitTelemetry(ctx, cfg.ServiceName)
	if err != nil {
		log.Printf("Failed to initialize telemetry: %v", err)
	}
	defer func() {
		if shutdownTelemetry != nil {
			_ = shutdownTelemetry(ctx)
		}
	}()

	// Setup router
	router := gin.New()

	// Add middlewares (CORS, RequestID, OTel, etc.)
	router.Use(otelgin.Middleware(cfg.ServiceName))
	router.Use(middleware.TraceHeader())
	router.Use(middleware.RequestID())
	router.Use(middleware.Logging())
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())

	// Metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Register order module (wiring dependencies, handlers, routes)
	feature.Register(router)

	// Serve API docs at /docs
	router.GET("/docs/*any", openapiui.WrapHandler(openapiui.Config{
		SpecURL:      "/docs/openapi.json",
		SpecFilePath: "./docs/swagger.json",
		Title:        "Order API Docs",
		Theme:        "light",
	}))

	// Ping endpoint
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Printf("Starting HTTP Server on :%s...\n", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}
