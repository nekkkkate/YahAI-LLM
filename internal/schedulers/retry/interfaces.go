package retry

import (
	"context"
	"errors"
	"llm-service-lab/internal/models"
	"time"
)

type RetryPolicy struct {
	MaxRetries    int
	InitialDelay  time.Duration
	MaxDelay      time.Duration
	BackoffFactor float64
}

type RetryStrategy[T any] interface {
	SubmitRequest(ctx context.Context, req T, executor func(context.Context, T) (models.LLMResponse, error)) error

	GetStats() models.RetryStats

	GetFailedRequests() []T

	ClearFailedRequests() error

	Shutdown(ctx context.Context) error

	IsShutdown() bool
}

type LLMRetryStrategy = RetryStrategy[models.LLMRequest]

var (
	ErrRetryStrategyIsShutdown = errors.New("retry strategy is shutdown")
	ErrMaxRetriesReached       = errors.New("max retries reached")
)
