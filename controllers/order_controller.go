// controllers/order_controller.go
package controllers

import (
	"net/http"
	"strings"
	"github.com/Abhin-Krishna-MP/ecommerce-backend/database"
	"github.com/Abhin-Krishna-MP/ecommerce-backend/services"
	"github.com/gin-gonic/gin"
)

// OrderItemInput represents one item in the posted order
type OrderItemInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=1"`
}

// OrderCreateInput is the body for creating an order
type OrderCreateInput struct {
	Items []OrderItemInput `json:"items" binding:"required,dive"`
	// optionally you can accept shipping info, etc.
}

// POST /orders
func CreateOrder(c *gin.Context) {
	// get user_id from the middleware (assuming middleware sets it)
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		JSONError(c, http.StatusUnauthorized, "user not found in context")
		return
	}
	userID := uint(userIDRaw.(float64))

	var input OrderCreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		JSONError(c, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	service := services.OrderService{
	DB: database.DB,
}

var items []services.OrderItemInput

for _, it := range input.Items {
	items = append(items, services.OrderItemInput{
		ProductID: it.ProductID,
		Quantity:  it.Quantity,
	})
}

err := service.CreateOrder(userID, items)
	if err != nil {
		// if your error text includes "out of stock", convert to 400
		if strings.Contains(err.Error(), "out of stock") {
			JSONError(c, http.StatusBadRequest, err.Error())
			return
		}
		JSONError(c, http.StatusInternalServerError, "failed to create order: "+err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "order created"})
}

// Helper function to send consistent JSON error responses
func JSONError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"error": message,
	})
}
