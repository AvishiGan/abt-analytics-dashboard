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

	// 2. Get the absolute path to the data file
	_, currentFile, _, _ := runtime.Caller(0)
	projectRoot := filepath.Dir(filepath.Dir(currentFile))
	dataFilePath := filepath.Join(projectRoot, "data", "sales.csv")

	// 3. Load the data from CSV into memory
	log.Println("Loading sales data...")
	err := saleService.LoadSalesData(dataFilePath)
	if err != nil {
		log.Fatalf("Fatal error during data loading: %v", err)
	}
	log.Println("Data loaded successfully!")

	// 4. Initialize the Gin router
	router := gin.Default()

	// 5. Add CORS middleware to allow requests from our frontend
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		c.Next()
	})

	// 6. Initialize controllers and inject the service
	analyticsController := controllers.NewAnalyticsController(saleService)

	// 7. Define API routes
	api := router.Group("/api")
	{
		api.GET("/revenue/country", analyticsController.GetCountryRevenue)
		api.GET("/products/top", analyticsController.GetTopProducts)
		api.GET("/sales/monthly", analyticsController.GetMonthlySales)
		api.GET("/regions/top", analyticsController.GetTopRegions)
	}

	// 8. Get the absolute path to the frontend directory
	frontendPath := filepath.Join(projectRoot, "frontend")

	// Serve static files (CSS, JS, images)
	router.Static("/static", frontendPath)

	// Serve the main HTML file for all other routes (SPA support)
	router.NoRoute(func(c *gin.Context) {
		c.File(filepath.Join(frontendPath, "index.html"))
	})

	// 9. Basic health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "records_loaded": len(saleService.Sales)})
	})

	// 10. Start the server
	log.Println("ABT Analytics Dashboard server starting on :8080")
	log.Printf("Frontend path: %s", frontendPath)
	log.Println("Access the dashboard at: http://localhost:8080")

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
