package services

import (
	"fmt"
	"os"
	"sort"
	"time" // Added for date range calculation

	"abt-analytics-dashboard/internal/models" // Import our models

	"github.com/gocarina/gocsv" // CSV library
)

// SaleService holds our in-memory data and provides methods to query it.
type SaleService struct {
	Sales []models.Sale
}

// LoadSalesData reads the CSV file and populates the Sales slice.
// This must be called once before any query methods.
func (s *SaleService) LoadSalesData(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open data file: %w", err)
	}
	defer file.Close()

	// gocsv.UnmarshalFile handles the parsing and mapping to our struct slice.
	if err := gocsv.UnmarshalFile(file, &s.Sales); err != nil {
		return fmt.Errorf("failed to parse CSV data: %w", err)
	}

	// Validate loaded data
	if len(s.Sales) == 0 {
		return fmt.Errorf("no sales records loaded from CSV file")
	}

	fmt.Printf("Successfully loaded %d sales records.\n", len(s.Sales))
	return nil
}

// CountryRevenueSummary is the Data Transfer Object (DTO) for the API response.
type CountryRevenueSummary struct {
	Country      string  `json:"country"`
	ProductName  string  `json:"product_name"`
	TotalRevenue float64 `json:"total_revenue"`
	Transactions int     `json:"transaction_count"`
}

// GetCountryRevenue calculates the total revenue and transaction count per product per country.
func (s *SaleService) GetCountryRevenue() ([]CountryRevenueSummary, error) {
	if len(s.Sales) == 0 {
		return []CountryRevenueSummary{}, nil
	}

	// Use a nested map for efficient aggregation: map[country]map[product]*Summary
	summaryMap := make(map[string]map[string]*CountryRevenueSummary)

	for _, sale := range s.Sales {
		// Initialize the inner map if this country is seen for the first time
		if _, countryExists := summaryMap[sale.Country]; !countryExists {
			summaryMap[sale.Country] = make(map[string]*CountryRevenueSummary)
		}

		productMap := summaryMap[sale.Country]
		// Get the summary for this specific country and product
		summary, productExists := productMap[sale.ProductName]
		if !productExists {
			// If it doesn't exist, create it
			summary = &CountryRevenueSummary{
				Country:     sale.Country,
				ProductName: sale.ProductName,
			}
			productMap[sale.ProductName] = summary
		}
		// Add the data from the current sale record
		summary.TotalRevenue += sale.TotalRevenue
		summary.Transactions += 1 // Count each sale as a transaction
	}

	// Flatten the nested map into a slice
	result := make([]CountryRevenueSummary, 0)
	for _, productMap := range summaryMap {
		for _, summary := range productMap {
			result = append(result, *summary)
		}
	}

	// Sort by Total Revenue in descending order
	sort.Slice(result, func(i, j int) bool {
		return result[i].TotalRevenue > result[j].TotalRevenue
	})

	return result, nil
}

// ProductSummary DTO for the top products endpoint.
type ProductSummary struct {
	ProductName      string  `json:"product_name"`
	TransactionCount int     `json:"transaction_count"`
	TotalRevenue     float64 `json:"total_revenue"`
	StockQuantity    int     `json:"stock_quantity"` // Note: This takes the last seen stock value. Logic might need refinement.
}

// GetTopProducts gets the top 20 products by number of transactions (purchase frequency).
func (s *SaleService) GetTopProducts() ([]ProductSummary, error) {
	if len(s.Sales) == 0 {
		return []ProductSummary{}, nil
	}

	// Map to aggregate data by product name
	productMap := make(map[string]*ProductSummary)

	for _, sale := range s.Sales {
		summary, exists := productMap[sale.ProductName]
		if !exists {
			summary = &ProductSummary{
				ProductName: sale.ProductName,
				// Initialize stock with the first seen value.
				// This is a simplification. A real dataset might require deduplication.
				StockQuantity: sale.StockQuantity,
			}
			productMap[sale.ProductName] = summary
		}
		summary.TransactionCount += 1
		summary.TotalRevenue += sale.TotalRevenue
		// Overwrite stock with the latest value. This is naive.
		summary.StockQuantity = sale.StockQuantity
	}

	// Convert the map to a slice
	result := make([]ProductSummary, 0, len(productMap))
	for _, summary := range productMap {
		result = append(result, *summary)
	}

	// Sort by TransactionCount descending
	sort.Slice(result, func(i, j int) bool {
		return result[i].TransactionCount > result[j].TransactionCount
	})

	// Return the top 20
	if len(result) > 20 {
		return result[:20], nil
	}
	return result, nil
}

