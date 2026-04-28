package tests

import (
	"context"
	"sync"
	"testing"
	"time"

	"homework-correction-service/internal/limiter"
)

func TestRateLimiter_AllowsUpToQPS(t *testing.T) {
	lim := limiter.New(5) // 5 QPS

	ctx := context.Background()
	start := time.Now()

	// 快速获取5个令牌应该成功
	for i := 0; i < 5; i++ {
		if err := lim.Acquire(ctx); err != nil {
			t.Fatalf("failed to acquire token %d: %v", i, err)
		}
	}

	// 第6个应该阻塞直到下一秒补充
	done := make(chan bool)
	go func() {
		lim.Acquire(ctx)
		done <- true
	}()

	select {
	case <-done:
		t.Error("expected 6th acquire to block")
	case <-time.After(500 * time.Millisecond):
		// expected, should block
	}

	<-done
	elapsed := time.Since(start)
	if elapsed < 900*time.Millisecond {
		t.Errorf("expected at least 1 second for 6th token, got %v", elapsed)
	}
}

func TestRateLimiter_ConcurrentAcquire(t *testing.T) {
	lim := limiter.New(10)
	ctx := context.Background()

	var wg sync.WaitGroup
	errors := make(chan error, 20)

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := lim.Acquire(ctx); err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		t.Errorf("acquire failed: %v", err)
	}
}
