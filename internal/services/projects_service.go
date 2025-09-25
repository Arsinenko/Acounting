package services

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"

	gen "Acouning/internal/database/gen"
)

type ProjectsService struct {
	db      gen.DBTX
	queries *gen.Queries
}

func NewProjectsService(db gen.DBTX) *ProjectsService {
	return &ProjectsService{db: db, queries: gen.New(db)}
}

func (s *ProjectsService) WithTx(tx *sql.Tx) *ProjectsService {
	return &ProjectsService{db: tx, queries: s.queries.WithTx(tx)}
}

func (s *ProjectsService) Create(ctx context.Context, name string, description sql.NullString, startDate time.Time, endDate sql.NullTime, status string, budgetAmount string, estimatedCost sql.NullString, customerID uuid.UUID) (gen.Project, error) {
	if name == "" || status == "" || budgetAmount == "" || customerID == uuid.Nil {
		return gen.Project{}, errors.New("name, status, budgetAmount, customerID are required")
	}
	return s.queries.CreateProject(ctx, gen.CreateProjectParams{
		Name:          name,
		Description:   description,
		StartDate:     startDate,
		EndDate:       endDate,
		Status:        status,
		BudgetAmount:  budgetAmount,
		EstimatedCost: estimatedCost,
		CustomerID:    customerID,
	})
}

func (s *ProjectsService) Update(ctx context.Context, arg gen.UpdateProjectParams) (gen.Project, error) {
	if arg.ID == uuid.Nil || arg.Name == "" || arg.Status == "" || arg.BudgetAmount == "" || arg.CustomerID == uuid.Nil {
		return gen.Project{}, errors.New("invalid update params")
	}
	return s.queries.UpdateProject(ctx, arg)
}

func (s *ProjectsService) GetByID(ctx context.Context, id uuid.UUID) (gen.Project, error) {
	return s.queries.GetProjectByID(ctx, id)
}

func (s *ProjectsService) GetWithCustomer(ctx context.Context, id uuid.UUID) (gen.GetProjectWithCustomerRow, error) {
	return s.queries.GetProjectWithCustomer(ctx, id)
}

func (s *ProjectsService) List(ctx context.Context, limit, offset int32, statusFilter string, customerIDFilter uuid.UUID) ([]gen.Project, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.queries.ListProjects(ctx, gen.ListProjectsParams{
		Limit:            limit,
		Offset:           offset,
		StatusFilter:     statusFilter,
		CustomerIDFilter: customerIDFilter,
	})
}

func (s *ProjectsService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.queries.DeleteProject(ctx, id)
}

func (s *ProjectsService) CreateEstimate(ctx context.Context, projectID uuid.UUID, version string, estimateDate time.Time, totalAmount string, details pqtype.NullRawMessage) (gen.ProjectEstimate, error) {
	if projectID == uuid.Nil || version == "" || totalAmount == "" {
		return gen.ProjectEstimate{}, errors.New("projectID, version, totalAmount are required")
	}
	return s.queries.CreateProjectEstimate(ctx, gen.CreateProjectEstimateParams{
		ProjectID:    projectID,
		Version:      version,
		EstimateDate: estimateDate,
		TotalAmount:  totalAmount,
		Details:      details,
	})
}

func (s *ProjectsService) ListEstimates(ctx context.Context, projectID uuid.UUID) ([]gen.ProjectEstimate, error) {
	if projectID == uuid.Nil {
		return nil, errors.New("projectID is required")
	}
	return s.queries.GetProjectEstimatesByProjectID(ctx, projectID)
}
