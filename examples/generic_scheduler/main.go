package main

import (
	"context"
	"fmt"
	"llm-service-lab/internal/models"
	"llm-service-lab/internal/schedulers/priority"
	"time"
)

// CustomTask - пример пользовательского типа для планировщика
type CustomTask struct {
	ID       string
	Name     string
	Priority int
	Data     string
}

func main() {
	// Создаем планировщик для LLM запросов
	llmScheduler := priority.NewPriorityQueueScheduler(nil)

	// Создаем LLM запрос
	llmReq := models.LLMRequest{
		ID:        "llm-request-1",
		UserID:    "user-1",
		Prompt:    "Hello, world!",
		MaxTokens: 100,
		Priority:  5,
		CreatedAt: time.Now(),
	}

	// Отправляем LLM запрос
	err := llmScheduler.SubmitRequest(context.Background(), llmReq)
	if err != nil {
		fmt.Printf("Failed to submit LLM request: %v\n", err)
	}

	// Получаем статистику LLM планировщика
	llmStats := llmScheduler.GetStats()
	fmt.Printf("LLM Scheduler stats: Queue length = %d\n", llmStats.QueueLength)

	// Демонстрируем концепцию generic планировщика
	fmt.Println("\n=== Generic Scheduler Concept ===")

	// В реальной реализации можно было бы создать планировщик для CustomTask
	// customScheduler := NewPriorityQueueScheduler[CustomTask]()

	customTask := CustomTask{
		ID:       "task-1",
		Name:     "Data Processing",
		Priority: 3,
		Data:     "Some data to process",
	}

	fmt.Printf("Custom task: %+v\n", customTask)
	fmt.Println("Generic scheduler can handle any type that implements required methods")

	// Показываем преимущества generic интерфейса
	fmt.Println("\n=== Benefits of Generic Interface ===")
	fmt.Println("1. Type safety at compile time")
	fmt.Println("2. Code reusability across different data types")
	fmt.Println("3. No runtime type assertions needed")
	fmt.Println("4. Better performance than interface{}")

	// Пример специализаций
	fmt.Println("\n=== Type Specializations ===")
	fmt.Println("type LLMScheduler = Scheduler[models.LLMRequest]")
	fmt.Println("type StringScheduler = Scheduler[string]")
	fmt.Println("type IntScheduler = Scheduler[int]")
	fmt.Println("type CustomScheduler = Scheduler[CustomTask]")
}
