package main

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Product struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"` // cents
	Currency    string `json:"currency"`
	Inventory   int    `json:"inventory"`
	Category    string `json:"category"`
	ImageURL    string `json:"imageUrl,omitempty"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

var (
	products = make(map[string]Product)
	mu       sync.RWMutex
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3002"
	}

	// Seed some products
	seedProducts()

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		mu.RLock()
		count := len(products)
		mu.RUnlock()
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "products", "productCount": count})
	})

	r.GET("/", listProducts)
	r.GET("/:id", getProduct)
	r.POST("/", createProduct)
	r.PUT("/:id", updateProduct)
	r.DELETE("/:id", deleteProduct)

	r.Run(":" + port)
}

func seedProducts() {
	seeds := []Product{
		{Name: "Wireless Headphones", Description: "Premium noise-canceling headphones", Price: 29999, Category: "electronics", Inventory: 50},
		{Name: "Coffee Maker", Description: "12-cup programmable coffee maker", Price: 7999, Category: "kitchen", Inventory: 30},
		{Name: "Running Shoes", Description: "Lightweight performance running shoes", Price: 12999, Category: "sports", Inventory: 100},
	}
	for _, p := range seeds {
		p.ID = uuid.New().String()
		p.Currency = "USD"
		p.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		p.UpdatedAt = p.CreatedAt
		products[p.ID] = p
	}
}

func listProducts(c *gin.Context) {
	query := strings.ToLower(c.Query("query"))
	category := c.Query("category")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	mu.RLock()
	defer mu.RUnlock()

	var results []Product
	for _, p := range products {
		if category != "" && p.Category != category {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(p.Name), query) {
			continue
		}
		results = append(results, p)
	}

	// Pagination
	if offset > len(results) {
		results = []Product{}
	} else {
		end := offset + limit
		if end > len(results) {
			end = len(results)
		}
		results = results[offset:end]
	}

	c.JSON(http.StatusOK, gin.H{"products": results, "total": len(results)})
}

func getProduct(c *gin.Context) {
	id := c.Param("id")
	mu.RLock()
	p, ok := products[id]
	mu.RUnlock()

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}
	c.JSON(http.StatusOK, p)
}

func createProduct(c *gin.Context) {
	var p Product
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p.ID = uuid.New().String()
	p.Currency = "USD"
	p.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	p.UpdatedAt = p.CreatedAt

	mu.Lock()
	products[p.ID] = p
	mu.Unlock()

	c.JSON(http.StatusCreated, p)
}

func updateProduct(c *gin.Context) {
	id := c.Param("id")
	mu.Lock()
	defer mu.Unlock()

	p, ok := products[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	var update Product
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if update.Name != "" {
		p.Name = update.Name
	}
	if update.Description != "" {
		p.Description = update.Description
	}
	if update.Price > 0 {
		p.Price = update.Price
	}
	if update.Inventory >= 0 {
		p.Inventory = update.Inventory
	}
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	products[id] = p

	c.JSON(http.StatusOK, p)
}

func deleteProduct(c *gin.Context) {
	id := c.Param("id")
	mu.Lock()
	defer mu.Unlock()

	if _, ok := products[id]; !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}
	delete(products, id)
	c.JSON(http.StatusOK, gin.H{"deleted": id})
}
