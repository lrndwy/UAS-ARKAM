package service

import (
	"context"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
	redisinfra "github.com/uas-arkam/infrastructure-monitoring/internal/infrastructure/redis"
)

type ProductService struct {
	repo  repository.ProductRepository
	cache *CacheService
}

func NewProductService(repo repository.ProductRepository, cache *CacheService) *ProductService {
	return &ProductService{repo: repo, cache: cache}
}

func (s *ProductService) List(ctx context.Context) ([]entity.Product, bool, error) {
	var items []entity.Product
	hit, err := s.cache.GetOrLoad(ctx, redisinfra.CacheKey("products", "all"), &items, func() (interface{}, error) {
		return s.repo.FindAll(ctx)
	})
	return items, hit, err
}

func (s *ProductService) GetByID(ctx context.Context, id uint) (*entity.Product, bool, error) {
	var item entity.Product
	hit, err := s.cache.GetOrLoad(ctx, redisinfra.CacheKey("products", id), &item, func() (interface{}, error) {
		return s.repo.FindByID(ctx, id)
	})
	if err != nil {
		return nil, hit, err
	}
	return &item, hit, nil
}

func (s *ProductService) Create(ctx context.Context, p *entity.Product) error {
	if err := s.repo.Create(ctx, p); err != nil {
		return err
	}
	s.invalidate(ctx)
	return nil
}

func (s *ProductService) Update(ctx context.Context, p *entity.Product) error {
	if err := s.repo.Update(ctx, p); err != nil {
		return err
	}
	s.invalidate(ctx)
	s.cache.Invalidate(ctx, redisinfra.CacheKey("products", p.ID))
	return nil
}

func (s *ProductService) Delete(ctx context.Context, id uint) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.invalidate(ctx)
	s.cache.Invalidate(ctx, redisinfra.CacheKey("products", id))
	return nil
}

func (s *ProductService) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}

func (s *ProductService) invalidate(ctx context.Context) {
	s.cache.Invalidate(ctx, redisinfra.CacheKey("products", "all"))
	s.cache.InvalidatePattern(ctx, "cache:dashboard:*")
}
