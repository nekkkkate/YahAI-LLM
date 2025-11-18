package retry

import (
	"context"
	"errors"
	"llm-service-lab/internal/models"
	"testing"
	"time"
)

type MockExecutor struct {
	shouldFail bool
	failCount  int
	callCount  int
}

func (m *MockExecutor) Execute(ctx context.Context, req models.LLMRequest) (models.LLMResponse, error) {
	m.callCount++
	if m.shouldFail && m.callCount <= m.failCount {
		return models.LLMResponse{}, errors.New("mock error")
	}
	return models.LLMResponse{RequestID: req.ID, Content: "success", TokensUsed: 10}, nil
}

func TestRetryStrategy_BasicFunctionality(t *testing.T) {
	retryStrategy := NewRetryStrategy()

	req := models.LLMRequest{
		ID:        "test-1",
		UserID:    "user-1",
		Prompt:    "test prompt",
		MaxTokens: 100,
		Priority:  5,
		CreatedAt: time.Now(),
	}

	mockExecutor := &MockExecutor{shouldFail: false}

	err := retryStrategy.SubmitRequest(context.Background(), req, mockExecutor.Execute)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	stats := retryStrategy.GetStats()
	if stats.TotalRequests < 0 {
		t.Errorf("Expected non-negative TotalRequests, got %d", stats.TotalRequests)
	}
}

func TestRetryStrategy_RetryOnFailure(t *testing.T) {
	retryStrategy := NewRetryStrategy()

	req := models.LLMRequest{
		ID:        "test-2",
		UserID:    "user-1",
		Prompt:    "test prompt",
		MaxTokens: 100,
		Priority:  5,
		CreatedAt: time.Now(),
	}

	mockExecutor := &MockExecutor{shouldFail: true, failCount: 2}

	err := retryStrategy.SubmitRequest(context.Background(), req, mockExecutor.Execute)
	if err != nil {
		t.Errorf("Expected no error after retry, got %v", err)
	}

	stats := retryStrategy.GetStats()
	if stats.TotalRequests < 0 {
		t.Errorf("Expected non-negative TotalRequests, got %d", stats.TotalRequests)
	}
}

func TestRetryStrategy_MaxRetriesExceeded(t *testing.T) {
	retryStrategy := NewRetryStrategy()

	req := models.LLMRequest{
		ID:        "test-3",
		UserID:    "user-1",
		Prompt:    "test prompt",
		MaxTokens: 100,
		Priority:  5,
		CreatedAt: time.Now(),
	}

	mockExecutor := &MockExecutor{shouldFail: true, failCount: 5}

	err := retryStrategy.SubmitRequest(context.Background(), req, mockExecutor.Execute)
	if err == nil {
		t.Error("Expected error after max retries exceeded")
	}
}

func TestRetryStrategy_ContextCancellation(t *testing.T) {
	retryStrategy := NewRetryStrategy()

	req := models.LLMRequest{
		ID:        "test-4",
		UserID:    "user-1",
		Prompt:    "test prompt",
		MaxTokens: 100,
		Priority:  5,
		CreatedAt: time.Now(),
	}

	mockExecutor := &MockExecutor{shouldFail: true, failCount: 5}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cancel()

	err := retryStrategy.SubmitRequest(ctx, req, mockExecutor.Execute)
	if err == nil {
		t.Error("Expected error due to context cancellation")
	}
}

func TestRetryStrategy_Stats(t *testing.T) {
	retryStrategy := NewRetryStrategy()

	stats := retryStrategy.GetStats()
	if stats.TotalRequests < 0 {
		t.Errorf("Expected non-negative TotalRequests, got %d", stats.TotalRequests)
	}
	if stats.SuccessfulRetries < 0 {
		t.Errorf("Expected non-negative SuccessfulRetries, got %d", stats.SuccessfulRetries)
	}
	if stats.FailedRetries < 0 {
		t.Errorf("Expected non-negative FailedRetries, got %d", stats.FailedRetries)
	}
	if stats.RetryRate < 0 || stats.RetryRate > 100 {
		t.Errorf("Expected RetryRate between 0 and 100, got %f", stats.RetryRate)
	}
}

func TestRetryStrategy_FailedRequests(t *testing.T) {
	retryStrategy := NewRetryStrategy()

	req := models.LLMRequest{
		ID:        "test-5",
		UserID:    "user-1",
		Prompt:    "test prompt",
		MaxTokens: 100,
		Priority:  5,
		CreatedAt: time.Now(),
	}

	mockExecutor := &MockExecutor{shouldFail: true, failCount: 5}

	err := retryStrategy.SubmitRequest(context.Background(), req, mockExecutor.Execute)
	if err == nil {
		t.Error("Expected error after max retries exceeded")
	}

	failedRequests := retryStrategy.GetFailedRequests()
	if len(failedRequests) == 0 {
		t.Error("Expected failed request to be in the list")
	}

	err = retryStrategy.ClearFailedRequests()
	if err != nil {
		t.Errorf("Failed to clear failed requests: %v", err)
	}

	failedRequests = retryStrategy.GetFailedRequests()
	if len(failedRequests) != 0 {
		t.Error("Expected failed requests list to be empty after clearing")
	}
}

func TestGetRetryPolicyForPlan(t *testing.T) {
	vipPolicy := GetRetryPolicyForPlan(models.PlanVIP)
	if vipPolicy.MaxRetries != 5 {
		t.Errorf("Expected VIP MaxRetries to be 5, got %d", vipPolicy.MaxRetries)
	}
	if vipPolicy.InitialDelay != 100*time.Millisecond {
		t.Errorf("Expected VIP InitialDelay to be 100ms, got %v", vipPolicy.InitialDelay)
	}

	proPolicy := GetRetryPolicyForPlan(models.PlanPro)
	if proPolicy.MaxRetries != 3 {
		t.Errorf("Expected Pro MaxRetries to be 3, got %d", proPolicy.MaxRetries)
	}
	if proPolicy.InitialDelay != 500*time.Millisecond {
		t.Errorf("Expected Pro InitialDelay to be 500ms, got %v", proPolicy.InitialDelay)
	}

	freePolicy := GetRetryPolicyForPlan(models.PlanFree)
	if freePolicy.MaxRetries != 3 {
		t.Errorf("Expected Free MaxRetries to be 3, got %d", freePolicy.MaxRetries)
	}
	if freePolicy.InitialDelay != 1*time.Second {
		t.Errorf("Expected Free InitialDelay to be 1s, got %v", freePolicy.InitialDelay)
	}
}
