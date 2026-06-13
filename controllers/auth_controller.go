package controllers

import (
	"net/http"
	"github.com/Abhin-Krishna-MP/ecommerce-backend/database" // Import the new DB package
	"github.com/Abhin-Krishna-MP/ecommerce-backend/models"
	"github.com/Abhin-Krishna-MP/ecommerce-backend/services"
	"github.com/gin-gonic/gin"
)

// Struct to define what the JSON body looks like
type AuthInput struct {
	Email    string `json:"email" binding:"required,email"`	
	Password string `json:"password" binding:"required"`
}

// POST /signup
func Signup(c *gin.Context) {
	var input AuthInput 

	// 1. Bind JSON to struct
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. Create User instance
	user1 := models.User{
		Email: input.Email,
	}

	// 3. Hash Password (using the method from your user.go)
	if err := user1.HashPassword(input.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// 4. Save to DB
	// Note: We check if email already exists
	if err := database.DB.Create(&user1).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User already exists or database error"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
}

// POST /login
func Login(c *gin.Context) {
	var input AuthInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	service := services.AuthService{
		DB: database.DB,
	}

	token, err := service.Login(input.Email, input.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}