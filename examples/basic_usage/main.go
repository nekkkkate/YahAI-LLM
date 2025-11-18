package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== LLM Service Demo ===")
	fmt.Println("NOTE: This example requires you to implement the components first!")
	fmt.Println("Run: go test ./... to see what needs to be implemented")
	fmt.Println()

	fmt.Println("TODO: Раскомментируйте код после реализации компонентов")

	// TODO: Раскомментируйте после реализации компонентов
	/*
		// Создаем компоненты (студент должен реализовать эти функции)
		mockLLM := llm.NewMockLLM(100*time.Millisecond, 0.1) // 10% ошибок
		userManager := limits.NewUserManager()
		llmService := llm.NewService(mockLLM, userManager)

		// Пользователи создаются автоматически при первом обращении
		userIDs := []string{"free-user", "pro-user", "vip-user"}
		users := make([]*models.User, len(userIDs))

		for i, userID := range userIDs {
			user, err := userManager.GetUser(userID)
			if err != nil {
				log.Fatalf("Failed to get user %s: %v", userID, err)
			}
			users[i] = user
			fmt.Printf("Got user: %s (%s plan)\n", user.ID, user.Plan)
		}

		// Создаем планировщик
		scheduler := scheduler.NewPriorityQueueScheduler(llmService, 3)
		err := scheduler.Start()
		if err != nil {
			log.Fatalf("Failed to start scheduler: %v", err)
		}
		defer scheduler.Stop()

		// Получаем каналы
		requestChan := scheduler.RequestChannel()
		responseChan := scheduler.ResponseChannel()
		statsChan := scheduler.StatsChannel()

		// Отправляем запросы от разных пользователей
		requests := []models.LLMRequest{
			{ID: "req-1", UserID: "free-user", Prompt: "Hello from free user", MaxTokens: 50, Priority: 1, CreatedAt: time.Now()},
			{ID: "req-2", UserID: "pro-user", Prompt: "Complex question from pro user", MaxTokens: 200, Priority: 5, CreatedAt: time.Now()},
			{ID: "req-3", UserID: "vip-user", Prompt: "VIP request with high priority", MaxTokens: 500, Priority: 10, CreatedAt: time.Now()},
			{ID: "req-4", UserID: "free-user", Prompt: "Another free user request", MaxTokens: 100, Priority: 2, CreatedAt: time.Now()},
			{ID: "req-5", UserID: "pro-user", Prompt: "Pro user analytics request", MaxTokens: 300, Priority: 7, CreatedAt: time.Now()},
		}

		// Отправляем запросы
		for _, req := range requests {
			select {
			case requestChan <- req:
				fmt.Printf("Sent request: %s from %s\n", req.ID, req.UserID)
			default:
				fmt.Printf("Failed to send request: %s (queue full)\n", req.ID)
			}
		}

		// Обрабатываем ответы
		go func() {
			for response := range responseChan {
				if response.Error != nil {
					fmt.Printf("❌ Error for request %s: %v\n", response.RequestID, response.Error)
				} else {
					fmt.Printf("✅ Response for %s: %s (tokens: %d)\n",
						response.RequestID, response.Content[:50]+"...", response.TokensUsed)
				}
			}
		}()

		// Мониторинг статистики
		go func() {
			for stats := range statsChan {
				fmt.Printf("📊 Stats: Queue=%d, Active=%d, Processed=%d, AvgWait=%v\n",
					stats.QueueLength, stats.ActiveRequests, stats.TotalProcessed, stats.AverageWaitTime)
			}
		}()

		// Ждем завершения обработки
		time.Sleep(5 * time.Second)

		// Показываем финальную статистику пользователей
		fmt.Println("\n=== Final User Statistics ===")
		for _, user := range users {
			stats := llmService.GetUserStats(user.ID)
			fmt.Printf("User %s (%s): Tokens used=%d/%d, Requests today=%d\n",
				user.ID, user.Plan, stats.TokensUsed, user.TokenLimit, stats.RequestsToday)
		}

		// Показываем статистику сервиса
		serviceStats := llmService.GetServiceStats()
		fmt.Printf("\n=== Service Statistics ===\n")
		fmt.Printf("Total requests: %d\n", serviceStats.TotalRequests)
		fmt.Printf("Average response time: %v\n", serviceStats.AverageResponseTime)
	*/
}
