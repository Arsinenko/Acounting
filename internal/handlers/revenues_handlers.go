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

type RevenuesHandlers struct {
	Svc *services.RevenuesService
}

func RegisterRevenuesRoutes(rg *gin.RouterGroup, svc *services.RevenuesService) {
	h := &RevenuesHandlers{Svc: svc}
	g := rg.Group("/revenues")
	{
		g.POST("/", h.create)
		g.GET("/", h.list)
		g.GET(":id", h.get)
		g.PUT(":id", h.update)
		g.DELETE(":id", h.delete)
		g.GET("/total/:projectId", h.totalByProject)
		g.GET("/total-paid/:projectId", h.totalPaidByProject)
	}
}

// @Summary Create revenue
// @Description Create a new revenue record
// @Tags Revenues
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body map[string]string true "Revenue data"
// @Success 201 {object} gen.Revenue
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/revenues/ [post]
func (h *RevenuesHandlers) create(c *gin.Context) {
	var body struct {
		ProjectID     uuid.UUID      `json:"project_id" binding:"required"`
		CustomerID    uuid.UUID      `json:"customer_id" binding:"required"`
		RevenueType   string         `json:"revenue_type" binding:"required"`
		Description   sql.NullString `json:"description"`
		Amount        string         `json:"amount" binding:"required"`
		RevenueDate   time.Time      `json:"revenue_date" binding:"required"`
		InvoiceRef    sql.NullString `json:"invoice_ref"`
		PaymentStatus string         `json:"payment_status" binding:"required"`
		PaidAmount    sql.NullString `json:"paid_amount"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.Svc.Create(c.Request.Context(), body.ProjectID, body.CustomerID, body.RevenueType, body.Description, body.Amount, body.RevenueDate, body.InvoiceRef, body.PaymentStatus, body.PaidAmount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// @Summary Update revenue
// @Description Update existing revenue
// @Tags Revenues
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "Revenue ID"
// @Param request body gen.UpdateRevenueParams true "Revenue update"
// @Success 200 {object} gen.Revenue
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/revenues/{id} [put]
func (h *RevenuesHandlers) update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body gen.UpdateRevenueParams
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

// @Summary Get revenue by ID
// @Description Retrieve revenue by ID
// @Tags Revenues
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Revenue ID"
// @Success 200 {object} gen.Revenue
// @Failure 400 {object} map[string]string "Invalid id"
// @Failure 404 {object} map[string]string "Not found"
// @Router /api/revenues/{id} [get]
func (h *RevenuesHandlers) get(c *gin.Context) {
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

// @Summary List revenues
// @Description List revenues with filters
// @Tags Revenues
// @Security ApiKeyAuth
// @Produce json
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Param project_id query string false "Project ID"
// @Param customer_id query string false "Customer ID"
// @Param payment_status query string false "Payment status"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {array} gen.Revenue
// @Failure 400 {object} map[string]string "Invalid filters"
// @Router /api/revenues/ [get]
func (h *RevenuesHandlers) list(c *gin.Context) {
	var q struct {
		Limit               int32     `form:"limit"`
		Offset              int32     `form:"offset"`
		ProjectIDFilter     uuid.UUID `form:"project_id"`
		CustomerIDFilter    uuid.UUID `form:"customer_id"`
		PaymentStatusFilter string    `form:"payment_status"`
		StartDate           time.Time `form:"start_date" time_format:"2006-01-02"`
		EndDate             time.Time `form:"end_date" time_format:"2006-01-02"`
	}
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	items, err := h.Svc.List(c.Request.Context(), q.Limit, q.Offset, q.ProjectIDFilter, q.CustomerIDFilter, q.PaymentStatusFilter, q.StartDate, q.EndDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// @Summary Delete revenue
// @Description Delete revenue by ID
// @Tags Revenues
// @Security ApiKeyAuth
// @Param id path string true "Revenue ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/revenues/{id} [delete]
func (h *RevenuesHandlers) delete(c *gin.Context) {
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

// @Summary Total revenue by project
// @Description Get total revenue amount by project
// @Tags Revenues
// @Security ApiKeyAuth
// @Produce json
// @Param projectId path string true "Project ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/revenues/total/{projectId} [get]
func (h *RevenuesHandlers) totalByProject(c *gin.Context) {
	pid, err := uuid.Parse(c.Param("projectId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}
	row, err := h.Svc.TotalByProject(c.Request.Context(), pid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, row)
}

// @Summary Total paid revenue by project
// @Description Get total paid revenue amount by project
// @Tags Revenues
// @Security ApiKeyAuth
// @Produce json
// @Param projectId path string true "Project ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/revenues/total-paid/{projectId} [get]
func (h *RevenuesHandlers) totalPaidByProject(c *gin.Context) {
	pid, err := uuid.Parse(c.Param("projectId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}
	row, err := h.Svc.TotalPaidByProject(c.Request.Context(), pid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, row)
}
