package mysql

import (
	"context"
	"time"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
	"gorm.io/gorm"
)

type securityEventRepo struct{ db *gorm.DB }

func NewSecurityEventRepository(db *gorm.DB) repository.SecurityEventRepository {
	return &securityEventRepo{db: db}
}

func (r *securityEventRepo) Create(ctx context.Context, event *entity.SecurityEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *securityEventRepo) CreateBatch(ctx context.Context, events []entity.SecurityEvent) error {
	if len(events) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&events).Error
}

func (r *securityEventRepo) List(ctx context.Context, source string, limit, offset int) ([]entity.SecurityEvent, error) {
	var events []entity.SecurityEvent
	q := r.db.WithContext(ctx).Order("created_at DESC")
	if source != "" {
		q = q.Where("source = ?", source)
	}
	err := q.Limit(limit).Offset(offset).Find(&events).Error
	return events, err
}

func (r *securityEventRepo) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.SecurityEvent{}).Count(&count).Error
	return count, err
}

func (r *securityEventRepo) CountBySource(ctx context.Context, source entity.SecuritySource) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.SecurityEvent{}).Where("source = ?", source).Count(&count).Error
	return count, err
}

func (r *securityEventRepo) CountTodayBySource(ctx context.Context, source entity.SecuritySource) (int64, error) {
	var count int64
	start := time.Now().Truncate(24 * time.Hour)
	err := r.db.WithContext(ctx).Model(&entity.SecurityEvent{}).
		Where("source = ? AND created_at >= ?", source, start).
		Count(&count).Error
	return count, err
}

func (r *securityEventRepo) EventsPerHour(ctx context.Context, hours int) ([]repository.HourlySecurityCount, error) {
	since := time.Now().Add(-time.Duration(hours) * time.Hour)
	var results []repository.HourlySecurityCount
	err := r.db.WithContext(ctx).Model(&entity.SecurityEvent{}).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d %H:00:00') as hour, COUNT(*) as count").
		Where("created_at >= ?", since).
		Group("hour").
		Order("hour ASC").
		Scan(&results).Error
	return results, err
}

func (r *securityEventRepo) EventsPerHourBySource(ctx context.Context, hours int) ([]repository.HourlySecurityBySource, error) {
	since := time.Now().Add(-time.Duration(hours) * time.Hour)
	var results []repository.HourlySecurityBySource
	err := r.db.WithContext(ctx).Model(&entity.SecurityEvent{}).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d %H:00:00') as hour, source, COUNT(*) as count").
		Where("created_at >= ?", since).
		Group("hour, source").
		Order("hour ASC").
		Scan(&results).Error
	return results, err
}

func (r *securityEventRepo) TopAttackIPs(ctx context.Context, limit int) ([]repository.AttackIPCount, error) {
	var results []repository.AttackIPCount
	err := r.db.WithContext(ctx).Model(&entity.SecurityEvent{}).
		Select("source_ip, COUNT(*) as count").
		Where("source_ip IS NOT NULL AND source_ip != ''").
		Group("source_ip").
		Order("count DESC").
		Limit(limit).
		Scan(&results).Error
	return results, err
}

func (r *securityEventRepo) RecentEvents(ctx context.Context, limit int) ([]entity.SecurityEvent, error) {
	var events []entity.SecurityEvent
	err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&events).Error
	return events, err
}
