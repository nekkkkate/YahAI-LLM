package llm

import (
	"context"
	"fmt"
	"llm-service-lab/internal/limits"
	"llm-service-lab/internal/models"
	"math/rand"
	"sync"
	"testing"
	"time"
)

type MockLLM struct {
	processTime time.Duration
	errorRate   float64
	rand        *rand.Rand
}

func NewMockLLM(processTime time.Duration, errorRate float64) LLMProvider {
	return &MockLLM{
		processTime: processTime,
		errorRate:   errorRate,
		rand:        rand.New(rand.NewSource(42)),
	}
}

func (m *MockLLM) GenerateResponse(ctx context.Context, prompt string, maxTokens int) (string, int, error) {
	time.Sleep(m.processTime)

	if m.errorRate > 0 && m.rand.Float64() < m.errorRate {
		return "", 0, fmt.Errorf("mock error")
	}

	return "Mock response for: " + prompt, 10, nil
}

func TestService_ProcessRequest(t *testing.T) {
	mockLLM := NewMockLLM(10*time.Millisecond, 0.0)
	userManager := limits.NewUserManager()
	service := NewService(mockLLM, userManager)

	_, err := userManager.GetUser("user-1")
	if err != nil {
		t.Fatalf("Failed to get user: %v", err)
	}

	req := models.LLMRequest{
		ID:        "req-1",
		UserID:    "user-1",
		Prompt:    "test prompt",
		MaxTokens: 100,
		Priority:  5,
		CreatedAt: time.Now(),
	}

	response, err := service.ProcessRequest(context.Background(), req)
	if err != nil {
		t.Errorf("Failed to process request: %v", err)
	}
	if response.RequestID != req.ID {
		t.Errorf("Expected RequestID %s, got %s", req.ID, response.RequestID)
	}
	if response.Content == "" {
		t.Error("Expected non-empty content")
	}
	if response.TokensUsed <= 0 {
		t.Error("Expected positive tokens used")
	}
}

func TestService_LimitsEnforcement(t *testing.T) {
	mockLLM := NewMockLLM(10*time.Millisecond, 0.0)
	userManager := limits.NewUserManager()
	service := NewService(mockLLM, userManager)

	_, err := userManager.GetUser("user-1")
	if err != nil {
		t.Fatalf("Failed to get user: %v", err)
	}

	err = userManager.UpdateUserStats("user-1", 1000) // Используем все 1000 токенов
	if err != nil {
		t.Fatalf("Failed to update user stats: %v", err)
	}

	req := models.LLMRequest{
		ID:        "req-1",
		UserID:    "user-1",
		Prompt:    "very long prompt that should exceed limits",
		MaxTokens: 100,
		Priority:  5,
		CreatedAt: time.Now(),
	}

	response, err := service.ProcessRequest(context.Background(), req)
	if err == nil {
		t.Error("Expected error due to limits exceeded")
	}
	if response.Error == nil {
		t.Error("Expected error in response")
	}
}

func TestService_ConcurrentRequests(t *testing.T) {
	mockLLM := NewMockLLM(10*time.Millisecond, 0.0)
	userManager := limits.NewUserManager()
	service := NewService(mockLLM, userManager)

	_, err := userManager.GetUser("user-1")
	if err != nil {
		t.Fatalf("Failed to get user: %v", err)
	}

	const numRequests = 10
	const numGoroutines = 5
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numRequests; j++ {
				req := models.LLMRequest{
					ID:        fmt.Sprintf("req-%d-%d", id, j),
					UserID:    "user-1",
					Prompt:    "concurrent test",
					MaxTokens: 50,
					Priority:  5,
					CreatedAt: time.Now(),
				}
				_, err := service.ProcessRequest(context.Background(), req)
				if err != nil {
					t.Errorf("Failed to process concurrent request: %v", err)
				}
			}
		}(i)
	}

	wg.Wait()

	stats := service.GetServiceStats()
	if stats.TotalRequests != numRequests*numGoroutines {
		t.Errorf("Expected %d total requests, got %d", numRequests*numGoroutines, stats.TotalRequests)
	}
	if stats.ActiveRequests != 0 {
		t.Errorf("Expected 0 active requests, got %d", stats.ActiveRequests)
	}
}
