package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/uas-arkam/infrastructure-monitoring/internal/config"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
)

const CacheStatusKey = "cache_status"

type DashboardNotifier interface {
	Notify(c *gin.Context)
}

func RequestLogger(cfg *config.Config, logRepo repository.RequestLogRepository, notifier DashboardNotifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/api/health" || strings.HasSuffix(path, "/dashboard/ws") || strings.HasSuffix(path, "/security/ws") || path == "/api/security/ingest" {
			c.Next()
			return
		}

		start := time.Now()
		c.Next()
		elapsed := time.Since(start)

		cacheStatus := entity.CacheNone
		if v, ok := c.Get(CacheStatusKey); ok {
			if cs, ok := v.(entity.CacheStatus); ok {
				cacheStatus = cs
			}
		}

		log := &entity.RequestLog{
			Endpoint:       c.Request.URL.Path,
			Method:         c.Request.Method,
			ServerName:     cfg.ServerName,
			ResponseTimeMs: int(elapsed.Milliseconds()),
			CacheStatus:    cacheStatus,
		}
		_ = logRepo.Create(c.Request.Context(), log)

		if notifier != nil {
			notifier.Notify(c)
		}
	}
}

func SetCacheStatus(c *gin.Context, hit bool) {
	if hit {
		c.Set(CacheStatusKey, entity.CacheHit)
	} else {
		c.Set(CacheStatusKey, entity.CacheMiss)
	}
}
