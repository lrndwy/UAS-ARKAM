package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/uas-arkam/infrastructure-monitoring/internal/config"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
)

const CacheStatusKey = "cache_status"

func RequestLogger(cfg *config.Config, logRepo repository.RequestLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/api/health" {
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
	}
}

func SetCacheStatus(c *gin.Context, hit bool) {
	if hit {
		c.Set(CacheStatusKey, entity.CacheHit)
	} else {
		c.Set(CacheStatusKey, entity.CacheMiss)
	}
}
