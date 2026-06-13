package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Abhin-Krishna-MP/ecommerce-backend/database"
	"github.com/Abhin-Krishna-MP/ecommerce-backend/models"
	"github.com/gin-gonic/gin"
)

// GET /products?page=1&limit=10&sort=price_asc&search=phone
func GetProducts(c *gin.Context) {
    db := database.DB

    // parse query params
    pageStr := c.DefaultQuery("page", "1")
    limitStr := c.DefaultQuery("limit", "10")
    sort := c.DefaultQuery("sort", "created_desc")
    search := c.Query("search")

    page, _ := strconv.Atoi(pageStr)
    limit, _ := strconv.Atoi(limitStr)
    if page < 1 {
        page = 1
    }
    if limit < 1 || limit > 100 {
        limit = 10
    }
    offset := (page - 1) * limit

    var products []models.Product
    query := db.Model(&models.Product{})

    if search != "" {
        // simple search on name/description
        like := "%" + strings.ToLower(search) + "%"
        query = query.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", like, like)
    }

    // sorting
    switch sort {
    case "price_asc":
        query = query.Order("price ASC")
    case "price_desc":
        query = query.Order("price DESC")
    case "name_asc":
        query = query.Order("name ASC")
    case "name_desc":
        query = query.Order("name DESC")
    default:
        query = query.Order("created_at DESC")
    }

    var total int64
    if err := query.Count(&total).Error; err != nil {
        JSONError(c, http.StatusInternalServerError, "failed to count products")
        return
    }

    if err := query.Offset(offset).Limit(limit).Find(&products).Error; err != nil {
        JSONError(c, http.StatusInternalServerError, "failed to fetch products")
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "ok": true,
        "data": products,
        "meta": gin.H{
            "page":  page,
            "limit": limit,
            "total": total,
        },
    })
}


// GET /products/:id
func GetProductByID(c *gin.Context) {
    id := c.Param("id")
    var product models.Product
    
    if err := database.DB.First(&product, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
        return
    }   
    c.JSON(http.StatusOK, product)
}

// POST /products (Admin Only)
func CreateProduct(c *gin.Context) {
    var newProduct models.Product

    if err := c.ShouldBindJSON(&newProduct); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    result := database.DB.Create(&newProduct)
    if result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, newProduct)
}

// PUT /products/:id (Admin Only)
func UpdateProduct(c *gin.Context) {
    id := c.Param("id")
    var product models.Product
    
    // Check if product exists
    if err := database.DB.First(&product, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
        return
    }

    // Bind new data
    var updatedData models.Product
    if err := c.ShouldBindJSON(&updatedData); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Update
    database.DB.Model(&product).Updates(updatedData)
    c.JSON(http.StatusOK, product)
}

// DELETE /products/:id (Admin Only)
func DeleteProduct(c *gin.Context) {
    id := c.Param("id")
    var product models.Product
    
    if err := database.DB.First(&product, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
        return
    }

    database.DB.Delete(&product)
    c.JSON(http.StatusOK, gin.H{"message": "Product deleted"})
}