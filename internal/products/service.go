package products

import (
	"context"
	repo "golang-prod-api/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	FindProductById(ctx context.Context, id int64) (repo.Product, error)
}

type svc struct {
	// repository
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}

// Breaking the function signature down:

// func → we are defining a function

// (s *svc) → this is called a receiver, it’s like saying:
// “This function belongs to this store (svc) instance”
// (similar to this in Java or self in Python)

// ListProducts → the function name

// (ctx context.Context) → parameters, in this case a context object (used for things like timeout, cancellation, tracing requests)

// error → return type. Go functions must explicitly say what they return.
func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *svc) FindProductById(ctx context.Context, id int64) (repo.Product, error) {
	return s.repo.FindProductByID(ctx, id)
}
