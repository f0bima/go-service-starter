package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/f0bima/go-order-starter/internal/feature/order/domain"
)

type CQRSHandler struct {
	projRepo domain.ProjectionRepository
}

func NewCQRSHandler(projRepo domain.ProjectionRepository) *CQRSHandler {
	return &CQRSHandler{
		projRepo: projRepo,
	}
}

func (h *CQRSHandler) HandleUserCreated(msg *message.Message) error {
	var event domain.UserCreatedEvent
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return fmt.Errorf("failed to unmarshal user created event: %w", err)
	}

	log.Printf("[CQRS] Received UserCreatedEvent for ID: %s. Updating projection...", event.ID)

	userView := &domain.UserView{
		ID:        event.ID,
		Email:     event.Email,
		Name:      event.Name,
		CreatedAt: event.CreatedAt,
		UpdatedAt: time.Now(),
	}

	if err := h.projRepo.UpsertUserView(context.Background(), userView); err != nil {
		return fmt.Errorf("failed to upsert user view: %w", err)
	}

	log.Printf("[CQRS] Successfully updated UserView projection for ID: %s", event.ID)
	return nil
}
