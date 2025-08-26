// Configuration
const API_BASE = "http://localhost:8080/api";

// DOM Elements
const elements = {
  revenueTable: document.getElementById("revenueTable"),
  topProductsChart: document.getElementById("topProductsChart"),
  monthlySalesChart: document.getElementById("monthlySalesChart"),
  topRegionsChart: document.getElementById("topRegionsChart"),
  dataTime: document.getElementById("dataTime"),
};

// Chart instances
const charts = {};

// Utility function for API calls
async function fetchData(endpoint) {
  try {
    console.log(`Fetching data from: ${API_BASE}${endpoint}`);
    const response = await fetch(`${API_BASE}${endpoint}`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
        'Accept': 'application/json'
      },
      mode: 'cors'
    });
    
    console.log(`Response status: ${response.status}`);
    console.log(`Response headers:`, response.headers);
    
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }
    
    const response_data = await response.json();
    console.log(`Data received for ${endpoint}:`, response_data);
    console.log(`Response structure:`, Object.keys(response_data));
    console.log(`Response.data:`, response_data.data);
    console.log(`Response.Data:`, response_data.Data);
    
    // Extract data from API response wrapper
    if (response_data && response_data.data) {
      console.log(`Using response_data.data:`, Array.isArray(response_data.data));
      return response_data.data;
    } else if (response_data && response_data.Data) {
      console.log(`Using response_data.Data:`, Array.isArray(response_data.Data));
      return response_data.Data;
    } else {
      console.warn(`No data field in response for ${endpoint}:`, response_data);
      return response_data; // fallback to raw response
    }
  } catch (error) {
    console.error(`Error fetching ${endpoint}:`, error);
    console.error(`Full error details:`, {
      message: error.message,
      stack: error.stack,
      endpoint: endpoint
    });
    throw error;
  }
}

// Format currency
function formatCurrency(amount) {
  return new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(amount);
}

// Render Revenue Table
function renderRevenueTable(data) {
  const tbody = elements.revenueTable.querySelector("tbody");
  tbody.innerHTML = "";

  data.forEach((item) => {
    const row = document.createElement("tr");
    row.innerHTML = `
            <td>${item.country}</td>
            <td>${item.product_name}</td>
            <td>${formatCurrency(item.total_revenue)}</td>
            <td>${item.transaction_count.toLocaleString()}</td>
        `;
    tbody.appendChild(row);
  });
}

