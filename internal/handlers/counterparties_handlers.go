package handlers

import (
	"database/sql"
	"net/http"

	gen "Acouning/internal/database/gen"
	"Acouning/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
)

type CounterpartiesHandlers struct {
	Svc *services.CounterpartiesService
}

func RegisterCounterpartiesRoutes(rg *gin.RouterGroup, svc *services.CounterpartiesService) {
	h := &CounterpartiesHandlers{Svc: svc}
	g := rg.Group("/counterparties")
	{
		g.POST("/", h.create)
		g.GET("/", h.list)
		g.GET(":id", h.get)
		g.PUT(":id", h.update)
		g.DELETE(":id", h.delete)
	}
}

// @Summary Create counterparty
// @Description Create a new counterparty
// @Tags Counterparties
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body map[string]string true "Counterparty data"
// @Success 201 {object} gen.Counterparty
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/counterparties/ [post]
func (h *CounterpartiesHandlers) create(c *gin.Context) {
	var body struct {
		Name          string                `json:"name" binding:"required"`
		Type          string                `json:"type" binding:"required"`
		Inn           sql.NullString        `json:"inn"`
		Kpp           sql.NullString        `json:"kpp"`
		LegalAddress  sql.NullString        `json:"legal_address"`
		Phone         sql.NullString        `json:"phone"`
		Email         sql.NullString        `json:"email"`
		BankDetails   pqtype.NullRawMessage `json:"bank_details"`
		ContactPerson sql.NullString        `json:"contact_person"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.Svc.Create(c.Request.Context(), body.Name, body.Type, body.Inn, body.Kpp, body.LegalAddress, body.Phone, body.Email, body.ContactPerson, body.BankDetails)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// @Summary Update counterparty
// @Description Update an existing counterparty
// @Tags Counterparties
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "Counterparty ID"
// @Param request body gen.UpdateCounterpartyParams true "Counterparty update"
// @Success 200 {object} gen.Counterparty
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/counterparties/{id} [put]
func (h *CounterpartiesHandlers) update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body gen.UpdateCounterpartyParams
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

// @Summary Get counterparty by ID
// @Description Retrieve counterparty by ID
// @Tags Counterparties
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Counterparty ID"
// @Success 200 {object} gen.Counterparty
// @Failure 400 {object} map[string]string "Invalid id"
// @Failure 404 {object} map[string]string "Not found"
// @Router /api/counterparties/{id} [get]
func (h *CounterpartiesHandlers) get(c *gin.Context) {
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

// @Summary List counterparties
// @Description List counterparties with filters
// @Tags Counterparties
// @Security ApiKeyAuth
// @Produce json
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Param name query string false "Name"
// @Param type query string false "Type"
// @Success 200 {array} gen.Counterparty
// @Failure 400 {object} map[string]string "Invalid filters"
// @Router /api/counterparties/ [get]
func (h *CounterpartiesHandlers) list(c *gin.Context) {
	var q struct {
		Limit      int32  `form:"limit"`
		Offset     int32  `form:"offset"`
		NameFilter string `form:"name"`
		TypeFilter string `form:"type"`
	}
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	items, err := h.Svc.List(c.Request.Context(), q.Limit, q.Offset, q.NameFilter, q.TypeFilter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// @Summary Delete counterparty
// @Description Delete counterparty by ID
// @Tags Counterparties
// @Security ApiKeyAuth
// @Param id path string true "Counterparty ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/counterparties/{id} [delete]
func (h *CounterpartiesHandlers) delete(c *gin.Context) {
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
