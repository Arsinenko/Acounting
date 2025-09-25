package services

import (
	"context"
	"database/sql"
	"errors"
	"time"

	gen "Acouning/internal/database/gen"
	"github.com/google/uuid"
)

type ExpensesService struct {
	db      gen.DBTX
	queries *gen.Queries
}

func NewExpensesService(db gen.DBTX) *ExpensesService {
	return &ExpensesService{db: db, queries: gen.New(db)}
}

func (s *ExpensesService) WithTx(tx *sql.Tx) *ExpensesService {
	return &ExpensesService{db: tx, queries: s.queries.WithTx(tx)}
}

func (s *ExpensesService) Create(ctx context.Context, projectID uuid.NullUUID, counterpartyID uuid.NullUUID, expenseType string, description sql.NullString, amount string, expenseDate time.Time, documentRef sql.NullString, status string) (gen.Expense, error) {
	if expenseType == "" || amount == "" || status == "" {
		return gen.Expense{}, errors.New("expenseType, amount, status are required")
	}
	return s.queries.CreateExpense(ctx, gen.CreateExpenseParams{
		ProjectID:      projectID,
		CounterpartyID: counterpartyID,
		ExpenseType:    expenseType,
		Description:    description,
		Amount:         amount,
		ExpenseDate:    expenseDate,
		DocumentRef:    documentRef,
		Status:         status,
	})
}

func (s *ExpensesService) Update(ctx context.Context, arg gen.UpdateExpenseParams) (gen.Expense, error) {
	if arg.ID == uuid.Nil || arg.ExpenseType == "" || arg.Amount == "" || arg.Status == "" {
		return gen.Expense{}, errors.New("invalid update params")
	}
	return s.queries.UpdateExpense(ctx, arg)
}

func (s *ExpensesService) GetByID(ctx context.Context, id uuid.UUID) (gen.Expense, error) {
	return s.queries.GetExpenseByID(ctx, id)
}

func (s *ExpensesService) List(ctx context.Context, limit, offset int32, projectIDFilter, counterpartyIDFilter uuid.UUID, expenseTypeFilter, statusFilter string, startDate, endDate time.Time) ([]gen.Expense, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.queries.ListExpenses(ctx, gen.ListExpensesParams{
		Limit:                limit,
		Offset:               offset,
		ProjectIDFilter:      projectIDFilter,
		CounterpartyIDFilter: counterpartyIDFilter,
		ExpenseTypeFilter:    expenseTypeFilter,
		StatusFilter:         statusFilter,
		StartDateFilter:      startDate,
		EndDateFilter:        endDate,
	})
}

func (s *ExpensesService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.queries.DeleteExpense(ctx, id)
}

// Material expenses
func (s *ExpensesService) AddMaterial(ctx context.Context, expenseID uuid.UUID, materialName, unit, quantity, unitPrice string) (gen.MaterialExpense, error) {
	if expenseID == uuid.Nil || materialName == "" || unit == "" || quantity == "" || unitPrice == "" {
		return gen.MaterialExpense{}, errors.New("all fields are required")
	}
	return s.queries.CreateMaterialExpense(ctx, gen.CreateMaterialExpenseParams{
		ExpenseID:    expenseID,
		MaterialName: materialName,
		Unit:         unit,
		Quantity:     quantity,
		UnitPrice:    unitPrice,
	})
}

func (s *ExpensesService) UpdateMaterial(ctx context.Context, arg gen.UpdateMaterialExpenseParams) (gen.MaterialExpense, error) {
	if arg.ID == uuid.Nil || arg.MaterialName == "" || arg.Unit == "" || arg.Quantity == "" || arg.UnitPrice == "" {
		return gen.MaterialExpense{}, errors.New("invalid update params")
	}
	return s.queries.UpdateMaterialExpense(ctx, arg)
}

func (s *ExpensesService) DeleteMaterial(ctx context.Context, id uuid.UUID) error {
	return s.queries.DeleteMaterialExpense(ctx, id)
}

func (s *ExpensesService) GetMaterials(ctx context.Context, expenseID uuid.UUID) ([]gen.MaterialExpense, error) {
	if expenseID == uuid.Nil {
		return nil, errors.New("expenseID is required")
	}
	return s.queries.GetMaterialExpensesByExpenseID(ctx, expenseID)
}

// Payroll expenses
func (s *ExpensesService) AddPayroll(ctx context.Context, expenseID uuid.UUID, employeeName string, position sql.NullString, periodStart, periodEnd time.Time, hourlyRate, hoursWorked sql.NullString, salaryAmount string) (gen.PayrollExpense, error) {
	if expenseID == uuid.Nil || employeeName == "" || salaryAmount == "" {
		return gen.PayrollExpense{}, errors.New("expenseID, employeeName, salaryAmount are required")
	}
	return s.queries.CreatePayrollExpense(ctx, gen.CreatePayrollExpenseParams{
		ExpenseID:    expenseID,
		EmployeeName: employeeName,
		Position:     position,
		PeriodStart:  periodStart,
		PeriodEnd:    periodEnd,
		HourlyRate:   hourlyRate,
		HoursWorked:  hoursWorked,
		SalaryAmount: salaryAmount,
	})
}

func (s *ExpensesService) UpdatePayroll(ctx context.Context, arg gen.UpdatePayrollExpenseParams) (gen.PayrollExpense, error) {
	if arg.ID == uuid.Nil || arg.EmployeeName == "" || arg.SalaryAmount == "" {
		return gen.PayrollExpense{}, errors.New("invalid update params")
	}
	return s.queries.UpdatePayrollExpense(ctx, arg)
}

func (s *ExpensesService) DeletePayroll(ctx context.Context, id uuid.UUID) error {
	return s.queries.DeletePayrollExpense(ctx, id)
}

func (s *ExpensesService) GetPayrolls(ctx context.Context, expenseID uuid.UUID) ([]gen.PayrollExpense, error) {
	if expenseID == uuid.Nil {
		return nil, errors.New("expenseID is required")
	}
	return s.queries.GetPayrollExpensesByExpenseID(ctx, expenseID)
}

// Aggregations
func (s *ExpensesService) TotalByProject(ctx context.Context, projectID uuid.NullUUID) (interface{}, error) {
	return s.queries.GetTotalExpensesByProject(ctx, projectID)
}
