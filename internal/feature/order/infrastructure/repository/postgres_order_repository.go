package repository

import (
	"context"
	"encoding/json"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	watermillsql "github.com/ThreeDotsLabs/watermill-sql/v3/pkg/sql"
	"github.com/f0bima/go-order-starter/internal/feature/order/domain"
	"gorm.io/gorm"
)

type postgresOrderRepository struct {
	db        *gorm.DB
	publisher *watermillsql.Publisher
}

func NewPostgresOrderRepository(db *gorm.DB, publisher *watermillsql.Publisher) domain.OrderRepository {
	return &postgresOrderRepository{
		db:        db,
		publisher: publisher,
	}
}

func (r *postgresOrderRepository) CreateOrder(ctx context.Context, order *domain.Order) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		event := domain.OrderCreatedEvent{
			OrderID:    order.ID,
			CustomerID: order.CustomerID,
			Amount:     order.Amount,
		}
		payload, err := json.Marshal(event)
		if err != nil {
			return err
		}

		msg := message.NewMessage(watermill.NewUUID(), payload)

		err = r.publisher.Publish("order.created", msg)
		if err != nil {
			return err
		}

		return nil
	})
}

func (r *postgresOrderRepository) UpdateOrderStatus(ctx context.Context, orderID string, status domain.OrderStatus) error {
	return r.db.WithContext(ctx).Model(&domain.Order{}).Where("id = ?", orderID).Update("status", status).Error
}

func (r *postgresOrderRepository) GetOrdersByCustomer(ctx context.Context, customerID string) ([]domain.OrderWithUser, error) {
	var results []domain.OrderWithUser

	err := r.db.WithContext(ctx).
		Table("orders").
		Select("orders.*, user_views.name as customer_name, user_views.email as customer_email").
		Joins("left join user_views on user_views.id = orders.customer_id").
		Where("orders.customer_id = ?", customerID).
		Scan(&results).Error

	return results, err
}
