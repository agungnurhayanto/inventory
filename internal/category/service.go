package category

import "context"

type Service struct {
	repo *Repository
}

func NewService(dataRepo *Repository) *Service {
	return &Service{
		repo: dataRepo,
	}
}

func (s *Service) GetAll(ctx context.Context, limit int, offset int) ([]Category, error) {
	return s.repo.FindAll(ctx, limit, offset)
}

func (s *Service) Create(ctx context.Context, req CreateCategoryRequest) (*Category, error) {
	return s.repo.Create(ctx, req)
}
