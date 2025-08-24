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
