package realtime

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/uas-arkam/infrastructure-monitoring/internal/service"
)

const SecurityChannel = "security:updates"

type SecurityBroadcaster struct {
	hub       *Hub
	rdb       *redis.Client
	security  *service.SecurityService
	debounce  time.Duration
	mu        sync.Mutex
	pending   bool
	debounceTimer *time.Timer
}

func NewSecurityBroadcaster(hub *Hub, rdb *redis.Client, security *service.SecurityService) *SecurityBroadcaster {
	return &SecurityBroadcaster{
		hub:      hub,
		rdb:      rdb,
		security: security,
		debounce: 75 * time.Millisecond,
	}
}

func (b *SecurityBroadcaster) Notify(ctx context.Context) {
	_ = b.rdb.Publish(ctx, SecurityChannel, "update").Err()
}

func (b *SecurityBroadcaster) Start(ctx context.Context) {
	pubsub := b.rdb.Subscribe(ctx, SecurityChannel)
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

func (b *SecurityBroadcaster) schedulePush(ctx context.Context) {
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

func (b *SecurityBroadcaster) push(ctx context.Context) {
	data, err := b.security.GetOverview(ctx)
	if err != nil {
		log.Printf("security broadcast: %v", err)
		return
	}
	b.hub.Broadcast(data)
}

func (b *SecurityBroadcaster) PushNow(ctx context.Context) {
	b.push(ctx)
}
