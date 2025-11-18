package models

import (
	"time"
)

type PlanType string

const (
	PlanFree PlanType = "free"
	PlanPro  PlanType = "pro"
	PlanVIP  PlanType = "vip"
)

type User struct {
	ID           string
	Plan         PlanType
	TokenLimit   int
	RequestLimit int
}

type LLMRequest struct {
	ID        string
	UserID    string
	Prompt    string
	MaxTokens int
	Priority  int // 1-10, где 10 - максимальный приоритет
	CreatedAt time.Time
}

type LLMResponse struct {
	RequestID  string
	Content    string
	TokensUsed int
	Error      error
}

type UserStats struct {
	UserID             string
	TokensUsed         int
	TokensRemaining    int
	RequestsToday      int
	RequestsThisMinute int
	LastRequestAt      time.Time
}

type ServiceStats struct {
	TotalRequests       int
	ActiveRequests      int
	AverageResponseTime time.Duration
	ActiveWorkers       int
	QueueLength         int
}

type QueueStats struct {
	QueueLength     int
	ActiveRequests  int
	TotalProcessed  int
	AverageWaitTime time.Duration
}

type RetryStats struct {
	TotalRequests     int
	SuccessfulRetries int
	FailedRetries     int
	RetryRate         float64 // Процент запросов, которые потребовали retry
	AverageRetries    float64 // Среднее количество попыток на запрос
	LastRetryAt       time.Time
}
