package services

import (
	"abt-analytics-dashboard/internal/models"
	"testing"
	"time"
)

// Helper function to create test data
func createTestSales() []models.Sale {
	return []models.Sale{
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
		{
			TransactionID: "T003",
			ProductName:   "Product A",
			Quantity:      3,
			UnitPrice:     50.0,
			TotalRevenue:  150.0,
			Region:        "Europe",
			Country:       "Germany",
			SaleDate:      time.Date(2024, 1, 17, 0, 0, 0, 0, time.UTC),
			StockQuantity: 150,
		},
		{
			TransactionID: "T004",
			ProductName:   "Product B",
			Quantity:      2,
			UnitPrice:     75.0,
			TotalRevenue:  150.0,
			Region:        "North America",
			Country:       "Canada",
			SaleDate:      time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
			StockQuantity: 200,
		},
	}
}

func TestSaleService_GetCountryRevenue(t *testing.T) {
	service := &SaleService{
		Sales: createTestSales(),
	}

	result, err := service.GetCountryRevenue()
	if err != nil {
		t.Fatalf("GetCountryRevenue failed: %v", err)
	}

	// Verify we get the expected number of results
	expectedCount := 3 // USA, UK, Germany, Canada - but some products may be grouped
	if len(result) < expectedCount {
		t.Errorf("Expected at least %d results, got %d", expectedCount, len(result))
	}

	// Verify results are sorted by revenue (descending)
	for i := 1; i < len(result); i++ {
		if result[i-1].TotalRevenue < result[i].TotalRevenue {
			t.Errorf("Results not sorted by revenue. Position %d (%f) < Position %d (%f)",
				i-1, result[i-1].TotalRevenue, i, result[i].TotalRevenue)
		}
	}

	// Verify specific expected results
	found := false
	for _, r := range result {
		if r.Country == "USA" && r.ProductName == "Product A" {
			if r.TotalRevenue != 100.0 || r.Transactions != 1 {
				t.Errorf("USA Product A: expected revenue=100.0, transactions=1, got revenue=%f, transactions=%d",
					r.TotalRevenue, r.Transactions)
			}
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected to find USA Product A in results")
	}
}

func TestSaleService_GetTopProducts(t *testing.T) {
	service := &SaleService{
		Sales: createTestSales(),
	}

	result, err := service.GetTopProducts()
	if err != nil {
		t.Fatalf("GetTopProducts failed: %v", err)
	}

	// Verify we get results
	if len(result) == 0 {
		t.Error("Expected results, got empty slice")
	}

	// Verify results are sorted by transaction count (descending)
	for i := 1; i < len(result); i++ {
		if result[i-1].TransactionCount < result[i].TransactionCount {
			t.Errorf("Results not sorted by transaction count. Position %d (%d) < Position %d (%d)",
				i-1, result[i-1].TransactionCount, i, result[i].TransactionCount)
		}
	}

	// Verify Product A and B are both present (they have multiple transactions)
	productAFound := false
	productBFound := false
	for _, r := range result {
		if r.ProductName == "Product A" {
			productAFound = true
			if r.TransactionCount != 2 {
				t.Errorf("Product A: expected 2 transactions, got %d", r.TransactionCount)
			}
			if r.TotalRevenue != 250.0 { // 100 + 150
				t.Errorf("Product A: expected revenue=250.0, got %f", r.TotalRevenue)
			}
		}
		if r.ProductName == "Product B" {
			productBFound = true
			if r.TransactionCount != 2 {
				t.Errorf("Product B: expected 2 transactions, got %d", r.TransactionCount)
			}
		}
	}

	if !productAFound {
		t.Error("Expected to find Product A in results")
	}
	if !productBFound {
		t.Error("Expected to find Product B in results")
	}
}

func TestSaleService_GetMonthlySales(t *testing.T) {
	service := &SaleService{
		Sales: createTestSales(),
	}

	result, err := service.GetMonthlySales()
	if err != nil {
		t.Fatalf("GetMonthlySales failed: %v", err)
	}

	// Verify we get results
	if len(result) == 0 {
		t.Error("Expected results, got empty slice")
	}

	// Verify results are sorted chronologically
	for i := 1; i < len(result); i++ {
		if result[i-1].YearMonth > result[i].YearMonth {
			t.Errorf("Results not sorted chronologically. Position %d (%s) > Position %d (%s)",
				i-1, result[i-1].YearMonth, i, result[i].YearMonth)
		}
	}

	// Check for expected months
	jan2024Found := false
	feb2024Found := false
	for _, r := range result {
		if r.YearMonth == "2024-01" {
			jan2024Found = true
			expectedRevenue := 325.0 // 100 + 75 + 150
			if r.SalesVolume != expectedRevenue {
				t.Errorf("January 2024: expected revenue=%f, got %f", expectedRevenue, r.SalesVolume)
			}
		}
		if r.YearMonth == "2024-02" {
			feb2024Found = true
			expectedRevenue := 150.0 // Only one transaction in Feb
			if r.SalesVolume != expectedRevenue {
				t.Errorf("February 2024: expected revenue=%f, got %f", expectedRevenue, r.SalesVolume)
			}
		}
	}

	if !jan2024Found {
		t.Error("Expected to find 2024-01 in results")
	}
	if !feb2024Found {
		t.Error("Expected to find 2024-02 in results")
	}
}

func TestSaleService_GetTopRegions(t *testing.T) {
	service := &SaleService{
		Sales: createTestSales(),
	}

	result, err := service.GetTopRegions()
	if err != nil {
		t.Fatalf("GetTopRegions failed: %v", err)
	}

	// Verify we get results
	if len(result) == 0 {
		t.Error("Expected results, got empty slice")
	}

	// Verify results are sorted by revenue (descending)
	for i := 1; i < len(result); i++ {
		if result[i-1].TotalRevenue < result[i].TotalRevenue {
			t.Errorf("Results not sorted by revenue. Position %d (%f) < Position %d (%f)",
				i-1, result[i-1].TotalRevenue, i, result[i].TotalRevenue)
		}
	}

	// Verify expected regions
	naFound := false
	europeFound := false
	for _, r := range result {
		if r.Region == "North America" {
			naFound = true
			expectedRevenue := 250.0 // 100 (USA) + 150 (Canada)
			expectedItems := 4       // 2 + 2
			if r.TotalRevenue != expectedRevenue {
				t.Errorf("North America: expected revenue=%f, got %f", expectedRevenue, r.TotalRevenue)
			}
			if r.ItemsSold != expectedItems {
				t.Errorf("North America: expected items=%d, got %d", expectedItems, r.ItemsSold)
			}
		}
		if r.Region == "Europe" {
			europeFound = true
			expectedRevenue := 225.0 // 75 (UK) + 150 (Germany)
			expectedItems := 4       // 1 + 3
			if r.TotalRevenue != expectedRevenue {
				t.Errorf("Europe: expected revenue=%f, got %f", expectedRevenue, r.TotalRevenue)
			}
			if r.ItemsSold != expectedItems {
				t.Errorf("Europe: expected items=%d, got %d", expectedItems, r.ItemsSold)
			}
		}
	}

	if !naFound {
		t.Error("Expected to find North America in results")
	}
	if !europeFound {
		t.Error("Expected to find Europe in results")
	}
}

// Test with empty data
func TestSaleService_EmptyData(t *testing.T) {
	service := &SaleService{
		Sales: []models.Sale{},
	}

	// All methods should handle empty data gracefully
	countryRevenue, _ := service.GetCountryRevenue()
	if len(countryRevenue) != 0 {
		t.Error("Expected empty results for country revenue with no data")
	}

	topProducts, _ := service.GetTopProducts()
	if len(topProducts) != 0 {
		t.Error("Expected empty results for top products with no data")
	}

	monthlySales, _ := service.GetMonthlySales()
	if len(monthlySales) != 0 {
		t.Error("Expected empty results for monthly sales with no data")
	}

	topRegions, _ := service.GetTopRegions()
	if len(topRegions) != 0 {
		t.Error("Expected empty results for top regions with no data")
	}
}

// Benchmark tests for performance validation
func BenchmarkSaleService_GetCountryRevenue(b *testing.B) {
	service := &SaleService{
		Sales: createTestSales(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.GetCountryRevenue()
	}
}

func BenchmarkSaleService_GetTopProducts(b *testing.B) {
	service := &SaleService{
		Sales: createTestSales(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.GetTopProducts()
	}
}

func BenchmarkSaleService_GetMonthlySales(b *testing.B) {
	service := &SaleService{
		Sales: createTestSales(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.GetMonthlySales()
	}
}

func BenchmarkSaleService_GetTopRegions(b *testing.B) {
	service := &SaleService{
		Sales: createTestSales(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.GetTopRegions()
	}
}
