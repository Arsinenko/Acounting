package handlers

import (
	"net/http"

	"Acouning/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ReportsHandlers struct {
	Svc *services.ReportsService
}

func RegisterReportsRoutes(rg *gin.RouterGroup, svc *services.ReportsService) {
	h := &ReportsHandlers{Svc: svc}
	g := rg.Group("/reports")
	{
		g.GET("/ap-aging", h.apAging)
		g.GET("/ar-aging", h.arAging)
		g.GET("/budget-vs-actual/:projectId", h.budgetVsActual)
		g.GET("/project-expense-details", h.projectExpenseDetails)
		g.GET("/project-profitability/:projectId", h.projectProfitability)
	}
}

// @Summary Accounts Payable Aging
// @Description Get AP aging report
// @Tags Reports
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {array} map[string]interface{}
// @Router /api/reports/ap-aging [get]
func (h *ReportsHandlers) apAging(c *gin.Context) {
	rows, err := h.Svc.AccountsPayableAging(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rows)
}

// @Summary Accounts Receivable Aging
// @Description Get AR aging report
// @Tags Reports
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {array} map[string]interface{}
// @Router /api/reports/ar-aging [get]
func (h *ReportsHandlers) arAging(c *gin.Context) {
	rows, err := h.Svc.AccountsReceivableAging(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rows)
}

// @Summary Budget vs Actual by project
// @Description Get budget vs actual for a project
// @Tags Reports
// @Security ApiKeyAuth
// @Produce json
// @Param projectId path string true "Project ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/reports/budget-vs-actual/{projectId} [get]
func (h *ReportsHandlers) budgetVsActual(c *gin.Context) {
	pid, err := uuid.Parse(c.Param("projectId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}
	row, err := h.Svc.BudgetVsActualByProject(c.Request.Context(), pid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, row)
}

// @Summary Project expense details
// @Description Get expense details grouped by project
// @Tags Reports
// @Security ApiKeyAuth
// @Produce json
// @Param project_id query string false "Project ID"
// @Success 200 {array} map[string]interface{}
// @Failure 400 {object} map[string]string "Invalid filters"
// @Router /api/reports/project-expense-details [get]
func (h *ReportsHandlers) projectExpenseDetails(c *gin.Context) {
	var q struct {
		ProjectID uuid.NullUUID `form:"project_id"`
	}
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	rows, err := h.Svc.ProjectExpenseDetails(c.Request.Context(), q.ProjectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rows)
}

// @Summary Project profitability
// @Description Get project profitability
// @Tags Reports
// @Security ApiKeyAuth
// @Produce json
// @Param projectId path string true "Project ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/reports/project-profitability/{projectId} [get]
func (h *ReportsHandlers) projectProfitability(c *gin.Context) {
	pid, err := uuid.Parse(c.Param("projectId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}
	row, err := h.Svc.ProjectProfitability(c.Request.Context(), pid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, row)
}
