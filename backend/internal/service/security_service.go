package service

import (
	"context"
	"time"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/repository"
	"github.com/uas-arkam/infrastructure-monitoring/internal/dto"
)

type SecurityService struct {
	repo repository.SecurityEventRepository
}

func NewSecurityService(repo repository.SecurityEventRepository) *SecurityService {
	return &SecurityService{repo: repo}
}

func (s *SecurityService) Ingest(ctx context.Context, inputs []dto.SecurityEventInput) (int, error) {
	events := make([]entity.SecurityEvent, len(inputs))
	for i, in := range inputs {
		sev := entity.SeverityMedium
		if in.Severity != "" {
			sev = entity.SecuritySeverity(in.Severity)
		}
		events[i] = entity.SecurityEvent{
			Source:    entity.SecuritySource(in.Source),
			EventType: in.EventType,
			Severity:  sev,
			SourceIP:  in.SourceIP,
			Target:    in.Target,
			Message:   in.Message,
		}
	}
	if err := s.repo.CreateBatch(ctx, events); err != nil {
		return 0, err
	}
	return len(events), nil
}

func (s *SecurityService) GetOverview(ctx context.Context) (*dto.SecurityOverviewResponse, error) {
	wafToday, _ := s.repo.CountTodayBySource(ctx, entity.SecurityWAF)
	failToday, _ := s.repo.CountTodayBySource(ctx, entity.SecurityFail2ban)
	idsToday, _ := s.repo.CountTodayBySource(ctx, entity.SecurityIDS)
	ipsToday, _ := s.repo.CountTodayBySource(ctx, entity.SecurityIPS)

	wafTotal, _ := s.repo.CountBySource(ctx, entity.SecurityWAF)
	failTotal, _ := s.repo.CountBySource(ctx, entity.SecurityFail2ban)
	idsTotal, _ := s.repo.CountBySource(ctx, entity.SecurityIDS)
	ipsTotal, _ := s.repo.CountBySource(ctx, entity.SecurityIPS)
	total, _ := s.repo.Count(ctx)

	perHour, _ := s.repo.EventsPerHourBySource(ctx, 24)
	topIPs, _ := s.repo.TopAttackIPs(ctx, 10)
	recent, _ := s.repo.RecentEvents(ctx, 20)

	hourItems := make([]dto.SecurityHourlyBySourceItem, len(perHour))
	for i, h := range perHour {
		hourItems[i] = dto.SecurityHourlyBySourceItem{
			Hour: h.Hour, Source: h.Source, Count: h.Count,
		}
	}

	ipItems := make([]dto.AttackIPItem, len(topIPs))
	for i, ip := range topIPs {
		ipItems[i] = dto.AttackIPItem{SourceIP: ip.SourceIP, Count: ip.Count}
	}

	recentDTO := make([]dto.SecurityEventDTO, len(recent))
	for i, e := range recent {
		recentDTO[i] = toSecurityEventDTO(e)
	}

	return &dto.SecurityOverviewResponse{
		Components: dto.SecurityComponents{
			WAF:         dto.SecurityComponentStatus{Status: "ACTIVE", Count: wafToday},
			Fail2ban:    dto.SecurityComponentStatus{Status: "ACTIVE", Count: failToday, Extra: failTotal},
			SuricataIDS: dto.SecurityComponentStatus{Status: "ACTIVE", Count: idsToday},
			SuricataIPS: dto.SecurityComponentStatus{Status: "ACTIVE", Count: ipsToday},
		},
		Stats: dto.SecurityStats{
			TotalEvents: total,
			WAFBlocks:   wafTotal,
			SSHBans:     failTotal,
			IDSAlerts:   idsTotal,
			IPSBlocks:   ipsTotal,
		},
		EventsPerHour: hourItems,
		TopAttackIPs:  ipItems,
		RecentEvents:  recentDTO,
	}, nil
}

func (s *SecurityService) ListEvents(ctx context.Context, source string, limit, offset int) ([]dto.SecurityEventDTO, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	events, err := s.repo.List(ctx, source, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]dto.SecurityEventDTO, len(events))
	for i, e := range events {
		out[i] = toSecurityEventDTO(e)
	}
	return out, nil
}

func toSecurityEventDTO(e entity.SecurityEvent) dto.SecurityEventDTO {
	return dto.SecurityEventDTO{
		ID:        e.ID,
		Source:    string(e.Source),
		EventType: e.EventType,
		Severity:  string(e.Severity),
		SourceIP:  e.SourceIP,
		Target:    e.Target,
		Message:   e.Message,
		CreatedAt: e.CreatedAt.Format(time.RFC3339),
	}
}
