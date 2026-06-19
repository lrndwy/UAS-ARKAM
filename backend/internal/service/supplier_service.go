package service

import (
	"context"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
	redisinfra "github.com/uas-arkam/infrastructure-monitoring/internal/infrastructure/redis"
)

type SupplierService struct {
	repo  repository.SupplierRepository
	cache *CacheService
}

func NewSupplierService(repo repository.SupplierRepository, cache *CacheService) *SupplierService {
	return &SupplierService{repo: repo, cache: cache}
}

func (s *SupplierService) List(ctx context.Context) ([]entity.Supplier, bool, error) {
	var items []entity.Supplier
	hit, err := s.cache.GetOrLoad(ctx, redisinfra.CacheKey("suppliers", "all"), &items, func() (interface{}, error) {
		return s.repo.FindAll(ctx)
	})
	return items, hit, err
}

func (s *SupplierService) GetByID(ctx context.Context, id uint) (*entity.Supplier, bool, error) {
	var item entity.Supplier
	hit, err := s.cache.GetOrLoad(ctx, redisinfra.CacheKey("suppliers", id), &item, func() (interface{}, error) {
		return s.repo.FindByID(ctx, id)
	})
	if err != nil {
		return nil, hit, err
	}
	return &item, hit, nil
}

func (s *SupplierService) Create(ctx context.Context, sup *entity.Supplier) error {
	if err := s.repo.Create(ctx, sup); err != nil {
		return err
	}
	s.invalidate(ctx)
	return nil
}

func (s *SupplierService) Update(ctx context.Context, sup *entity.Supplier) error {
	if err := s.repo.Update(ctx, sup); err != nil {
		return err
	}
	s.invalidate(ctx)
	s.cache.Invalidate(ctx, redisinfra.CacheKey("suppliers", sup.ID))
	return nil
}

func (s *SupplierService) Delete(ctx context.Context, id uint) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.invalidate(ctx)
	s.cache.Invalidate(ctx, redisinfra.CacheKey("suppliers", id))
	return nil
}

func (s *SupplierService) Count(ctx context.Context) (int64, error) {
	return s.repo.Count(ctx)
}

func (s *SupplierService) invalidate(ctx context.Context) {
	s.cache.Invalidate(ctx, redisinfra.CacheKey("suppliers", "all"))
	s.cache.InvalidatePattern(ctx, "cache:dashboard:*")
}
