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

func (s *Service) Update(ctx context.Context, id string, req UpdateCategoryRequest) (*Category, error) {
	return s.repo.Update(ctx, id, req)
}

func (s *Service) GetByID(ctx context.Context, id string) (*Category, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	used, err := s.repo.IsUsed(ctx, id)
	if err != nil {
		return err
	}

	if used {
		return ErrCategoryInUse
	}

	return s.repo.Delete(ctx, id)
}
