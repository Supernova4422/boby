package command

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/BKrajancic/boby/m/v2/src/service"
	"github.com/BKrajancic/boby/m/v2/src/storage"
)

func TestRateLimitedCommandConcurrent(t *testing.T) {
	ts := storage.GetTempStorage()
	var s storage.Storage = &ts

	var executed atomic.Int32
	baseCmd := Command{
		Trigger: "test",
		Exec: func(sender service.Conversation, user service.User, msg []interface{}, st *storage.Storage, sink func(service.Conversation, service.Message) error) error {
			executed.Add(1)
			return sink(sender, service.Message{Description: "ok"})
		},
	}

	cfg := RateLimitConfig{
		TimesPerInterval:   3,
		SecondsPerInterval: 60,
		Body:               "slow down",
		ID:                 "concurrent_test",
	}
	rlCmd := cfg.GetRateLimitedCommand(baseCmd)

	conv := service.Conversation{ServiceID: "Discord", ConversationID: "1"}
	user := service.User{ServiceID: "Discord", Name: "user1"}
	noopSink := func(service.Conversation, service.Message) error { return nil }

	const goroutines = 12
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			if err := rlCmd.Exec(conv, user, nil, &s, noopSink); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	if got := executed.Load(); got != 3 {
		t.Fatalf("expected exactly 3 executions under rate limit, got %d", got)
	}
}
