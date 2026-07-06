package handler

import (
	"context"

	"github.com/f0bima/go-order-starter/internal/feature/order/delivery/http/dto"
	"github.com/f0bima/go-order-starter/internal/feature/order/delivery/http/response"
	"github.com/f0bima/go-order-starter/internal/feature/order/domain"
	"github.com/gin-gonic/gin"
)

// OrderUseCase defines the use case interface for order handling.
type OrderUseCase interface {
	CreateOrder(ctx context.Context, customerID string, amount float64) (*domain.Order, error)
	GetCustomerOrders(ctx context.Context, customerID string) ([]domain.OrderWithUser, error)
}

type OrderHandler struct {
	useCase OrderUseCase
}

// NewOrderHandler creates a new instance of OrderHandler
func NewOrderHandler(useCase OrderUseCase) *OrderHandler {
	return &OrderHandler{useCase: useCase}
}

// CreateOrder @Summary Create a new order
// @Description Create a new order for the authenticated user
// @Tags order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateOrderRequest true "Order details"
// @Success 201 {object} response.SuccessResponse{data=dto.OrderResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	customerID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "UNAUTHORIZED", "unauthorized")
		return
	}

	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	order, err := h.useCase.CreateOrder(c.Request.Context(), customerID.(string), req.Amount)
	if err != nil {
		response.InternalServerError(c, "INTERNAL_ERROR", err.Error())
		return
	}

	response.Created(c, dto.FromDomainOrder(order))
}

// GetMyOrders @Summary Get user's orders
// @Description Retrieve a list of orders created by the authenticated user
// @Tags order
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=[]dto.OrderResponse}
// @Failure 401 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /orders [get]
func (h *OrderHandler) GetMyOrders(c *gin.Context) {
	customerID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "UNAUTHORIZED", "unauthorized")
		return
	}

	orders, err := h.useCase.GetCustomerOrders(c.Request.Context(), customerID.(string))
	if err != nil {
		response.InternalServerError(c, "INTERNAL_ERROR", err.Error())
		return
	}

	response.OK(c, dto.FromDomainOrders(orders))
}