// Render Top Products Chart
function renderTopProductsChart(data) {
  const ctx = elements.topProductsChart.getContext("2d");

  // Prepare data for chart
  const labels = data.map((item) => item.product_name);
  const transactionData = data.map((item) => item.transaction_count);
  const stockData = data.map((item) => item.stock_quantity);

  if (charts.topProducts) {
    charts.topProducts.destroy();
  }

  charts.topProducts = new Chart(ctx, {
    type: "bar",
    data: {
      labels: labels,
      datasets: [
        {
          label: "Number of Transactions",
          data: transactionData,
          backgroundColor: "rgba(54, 162, 235, 0.8)",
          borderColor: "rgba(54, 162, 235, 1)",
          borderWidth: 1,
          yAxisID: "y",
        },
        {
          label: "Stock Quantity",
          data: stockData,
          backgroundColor: "rgba(255, 99, 132, 0.6)",
          borderColor: "rgba(255, 99, 132, 1)",
          borderWidth: 1,
          type: "line",
          yAxisID: "y1",
        },
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      scales: {
        y: {
          beginAtZero: true,
          title: {
            display: true,
            text: "Transactions",
          },
        },
        y1: {
          beginAtZero: true,
          position: "right",
          title: {
            display: true,
            text: "Stock Quantity",
          },
          grid: {
            drawOnChartArea: false,
          },
        },
      },
      plugins: {
        title: {
          display: true,
          text: "Top 20 Products by Transactions with Stock Levels",
        },
      },
    },
  });
}

// Render Monthly Sales Chart
function renderMonthlySalesChart(data) {
  const ctx = elements.monthlySalesChart.getContext("2d");

  if (charts.monthlySales) {
    charts.monthlySales.destroy();
  }

  charts.monthlySales = new Chart(ctx, {
    type: "line",
    data: {
      labels: data.map((item) => item.year_month),
      datasets: [
        {
          label: "Sales Volume",
          data: data.map((item) => item.sales_volume),
          backgroundColor: "rgba(75, 192, 192, 0.2)",
          borderColor: "rgba(75, 192, 192, 1)",
          borderWidth: 2,
          tension: 0.1,
          fill: true,
        },
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      scales: {
        y: {
          beginAtZero: true,
          title: {
            display: true,
            text: "Sales Volume (USD)",
          },
        },
      },
      plugins: {
        title: {
          display: true,
          text: "Monthly Sales Trend",
        },
      },
    },
  });
}

// Render Top Regions Chart
function renderTopRegionsChart(data) {
  const ctx = elements.topRegionsChart.getContext("2d");

  if (charts.topRegions) {
    charts.topRegions.destroy();
  }

  charts.topRegions = new Chart(ctx, {
    type: "bar",
    data: {
      labels: data.map((item) => item.region),
      datasets: [
        {
          label: "Total Revenue",
          data: data.map((item) => item.total_revenue),
          backgroundColor: "rgba(153, 102, 255, 0.8)",
          borderColor: "rgba(153, 102, 255, 1)",
          borderWidth: 1,
          yAxisID: "y",
        },
        {
          label: "Items Sold",
          data: data.map((item) => item.items_sold),
          backgroundColor: "rgba(255, 159, 64, 0.6)",
          borderColor: "rgba(255, 159, 64, 1)",
          borderWidth: 1,
          type: "line",
          yAxisID: "y1",
        },
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      scales: {
        y: {
          beginAtZero: true,
          title: {
            display: true,
            text: "Revenue (USD)",
          },
        },
        y1: {
          beginAtZero: true,
          position: "right",
          title: {
            display: true,
            text: "Items Sold",
          },
          grid: {
            drawOnChartArea: false,
          },
        },
      },
      plugins: {
        title: {
          display: true,
          text: "Top 30 Regions by Revenue and Items Sold",
        },
      },
    },
  });
}

// Update data timestamp
function updateDataTimestamp() {
  elements.dataTime.textContent = new Date().toLocaleString();
}

// Show loading state
function showLoading() {
  elements.revenueTable.querySelector("tbody").innerHTML = '<tr><td colspan="4" class="loading">Loading data...</td></tr>';
  elements.dataTime.textContent = "Loading...";
}

// Hide loading state
function hideLoading() {
  elements.dataTime.textContent = new Date().toLocaleString();
}

// Main initialization function
async function initDashboard() {
  try {
    console.log("Initializing dashboard...");
    showLoading();
    
    // Test backend connectivity first
    console.log("Testing backend connectivity...");
    try {
      const healthResponse = await fetch("http://localhost:8080/health");
      const healthData = await healthResponse.json();
      console.log("Backend health check:", healthData);
    } catch (healthError) {
      console.error("Backend health check failed:", healthError);
      throw new Error("Cannot connect to backend server. Please ensure it's running on port 8080.");
    }

    // Fetch all data in parallel for better performance
    const [revenueData, topProductsData, monthlySalesData, topRegionsData] =
      await Promise.all([
        fetchData("/revenue/country"),
        fetchData("/products/top"),
        fetchData("/sales/monthly"),
        fetchData("/regions/top"),
      ]);

    console.log("Data loaded successfully:", {
      revenueRecords: revenueData.length,
      topProducts: topProductsData.length,
      monthlyData: monthlySalesData.length,
      topRegions: topRegionsData.length,
    });

    // Render all components
    renderRevenueTable(revenueData);
    renderTopProductsChart(topProductsData);
    renderMonthlySalesChart(monthlySalesData);
    renderTopRegionsChart(topRegionsData);

    hideLoading();
  } catch (error) {
    console.error("Failed to initialize dashboard:", error);
    elements.revenueTable.querySelector("tbody").innerHTML = 
      `<tr><td colspan="4" class="loading">Error: ${error.message}</td></tr>`;
    elements.dataTime.textContent = "Error occurred";
    alert(
      "Failed to load dashboard data. Please make sure the backend server is running."
    );
  }
}

// Start the dashboard when page loads
document.addEventListener("DOMContentLoaded", initDashboard);
