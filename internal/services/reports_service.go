package services

import (
	"context"
	"database/sql"

	gen "Acouning/internal/database/gen"
	"github.com/google/uuid"
)

type ReportsService struct {
	db      gen.DBTX
	queries *gen.Queries
}

func NewReportsService(db gen.DBTX) *ReportsService {
	return &ReportsService{db: db, queries: gen.New(db)}
}

func (s *ReportsService) WithTx(tx *sql.Tx) *ReportsService {
	return &ReportsService{db: tx, queries: s.queries.WithTx(tx)}
}

func (s *ReportsService) AccountsPayableAging(ctx context.Context) ([]gen.GetAccountsPayableAgingRow, error) {
	return s.queries.GetAccountsPayableAging(ctx)
}

func (s *ReportsService) AccountsReceivableAging(ctx context.Context) ([]gen.GetAccountsReceivableAgingRow, error) {
	return s.queries.GetAccountsReceivableAging(ctx)
}

func (s *ReportsService) BudgetVsActualByProject(ctx context.Context, projectID uuid.UUID) (gen.GetBudgetVsActualByProjectRow, error) {
	return s.queries.GetBudgetVsActualByProject(ctx, projectID)
}

func (s *ReportsService) ProjectExpenseDetails(ctx context.Context, projectID uuid.NullUUID) ([]gen.GetProjectExpenseDetailsRow, error) {
	return s.queries.GetProjectExpenseDetails(ctx, projectID)
}

func (s *ReportsService) ProjectProfitability(ctx context.Context, projectID uuid.UUID) (gen.GetProjectProfitabilityRow, error) {
	return s.queries.GetProjectProfitability(ctx, projectID)
}
