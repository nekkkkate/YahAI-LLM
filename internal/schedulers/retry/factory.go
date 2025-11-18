package retry

import (
	"context"
	"llm-service-lab/internal/limits"
	"llm-service-lab/internal/models"
	"sync"
	"time"
)

const (
	FirstRetryFromZero = 0
)

type MyRetryStrategy struct {
	mu                   sync.Mutex
	userManager          limits.UserManager
	stats                models.RetryStats
	failedRequests       []models.LLMRequest
	isShutdown           bool
	totalRetriedAttempts int
}

func NewRetryStrategy() LLMRetryStrategy {
	return &MyRetryStrategy{
		userManager: limits.NewUserManager(),
		stats: models.RetryStats{
			TotalRequests:     0,
			SuccessfulRetries: 0,
			FailedRetries:     0,
			RetryRate:         0.0,
			AverageRetries:    0.0,
			LastRetryAt:       time.Now(),
		},
		failedRequests:       make([]models.LLMRequest, 0),
		isShutdown:           false,
		totalRetriedAttempts: 0,
	}
}

func GetRetryPolicyForPlan(plan models.PlanType) RetryPolicy {
	switch plan {
	case models.PlanVIP:
		return RetryPolicy{
			MaxRetries:    5,
			InitialDelay:  100 * time.Millisecond,
			MaxDelay:      5 * time.Second,
			BackoffFactor: 1.5,
		}
	case models.PlanPro:
		return RetryPolicy{
			MaxRetries:    3,
			InitialDelay:  500 * time.Millisecond,
			MaxDelay:      10 * time.Second,
			BackoffFactor: 2.0,
		}
	case models.PlanFree:
		return RetryPolicy{
			MaxRetries:    3,
			InitialDelay:  1 * time.Second,
			MaxDelay:      30 * time.Second,
			BackoffFactor: 2.5,
		}
	default:
		return RetryPolicy{
			MaxRetries:    3,
			InitialDelay:  1 * time.Second,
			MaxDelay:      30 * time.Second,
			BackoffFactor: 2.0,
		}
	}
}

func (rs *MyRetryStrategy) SubmitRequest(ctx context.Context, req models.LLMRequest, executor func(context.Context, models.LLMRequest) (models.LLMResponse, error)) error {
	rs.mu.Lock()
	if rs.isShutdown {
		rs.mu.Unlock()
		return ErrRetryStrategyIsShutdown
	}
	rs.mu.Unlock()
	rs.stats.TotalRequests++
	user, userNotFound := rs.userManager.GetUser(req.UserID)
	if userNotFound != nil {
		return userNotFound
	}
	policy := GetRetryPolicyForPlan(user.Plan)
	return rs.executeWithRetry(ctx, req, executor, policy, FirstRetryFromZero, policy.InitialDelay)
}

func (rs *MyRetryStrategy) executeWithRetry(
	ctx context.Context,
	req models.LLMRequest,
	executor func(context.Context, models.LLMRequest) (models.LLMResponse, error),
	policy RetryPolicy,
	attempt int,
	currentDelay time.Duration) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	if attempt > FirstRetryFromZero {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(currentDelay):
		}
	}

	_, err := executor(ctx, req)
	if err == nil {
		rs.recordSuccess(attempt > FirstRetryFromZero)
		return nil
	}

	if attempt >= policy.MaxRetries {
		rs.recordFailure(req)
		return ErrMaxRetriesReached
	}
	rs.mu.Lock()
	rs.totalRetriedAttempts++
	rs.mu.Unlock()

	nextDelay := rs.calculateNextDelay(currentDelay, policy.BackoffFactor, policy.MaxDelay)

	return rs.executeWithRetry(ctx, req, executor, policy, attempt+1, nextDelay)
}

func (rs *MyRetryStrategy) calculateNextDelay(
	currentDelay time.Duration,
	backoffFactor float64,
	maxDelay time.Duration,
) time.Duration {
	nextDelay := time.Duration(float64(currentDelay) * backoffFactor)
	if nextDelay > maxDelay {
		return maxDelay
	}
	return nextDelay
}

func (rs *MyRetryStrategy) recordSuccess(wasRetry bool) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if wasRetry {
		rs.stats.SuccessfulRetries++
	}
	rs.updateStats()
}

func (rs *MyRetryStrategy) recordFailure(req models.LLMRequest) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	rs.stats.FailedRetries++
	rs.failedRequests = append(rs.failedRequests, req)
	rs.updateStats()
}

func (rs *MyRetryStrategy) updateStats() {
	retryCount := rs.stats.SuccessfulRetries + rs.stats.FailedRetries
	if rs.stats.TotalRequests > 0 {
		rs.stats.RetryRate = (float64(retryCount) / float64(rs.stats.TotalRequests)) * 100
	} else {
		rs.stats.RetryRate = 0.0
	}

	if retryCount > 0 {
		rs.stats.AverageRetries = float64(rs.totalRetriedAttempts) / float64(retryCount)
	} else {
		rs.stats.AverageRetries = 0.0
	}
}

func (rs *MyRetryStrategy) GetStats() models.RetryStats {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return rs.stats
}

func (rs *MyRetryStrategy) GetFailedRequests() []models.LLMRequest {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	result := make([]models.LLMRequest, len(rs.failedRequests))
	copy(result, rs.failedRequests)
	return result
}

func (rs *MyRetryStrategy) ClearFailedRequests() error {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	rs.failedRequests = rs.failedRequests[:0]
	return nil
}

func (rs *MyRetryStrategy) Shutdown(ctx context.Context) error {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	rs.isShutdown = true
	return nil
}

func (rs *MyRetryStrategy) IsShutdown() bool {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return rs.isShutdown
}
