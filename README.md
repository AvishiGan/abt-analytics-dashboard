# ABT Analytics Dashboard

A high-performance analytics dashboard built with Go backend and JavaScript frontend to analyze business metrics from sales data.

<p align="center">
  <img width="720" height="1632" alt="ABT-Dashboard" src="https://github.com/user-attachments/assets/a8b91cf5-30a8-4ec6-a367-d88837dcb437" />
</p>

## Features

- **Country-Level Revenue Table**: Revenue by country and product, sorted by total revenue
- **Top 20 Products**: Most frequently purchased products with stock levels
- **Monthly Sales Volume**: Sales trends over time
- **Top 30 Regions**: Revenue and items sold by region

## Quick Start

### Prerequisites
- Go 1.23+
- Modern web browser

### Setup
1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Run the application**
   ```bash
   go run ./cmd/server
   ```

3. **Access dashboard**
   - Open http://localhost:8080 in your browser
   - Dashboard loads within 10 seconds

## Project Structure
```
abt-analytics-dashboard/
├── cmd/server/           # Main application
├── internal/
│   ├── controllers/      # HTTP handlers
│   ├── models/          # Data structures
│   └── services/        # Business logic
├── frontend/            # Dashboard UI
├── data/               # CSV data files
└── README.md           # This file
```

## API Endpoints

| Endpoint | Description |
|----------|-------------|
| `/health` | Health check |
| `/api/revenue/country` | Country revenue data |
| `/api/products/top` | Top products |
| `/api/sales/monthly` | Monthly sales |
| `/api/regions/top` | Top regions |

## Testing

### Run Tests
```bash
go test ./internal/... -v
```

### Generate Coverage Report
```bash
# Generate coverage profile
go test ./internal/services ./internal/controllers -coverprofile=coverage.out

# View coverage report
go tool cover -func coverage.out

# Generate HTML report
go tool cover -html coverage.out -o coverage.html
```

## Data Format

Expected CSV columns:
```csv
transaction_id,product_name,quantity,unit_price,total_revenue,region,country,sale_date,stock_quantity
```

## Technology Stack

- **Backend**: Go, Gin Framework
- **Frontend**: JavaScript, Chart.js
- **Data**: CSV processing with gocsv
- **Testing**: Go testing package

---

**Dashboard URL**: http://localhost:8080
