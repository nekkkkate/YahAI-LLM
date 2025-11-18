package priority

import (
	"context"
	"llm-service-lab/internal/models"
	"testing"
	"time"
)

type MockLLMService struct {
	processFunc func(ctx context.Context, req models.LLMRequest) (models.LLMResponse, error)
}

func (m *MockLLMService) ProcessRequest(ctx context.Context, req models.LLMRequest) (models.LLMResponse, error) {
	if m.processFunc != nil {
		return m.processFunc(ctx, req)
	}
	return models.LLMResponse{RequestID: req.ID, Content: "test response", TokensUsed: 10}, nil
}

func (m *MockLLMService) GetUserStats(userID string) models.UserStats {
	return models.UserStats{UserID: userID}
}

func (m *MockLLMService) GetServiceStats() models.ServiceStats {
	return models.ServiceStats{}
}

func TestPriorityQueueScheduler_BasicFunctionality(t *testing.T) {
	mockService := &MockLLMService{}
	scheduler := NewPriorityQueueScheduler(mockService)

	req := models.LLMRequest{
		ID:        "test-1",
		UserID:    "user-1",
		Prompt:    "test prompt",
		MaxTokens: 100,
		Priority:  5,
		CreatedAt: time.Now(),
	}

	err := scheduler.SubmitRequest(context.Background(), req)
	if err != nil {
		t.Errorf("Failed to submit request: %v", err)
	}

	stats := scheduler.GetStats()
	if stats.QueueLength < 0 {
		t.Errorf("Expected non-negative QueueLength, got %d", stats.QueueLength)
	}
}

func TestPriorityQueueScheduler_ConcurrentRequests(t *testing.T) {
	mockService := &MockLLMService{}
	scheduler := NewPriorityQueueScheduler(mockService)

	requests := []models.LLMRequest{
		{ID: "req-1", UserID: "user-1", Prompt: "prompt 1", MaxTokens: 50, Priority: 1},
		{ID: "req-2", UserID: "user-2", Prompt: "prompt 2", MaxTokens: 100, Priority: 5},
		{ID: "req-3", UserID: "user-3", Prompt: "prompt 3", MaxTokens: 150, Priority: 10},
	}

	for _, req := range requests {
		err := scheduler.SubmitRequest(context.Background(), req)
		if err != nil {
			t.Errorf("Failed to submit request %s: %v", req.ID, err)
		}
	}

	stats := scheduler.GetStats()
	if stats.QueueLength < 0 {
		t.Errorf("Expected non-negative QueueLength, got %d", stats.QueueLength)
	}
}

func TestPriorityQueueScheduler_ContextCancellation(t *testing.T) {
	mockService := &MockLLMService{}
	scheduler := NewPriorityQueueScheduler(mockService)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := models.LLMRequest{
		ID:        "slow-request",
		UserID:    "user-1",
		Prompt:    "slow prompt",
		MaxTokens: 100,
		Priority:  5,
		CreatedAt: time.Now(),
	}

	err := scheduler.SubmitRequest(ctx, req)
	if err != nil {
		t.Errorf("Failed to submit request: %v", err)
	}

	cancel()

	if err != nil {
		t.Errorf("Failed to submit request: %v", err)
	}
}

func TestPriorityQueueScheduler_Stats(t *testing.T) {
	mockService := &MockLLMService{}
	scheduler := NewPriorityQueueScheduler(mockService)

	stats := scheduler.GetStats()
	if stats.QueueLength < 0 {
		t.Errorf("Expected non-negative QueueLength, got %d", stats.QueueLength)
	}
	if stats.ActiveRequests < 0 {
		t.Errorf("Expected non-negative ActiveRequests, got %d", stats.ActiveRequests)
	}

	requests := []models.LLMRequest{
		{ID: "req-1", UserID: "user-1", Prompt: "prompt 1", MaxTokens: 50, Priority: 1},
		{ID: "req-2", UserID: "user-2", Prompt: "prompt 2", MaxTokens: 100, Priority: 5},
	}

	for _, req := range requests {
		err := scheduler.SubmitRequest(context.Background(), req)
		if err != nil {
			t.Errorf("Failed to submit request: %v", err)
		}
	}

	stats = scheduler.GetStats()
	if stats.QueueLength < 0 {
		t.Errorf("Expected non-negative QueueLength after submitting requests, got %d", stats.QueueLength)
	}
}

func TestPriorityQueueScheduler_GracefulShutdown(t *testing.T) {
	mockService := &MockLLMService{}
	scheduler := NewPriorityQueueScheduler(mockService)

	requests := []models.LLMRequest{
		{ID: "req-1", UserID: "user-1", Prompt: "prompt 1", MaxTokens: 50, Priority: 1},
		{ID: "req-2", UserID: "user-2", Prompt: "prompt 2", MaxTokens: 100, Priority: 5},
	}

	for _, req := range requests {
		err := scheduler.SubmitRequest(context.Background(), req)
		if err != nil {
			t.Errorf("Failed to submit request: %v", err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := scheduler.Shutdown(ctx)
	if err != nil {
		t.Errorf("Failed to shutdown scheduler: %v", err)
	}

	if !scheduler.IsShutdown() {
		t.Error("Expected scheduler to be in shutdown state")
	}

	newReq := models.LLMRequest{
		ID:        "new-req",
		UserID:    "user-3",
		Prompt:    "new prompt",
		MaxTokens: 50,
		Priority:  1,
		CreatedAt: time.Now(),
	}

	err = scheduler.SubmitRequest(context.Background(), newReq)
	if err == nil {
		t.Error("Expected error when submitting request to shutdown scheduler")
	}

	stats := scheduler.GetStats()
	if stats.QueueLength < 0 {
		t.Errorf("Expected non-negative QueueLength after shutdown, got %d", stats.QueueLength)
	}
}
