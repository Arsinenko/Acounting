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

type JournalHandlers struct {
	Svc *services.JournalService
}

func RegisterJournalRoutes(rg *gin.RouterGroup, svc *services.JournalService) {
	h := &JournalHandlers{Svc: svc}
	g := rg.Group("/journal")
	{
		g.POST("/", h.create)
		g.GET("/", h.list)
		g.GET(":id", h.get)
		g.PUT(":id", h.update)
		g.DELETE(":id", h.delete)
		g.GET("/by-source", h.bySource)
	}
}

// @Summary Create journal entry
// @Description Create a new journal entry
// @Tags Journal
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body map[string]string true "Journal entry data"
// @Success 201 {object} gen.JournalEntry
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/journal/ [post]
func (h *JournalHandlers) create(c *gin.Context) {
	var body struct {
		EntryDate          time.Time      `json:"entry_date" binding:"required"`
		Description        sql.NullString `json:"description"`
		DebitAccount       string         `json:"debit_account" binding:"required"`
		CreditAccount      string         `json:"credit_account" binding:"required"`
		Amount             string         `json:"amount" binding:"required"`
		SourceDocumentID   uuid.NullUUID  `json:"source_document_id"`
		SourceDocumentType sql.NullString `json:"source_document_type"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	uidStr, _ := c.Get("user_id")
	uid, _ := uuid.Parse(uidStr.(string))
	item, err := h.Svc.Create(c.Request.Context(), body.EntryDate, body.Description, body.DebitAccount, body.CreditAccount, body.Amount, body.SourceDocumentID, body.SourceDocumentType, uid)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// @Summary Update journal entry
// @Description Update an existing journal entry
// @Tags Journal
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "Journal ID"
// @Param request body gen.UpdateJournalEntryParams true "Update params"
// @Success 200 {object} gen.JournalEntry
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/journal/{id} [put]
func (h *JournalHandlers) update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body gen.UpdateJournalEntryParams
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

// @Summary Get journal entry
// @Description Get journal entry by ID
// @Tags Journal
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Journal ID"
// @Success 200 {object} gen.JournalEntry
// @Failure 400 {object} map[string]string "Invalid id"
// @Failure 404 {object} map[string]string "Not found"
// @Router /api/journal/{id} [get]
func (h *JournalHandlers) get(c *gin.Context) {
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

// @Summary List journal entries
// @Description List journal entries with filters
// @Tags Journal
// @Security ApiKeyAuth
// @Produce json
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param debit_account query string false "Debit account"
// @Param credit_account query string false "Credit account"
// @Success 200 {array} gen.JournalEntry
// @Failure 400 {object} map[string]string "Invalid filters"
// @Router /api/journal/ [get]
func (h *JournalHandlers) list(c *gin.Context) {
	var q struct {
		Limit         int32     `form:"limit"`
		Offset        int32     `form:"offset"`
		StartDate     time.Time `form:"start_date" time_format:"2006-01-02"`
		EndDate       time.Time `form:"end_date" time_format:"2006-01-02"`
		DebitAccount  string    `form:"debit_account"`
		CreditAccount string    `form:"credit_account"`
	}
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	items, err := h.Svc.List(c.Request.Context(), q.Limit, q.Offset, q.StartDate, q.EndDate, q.DebitAccount, q.CreditAccount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// @Summary Delete journal entry
// @Description Delete journal entry by ID
// @Tags Journal
// @Security ApiKeyAuth
// @Param id path string true "Journal ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/journal/{id} [delete]
func (h *JournalHandlers) delete(c *gin.Context) {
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

// @Summary Get by source document
// @Description Get journal entries by source document
// @Tags Journal
// @Security ApiKeyAuth
// @Produce json
// @Param source_document_id query string true "Source document ID"
// @Param source_document_type query string true "Source document type"
// @Success 200 {array} gen.JournalEntry
// @Failure 400 {object} map[string]string "Invalid filters"
// @Router /api/journal/by-source [get]
func (h *JournalHandlers) bySource(c *gin.Context) {
	var q struct {
		SourceDocumentID   uuid.NullUUID  `form:"source_document_id" binding:"required"`
		SourceDocumentType sql.NullString `form:"source_document_type" binding:"required"`
	}
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	items, err := h.Svc.GetBySourceDocument(c.Request.Context(), q.SourceDocumentID, q.SourceDocumentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}
