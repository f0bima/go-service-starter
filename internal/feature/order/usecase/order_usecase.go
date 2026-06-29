package usecase

import (
	"context"
	"time"

	"github.com/f0bima/go-order-starter/internal/feature/order/domain"
	"github.com/google/uuid"
)

type OrderUseCase interface {
	CreateOrder(ctx context.Context, customerID string, amount float64) (*domain.Order, error)
	GetCustomerOrders(ctx context.Context, customerID string) ([]domain.OrderWithUser, error)
}

type orderUseCase struct {
	orderRepo domain.OrderRepository
}

func NewOrderUseCase(orderRepo domain.OrderRepository) OrderUseCase {
	return &orderUseCase{
		orderRepo: orderRepo,
	}
}

func (u *orderUseCase) CreateOrder(ctx context.Context, customerID string, amount float64) (*domain.Order, error) {
	order := &domain.Order{
		ID:         uuid.New().String(),
		CustomerID: customerID,
		Amount:     amount,
		Status:     domain.OrderStatusPending,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := u.orderRepo.CreateOrder(ctx, order); err != nil {
		return nil, err
	}

	return order, nil
}

func (u *orderUseCase) GetCustomerOrders(ctx context.Context, customerID string) ([]domain.OrderWithUser, error) {
	return u.orderRepo.GetOrdersByCustomer(ctx, customerID)
}
