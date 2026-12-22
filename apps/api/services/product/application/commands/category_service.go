package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/Briyantama/POS-Stery/services/product/domain"
	"uuid"
)

const maxCategoryName = 100

// CategoryService is the create, rename and list use cases for categories.
type CategoryService struct{ repo domain.CategoryRepository }

func NewCategoryService(repo domain.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func validCategoryName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > maxCategoryName {
		return "", fmt.Errorf("name must be 1 to %d characters: %w", maxCategoryName, domain.ErrInvalidArgument)
	}
	return name, nil
}

func (s *CategoryService) Create(ctx context.Context, tenantID uuid.UUID, name string) (*domain.Category, error) {
	name, err := validCategoryName(name)
	if err != nil {
		return nil, err
	}
	c := &domain.Category{ID: uuid.NewV7(), TenantID: tenantID, Name: name}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}
	return c, nil
}

func (s *CategoryService) Rename(ctx context.Context, tenantID, id uuid.UUID, name string) (*domain.Category, error) {
	name, err := validCategoryName(name)
	if err != nil {
		return nil, err
	}
	return s.repo.Rename(ctx, tenantID, id, name)
}

func (s *CategoryService) List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*domain.Category, int, error) {
	return s.repo.List(ctx, tenantID, limit, offset)
}
