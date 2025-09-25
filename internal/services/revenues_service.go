package services

import (
	"context"
	"database/sql"
	"errors"
	"time"

	gen "Acouning/internal/database/gen"
	"github.com/google/uuid"
)

type RevenuesService struct {
	db      gen.DBTX
	queries *gen.Queries
}

func NewRevenuesService(db gen.DBTX) *RevenuesService {
	return &RevenuesService{db: db, queries: gen.New(db)}
}

func (s *RevenuesService) WithTx(tx *sql.Tx) *RevenuesService {
	return &RevenuesService{db: tx, queries: s.queries.WithTx(tx)}
}

func (s *RevenuesService) Create(ctx context.Context, projectID, customerID uuid.UUID, revenueType string, description sql.NullString, amount string, revenueDate time.Time, invoiceRef sql.NullString, paymentStatus string, paidAmount sql.NullString) (gen.Revenue, error) {
	if projectID == uuid.Nil || customerID == uuid.Nil || revenueType == "" || amount == "" || paymentStatus == "" {
		return gen.Revenue{}, errors.New("projectID, customerID, revenueType, amount, paymentStatus are required")
	}
	return s.queries.CreateRevenue(ctx, gen.CreateRevenueParams{
		ProjectID:     projectID,
		CustomerID:    customerID,
		RevenueType:   revenueType,
		Description:   description,
		Amount:        amount,
		RevenueDate:   revenueDate,
		InvoiceRef:    invoiceRef,
		PaymentStatus: paymentStatus,
		PaidAmount:    paidAmount,
	})
}

func (s *RevenuesService) Update(ctx context.Context, arg gen.UpdateRevenueParams) (gen.Revenue, error) {
	if arg.ID == uuid.Nil || arg.ProjectID == uuid.Nil || arg.CustomerID == uuid.Nil || arg.RevenueType == "" || arg.Amount == "" || arg.PaymentStatus == "" {
		return gen.Revenue{}, errors.New("invalid update params")
	}
	return s.queries.UpdateRevenue(ctx, arg)
}

func (s *RevenuesService) GetByID(ctx context.Context, id uuid.UUID) (gen.Revenue, error) {
	return s.queries.GetRevenueByID(ctx, id)
}

func (s *RevenuesService) List(ctx context.Context, limit, offset int32, projectIDFilter, customerIDFilter uuid.UUID, paymentStatusFilter string, startDate, endDate time.Time) ([]gen.Revenue, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.queries.ListRevenues(ctx, gen.ListRevenuesParams{
		Limit:               limit,
		Offset:              offset,
		ProjectIDFilter:     projectIDFilter,
		CustomerIDFilter:    customerIDFilter,
		PaymentStatusFilter: paymentStatusFilter,
		StartDateFilter:     startDate,
		EndDateFilter:       endDate,
	})
}

func (s *RevenuesService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.queries.DeleteRevenue(ctx, id)
}

// Aggregations
func (s *RevenuesService) TotalByProject(ctx context.Context, projectID uuid.UUID) (interface{}, error) {
	return s.queries.GetTotalRevenuesByProject(ctx, projectID)
}

func (s *RevenuesService) TotalPaidByProject(ctx context.Context, projectID uuid.UUID) (interface{}, error) {
	return s.queries.GetTotalPaidRevenuesByProject(ctx, projectID)
}
