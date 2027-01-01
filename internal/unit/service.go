package unit

import "context"

type Service struct {
	repo *Repository
}

func NewService(dataRepo *Repository) *Service {
	return &Service{
		repo: dataRepo,
	}
}

func (s *Service) GetAll(ctx context.Context, limit int, offset int) ([]Unit, error) {
	return s.repo.FindAll(ctx, limit, offset)
}

func (s *Service) FindById(ctx context.Context, id string) (*Unit, error) {
	return s.repo.FindById(ctx, id)
}

func (s *Service) Create(ctx context.Context, req CreateUnitRequest) (*Unit, error) {
	return s.repo.Create(ctx, req)
}

func (s *Service) Update(ctx context.Context, id string, req UpdateUnitRequest) (*Unit, error) {
	return s.repo.Update(ctx, id, req)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	used, err := s.repo.IsUsed(ctx, id)
	if err != nil {
		return err
	}

	if used {
		return ErrUnitInUse
	}
	return s.repo.Delete(ctx, id)
}
