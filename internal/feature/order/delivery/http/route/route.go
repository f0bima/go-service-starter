package route

import (
	"log"

	"github.com/MicahParks/keyfunc/v2"
	"github.com/f0bima/go-order-starter/internal/feature/order/delivery/http/handler"
	"github.com/f0bima/go-order-starter/internal/feature/order/delivery/http/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up order endpoints.
func RegisterRoutes(router *gin.Engine, jwks *keyfunc.JWKS, orderHandler *handler.OrderHandler) {
	authGroup := router.Group("/")
	if jwks != nil {
		authGroup.Use(middleware.Auth(jwks))
	} else {
		log.Println("WARNING: Running without actual JWT verification due to missing JWKS")
		authGroup.Use(func(c *gin.Context) {
			c.Set("user_id", "dummy-user-123")
			c.Next()
		})
	}

	authGroup.POST("/orders", orderHandler.CreateOrder)
	authGroup.GET("/orders", orderHandler.GetMyOrders)
}
