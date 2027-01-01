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

func (s *Service) GetByID(ctx context.Context, id string) (*ProductDetail, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id string, req UpdateProductRequest) (*ProductDetail, error) {
	return s.repo.Update(ctx, id, req)
}

func (s *Service) Create(ctx context.Context, req CreateProductRequest) (*Product, error) {
	return s.repo.Create(ctx, req)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
