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
    const response = await fetch(`${API_BASE}${endpoint}`);
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }
    return await response.json();
  } catch (error) {
    console.error(`Error fetching ${endpoint}:`, error);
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

// Main initialization function
async function initDashboard() {
  try {
    console.log("Initializing dashboard...");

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

    updateDataTimestamp();
  } catch (error) {
    console.error("Failed to initialize dashboard:", error);
    alert(
      "Failed to load dashboard data. Please make sure the backend server is running."
    );
  }
}

// Start the dashboard when page loads
document.addEventListener("DOMContentLoaded", initDashboard);
