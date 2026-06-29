package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/f0bima/go-order-starter/internal/feature/order/domain"
)

type SagaHandler struct {
	orderRepo domain.OrderRepository
}

func NewSagaHandler(orderRepo domain.OrderRepository) *SagaHandler {
	return &SagaHandler{
		orderRepo: orderRepo,
	}
}

func (h *SagaHandler) HandlePaymentFailed(msg *message.Message) error {
	var event domain.PaymentFailedEvent
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return fmt.Errorf("failed to unmarshal payment failed event: %w", err)
	}

	log.Printf("[SAGA] Received PaymentFailedEvent for OrderID: %s, Reason: %s", event.OrderID, event.Reason)

	// Compensate: Set order status to CANCELED
	if err := h.orderRepo.UpdateOrderStatus(context.Background(), event.OrderID, domain.OrderStatusCanceled); err != nil {
		return fmt.Errorf("failed to update order status to CANCELED: %w", err)
	}

	log.Printf("[SAGA] Order %s compensated successfully", event.OrderID)
	return nil
}
