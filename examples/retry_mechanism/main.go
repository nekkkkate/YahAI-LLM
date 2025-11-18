package main

import (
	"context"
	"fmt"
	"llm-service-lab/internal/models"
	"llm-service-lab/internal/retry"
	"time"
)

// MockLLMService для демонстрации
type MockLLMService struct {
	failCount int
	callCount int
}

func (m *MockLLMService) ProcessRequest(ctx context.Context, req models.LLMRequest) (models.LLMResponse, error) {
	m.callCount++
	if m.callCount <= m.failCount {
		return models.LLMResponse{}, fmt.Errorf("simulated error on attempt %d", m.callCount)
	}
	return models.LLMResponse{
		RequestID:  req.ID,
		Content:    "Success after retries!",
		TokensUsed: 10,
	}, nil
}

func main() {
	// Создаем retry manager
	retryManager := retry.NewRetryManager()

	// Демонстрируем разные политики retry для разных тарифов
	fmt.Println("=== Retry Policies by Plan ===")

	vipPolicy := retry.GetRetryPolicyForPlan(models.PlanVIP)
	fmt.Printf("VIP: %d retries, %v initial delay, %v max delay\n",
		vipPolicy.MaxRetries, vipPolicy.InitialDelay, vipPolicy.MaxDelay)

	proPolicy := retry.GetRetryPolicyForPlan(models.PlanPro)
	fmt.Printf("Pro:  %d retries, %v initial delay, %v max delay\n",
		proPolicy.MaxRetries, proPolicy.InitialDelay, proPolicy.MaxDelay)

	freePolicy := retry.GetRetryPolicyForPlan(models.PlanFree)
	fmt.Printf("Free: %d retries, %v initial delay, %v max delay\n",
		freePolicy.MaxRetries, freePolicy.InitialDelay, freePolicy.MaxDelay)

	// Создаем запросы для разных пользователей
	requests := []models.LLMRequest{
		{
			ID:        "vip-request",
			UserID:    "user-vip",
			Prompt:    "VIP user request",
			MaxTokens: 100,
			Priority:  10,
			CreatedAt: time.Now(),
		},
		{
			ID:        "pro-request",
			UserID:    "user-pro",
			Prompt:    "Pro user request",
			MaxTokens: 100,
			Priority:  5,
			CreatedAt: time.Now(),
		},
		{
			ID:        "free-request",
			UserID:    "user-free",
			Prompt:    "Free user request",
			MaxTokens: 100,
			Priority:  1,
			CreatedAt: time.Now(),
		},
	}

	// Тестируем retry для каждого запроса
	for _, req := range requests {
		fmt.Printf("\n=== Testing %s ===\n", req.ID)

		// Создаем сервис, который будет падать первые 2 раза
		mockService := &MockLLMService{failCount: 2}

		// Выполняем запрос с retry
		start := time.Now()
		resp, err := retryManager.ExecuteWithRetry(context.Background(), req, mockService.ProcessRequest)
		duration := time.Since(start)

		if err != nil {
			fmt.Printf("❌ Failed after retries: %v\n", err)
		} else {
			fmt.Printf("✅ Success: %s (took %v, %d attempts)\n",
				resp.Content, duration, mockService.callCount)
		}
	}

	// Получаем статистику retry
	fmt.Println("\n=== Retry Statistics ===")
	stats := retryManager.GetRetryStats()
	fmt.Printf("Total requests: %d\n", stats.TotalRequests)
	fmt.Printf("Successful retries: %d\n", stats.SuccessfulRetries)
	fmt.Printf("Failed retries: %d\n", stats.FailedRetries)
	fmt.Printf("Retry rate: %.2f%%\n", stats.RetryRate)
	fmt.Printf("Average retries: %.2f\n", stats.AverageRetries)

	// Проверяем неудачные запросы
	fmt.Println("\n=== Failed Requests ===")
	failedRequests := retryManager.GetFailedRequests()
	if len(failedRequests) > 0 {
		fmt.Printf("Found %d failed requests:\n", len(failedRequests))
		for _, req := range failedRequests {
			fmt.Printf("  - %s (User: %s)\n", req.ID, req.UserID)
		}
	} else {
		fmt.Println("No failed requests found")
	}

	// Демонстрируем обработку контекста
	fmt.Println("\n=== Context Cancellation Test ===")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	slowService := &MockLLMService{failCount: 10} // Много ошибок
	_, err := retryManager.ExecuteWithRetry(ctx, requests[0], slowService.ProcessRequest)
	if err != nil {
		fmt.Printf("Context cancelled as expected: %v\n", err)
	}
}
