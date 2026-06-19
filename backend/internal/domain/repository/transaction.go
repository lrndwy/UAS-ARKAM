package repository

import (
	"context"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
)

type TransactionRepository interface {
	FindAll(ctx context.Context) ([]entity.Transaction, error)
	FindByID(ctx context.Context, id uint) (*entity.Transaction, error)
	Create(ctx context.Context, t *entity.Transaction) error
	Update(ctx context.Context, t *entity.Transaction) error
	Delete(ctx context.Context, id uint) error
	Count(ctx context.Context) (int64, error)
}
