package mysql

import (
	"context"
	"time"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
	"gorm.io/gorm"
)

type requestLogRepo struct{ db *gorm.DB }

func NewRequestLogRepository(db *gorm.DB) repository.RequestLogRepository {
	return &requestLogRepo{db: db}
}

func (r *requestLogRepo) Create(ctx context.Context, log *entity.RequestLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *requestLogRepo) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.RequestLog{}).Count(&count).Error
	return count, err
}

func (r *requestLogRepo) RequestDistribution(ctx context.Context) ([]repository.ServerRequestCount, error) {
	var results []repository.ServerRequestCount
	err := r.db.WithContext(ctx).Model(&entity.RequestLog{}).
		Select("server_name, COUNT(*) as count").
		Group("server_name").
		Scan(&results).Error
	return results, err
}

func (r *requestLogRepo) RequestsPerHour(ctx context.Context, hours int) ([]repository.HourlyRequestCount, error) {
	since := time.Now().Add(-time.Duration(hours) * time.Hour)
	var results []repository.HourlyRequestCount
	err := r.db.WithContext(ctx).Model(&entity.RequestLog{}).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d %H:00:00') as hour, COUNT(*) as count").
		Where("created_at >= ?", since).
		Group("hour").
		Order("hour ASC").
		Scan(&results).Error
	return results, err
}

func (r *requestLogRepo) CacheAnalytics(ctx context.Context) ([]repository.CacheStatusCount, error) {
	var results []repository.CacheStatusCount
	err := r.db.WithContext(ctx).Model(&entity.RequestLog{}).
		Select("cache_status, COUNT(*) as count").
		Group("cache_status").
		Scan(&results).Error
	return results, err
}
