package dto

import "github.com/f0bima/go-order-starter/internal/feature/order/domain"

type CreateOrderRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type OrderResponse struct {
	ID            string  `json:"id"`
	CustomerID    string  `json:"customer_id"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	CustomerName  string  `json:"customer_name,omitempty"`
	CustomerEmail string  `json:"customer_email,omitempty"`
}

func FromDomainOrder(order *domain.Order) OrderResponse {
	return OrderResponse{
		ID:         order.ID,
		CustomerID: order.CustomerID,
		Amount:     order.Amount,
		Status:     string(order.Status),
	}
}

func FromDomainOrderWithUser(order domain.OrderWithUser) OrderResponse {
	return OrderResponse{
		ID:            order.ID,
		CustomerID:    order.CustomerID,
		Amount:        order.Amount,
		Status:        string(order.Status),
		CustomerName:  order.CustomerName,
		CustomerEmail: order.CustomerEmail,
	}
}

func FromDomainOrders(orders []domain.OrderWithUser) []OrderResponse {
	resp := []OrderResponse{}
	for _, o := range orders {
		resp = append(resp, FromDomainOrderWithUser(o))
	}
	return resp
}
