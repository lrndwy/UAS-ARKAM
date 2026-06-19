package repository

import (
	"context"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
)

type ProductRepository interface {
	FindAll(ctx context.Context) ([]entity.Product, error)
	FindByID(ctx context.Context, id uint) (*entity.Product, error)
	Create(ctx context.Context, p *entity.Product) error
	Update(ctx context.Context, p *entity.Product) error
	Delete(ctx context.Context, id uint) error
	Count(ctx context.Context) (int64, error)
	UpdateStock(ctx context.Context, id uint, delta int) error
}
