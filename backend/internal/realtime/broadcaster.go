package realtime

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/uas-arkam/infrastructure-monitoring/internal/service"
)

const DashboardChannel = "dashboard:updates"

type Broadcaster struct {
	hub       *Hub
	rdb       *redis.Client
	dashboard *service.DashboardService
	debounce  time.Duration

	mu       sync.Mutex
	pending  bool
	debounceTimer *time.Timer
}

func NewBroadcaster(hub *Hub, rdb *redis.Client, dashboard *service.DashboardService) *Broadcaster {
	return &Broadcaster{
		hub:       hub,
		rdb:       rdb,
		dashboard: dashboard,
		debounce:  75 * time.Millisecond,
	}
}

func (b *Broadcaster) Notify(ctx context.Context) {
	_ = b.rdb.Publish(ctx, DashboardChannel, "update").Err()
}

func (b *Broadcaster) Start(ctx context.Context) {
	pubsub := b.rdb.Subscribe(ctx, DashboardChannel)

	go func() {
		ch := pubsub.Channel()
		for {
			select {
			case <-ctx.Done():
				_ = pubsub.Close()
				return
			case _, ok := <-ch:
				if !ok {
					return
				}
				b.schedulePush(ctx)
			}
		}
	}()
}

func (b *Broadcaster) schedulePush(ctx context.Context) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.debounceTimer != nil {
		b.pending = true
		return
	}

	b.push(ctx)

	b.debounceTimer = time.AfterFunc(b.debounce, func() {
		b.mu.Lock()
		b.debounceTimer = nil
		shouldPush := b.pending
		b.pending = false
		b.mu.Unlock()

		if shouldPush {
			b.push(ctx)
		}
	})
}

func (b *Broadcaster) push(ctx context.Context) {
	data, err := b.dashboard.GetDashboardLive(ctx)
	if err != nil {
		log.Printf("dashboard broadcast: %v", err)
		return
	}
	b.hub.Broadcast(data)
}
