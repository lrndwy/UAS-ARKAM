package mysql

import (
	"context"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
	"gorm.io/gorm"
)

type productRepo struct{ db *gorm.DB }

func NewProductRepository(db *gorm.DB) repository.ProductRepository {
	return &productRepo{db: db}
}

func (r *productRepo) FindAll(ctx context.Context) ([]entity.Product, error) {
	var items []entity.Product
	err := r.db.WithContext(ctx).Preload("Category").Preload("Supplier").Order("id ASC").Find(&items).Error
	return items, err
}

func (r *productRepo) FindByID(ctx context.Context, id uint) (*entity.Product, error) {
	var item entity.Product
	err := r.db.WithContext(ctx).Preload("Category").Preload("Supplier").First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *productRepo) Create(ctx context.Context, p *entity.Product) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *productRepo) Update(ctx context.Context, p *entity.Product) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *productRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Product{}, id).Error
}

func (r *productRepo) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Product{}).Count(&count).Error
	return count, err
}

func (r *productRepo) UpdateStock(ctx context.Context, id uint, delta int) error {
	return r.db.WithContext(ctx).Model(&entity.Product{}).Where("id = ?", id).
		UpdateColumn("stock", gorm.Expr("stock + ?", delta)).Error
}
