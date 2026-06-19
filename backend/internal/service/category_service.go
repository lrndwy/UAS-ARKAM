package service

import (
	"context"
	"errors"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
	redisinfra "github.com/uas-arkam/infrastructure-monitoring/internal/infrastructure/redis"
	"gorm.io/gorm"
)

type CategoryService struct {
	repo  repository.CategoryRepository
	cache *CacheService
}

func NewCategoryService(repo repository.CategoryRepository, cache *CacheService) *CategoryService {
	return &CategoryService{repo: repo, cache: cache}
}

func (s *CategoryService) List(ctx context.Context) ([]entity.Category, bool, error) {
	var items []entity.Category
	hit, err := s.cache.GetOrLoad(ctx, redisinfra.CacheKey("categories", "all"), &items, func() (interface{}, error) {
		return s.repo.FindAll(ctx)
	})
	return items, hit, err
}

func (s *CategoryService) GetByID(ctx context.Context, id uint) (*entity.Category, bool, error) {
	var item entity.Category
	hit, err := s.cache.GetOrLoad(ctx, redisinfra.CacheKey("categories", id), &item, func() (interface{}, error) {
		return s.repo.FindByID(ctx, id)
	})
	if err != nil {
		return nil, hit, err
	}
	return &item, hit, nil
}

func (s *CategoryService) Create(ctx context.Context, cat *entity.Category) error {
	if err := s.repo.Create(ctx, cat); err != nil {
		return err
	}
	s.invalidate(ctx)
	return nil
}

func (s *CategoryService) Update(ctx context.Context, cat *entity.Category) error {
	if err := s.repo.Update(ctx, cat); err != nil {
		return err
	}
	s.invalidate(ctx)
	s.cache.Invalidate(ctx, redisinfra.CacheKey("categories", cat.ID))
	return nil
}

func (s *CategoryService) Delete(ctx context.Context, id uint) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.invalidate(ctx)
	s.cache.Invalidate(ctx, redisinfra.CacheKey("categories", id))
	return nil
}

func (s *CategoryService) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}

func (s *CategoryService) invalidate(ctx context.Context) {
	s.cache.Invalidate(ctx, redisinfra.CacheKey("categories", "all"))
	s.cache.InvalidatePattern(ctx, "cache:dashboard:*")
}

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
