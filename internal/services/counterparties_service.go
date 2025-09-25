package services

import (
	"context"
	"database/sql"
	"errors"

	gen "Acouning/internal/database/gen"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
)

type CounterpartiesService struct {
	db      gen.DBTX
	queries *gen.Queries
}

func NewCounterpartiesService(db gen.DBTX) *CounterpartiesService {
	return &CounterpartiesService{db: db, queries: gen.New(db)}
}

func (s *CounterpartiesService) WithTx(tx *sql.Tx) *CounterpartiesService {
	return &CounterpartiesService{db: tx, queries: s.queries.WithTx(tx)}
}

func (s *CounterpartiesService) Create(ctx context.Context, name, ctype string, inn, kpp, legalAddress, phone, email, contactPerson sql.NullString, bankDetails pqtype.NullRawMessage) (gen.Counterparty, error) {
	if name == "" || ctype == "" {
		return gen.Counterparty{}, errors.New("name and type are required")
	}
	return s.queries.CreateCounterparty(ctx, gen.CreateCounterpartyParams{
		Name:          name,
		Type:          ctype,
		Inn:           inn,
		Kpp:           kpp,
		LegalAddress:  legalAddress,
		Phone:         phone,
		Email:         email,
		BankDetails:   bankDetails,
		ContactPerson: contactPerson,
	})
}

func (s *CounterpartiesService) Update(ctx context.Context, arg gen.UpdateCounterpartyParams) (gen.Counterparty, error) {
	if arg.ID == uuid.Nil || arg.Name == "" || arg.Type == "" {
		return gen.Counterparty{}, errors.New("invalid update params")
	}
	return s.queries.UpdateCounterparty(ctx, arg)
}

func (s *CounterpartiesService) GetByID(ctx context.Context, id uuid.UUID) (gen.Counterparty, error) {
	return s.queries.GetCounterpartyByID(ctx, id)
}

func (s *CounterpartiesService) List(ctx context.Context, limit, offset int32, nameFilter, typeFilter string) ([]gen.Counterparty, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.queries.ListCounterparties(ctx, gen.ListCounterpartiesParams{
		Limit:      limit,
		Offset:     offset,
		NameFilter: nameFilter,
		TypeFilter: typeFilter,
	})
}

func (s *CounterpartiesService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.queries.DeleteCounterparty(ctx, id)
}
