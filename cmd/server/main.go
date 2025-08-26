package main

import (
	"log"
	"path/filepath"
	"runtime"

	"abt-analytics-dashboard/internal/controllers"
	"abt-analytics-dashboard/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Initialize the SaleService - our in-memory "database"
	saleService := &services.SaleService{}

	// 2. Get the absolute path to the project root
	// This gets the directory where main.go is located (cmd/server)
	_, currentFile, _, _ := runtime.Caller(0)
	currentDir := filepath.Dir(currentFile)
	// Go up two levels: from cmd/server to project root
	projectRoot := filepath.Dir(filepath.Dir(currentDir))

	// 3. Get the path to the data file
	dataFilePath := filepath.Join(projectRoot, "data", "sample_sales.csv")
	log.Printf("Looking for data file at: %s", dataFilePath)

	// 4. Load the data from CSV into memory
	log.Println("Loading sales data...")
	err := saleService.LoadSalesData(dataFilePath)
	if err != nil {
		log.Fatalf("Fatal error during data loading: %v", err)
	}
	log.Println("Data loaded successfully!")

	// 5. Initialize the Gin router
	router := gin.Default()

	// 6. Add CORS middleware to allow requests from our frontend
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Next()
	})

	// 7. Initialize controllers and inject the service
	analyticsController := controllers.NewAnalyticsController(saleService)

	// 8. Define API routes
	api := router.Group("/api")
	{
		api.GET("/revenue/country", analyticsController.GetCountryRevenue)
		api.GET("/products/top", analyticsController.GetTopProducts)
		api.GET("/sales/monthly", analyticsController.GetMonthlySales)
		api.GET("/regions/top", analyticsController.GetTopRegions)
		api.GET("/dashboard", analyticsController.GetDashboardData) // New consolidated endpoint
	}

	// 9. Get the absolute path to the frontend directory
	frontendPath := filepath.Join(projectRoot, "frontend")
	log.Printf("Serving frontend from: %s", frontendPath)

	// Serve static files (CSS, JS, images)
	router.Static("/static", frontendPath)

	// Serve the main HTML file for all other routes (SPA support)
	router.NoRoute(func(c *gin.Context) {
		c.File(filepath.Join(frontendPath, "index.html"))
	})

	// 10. Enhanced health check using the controller
	router.GET("/health", analyticsController.HealthCheck)

	// 11. Start the server
	log.Println("ABT Analytics Dashboard server starting on :8080")
	log.Println("Access the dashboard at: http://localhost:8080")
	log.Println("API documentation available at: http://localhost:8080/health")

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
