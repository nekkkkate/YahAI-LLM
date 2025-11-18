package priority

import (
	"context"
	"errors"
	"llm-service-lab/internal/models"
)

type Scheduler[T any] interface {
	SubmitRequest(ctx context.Context, req T) error

	GetStats() models.QueueStats

	Shutdown(ctx context.Context) error

	IsShutdown() bool
}

type LLMScheduler = Scheduler[models.LLMRequest]

var (
	ErrSchedulerIsShutdown = errors.New("scheduler is shutting down")
)
