package handlers

import (
	"database/sql"
	"net/http"
	"time"

	gen "Acouning/internal/database/gen"
	"Acouning/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentsHandlers struct {
	Svc *services.PaymentsService
}

func RegisterPaymentsRoutes(rg *gin.RouterGroup, svc *services.PaymentsService) {
	h := &PaymentsHandlers{Svc: svc}
	g := rg.Group("/payments")
	{
		g.POST("/", h.create)
		g.GET("/", h.list)
		g.GET(":id", h.get)
		g.PUT(":id", h.update)
		g.DELETE(":id", h.delete)
	}
}

// @Summary Create payment
// @Description Create a new payment transaction
// @Tags Payments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body map[string]string true "Payment data"
// @Success 201 {object} gen.Payment
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/payments/ [post]
func (h *PaymentsHandlers) create(c *gin.Context) {
	var body struct {
		TransactionType string         `json:"transaction_type" binding:"required"`
		Amount          string         `json:"amount" binding:"required"`
		PaymentDate     time.Time      `json:"payment_date" binding:"required"`
		Description     sql.NullString `json:"description"`
		RelatedToID     uuid.NullUUID  `json:"related_to_id"`
		RelatedToType   sql.NullString `json:"related_to_type"`
		CounterpartyID  uuid.NullUUID  `json:"counterparty_id"`
		BankAccount     sql.NullString `json:"bank_account"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.Svc.Create(c.Request.Context(), body.TransactionType, body.Amount, body.PaymentDate, body.Description, body.RelatedToID, body.RelatedToType, body.CounterpartyID, body.BankAccount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// @Summary Update payment
// @Description Update existing payment
// @Tags Payments
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "Payment ID"
// @Param request body gen.UpdatePaymentParams true "Payment update"
// @Success 200 {object} gen.Payment
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/payments/{id} [put]
func (h *PaymentsHandlers) update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body gen.UpdatePaymentParams
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	body.ID = id
	item, err := h.Svc.Update(c.Request.Context(), body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

// @Summary Get payment by ID
// @Description Retrieve payment by ID
// @Tags Payments
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Payment ID"
// @Success 200 {object} gen.Payment
// @Failure 400 {object} map[string]string "Invalid id"
// @Failure 404 {object} map[string]string "Not found"
// @Router /api/payments/{id} [get]
func (h *PaymentsHandlers) get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	item, err := h.Svc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, item)
}

// @Summary List payments
// @Description List payments with filters
// @Tags Payments
// @Security ApiKeyAuth
// @Produce json
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Param transaction_type query string false "Transaction type"
// @Param counterparty_id query string false "Counterparty ID"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {array} gen.Payment
// @Failure 400 {object} map[string]string "Invalid filters"
// @Router /api/payments/ [get]
func (h *PaymentsHandlers) list(c *gin.Context) {
	var q struct {
		Limit                 int32     `form:"limit"`
		Offset                int32     `form:"offset"`
		TransactionTypeFilter string    `form:"transaction_type"`
		CounterpartyIDFilter  uuid.UUID `form:"counterparty_id"`
		StartDate             time.Time `form:"start_date" time_format:"2006-01-02"`
		EndDate               time.Time `form:"end_date" time_format:"2006-01-02"`
	}
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	items, err := h.Svc.List(c.Request.Context(), q.Limit, q.Offset, q.TransactionTypeFilter, q.CounterpartyIDFilter, q.StartDate, q.EndDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// @Summary Delete payment
// @Description Delete payment by ID
// @Tags Payments
// @Security ApiKeyAuth
// @Param id path string true "Payment ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/payments/{id} [delete]
func (h *PaymentsHandlers) delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.Svc.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
