package controllers

import (
	"abt-analytics-dashboard/internal/models"
	"abt-analytics-dashboard/internal/services"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// Helper function to create test service with sample data
func createTestService() *services.SaleService {
	return &services.SaleService{
		Sales: []models.Sale{
			{
				TransactionID: "T001",
				ProductName:   "Product A",
				Quantity:      2,
				UnitPrice:     50.0,
				TotalRevenue:  100.0,
				Region:        "North America",
				Country:       "USA",
				SaleDate:      time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
				StockQuantity: 150,
			},
			{
				TransactionID: "T002",
				ProductName:   "Product B",
				Quantity:      1,
				UnitPrice:     75.0,
				TotalRevenue:  75.0,
				Region:        "Europe",
				Country:       "UK",
				SaleDate:      time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC),
				StockQuantity: 200,
			},
		},
	}
}

func TestAnalyticsController_GetCountryRevenue(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create test service and controller
	service := createTestService()
	controller := NewAnalyticsController(service)

	// Create test router
	router := gin.New()
	router.GET("/api/revenue/country", controller.GetCountryRevenue)

	// Create test request
	req, _ := http.NewRequest("GET", "/api/revenue/country", nil)
	w := httptest.NewRecorder()

	// Perform request
	router.ServeHTTP(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Verify JSON response
	var response []services.CountryRevenueSummary
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if len(response) == 0 {
		t.Error("Expected non-empty response")
	}

	// Verify Content-Type header
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json; charset=utf-8" {
		t.Errorf("Expected Content-Type 'application/json; charset=utf-8', got '%s'", contentType)
	}
}

func TestAnalyticsController_GetTopProducts(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := createTestService()
	controller := NewAnalyticsController(service)

	router := gin.New()
	router.GET("/api/products/top", controller.GetTopProducts)

	req, _ := http.NewRequest("GET", "/api/products/top", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response []services.ProductSummary
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if len(response) == 0 {
		t.Error("Expected non-empty response")
	}

	// Verify response contains expected fields
	if response[0].ProductName == "" {
		t.Error("Expected ProductName to be populated")
	}
	if response[0].TransactionCount <= 0 {
		t.Error("Expected TransactionCount to be positive")
	}
}

func TestAnalyticsController_GetMonthlySales(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := createTestService()
	controller := NewAnalyticsController(service)

	router := gin.New()
	router.GET("/api/sales/monthly", controller.GetMonthlySales)

	req, _ := http.NewRequest("GET", "/api/sales/monthly", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response []services.MonthlySalesSummary
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if len(response) == 0 {
		t.Error("Expected non-empty response")
	}

	// Verify response format
	if response[0].YearMonth == "" {
		t.Error("Expected YearMonth to be populated")
	}
	if response[0].SalesVolume <= 0 {
		t.Error("Expected SalesVolume to be positive")
	}
}

func TestAnalyticsController_GetTopRegions(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := createTestService()
	controller := NewAnalyticsController(service)

	router := gin.New()
	router.GET("/api/regions/top", controller.GetTopRegions)

	req, _ := http.NewRequest("GET", "/api/regions/top", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response []services.RegionSummary
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to unmarshal response: %v", err)
	}

	if len(response) == 0 {
		t.Error("Expected non-empty response")
	}

	// Verify response structure
	if response[0].Region == "" {
		t.Error("Expected Region to be populated")
	}
	if response[0].TotalRevenue <= 0 {
		t.Error("Expected TotalRevenue to be positive")
	}
	if response[0].ItemsSold <= 0 {
		t.Error("Expected ItemsSold to be positive")
	}
}

// Test with nil service (error case)
func TestAnalyticsController_NilService(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// This would cause a panic in real usage, but we're testing the controller structure
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when service is nil")
		}
	}()

	controller := NewAnalyticsController(nil)
	router := gin.New()
	router.GET("/test", controller.GetCountryRevenue)

	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)
}

// Benchmark tests for controller performance
func BenchmarkAnalyticsController_GetCountryRevenue(b *testing.B) {
	gin.SetMode(gin.TestMode)
	
	service := createTestService()
	controller := NewAnalyticsController(service)
	router := gin.New()
	router.GET("/api/revenue/country", controller.GetCountryRevenue)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", "/api/revenue/country", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}

func BenchmarkAnalyticsController_GetTopProducts(b *testing.B) {
	gin.SetMode(gin.TestMode)
	
	service := createTestService()
	controller := NewAnalyticsController(service)
	router := gin.New()
	router.GET("/api/products/top", controller.GetTopProducts)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", "/api/products/top", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}

// Test HTTP methods and headers
func TestAnalyticsController_HTTPMethods(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := createTestService()
	controller := NewAnalyticsController(service)
	router := gin.New()
	router.GET("/api/revenue/country", controller.GetCountryRevenue)

	// Test unsupported method
	req, _ := http.NewRequest("POST", "/api/revenue/country", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status %d for unsupported method, got %d", http.StatusNotFound, w.Code)
	}
}

// Test response headers
func TestAnalyticsController_ResponseHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := createTestService()
	controller := NewAnalyticsController(service)
	router := gin.New()
	router.GET("/api/revenue/country", controller.GetCountryRevenue)

	req, _ := http.NewRequest("GET", "/api/revenue/country", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Verify Content-Type
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json; charset=utf-8" {
		t.Errorf("Expected Content-Type 'application/json; charset=utf-8', got '%s'", contentType)
	}

	// Verify response is valid JSON
	var response interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Response is not valid JSON: %v", err)
	}
}
