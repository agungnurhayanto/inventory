package product

import "context"

type Service struct {
	repo *Repository
}

func NewService(dataRepo *Repository) *Service {
	return &Service{
		repo: dataRepo,
	}
}

func (s *Service) GetAll(ctx context.Context, limit int, offset int) ([]ProductDetail, error) {
	return s.repo.FindAll(ctx, limit, offset)
}

func (s *Service) Create(ctx context.Context, req CreateProductRequest) (*Product, error) {
	return s.repo.Create(ctx, req)
}
