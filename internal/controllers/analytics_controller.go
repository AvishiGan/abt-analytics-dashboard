package controllers

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"abt-analytics-dashboard/internal/models"
	"abt-analytics-dashboard/internal/services"

	"github.com/gin-gonic/gin"
)

// AnalyticsController handles all HTTP requests for analytics.
type AnalyticsController struct {
	SaleService *services.SaleService
}

// NewAnalyticsController creates a new controller with the injected service.
func NewAnalyticsController(saleService *services.SaleService) *AnalyticsController {
	if saleService == nil {
		log.Fatal("SaleService cannot be nil")
	}
	return &AnalyticsController{SaleService: saleService}
}

// logRequest logs incoming API requests with timing
func (ctrl *AnalyticsController) logRequest(c *gin.Context, startTime time.Time) {
	duration := time.Since(startTime)
	log.Printf("[API] %s %s - %d - %v", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), duration)
}

// sendErrorResponse sends a structured error response
func (ctrl *AnalyticsController) sendErrorResponse(c *gin.Context, statusCode int, message string, details string) {
	errorResponse := models.ErrorResponse{
		Code:    statusCode,
		Message: message,
		Details: details,
	}
	
	log.Printf("[ERROR] %s %s - %d: %s - %s", 
		c.Request.Method, c.Request.URL.Path, statusCode, message, details)
	
	c.JSON(statusCode, errorResponse)
}

// validateLimitParam validates and parses limit parameter
func (ctrl *AnalyticsController) validateLimitParam(c *gin.Context, defaultValue int) (int, error) {
	limitStr := c.Query("limit")
	if limitStr == "" {
		return defaultValue, nil
	}
	
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		return 0, err
	}
	
	if limit <= 0 || limit > 1000 {
		return 0, strconv.ErrRange
	}
	
	return limit, nil
}

// GetCountryRevenue handles GET /api/revenue/country
func (ctrl *AnalyticsController) GetCountryRevenue(c *gin.Context) {
	startTime := time.Now()
	defer ctrl.logRequest(c, startTime)

	// Validate query parameters
	limit, err := ctrl.validateLimitParam(c, 1000) // Default to all results
	if err != nil {
		ctrl.sendErrorResponse(c, http.StatusBadRequest, 
			"Invalid limit parameter", "Limit must be a positive integer between 1 and 1000")
		return
	}

	// Get data from service
	summary, err := ctrl.SaleService.GetCountryRevenue()
	if err != nil {
		ctrl.sendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve country revenue data", err.Error())
		return
	}

	// Apply limit if specified
	if limit > 0 && limit < len(summary) {
		summary = summary[:limit]
	}

	// Send success response
	response := models.NewSuccessResponse(summary, "Country revenue data retrieved successfully")
	c.JSON(http.StatusOK, response)
}

// GetTopProducts handles GET /api/products/top
func (ctrl *AnalyticsController) GetTopProducts(c *gin.Context) {
	startTime := time.Now()
	defer ctrl.logRequest(c, startTime)

	// Validate query parameters
	limit, err := ctrl.validateLimitParam(c, 20) // Default to top 20
	if err != nil {
		ctrl.sendErrorResponse(c, http.StatusBadRequest,
			"Invalid limit parameter", "Limit must be a positive integer between 1 and 1000")
		return
	}

	// Get data from service
	products, err := ctrl.SaleService.GetTopProducts()
	if err != nil {
		ctrl.sendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve top products data", err.Error())
		return
	}

	// Apply limit
	if limit > 0 && limit < len(products) {
		products = products[:limit]
	}

	// Send success response
	response := models.NewSuccessResponse(products, "Top products data retrieved successfully")
	c.JSON(http.StatusOK, response)
}

// GetMonthlySales handles GET /api/sales/monthly
func (ctrl *AnalyticsController) GetMonthlySales(c *gin.Context) {
	startTime := time.Now()
	defer ctrl.logRequest(c, startTime)

	// Get data from service
	sales, err := ctrl.SaleService.GetMonthlySales()
	if err != nil {
		ctrl.sendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve monthly sales data", err.Error())
		return
	}

	// Send success response
	response := models.NewSuccessResponse(sales, "Monthly sales data retrieved successfully")
	c.JSON(http.StatusOK, response)
}

// GetTopRegions handles GET /api/regions/top
func (ctrl *AnalyticsController) GetTopRegions(c *gin.Context) {
	startTime := time.Now()
	defer ctrl.logRequest(c, startTime)

	// Validate query parameters
	limit, err := ctrl.validateLimitParam(c, 30) // Default to top 30
	if err != nil {
		ctrl.sendErrorResponse(c, http.StatusBadRequest,
			"Invalid limit parameter", "Limit must be a positive integer between 1 and 1000")
		return
	}

	// Get data from service
	regions, err := ctrl.SaleService.GetTopRegions()
	if err != nil {
		ctrl.sendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve top regions data", err.Error())
		return
	}

	// Apply limit
	if limit > 0 && limit < len(regions) {
		regions = regions[:limit]
	}

	// Send success response
	response := models.NewSuccessResponse(regions, "Top regions data retrieved successfully")
	c.JSON(http.StatusOK, response)
}

// GetDashboardData handles GET /api/dashboard - returns all dashboard data in one request
func (ctrl *AnalyticsController) GetDashboardData(c *gin.Context) {
	startTime := time.Now()
	defer ctrl.logRequest(c, startTime)

	// Get all data from services
	countryRevenue, err1 := ctrl.SaleService.GetCountryRevenue()
	topProducts, err2 := ctrl.SaleService.GetTopProducts()
	monthlySales, err3 := ctrl.SaleService.GetMonthlySales()
	topRegions, err4 := ctrl.SaleService.GetTopRegions()

	// Check for any errors
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		errors := []string{}
		if err1 != nil {
			errors = append(errors, "country revenue: "+err1.Error())
		}
		if err2 != nil {
			errors = append(errors, "top products: "+err2.Error())
		}
		if err3 != nil {
			errors = append(errors, "monthly sales: "+err3.Error())
		}
		if err4 != nil {
			errors = append(errors, "top regions: "+err4.Error())
		}
		
		ctrl.sendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve dashboard data", "Errors: "+strings.Join(errors, "; "))
		return
	}

	// Create dashboard data structure
	dashboardData := models.DashboardData{
		CountryRevenues: countryRevenue,
		TopProducts:     topProducts,
		MonthlySales:    monthlySales,
		TopRegions:      topRegions,
		LastUpdated:     time.Now().Format(time.RFC3339),
	}

	// Send success response
	response := models.NewSuccessResponse(dashboardData, "Dashboard data retrieved successfully")
	c.JSON(http.StatusOK, response)
}

// HealthCheck handles GET /health - enhanced health check
func (ctrl *AnalyticsController) HealthCheck(c *gin.Context) {
	startTime := time.Now()
	defer ctrl.logRequest(c, startTime)

	// Check service health
	recordCount := len(ctrl.SaleService.Sales)
	
	healthData := gin.H{
		"status":         "ok",
		"timestamp":      time.Now().Format(time.RFC3339),
		"records_loaded": recordCount,
		"uptime":         time.Since(startTime).String(),
		"version":        "1.0.0",
	}

	c.JSON(http.StatusOK, healthData)
}
