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

type ExpensesHandlers struct {
	Svc *services.ExpensesService
}

func RegisterExpensesRoutes(rg *gin.RouterGroup, svc *services.ExpensesService) {
	h := &ExpensesHandlers{Svc: svc}
	g := rg.Group("/expenses")
	{
		g.POST("/", h.create)
		g.GET("/", h.list)
		g.GET(":id", h.get)
		g.PUT(":id", h.update)
		g.DELETE(":id", h.delete)

		mg := g.Group(":id/materials")
		{
			mg.POST("/", h.addMaterial)
			mg.GET("/", h.getMaterials)
			mg.PUT(":materialId", h.updateMaterial)
			mg.DELETE(":materialId", h.deleteMaterial)
		}

		pg := g.Group(":id/payrolls")
		{
			pg.POST("/", h.addPayroll)
			pg.GET("/", h.getPayrolls)
			pg.PUT(":payrollId", h.updatePayroll)
			pg.DELETE(":payrollId", h.deletePayroll)
		}
	}
}

// @Summary Create expense
// @Description Create a new expense entry
// @Tags Expenses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body map[string]string true "Expense data"
// @Success 201 {object} gen.Expense
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/expenses/ [post]
func (h *ExpensesHandlers) create(c *gin.Context) {
	var body struct {
		ProjectID      uuid.NullUUID  `json:"project_id"`
		CounterpartyID uuid.NullUUID  `json:"counterparty_id"`
		ExpenseType    string         `json:"expense_type" binding:"required"`
		Description    sql.NullString `json:"description"`
		Amount         string         `json:"amount" binding:"required"`
		ExpenseDate    time.Time      `json:"expense_date" binding:"required"`
		DocumentRef    sql.NullString `json:"document_ref"`
		Status         string         `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.Svc.Create(c.Request.Context(), body.ProjectID, body.CounterpartyID, body.ExpenseType, body.Description, body.Amount, body.ExpenseDate, body.DocumentRef, body.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// @Summary Update expense
// @Description Update an existing expense
// @Tags Expenses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "Expense ID"
// @Param request body gen.UpdateExpenseParams true "Expense update"
// @Success 200 {object} gen.Expense
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/expenses/{id} [put]
func (h *ExpensesHandlers) update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body gen.UpdateExpenseParams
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

// @Summary Get expense by ID
// @Description Retrieve a specific expense by ID
// @Tags Expenses
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Expense ID"
// @Success 200 {object} gen.Expense
// @Failure 400 {object} map[string]string "Invalid id"
// @Failure 404 {object} map[string]string "Not found"
// @Router /api/expenses/{id} [get]
func (h *ExpensesHandlers) get(c *gin.Context) {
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

// @Summary List expenses
// @Description List expenses with optional filters
// @Tags Expenses
// @Security ApiKeyAuth
// @Produce json
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Param project_id query string false "Project ID"
// @Param counterparty_id query string false "Counterparty ID"
// @Param expense_type query string false "Expense type"
// @Param status query string false "Status"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {array} gen.Expense
// @Failure 400 {object} map[string]string "Invalid filters"
// @Router /api/expenses/ [get]
func (h *ExpensesHandlers) list(c *gin.Context) {
	var q struct {
		Limit                int32     `form:"limit"`
		Offset               int32     `form:"offset"`
		ProjectIDFilter      uuid.UUID `form:"project_id"`
		CounterpartyIDFilter uuid.UUID `form:"counterparty_id"`
		ExpenseTypeFilter    string    `form:"expense_type"`
		StatusFilter         string    `form:"status"`
		StartDate            time.Time `form:"start_date" time_format:"2006-01-02"`
		EndDate              time.Time `form:"end_date" time_format:"2006-01-02"`
	}
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	items, err := h.Svc.List(c.Request.Context(), q.Limit, q.Offset, q.ProjectIDFilter, q.CounterpartyIDFilter, q.ExpenseTypeFilter, q.StatusFilter, q.StartDate, q.EndDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// @Summary Delete expense
// @Description Delete an expense by ID
// @Tags Expenses
// @Security ApiKeyAuth
// @Param id path string true "Expense ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/expenses/{id} [delete]
func (h *ExpensesHandlers) delete(c *gin.Context) {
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

// materials
// @Summary Add material to expense
// @Description Add material cost to an expense
// @Tags Expenses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "Expense ID"
// @Param request body map[string]string true "Material data"
// @Success 201 {object} gen.MaterialExpense
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/expenses/{id}/materials/ [post]
func (h *ExpensesHandlers) addMaterial(c *gin.Context) {
	expenseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid expense id"})
		return
	}
	var body struct {
		MaterialName string `json:"material_name" binding:"required"`
		Unit         string `json:"unit" binding:"required"`
		Quantity     string `json:"quantity" binding:"required"`
		UnitPrice    string `json:"unit_price" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.Svc.AddMaterial(c.Request.Context(), expenseID, body.MaterialName, body.Unit, body.Quantity, body.UnitPrice)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// @Summary Update material
// @Description Update a material expense
// @Tags Expenses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param materialId path string true "Material ID"
// @Param request body gen.UpdateMaterialExpenseParams true "Material update"
// @Success 200 {object} gen.MaterialExpense
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/expenses/{id}/materials/{materialId} [put]
func (h *ExpensesHandlers) updateMaterial(c *gin.Context) {
	id, err := uuid.Parse(c.Param("materialId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid material id"})
		return
	}
	var body gen.UpdateMaterialExpenseParams
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	body.ID = id
	item, err := h.Svc.UpdateMaterial(c.Request.Context(), body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

// @Summary Delete material
// @Description Delete a material expense
// @Tags Expenses
// @Security ApiKeyAuth
// @Param materialId path string true "Material ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/expenses/{id}/materials/{materialId} [delete]
func (h *ExpensesHandlers) deleteMaterial(c *gin.Context) {
	id, err := uuid.Parse(c.Param("materialId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid material id"})
		return
	}
	if err := h.Svc.DeleteMaterial(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Get materials
// @Description List materials for an expense
// @Tags Expenses
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Expense ID"
// @Success 200 {array} gen.MaterialExpense
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/expenses/{id}/materials/ [get]
func (h *ExpensesHandlers) getMaterials(c *gin.Context) {
	expenseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid expense id"})
		return
	}
	items, err := h.Svc.GetMaterials(c.Request.Context(), expenseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// payrolls
// @Summary Add payroll to expense
// @Description Add payroll cost to an expense
// @Tags Expenses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "Expense ID"
// @Param request body map[string]string true "Payroll data"
// @Success 201 {object} gen.PayrollExpense
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/expenses/{id}/payrolls/ [post]
func (h *ExpensesHandlers) addPayroll(c *gin.Context) {
	expenseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid expense id"})
		return
	}
	var body struct {
		EmployeeName string         `json:"employee_name" binding:"required"`
		Position     sql.NullString `json:"position"`
		PeriodStart  time.Time      `json:"period_start" binding:"required"`
		PeriodEnd    time.Time      `json:"period_end" binding:"required"`
		HourlyRate   sql.NullString `json:"hourly_rate"`
		HoursWorked  sql.NullString `json:"hours_worked"`
		SalaryAmount string         `json:"salary_amount" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.Svc.AddPayroll(c.Request.Context(), expenseID, body.EmployeeName, body.Position, body.PeriodStart, body.PeriodEnd, body.HourlyRate, body.HoursWorked, body.SalaryAmount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// @Summary Update payroll
// @Description Update payroll expense
// @Tags Expenses
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payrollId path string true "Payroll ID"
// @Param request body gen.UpdatePayrollExpenseParams true "Payroll update"
// @Success 200 {object} gen.PayrollExpense
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/expenses/{id}/payrolls/{payrollId} [put]
func (h *ExpensesHandlers) updatePayroll(c *gin.Context) {
	id, err := uuid.Parse(c.Param("payrollId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payroll id"})
		return
	}
	var body gen.UpdatePayrollExpenseParams
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	body.ID = id
	item, err := h.Svc.UpdatePayroll(c.Request.Context(), body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

// @Summary Delete payroll
// @Description Delete a payroll expense
// @Tags Expenses
// @Security ApiKeyAuth
// @Param payrollId path string true "Payroll ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/expenses/{id}/payrolls/{payrollId} [delete]
func (h *ExpensesHandlers) deletePayroll(c *gin.Context) {
	id, err := uuid.Parse(c.Param("payrollId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payroll id"})
		return
	}
	if err := h.Svc.DeletePayroll(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Get payrolls
// @Description List payrolls for an expense
// @Tags Expenses
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "Expense ID"
// @Success 200 {array} gen.PayrollExpense
// @Failure 400 {object} map[string]string "Invalid id"
// @Router /api/expenses/{id}/payrolls/ [get]
func (h *ExpensesHandlers) getPayrolls(c *gin.Context) {
	expenseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid expense id"})
		return
	}
	items, err := h.Svc.GetPayrolls(c.Request.Context(), expenseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}
