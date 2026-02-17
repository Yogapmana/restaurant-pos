package service

import (
	"restoran_pos/domain"
	"restoran_pos/repository"
	"time"
)

// ReportService handles business logic for reports
type ReportService struct {
	orderRepo     *repository.OrderRepository
	orderItemRepo *repository.OrderItemRepository
	productRepo   *repository.ProductRepository
}

// NewReportService creates a new ReportService
func NewReportService(
	orderRepo *repository.OrderRepository,
	orderItemRepo *repository.OrderItemRepository,
	productRepo *repository.ProductRepository,
) *ReportService {
	return &ReportService{
		orderRepo:     orderRepo,
		orderItemRepo: orderItemRepo,
		productRepo:   productRepo,
	}
}

// DashboardSummary represents the dashboard summary data
type DashboardSummary struct {
	TodayRevenue    float64          `json:"today_revenue"`
	TodayOrderCount int64            `json:"today_order_count"`
	LowStockCount   int              `json:"low_stock_count"`
	LowStockItems   []domain.Product `json:"low_stock_items"`
}

// SalesReport represents sales report data
type SalesReport struct {
	StartDate    time.Time      `json:"start_date"`
	EndDate      time.Time      `json:"end_date"`
	TotalRevenue float64        `json:"total_revenue"`
	TotalTax     float64        `json:"total_tax"`
	OrderCount   int            `json:"order_count"`
	Orders       []domain.Order `json:"orders"`
}

// ProductReport represents product sales report
type ProductReport struct {
	StartDate       time.Time                        `json:"start_date"`
	EndDate         time.Time                        `json:"end_date"`
	BestSellers     []repository.BestSellingProduct  `json:"best_sellers"`
}

// StockReport represents stock report data
type StockReport struct {
	TotalProducts   int              `json:"total_products"`
	LowStockCount   int              `json:"low_stock_count"`
	OutOfStockCount int              `json:"out_of_stock_count"`
	Products        []domain.Product `json:"products"`
}

// GetDashboardSummary returns dashboard summary for today
func (s *ReportService) GetDashboardSummary() (*DashboardSummary, error) {
	revenue, err := s.orderRepo.GetTodayRevenue()
	if err != nil {
		return nil, err
	}

	orderCount, err := s.orderRepo.GetTodayOrderCount()
	if err != nil {
		return nil, err
	}

	lowStock, err := s.productRepo.FindLowStock(DefaultLowStockThreshold)
	if err != nil {
		return nil, err
	}

	return &DashboardSummary{
		TodayRevenue:    revenue,
		TodayOrderCount: orderCount,
		LowStockCount:   len(lowStock),
		LowStockItems:   lowStock,
	}, nil
}

// GetSalesReport returns sales report for a date range
func (s *ReportService) GetSalesReport(startDate, endDate time.Time) (*SalesReport, error) {
	// Adjust end date to include the full day
	endDate = endDate.Add(24*time.Hour - time.Second)

	orders, err := s.orderRepo.FindPaidByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	var totalRevenue, totalTax float64
	for _, order := range orders {
		totalRevenue += order.TotalAmount
		totalTax += order.TaxAmount
	}

	return &SalesReport{
		StartDate:    startDate,
		EndDate:      endDate,
		TotalRevenue: totalRevenue,
		TotalTax:     totalTax,
		OrderCount:   len(orders),
		Orders:       orders,
	}, nil
}

// GetProductReport returns best selling products report
func (s *ReportService) GetProductReport(startDate, endDate time.Time, limit int) (*ProductReport, error) {
	// Adjust end date to include the full day
	endDate = endDate.Add(24*time.Hour - time.Second)

	if limit <= 0 {
		limit = 10
	}

	bestSellers, err := s.orderItemRepo.GetBestSellingProducts(startDate, endDate, limit)
	if err != nil {
		return nil, err
	}

	return &ProductReport{
		StartDate:   startDate,
		EndDate:     endDate,
		BestSellers: bestSellers,
	}, nil
}

// GetStockReport returns current stock report
func (s *ReportService) GetStockReport() (*StockReport, error) {
	products, err := s.productRepo.FindAll()
	if err != nil {
		return nil, err
	}

	var lowStockCount, outOfStockCount int
	for _, p := range products {
		if p.Stock == 0 {
			outOfStockCount++
		} else if p.IsLowStock(DefaultLowStockThreshold) {
			lowStockCount++
		}
	}

	return &StockReport{
		TotalProducts:   len(products),
		LowStockCount:   lowStockCount,
		OutOfStockCount: outOfStockCount,
		Products:        products,
	}, nil
}
