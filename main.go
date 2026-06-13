    package main

    import (

        "github.com/Abhin-Krishna-MP/ecommerce-backend/controllers"
        "github.com/Abhin-Krishna-MP/ecommerce-backend/database"
        "github.com/Abhin-Krishna-MP/ecommerce-backend/middleware"
        "github.com/gin-gonic/gin"
    )



    func main() {
        database.InitDB()
        r := gin.Default()
        // --- Public Routes ---

        r.POST("/signup", controllers.Signup)
        r.POST("/login", controllers.Login)
        r.GET("/products", controllers.GetProducts)       // Anyone can view products
        r.GET("/products/:id", controllers.GetProductByID)

        // --- Protected Routes (User) ---
        // User must be logged in to access Cart
        userGroup := r.Group("/")
        userGroup.Use(middleware.AuthMiddleware())
        {   
            userGroup.POST("/cart", controllers.AddToCart)
            userGroup.GET("/cart", controllers.GetCart)
            userGroup.POST("/orders", controllers.CreateOrder)
        }

        // --- Protected Routes (Admin) ---
        // User must be logged in AND have role="admin" to change products
        adminGroup := r.Group("/admin")
        adminGroup.Use(middleware.AuthMiddleware(), middleware.RequireAdmin()) 
        {
            adminGroup.POST("/products", controllers.CreateProduct)
            adminGroup.PUT("/products/:id", controllers.UpdateProduct)
            adminGroup.DELETE("/products/:id", controllers.DeleteProduct)
        }
        r.Run(":8080")
    }
