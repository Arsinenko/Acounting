package services

import (
	"context"
	"database/sql"
	"errors"
	"time"

	gen "Acouning/internal/database/gen"
	"github.com/google/uuid"
)

type PaymentsService struct {
	db      gen.DBTX
	queries *gen.Queries
}

func NewPaymentsService(db gen.DBTX) *PaymentsService {
	return &PaymentsService{db: db, queries: gen.New(db)}
}

func (s *PaymentsService) WithTx(tx *sql.Tx) *PaymentsService {
	return &PaymentsService{db: tx, queries: s.queries.WithTx(tx)}
}

func (s *PaymentsService) Create(ctx context.Context, transactionType, amount string, paymentDate time.Time, description sql.NullString, relatedToID uuid.NullUUID, relatedToType sql.NullString, counterpartyID uuid.NullUUID, bankAccount sql.NullString) (gen.Payment, error) {
	if transactionType == "" || amount == "" {
		return gen.Payment{}, errors.New("transactionType and amount are required")
	}
	return s.queries.CreatePayment(ctx, gen.CreatePaymentParams{
		TransactionType: transactionType,
		Amount:          amount,
		PaymentDate:     paymentDate,
		Description:     description,
		RelatedToID:     relatedToID,
		RelatedToType:   relatedToType,
		CounterpartyID:  counterpartyID,
		BankAccount:     bankAccount,
	})
}

func (s *PaymentsService) Update(ctx context.Context, arg gen.UpdatePaymentParams) (gen.Payment, error) {
	if arg.ID == uuid.Nil || arg.TransactionType == "" || arg.Amount == "" {
		return gen.Payment{}, errors.New("invalid update params")
	}
	return s.queries.UpdatePayment(ctx, arg)
}

func (s *PaymentsService) GetByID(ctx context.Context, id uuid.UUID) (gen.Payment, error) {
	return s.queries.GetPaymentByID(ctx, id)
}

func (s *PaymentsService) List(ctx context.Context, limit, offset int32, transactionTypeFilter string, counterpartyIDFilter uuid.UUID, startDate, endDate time.Time) ([]gen.Payment, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.queries.ListPayments(ctx, gen.ListPaymentsParams{
		Limit:                 limit,
		Offset:                offset,
		TransactionTypeFilter: transactionTypeFilter,
		CounterpartyIDFilter:  counterpartyIDFilter,
		StartDateFilter:       startDate,
		EndDateFilter:         endDate,
	})
}

func (s *PaymentsService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.queries.DeletePayment(ctx, id)
}
