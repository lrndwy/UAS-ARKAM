package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
	redisinfra "github.com/uas-arkam/infrastructure-monitoring/internal/infrastructure/redis"
	"gorm.io/gorm"
)

var ErrInsufficientStock = errors.New("insufficient stock for OUT transaction")

type TransactionService struct {
	txRepo      repository.TransactionRepository
	productRepo repository.ProductRepository
	cache       *CacheService
	db          *gorm.DB
}

func NewTransactionService(
	txRepo repository.TransactionRepository,
	productRepo repository.ProductRepository,
	cache *CacheService,
	db *gorm.DB,
) *TransactionService {
	return &TransactionService{txRepo: txRepo, productRepo: productRepo, cache: cache, db: db}
}

func (s *TransactionService) List(ctx context.Context) ([]entity.Transaction, bool, error) {
	var items []entity.Transaction
	hit, err := s.cache.GetOrLoad(ctx, redisinfra.CacheKey("transactions", "all"), &items, func() (interface{}, error) {
		return s.txRepo.FindAll(ctx)
	})
	return items, hit, err
}

func (s *TransactionService) GetByID(ctx context.Context, id uint) (*entity.Transaction, bool, error) {
	var item entity.Transaction
	hit, err := s.cache.GetOrLoad(ctx, redisinfra.CacheKey("transactions", id), &item, func() (interface{}, error) {
		return s.txRepo.FindByID(ctx, id)
	})
	if err != nil {
		return nil, hit, err
	}
	return &item, hit, nil
}

func (s *TransactionService) Create(ctx context.Context, t *entity.Transaction) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product entity.Product
		if err := tx.First(&product, t.ProductID).Error; err != nil {
			return fmt.Errorf("product not found: %w", err)
		}

		delta := t.Qty
		if t.Type == entity.TransactionOut {
			if product.Stock < t.Qty {
				return ErrInsufficientStock
			}
			delta = -t.Qty
		}

		if err := tx.Create(t).Error; err != nil {
			return err
		}
		return tx.Model(&entity.Product{}).Where("id = ?", t.ProductID).
			UpdateColumn("stock", gorm.Expr("stock + ?", delta)).Error
	})
	if err != nil {
		return err
	}
	s.invalidate(ctx)
	return nil
}

func (s *TransactionService) Update(ctx context.Context, t *entity.Transaction) error {
	if err := s.txRepo.Update(ctx, t); err != nil {
		return err
	}
	s.invalidate(ctx)
	s.cache.Invalidate(ctx, redisinfra.CacheKey("transactions", t.ID))
	return nil
}

func (s *TransactionService) Delete(ctx context.Context, id uint) error {
	if err := s.txRepo.Delete(ctx, id); err != nil {
		return err
	}
	s.invalidate(ctx)
	s.cache.Invalidate(ctx, redisinfra.CacheKey("transactions", id))
	return nil
}

func (s *TransactionService) Count(ctx context.Context) (int64, error) {
	return s.txRepo.Count(ctx)
}

func (s *TransactionService) invalidate(ctx context.Context) {
	s.cache.Invalidate(ctx, redisinfra.CacheKey("transactions", "all"))
	s.cache.Invalidate(ctx, redisinfra.CacheKey("products", "all"))
	s.cache.InvalidatePattern(ctx, "cache:products:*")
	s.cache.InvalidatePattern(ctx, "cache:dashboard:*")
}
