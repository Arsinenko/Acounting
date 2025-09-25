package services

import (
	"context"
	"database/sql"
	"errors"
	"time"

	gen "Acouning/internal/database/gen"
	"github.com/google/uuid"
)

type JournalService struct {
	db      gen.DBTX
	queries *gen.Queries
}

func NewJournalService(db gen.DBTX) *JournalService {
	return &JournalService{db: db, queries: gen.New(db)}
}

func (s *JournalService) WithTx(tx *sql.Tx) *JournalService {
	return &JournalService{db: tx, queries: s.queries.WithTx(tx)}
}

func (s *JournalService) Create(ctx context.Context, entryDate time.Time, description sql.NullString, debitAccount, creditAccount, amount string, sourceDocumentID uuid.NullUUID, sourceDocumentType sql.NullString, createdBy uuid.UUID) (gen.JournalEntry, error) {
	if debitAccount == "" || creditAccount == "" || amount == "" || createdBy == uuid.Nil {
		return gen.JournalEntry{}, errors.New("debitAccount, creditAccount, amount, createdBy are required")
	}
	return s.queries.CreateJournalEntry(ctx, gen.CreateJournalEntryParams{
		EntryDate:          entryDate,
		Description:        description,
		DebitAccount:       debitAccount,
		CreditAccount:      creditAccount,
		Amount:             amount,
		SourceDocumentID:   sourceDocumentID,
		SourceDocumentType: sourceDocumentType,
		CreatedBy:          createdBy,
	})
}

func (s *JournalService) Update(ctx context.Context, arg gen.UpdateJournalEntryParams) (gen.JournalEntry, error) {
	if arg.ID == uuid.Nil || arg.DebitAccount == "" || arg.CreditAccount == "" || arg.Amount == "" {
		return gen.JournalEntry{}, errors.New("invalid update params")
	}
	return s.queries.UpdateJournalEntry(ctx, arg)
}

func (s *JournalService) GetByID(ctx context.Context, id uuid.UUID) (gen.JournalEntry, error) {
	return s.queries.GetJournalEntryByID(ctx, id)
}

func (s *JournalService) List(ctx context.Context, limit, offset int32, startDate, endDate time.Time, debitAccountFilter, creditAccountFilter string) ([]gen.JournalEntry, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.queries.ListJournalEntries(ctx, gen.ListJournalEntriesParams{
		Limit:               limit,
		Offset:              offset,
		StartDateFilter:     startDate,
		EndDateFilter:       endDate,
		DebitAccountFilter:  debitAccountFilter,
		CreditAccountFilter: creditAccountFilter,
	})
}

func (s *JournalService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.queries.DeleteJournalEntry(ctx, id)
}

func (s *JournalService) GetBySourceDocument(ctx context.Context, sourceDocumentID uuid.NullUUID, sourceDocumentType sql.NullString) ([]gen.JournalEntry, error) {
	return s.queries.GetJournalEntriesBySourceDocument(ctx, gen.GetJournalEntriesBySourceDocumentParams{
		SourceDocumentID:   sourceDocumentID,
		SourceDocumentType: sourceDocumentType,
	})
}
