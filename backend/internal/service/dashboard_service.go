package service

import (
	"context"
	"os"

	"github.com/uas-arkam/infrastructure-monitoring/internal/config"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
	"github.com/uas-arkam/infrastructure-monitoring/internal/dto"
	redisinfra "github.com/uas-arkam/infrastructure-monitoring/internal/infrastructure/redis"
	"gorm.io/gorm"
)

type DashboardService struct {
	cfg         *config.Config
	db          *gorm.DB
	redis       *redisinfra.Client
	cache       *CacheService
	categorySvc *CategoryService
	supplierSvc *SupplierService
	productSvc  *ProductService
	txSvc       *TransactionService
	logRepo     repository.RequestLogRepository
}

func NewDashboardService(
	cfg *config.Config,
	db *gorm.DB,
	redis *redisinfra.Client,
	cache *CacheService,
	categorySvc *CategoryService,
	supplierSvc *SupplierService,
	productSvc *ProductService,
	txSvc *TransactionService,
	logRepo repository.RequestLogRepository,
) *DashboardService {
	return &DashboardService{
		cfg: cfg, db: db, redis: redis, cache: cache,
		categorySvc: categorySvc, supplierSvc: supplierSvc,
		productSvc: productSvc, txSvc: txSvc, logRepo: logRepo,
	}
}

func (s *DashboardService) GetDashboardLive(ctx context.Context) (*dto.DashboardResponse, error) {
	return s.buildDashboard(ctx)
}

func (s *DashboardService) GetDashboard(ctx context.Context) (*dto.DashboardResponse, bool, error) {
	var resp dto.DashboardResponse
	hit, err := s.cache.GetOrLoad(ctx, redisinfra.CacheKey("dashboard", "full"), &resp, func() (interface{}, error) {
		return s.buildDashboard(ctx)
	})
	if err != nil {
		return nil, hit, err
	}
	return &resp, hit, nil
}

func (s *DashboardService) buildDashboard(ctx context.Context) (*dto.DashboardResponse, error) {
	mysqlStatus := "ONLINE"
	if err := s.db.WithContext(ctx).Exec("SELECT 1").Error; err != nil {
		mysqlStatus = "OFFLINE"
	}
	redisStatus := "ONLINE"
	if err := s.redis.Ping(ctx); err != nil {
		redisStatus = "OFFLINE"
	}

	catCount, _ := s.categorySvc.Count(ctx)
	supCount, _ := s.supplierSvc.Count(ctx)
	prodCount, _ := s.productSvc.Count(ctx)
	txCount, _ := s.txSvc.Count(ctx)
	reqCount, _ := s.logRepo.Count(ctx)
	dbQueries, _ := s.redis.GetDBQueryCount(ctx)

	dist, _ := s.logRepo.RequestDistribution(ctx)
	perHour, _ := s.logRepo.RequestsPerHour(ctx, 24)
	cacheStats, _ := s.logRepo.CacheAnalytics(ctx)

	distItems := make([]dto.RequestDistributionItem, len(dist))
	for i, d := range dist {
		distItems[i] = dto.RequestDistributionItem{ServerName: d.ServerName, Count: d.Count}
	}

	hourItems := make([]dto.RequestsPerHourItem, len(perHour))
	for i, h := range perHour {
		hourItems[i] = dto.RequestsPerHourItem{
			Hour:  h.Hour,
			Count: h.Count,
		}
	}

	cacheItems := make([]dto.CacheAnalyticsItem, len(cacheStats))
	for i, c := range cacheStats {
		cacheItems[i] = dto.CacheAnalyticsItem{CacheStatus: c.CacheStatus, Count: c.Count}
	}

	hostname, _ := os.Hostname()

	return &dto.DashboardResponse{
		Infrastructure: dto.InfrastructureStatus{
			Frontend:     "ONLINE",
			Backend1:     "ONLINE",
			Backend2:     "ONLINE",
			MySQL:        mysqlStatus,
			Redis:        redisStatus,
			LoadBalancer: "ONLINE",
		},
		Stats: dto.StatsSummary{
			TotalCategories:   catCount,
			TotalSuppliers:    supCount,
			TotalProducts:     prodCount,
			TotalTransactions: txCount,
			TotalRequests:     reqCount,
			DBQueries:         dbQueries,
		},
		CurrentServer: dto.ServerInfoResponse{
			ServerName: s.cfg.ServerName,
			Hostname:   hostname,
		},
		RequestDistribution: distItems,
		RequestsPerHour:     hourItems,
		CacheAnalytics:      cacheItems,
	}, nil
}

func (s *DashboardService) Health(ctx context.Context) dto.HealthResponse {
	resp := dto.HealthResponse{Backend: "ONLINE"}

	sqlDB, err := s.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		resp.MySQL = "OFFLINE"
	} else {
		resp.MySQL = "ONLINE"
	}

	if err := s.redis.Ping(ctx); err != nil {
		resp.Redis = "OFFLINE"
	} else {
		resp.Redis = "ONLINE"
	}
	return resp
}

func (s *DashboardService) ServerInfo(ctx context.Context) (dto.ServerInfoResponse, bool, error) {
	var info dto.ServerInfoResponse
	hit, err := s.cache.GetOrLoad(ctx, redisinfra.CacheKey("server-info"), &info, func() (interface{}, error) {
		hostname, _ := os.Hostname()
		return dto.ServerInfoResponse{
			ServerName: s.cfg.ServerName,
			Hostname:   hostname,
		}, nil
	})
	return info, hit, err
}

func (s *DashboardService) InvalidateDashboard(ctx context.Context) {
	s.cache.Invalidate(ctx, redisinfra.CacheKey("dashboard", "full"))
}
