package limiter

import (
	"context"
	"time"
)

// RateLimiter 基于 Channel 的令牌桶限流器（容量为 qps；每秒补充最多 qps 个令牌）
type RateLimiter struct {
	tokens chan struct{}
	qps    int
}

// New 创建限流器，qps 为每秒允许的请求数（突发不超过 qps，之后按整秒批次补充）
func New(qps int) *RateLimiter {
	if qps <= 0 {
		qps = 1
	}

	r := &RateLimiter{
		tokens: make(chan struct{}, qps),
		qps:    qps,
	}

	for i := 0; i < qps; i++ {
		r.tokens <- struct{}{}
	}

	go r.refill()

	return r
}

func (r *RateLimiter) refill() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for range ticker.C {
	inner:
		for i := 0; i < r.qps; i++ {
			select {
			case r.tokens <- struct{}{}:
			default:
				break inner
			}
		}
	}
}

// Acquire 阻塞获取令牌
func (r *RateLimiter) Acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.tokens:
		return nil
	}
}

// TryAcquire 非阻塞获取令牌
func (r *RateLimiter) TryAcquire() bool {
	select {
	case <-r.tokens:
		return true
	default:
		return false
	}
}
