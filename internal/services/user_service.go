package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	gen "Acouning/internal/database/gen"
)

type UserService struct {
	db      gen.DBTX
	queries *gen.Queries
}

func NewUserService(db gen.DBTX) *UserService {
	return &UserService{db: db, queries: gen.New(db)}
}

// Create registers a new user with pre-hashed password.
func (s *UserService) Create(ctx context.Context, username, passwordHash, email, role string) (gen.User, error) {
	if username == "" || passwordHash == "" || email == "" || role == "" {
		return gen.User{}, errors.New("all fields are required")
	}
	return s.queries.CreateUser(ctx, gen.CreateUserParams{
		Username:     username,
		PasswordHash: passwordHash,
		Email:        email,
		Role:         role,
	})
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (gen.User, error) {
	return s.queries.GetUserByID(ctx, id)
}

func (s *UserService) GetByUsername(ctx context.Context, username string) (gen.User, error) {
	if username == "" {
		return gen.User{}, errors.New("username is required")
	}
	return s.queries.GetUserByUsername(ctx, username)
}

func (s *UserService) List(ctx context.Context, limit, offset int32) ([]gen.User, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.queries.ListUsers(ctx, gen.ListUsersParams{Limit: limit, Offset: offset})
}

func (s *UserService) UpdateRole(ctx context.Context, id uuid.UUID, role string) (gen.User, error) {
	if role == "" {
		return gen.User{}, errors.New("role is required")
	}
	return s.queries.UpdateUserRole(ctx, gen.UpdateUserRoleParams{ID: id, Role: role})
}

func (s *UserService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.queries.DeleteUser(ctx, id)
}

// WithTx returns a copy of the service bound to the provided sql.Tx.
func (s *UserService) WithTx(tx *sql.Tx) *UserService {
	return &UserService{db: tx, queries: s.queries.WithTx(tx)}
}
