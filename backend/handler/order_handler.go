package handler

import (
	"encoding/json"
	"net/http"
	"restoran_pos/domain"
	"restoran_pos/dto"
	"restoran_pos/service"
	"restoran_pos/websocket"
	"strconv"

	"github.com/gin-gonic/gin"
)

// OrderHandler handles HTTP requests for orders
type OrderHandler struct {
	service *service.OrderService
	hub     *websocket.Hub
}

// NewOrderHandler creates a new OrderHandler
func NewOrderHandler(service *service.OrderService, hub *websocket.Hub) *OrderHandler {
	return &OrderHandler{
		service: service,
		hub:     hub,
	}
}

// GetAll returns all orders
// GET /api/v1/orders
func (h *OrderHandler) GetAll(c *gin.Context) {
	orders, err := h.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse("Orders retrieved successfully", orders))
}

// GetByID returns an order by ID
// GET /api/v1/orders/:id
func (h *OrderHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid order ID"))
		return
	}

	order, err := h.service.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse("Order retrieved successfully", order))
}

// GetByInvoice returns an order by invoice ID
// GET /api/v1/orders/invoice/:invoiceId
func (h *OrderHandler) GetByInvoice(c *gin.Context) {
	invoiceID := c.Param("invoiceId")
	if invoiceID == "" {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invoice ID is required"))
		return
	}

	order, err := h.service.GetByInvoiceID(invoiceID)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse("Order retrieved successfully", order))
}

// GetPending returns pending orders
// GET /api/v1/orders/pending
func (h *OrderHandler) GetPending(c *gin.Context) {
	orders, err := h.service.GetPendingOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse("Pending orders retrieved successfully", orders))
}

// Create creates a new order
// POST /api/v1/orders
func (h *OrderHandler) Create(c *gin.Context) {
	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(err.Error()))
		return
	}

	// Convert request to service input
	items := make([]service.OrderItemInput, len(req.Items))
	for i, item := range req.Items {
		items[i] = service.OrderItemInput{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	}

	input := service.CreateOrderInput{
		CustomerName: req.CustomerName,
		Items:        items,
	}

	order, err := h.service.Create(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(err.Error()))
		return
	}

	// Broadcast new order via WebSocket
	if h.hub != nil {
		message := map[string]interface{}{
			"type": "new_order",
			"data": order,
		}
		if msgBytes, err := json.Marshal(message); err == nil {
			h.hub.Broadcast(msgBytes)
		}
	}

	c.JSON(http.StatusCreated, dto.NewSuccessResponse("Order created successfully", order))
}

// ProcessPayment processes payment for an order
// POST /api/v1/orders/:id/pay
func (h *OrderHandler) ProcessPayment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid order ID"))
		return
	}

	var req dto.PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(err.Error()))
		return
	}

	input := service.PaymentInput{
		Method:       domain.PaymentMethod(req.Method),
		CashReceived: req.CashReceived,
		PaymentRef:   req.PaymentRef,
	}

	order, err := h.service.ProcessPayment(uint(id), input)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse("Payment processed successfully", order))
}

// CancelOrder cancels an order
// PATCH /api/v1/orders/:id/cancel
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid order ID"))
		return
	}

	order, err := h.service.CancelOrder(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse("Order cancelled successfully", order))
}
