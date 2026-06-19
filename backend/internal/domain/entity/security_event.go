package entity

import "time"

type SecuritySource string

const (
	SecurityWAF      SecuritySource = "WAF"
	SecurityFail2ban SecuritySource = "FAIL2BAN"
	SecurityIDS      SecuritySource = "IDS"
	SecurityIPS      SecuritySource = "IPS"
)

type SecuritySeverity string

const (
	SeverityLow      SecuritySeverity = "LOW"
	SeverityMedium   SecuritySeverity = "MEDIUM"
	SeverityHigh     SecuritySeverity = "HIGH"
	SeverityCritical SecuritySeverity = "CRITICAL"
)

type SecurityEvent struct {
	ID        uint64           `json:"id" gorm:"primaryKey"`
	Source    SecuritySource   `json:"source" gorm:"type:enum('WAF','FAIL2BAN','IDS','IPS');not null"`
	EventType string           `json:"event_type" gorm:"size:80;not null"`
	Severity  SecuritySeverity `json:"severity" gorm:"type:enum('LOW','MEDIUM','HIGH','CRITICAL');not null;default:MEDIUM"`
	SourceIP  string           `json:"source_ip" gorm:"size:45"`
	Target    string           `json:"target" gorm:"size:255"`
	Message   string           `json:"message" gorm:"type:text"`
	CreatedAt time.Time        `json:"created_at"`
}

func (SecurityEvent) TableName() string { return "security_events" }
