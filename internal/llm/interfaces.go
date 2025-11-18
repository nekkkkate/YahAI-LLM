package llm

import (
	"context"
	"llm-service-lab/internal/models"
)

type Service interface {
	ProcessRequest(ctx context.Context, req models.LLMRequest) (models.LLMResponse, error)

	GetServiceStats() models.ServiceStats
}
