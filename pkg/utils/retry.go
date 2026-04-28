package utils

import (
	"context"
	"fmt"
	"time"
)

// RetryableFunc 可重试的函数类型
type RetryableFunc func() error

// RetryWithBackoff 指数退避重试
func RetryWithBackoff(ctx context.Context, maxRetries int, baseDelay time.Duration, fn RetryableFunc) error {
	var lastErr error

	for i := 0; i <= maxRetries; i++ {
		if err := fn(); err != nil {
			lastErr = err

			// 最后一次重试失败，返回错误
			if i == maxRetries {
				return fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
			}

			// 计算退避时间: baseDelay * 2^i
			delay := baseDelay * time.Duration(1<<i)

			// 等待或监听context取消
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
				continue
			}
		}

		// 成功
		return nil
	}

	return lastErr
}
