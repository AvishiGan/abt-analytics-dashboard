package controllers

import (
	"net/http"

	"abt-analytics-dashboard/internal/services"

	"github.com/gin-gonic/gin"
)

// AnalyticsController handles all HTTP requests for analytics.
type AnalyticsController struct {
	SaleService *services.SaleService
}

// NewAnalyticsController creates a new controller with the injected service.
func NewAnalyticsController(saleService *services.SaleService) *AnalyticsController {
	return &AnalyticsController{SaleService: saleService}
}

// GetCountryRevenue handles GET /api/revenue/country
func (ctrl *AnalyticsController) GetCountryRevenue(c *gin.Context) {
	summary := ctrl.SaleService.GetCountryRevenue()
	c.JSON(http.StatusOK, summary)
}

// GetTopProducts handles GET /api/products/top
func (ctrl *AnalyticsController) GetTopProducts(c *gin.Context) {
	products := ctrl.SaleService.GetTopProducts()
	c.JSON(http.StatusOK, products)
}

// GetMonthlySales handles GET /api/sales/monthly
func (ctrl *AnalyticsController) GetMonthlySales(c *gin.Context) {
	sales := ctrl.SaleService.GetMonthlySales()
	c.JSON(http.StatusOK, sales)
}

// GetTopRegions handles GET /api/regions/top
func (ctrl *AnalyticsController) GetTopRegions(c *gin.Context) {
	regions := ctrl.SaleService.GetTopRegions()
	c.JSON(http.StatusOK, regions)
}
