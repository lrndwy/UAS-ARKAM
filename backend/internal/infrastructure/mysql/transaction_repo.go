package mysql

import (
	"context"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
	"gorm.io/gorm"
)

type transactionRepo struct{ db *gorm.DB }

func NewTransactionRepository(db *gorm.DB) repository.TransactionRepository {
	return &transactionRepo{db: db}
}

func (r *transactionRepo) FindAll(ctx context.Context) ([]entity.Transaction, error) {
	var items []entity.Transaction
	err := r.db.WithContext(ctx).Preload("Product").Order("id DESC").Find(&items).Error
	return items, err
}

func (r *transactionRepo) FindByID(ctx context.Context, id uint) (*entity.Transaction, error) {
	var item entity.Transaction
	err := r.db.WithContext(ctx).Preload("Product").First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *transactionRepo) Create(ctx context.Context, t *entity.Transaction) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *transactionRepo) Update(ctx context.Context, t *entity.Transaction) error {
	return r.db.WithContext(ctx).Save(t).Error
}

func (r *transactionRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Transaction{}, id).Error
}

func (r *transactionRepo) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Transaction{}).Count(&count).Error
	return count, err
}
