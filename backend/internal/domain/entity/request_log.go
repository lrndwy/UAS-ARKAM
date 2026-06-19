package entity

import "time"

type CacheStatus string

const (
	CacheHit  CacheStatus = "HIT"
	CacheMiss CacheStatus = "MISS"
	CacheNone CacheStatus = "NONE"
)

type RequestLog struct {
	ID             uint64      `json:"id" gorm:"primaryKey"`
	Endpoint       string      `json:"endpoint" gorm:"size:255;not null"`
	Method         string      `json:"method" gorm:"size:10;not null"`
	ServerName     string      `json:"server_name" gorm:"size:50;not null"`
	ResponseTimeMs int         `json:"response_time_ms" gorm:"not null"`
	CacheStatus    CacheStatus `json:"cache_status" gorm:"type:enum('HIT','MISS','NONE');not null;default:NONE"`
	CreatedAt      time.Time   `json:"created_at"`
}

func (RequestLog) TableName() string { return "request_logs" }
