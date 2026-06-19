package repository

import (
	"context"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
)

type SupplierRepository interface {
	FindAll(ctx context.Context) ([]entity.Supplier, error)
	FindByID(ctx context.Context, id uint) (*entity.Supplier, error)
	Create(ctx context.Context, s *entity.Supplier) error
	Update(ctx context.Context, s *entity.Supplier) error
	Delete(ctx context.Context, id uint) error
	Count(ctx context.Context) (int64, error)
}
