package models

import "time"

// Sale represents a single transaction record from the CSV.
// The struct tags help the gocsv library map CSV columns to fields.
type Sale struct {
	TransactionID string    `csv:"transaction_id"`
	ProductName   string    `csv:"product_name"`
	Quantity      int       `csv:"quantity"`
	UnitPrice     float64   `csv:"unit_price"`
	TotalRevenue  float64   `csv:"total_revenue"` // Assumed to be (Quantity * UnitPrice)
	Region        string    `csv:"region"`
	Country       string    `csv:"country"`
	SaleDate      time.Time `csv:"sale_date"`
	StockQuantity int       `csv:"stock_quantity"` // Current stock for the product
}

// APIResponse represents a standard API response structure
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// DashboardData represents the complete dashboard response
type DashboardData struct {
	CountryRevenues interface{} `json:"country_revenues"`
	TopProducts     interface{} `json:"top_products"`
	MonthlySales    interface{} `json:"monthly_sales"`
	TopRegions      interface{} `json:"top_regions"`
	LastUpdated     string      `json:"last_updated"`
}

// NewSuccessResponse creates a successful API response
func NewSuccessResponse(data interface{}, message string) *APIResponse {
	return &APIResponse{
		Success: true,
		Data:    data,
		Message: message,
	}
}
