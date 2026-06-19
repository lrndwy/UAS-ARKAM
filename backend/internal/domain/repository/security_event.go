package repository

import (
	"context"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
)

type SecurityEventRepository interface {
	Create(ctx context.Context, event *entity.SecurityEvent) error
	CreateBatch(ctx context.Context, events []entity.SecurityEvent) error
	List(ctx context.Context, source string, limit, offset int) ([]entity.SecurityEvent, error)
	Count(ctx context.Context) (int64, error)
	CountBySource(ctx context.Context, source entity.SecuritySource) (int64, error)
	CountTodayBySource(ctx context.Context, source entity.SecuritySource) (int64, error)
	EventsPerHour(ctx context.Context, hours int) ([]HourlySecurityCount, error)
	EventsPerHourBySource(ctx context.Context, hours int) ([]HourlySecurityBySource, error)
	TopAttackIPs(ctx context.Context, limit int) ([]AttackIPCount, error)
	RecentEvents(ctx context.Context, limit int) ([]entity.SecurityEvent, error)
}

type HourlySecurityCount struct {
	Hour  string `json:"hour"`
	Count int64  `json:"count"`
}

type HourlySecurityBySource struct {
	Hour   string `json:"hour"`
	Source string `json:"source"`
	Count  int64  `json:"count"`
}

type AttackIPCount struct {
	SourceIP string `json:"source_ip"`
	Count    int64  `json:"count"`
}
