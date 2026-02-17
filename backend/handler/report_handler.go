package handler

import (
	"net/http"
	"restoran_pos/dto"
	"restoran_pos/service"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// ReportHandler handles HTTP requests for reports
type ReportHandler struct {
	service *service.ReportService
}

// NewReportHandler creates a new ReportHandler
func NewReportHandler(service *service.ReportService) *ReportHandler {
	return &ReportHandler{service: service}
}

// GetDashboard returns dashboard summary
// GET /api/v1/reports/dashboard
func (h *ReportHandler) GetDashboard(c *gin.Context) {
	summary, err := h.service.GetDashboardSummary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse("Dashboard summary retrieved successfully", summary))
}

// GetSalesReport returns sales report
// GET /api/v1/reports/sales?start_date=2024-01-01&end_date=2024-01-31
func (h *ReportHandler) GetSalesReport(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("start_date and end_date are required"))
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid start_date format, use YYYY-MM-DD"))
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid end_date format, use YYYY-MM-DD"))
		return
	}

	if endDate.Before(startDate) {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("end_date must be after start_date"))
		return
	}

	report, err := h.service.GetSalesReport(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse("Sales report retrieved successfully", report))
}

// GetProductReport returns best-selling products report
// GET /api/v1/reports/products?start_date=2024-01-01&end_date=2024-01-31&limit=10
func (h *ReportHandler) GetProductReport(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("start_date and end_date are required"))
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid start_date format, use YYYY-MM-DD"))
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid end_date format, use YYYY-MM-DD"))
		return
	}

	limit := 10
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	report, err := h.service.GetProductReport(startDate, endDate, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse("Product report retrieved successfully", report))
}

// GetStockReport returns stock report
// GET /api/v1/reports/stock
func (h *ReportHandler) GetStockReport(c *gin.Context) {
	report, err := h.service.GetStockReport()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse("Stock report retrieved successfully", report))
}