// MonthlySalesSummary DTO for the monthly sales endpoint.
type MonthlySalesSummary struct {
	YearMonth   string  `json:"year_month"`   // Format "2006-01"
	SalesVolume float64 `json:"sales_volume"` // Total Revenue for that month
	// Could also add TransactionCount int
}

// GetMonthlySales calculates the total sales volume (revenue) per month.
func (s *SaleService) GetMonthlySales() ([]MonthlySalesSummary, error) {
	if len(s.Sales) == 0 {
		return []MonthlySalesSummary{}, nil
	}

	monthlyMap := make(map[string]float64) // Map "2006-01" to total revenue

	for _, sale := range s.Sales {
		// Format the sale date as "Year-Month"
		key := sale.SaleDate.Format("2006-01")
		monthlyMap[key] += sale.TotalRevenue
	}

	// Convert map to slice and sort by time
	result := make([]MonthlySalesSummary, 0, len(monthlyMap))
	for ym, volume := range monthlyMap {
		result = append(result, MonthlySalesSummary{YearMonth: ym, SalesVolume: volume})
	}
	// Sort chronologically. We assume YearMonth string sort is valid.
	sort.Slice(result, func(i, j int) bool {
		return result[i].YearMonth < result[j].YearMonth
	})

	return result, nil
}

// RegionSummary DTO for the top regions endpoint.
type RegionSummary struct {
	Region       string  `json:"region"`
	TotalRevenue float64 `json:"total_revenue"`
	ItemsSold    int     `json:"items_sold"` // Total quantity of items sold
}

// GetTopRegions gets the top 30 regions by total revenue.
func (s *SaleService) GetTopRegions() ([]RegionSummary, error) {
	if len(s.Sales) == 0 {
		return []RegionSummary{}, nil
	}

	regionMap := make(map[string]*RegionSummary)

	for _, sale := range s.Sales {
		summary, exists := regionMap[sale.Region]
		if !exists {
			summary = &RegionSummary{Region: sale.Region}
			regionMap[sale.Region] = summary
		}
		summary.TotalRevenue += sale.TotalRevenue
		summary.ItemsSold += sale.Quantity
	}

	result := make([]RegionSummary, 0, len(regionMap))
	for _, summary := range regionMap {
		result = append(result, *summary)
	}

	// Sort by Total Revenue descending
	sort.Slice(result, func(i, j int) bool {
		return result[i].TotalRevenue > result[j].TotalRevenue
	})

	// Return the top 30
	if len(result) > 30 {
		return result[:30], nil
	}
	return result, nil
}

// GetDataSummary returns a summary of the loaded data
func (s *SaleService) GetDataSummary() (*DataSummary, error) {
	if len(s.Sales) == 0 {
		return nil, fmt.Errorf("no data loaded")
	}

	// Calculate summary statistics
	totalRevenue := 0.0
	countrySet := make(map[string]bool)
	regionSet := make(map[string]bool)
	
	var earliestDate, latestDate *time.Time

	for _, sale := range s.Sales {
		totalRevenue += sale.TotalRevenue
		countrySet[sale.Country] = true
		regionSet[sale.Region] = true
		
		if earliestDate == nil || sale.SaleDate.Before(*earliestDate) {
			earliestDate = &sale.SaleDate
		}
		if latestDate == nil || sale.SaleDate.After(*latestDate) {
			latestDate = &sale.SaleDate
		}
	}

	summary := &DataSummary{
		TransactionCount: len(s.Sales),
		TotalRevenue:     totalRevenue,
		CountryCount:     len(countrySet),
		RegionCount:      len(regionSet),
	}

	if earliestDate != nil && latestDate != nil {
		summary.DateRange.Start = earliestDate.Format("2006-01-02")
		summary.DateRange.End = latestDate.Format("2006-01-02")
	}

	return summary, nil
}

// DataSummary represents a summary of loaded data
type DataSummary struct {
	TransactionCount int     `json:"transaction_count"`
	TotalRevenue     float64 `json:"total_revenue"`
	CountryCount     int     `json:"country_count"`
	RegionCount      int     `json:"region_count"`
	DateRange        struct {
		Start string `json:"start"`
		End   string `json:"end"`
	} `json:"date_range"`
}
