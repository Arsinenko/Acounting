package services

import (
	"context"
	"database/sql"
	"time"

	gen "Acouning/internal/database/gen"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
)

type UserActionsService struct {
	db      gen.DBTX
	queries *gen.Queries
}

func NewUserActionsService(db gen.DBTX) *UserActionsService {
	return &UserActionsService{db: db, queries: gen.New(db)}
}

func (s *UserActionsService) WithTx(tx *sql.Tx) *UserActionsService {
	return &UserActionsService{db: tx, queries: s.queries.WithTx(tx)}
}

func (s *UserActionsService) Log(ctx context.Context, userID uuid.UUID, actionType string, entityType sql.NullString, entityID uuid.NullUUID, details pqtype.NullRawMessage) (gen.UserActionsLog, error) {
	return s.queries.LogUserAction(ctx, gen.LogUserActionParams{
		UserID:     userID,
		ActionType: actionType,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    details,
	})
}

func (s *UserActionsService) List(ctx context.Context, limit, offset int32, userIDFilter uuid.UUID, actionTypeFilter string, startDate, endDate time.Time) ([]gen.UserActionsLog, error) {
	return s.queries.ListUserActions(ctx, gen.ListUserActionsParams{
		Limit:            limit,
		Offset:           offset,
		UserIDFilter:     userIDFilter,
		ActionTypeFilter: actionTypeFilter,
		StartDateFilter:  startDate,
		EndDateFilter:    endDate,
	})
}
