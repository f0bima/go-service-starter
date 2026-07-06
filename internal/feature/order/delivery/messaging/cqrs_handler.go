package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/f0bima/go-core/telemetry"
	"github.com/f0bima/go-order-starter/internal/feature/order/domain"
	internaltelemetry "github.com/f0bima/go-order-starter/internal/infrastructure/telemetry"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

type CQRSHandler struct {
	db       *gorm.DB
	projRepo domain.ProjectionRepository
}

func NewCQRSHandler(db *gorm.DB, projRepo domain.ProjectionRepository) *CQRSHandler {
	return &CQRSHandler{
		db:       db,
		projRepo: projRepo,
	}
}

func (h *CQRSHandler) HandleUserCreated(msg *message.Message) error {
	// Extract OpenTelemetry trace context from message metadata
	ctx := telemetry.ExtractWatermillContext(context.Background(), msg)
	tracer := otel.Tracer("order-service")
	ctx, span := tracer.Start(ctx, "CQRSHandler.HandleUserCreated", trace.WithSpanKind(trace.SpanKindConsumer))
	defer span.End()

	var event domain.UserCreatedEvent
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to unmarshal user created event: %w", err)
	}

	internaltelemetry.LogWithTrace(ctx, fmt.Sprintf("[CQRS] Received UserCreatedEvent for ID: %s", event.ID))

	// Begin Idempotent Consumer Transaction
	return h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Check Inbox (Deduplication)
		var count int64
		err := tx.Table("inbox_events").
			Where("message_id = ? AND consumer_name = ?", msg.UUID, "cqrs_user_created").
			Count(&count).Error
		if err != nil {
			return err
		}
		if count > 0 {
			internaltelemetry.LogWithTrace(ctx, fmt.Sprintf("[CQRS] Message %s already processed. Skipping.", msg.UUID))
			return nil // Ack message silently
		}

		// 2. Process Business Logic
		userView := &domain.UserView{
			ID:        event.ID,
			Email:     event.Email,
			Name:      event.Name,
			CreatedAt: event.CreatedAt,
			UpdatedAt: time.Now(),
		}

		// Because UpsertUserView uses db.Save, we need to bypass repo or ensure repo uses tx.
		// For simplicity, execute the save within this transaction directly
		if err := tx.Save(userView).Error; err != nil {
			span.RecordError(err)
			return fmt.Errorf("failed to upsert user view: %w", err)
		}

		// 3. Mark as processed in Inbox
		inboxEntry := map[string]interface{}{
			"message_id":    msg.UUID,
			"consumer_name": "cqrs_user_created",
			"processed_at":  time.Now(),
		}
		if err := tx.Table("inbox_events").Create(inboxEntry).Error; err != nil {
			return err
		}

		internaltelemetry.LogWithTrace(ctx, fmt.Sprintf("[CQRS] Successfully updated UserView projection for ID: %s", event.ID))
		return nil
	})
}
