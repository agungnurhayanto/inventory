package brand

import "context"

type Service struct {
	repo *Repository
}

func NewService(dataRepo *Repository) *Service {
	return &Service{
		repo: dataRepo,
	}
}

func (s *Service) GetAll(ctx context.Context, limit int, offset int) ([]Brand, error) {
	return s.repo.FindAll(ctx, limit, offset)
}

func (s *Service) GetById(ctx context.Context, id string) (*Brand, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, req CreateBrandRequest) (*Brand, error) {
	return s.repo.Create(ctx, req)
}

func (s *Service) Update(ctx context.Context, id string, req UpdateBrandRequest) (*Brand, error) {
	return s.repo.Update(ctx, id, req)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	used, err := s.repo.IsUsed(ctx, id)
	if err != nil {
		return err
	}

	if used {
		return ErrBrandInUse
	}

	return s.repo.Delete(ctx, id)
}
