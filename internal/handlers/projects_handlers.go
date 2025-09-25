package handlers

import (
	"database/sql"
	"net/http"
	"time"

	gen "Acouning/internal/database/gen"
	"Acouning/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
)

type ProjectsHandlers struct {
	Svc *services.ProjectsService
}

func RegisterProjectsRoutes(rg *gin.RouterGroup, svc *services.ProjectsService) {
	h := &ProjectsHandlers{Svc: svc}
	g := rg.Group("/projects")
	{
		g.POST("/", h.create)
		g.GET("/", h.list)
		g.GET(":id", h.get)
		g.PUT(":id", h.update)
		g.DELETE(":id", h.delete)
		g.GET(":id/with-customer", h.getWithCustomer)

		eg := g.Group(":id/estimates")
		{
			eg.POST("/", h.createEstimate)
			eg.GET("/", h.listEstimates)
		}
	}
}

// @Summary Create project
// @Description Create a new project
// @Tags Projects
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body map[string]string true "Project data"
// @Success 201 {object} gen.Project
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/projects/ [post]
func (h *ProjectsHandlers) create(c *gin.Context) {
	var body struct {
		Name          string         `json:"name" binding:"required"`
		Description   sql.NullString `json:"description"`
		StartDate     time.Time      `json:"start_date" binding:"required"`
		EndDate       sql.NullTime   `json:"end_date"`
		Status        string         `json:"status" binding:"required"`
		BudgetAmount  string         `json:"budget_amount" binding:"required"`
		EstimatedCost sql.NullString `json:"estimated_cost"`
		CustomerID    uuid.UUID      `json:"customer_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.Svc.Create(c.Request.Context(), body.Name, body.Description, body.StartDate, body.EndDate, body.Status, body.BudgetAmount, body.EstimatedCost, body.CustomerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// @Summary Update project
// @Description Update an existing project
// @Tags Projects
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param request body gen.UpdateProjectParams true "Project update"
// @Success 200 {object} gen.Project
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/projects/{id} [put]
func (h *ProjectsHandlers) update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body gen.UpdateProjectParams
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

// @Summary Get project
// @Description Get project by ID
// @Tags Projects
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Project ID"
// @Success 200 {object} gen.Project
// @Failure 400 {object} map[string]string "Invalid id"
// @Failure 404 {object} map[string]string "Not found"
// @Router /api/projects/{id} [get]
func (h *ProjectsHandlers) get(c *gin.Context) {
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

// @Summary Get project with customer
// @Description Get project and customer details
// @Tags Projects
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Project ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string "Invalid id"
// @Failure 404 {object} map[string]string "Not found"
// @Router /api/projects/{id}/with-customer [get]
func (h *ProjectsHandlers) getWithCustomer(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	row, err := h.Svc.GetWithCustomer(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, row)
}

// @Summary List projects
// @Description List projects with filters
// @Tags Projects
// @Security ApiKeyAuth
// @Produce json
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Param status query string false "Status"
// @Param customer_id query string false "Customer ID"
// @Success 200 {array} gen.Project
// @Failure 400 {object} map[string]string "Invalid filters"
// @Router /api/projects/ [get]
func (h *ProjectsHandlers) list(c *gin.Context) {
	var q struct {
		Limit            int32     `form:"limit"`
		Offset           int32     `form:"offset"`
		StatusFilter     string    `form:"status"`
		CustomerIDFilter uuid.UUID `form:"customer_id"`
	}
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	items, err := h.Svc.List(c.Request.Context(), q.Limit, q.Offset, q.StatusFilter, q.CustomerIDFilter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// @Summary Delete project
// @Description Delete project by ID
// @Tags Projects
// @Security ApiKeyAuth
// @Param id path string true "Project ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/projects/{id} [delete]
func (h *ProjectsHandlers) delete(c *gin.Context) {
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

// @Summary Create project estimate
// @Description Create a new estimate for a project
// @Tags Projects
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param request body map[string]string true "Estimate data"
// @Success 201 {object} gen.ProjectEstimate
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/projects/{id}/estimates/ [post]
func (h *ProjectsHandlers) createEstimate(c *gin.Context) {
	pid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}
	var body struct {
		Version      string                `json:"version" binding:"required"`
		EstimateDate time.Time             `json:"estimate_date" binding:"required"`
		TotalAmount  string                `json:"total_amount" binding:"required"`
		Details      pqtype.NullRawMessage `json:"details"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.Svc.CreateEstimate(c.Request.Context(), pid, body.Version, body.EstimateDate, body.TotalAmount, body.Details)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// @Summary List project estimates
// @Description List estimates for a project
// @Tags Projects
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Project ID"
// @Success 200 {array} gen.ProjectEstimate
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/projects/{id}/estimates/ [get]
func (h *ProjectsHandlers) listEstimates(c *gin.Context) {
	pid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}
	items, err := h.Svc.ListEstimates(c.Request.Context(), pid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}
