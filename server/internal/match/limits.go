package match

import (
	"fmt"
	"time"
)

type ConnectionLimits struct {
	MaxMessageBytes      int64
	MaxMessagesPerSecond int
	MaxQueriesPerSecond  int
}

func (limits ConnectionLimits) Validate() error {
	if limits.MaxMessageBytes < 1 {
		return fmt.Errorf("el tamaño máximo de mensaje debe ser positivo")
	}
	if limits.MaxMessagesPerSecond < 1 {
		return fmt.Errorf("el límite de mensajes por segundo debe ser positivo")
	}
	if limits.MaxQueriesPerSecond < 1 {
		return fmt.Errorf("el límite de consultas por segundo debe ser positivo")
	}
	return nil
}

type QueryRateLimiter struct {
	maximum     int
	windowStart time.Time
	count       int
}

func NewQueryRateLimiter(maximum int) (*QueryRateLimiter, error) {
	if maximum < 1 {
		return nil, fmt.Errorf("el límite de consultas por segundo debe ser positivo")
	}
	return &QueryRateLimiter{maximum: maximum}, nil
}

func (limiter *QueryRateLimiter) Allow(now time.Time) bool {
	if limiter.windowStart.IsZero() || now.Sub(limiter.windowStart) >= time.Second {
		limiter.windowStart = now
		limiter.count = 0
	}
	if limiter.count >= limiter.maximum {
		return false
	}
	limiter.count++
	return true
}
