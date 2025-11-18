package llm

import (
	"context"
	"fmt"
	"llm-service-lab/internal/limits"
	"llm-service-lab/internal/models"
	"llm-service-lab/internal/tokenizer"
	"math/rand"
	"sync"
	"time"
)

func NewService(llm LLMProvider, userManager limits.UserManager) Service {
	return &llmService{
		llm:         llm,
		userManager: userManager,
		tokenizer:   tokenizer.NewTokenizer(),
		rand:        rand.New(rand.NewSource(time.Now().UnixNano())),
		mu:          &sync.Mutex{},
		stats:       &models.ServiceStats{},
	}
}

type llmService struct {
	llm         LLMProvider
	userManager limits.UserManager
	tokenizer   tokenizer.Tokenizer
	rand        *rand.Rand
	mu          *sync.Mutex
	stats       *models.ServiceStats
}

func (s *llmService) ProcessRequest(ctx context.Context, req models.LLMRequest) (models.LLMResponse, error) {
	s.mu.Lock()
	s.stats.TotalRequests++
	s.stats.ActiveRequests++
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.stats.ActiveRequests--
		s.mu.Unlock()
	}()

	canProcess, err := s.userManager.CheckLimits(req.UserID)
	if err != nil {
		return models.LLMResponse{
			RequestID: req.ID,
			Error:     fmt.Errorf("failed to check limits: %w", err),
		}, err
	}

	if !canProcess {
		return models.LLMResponse{
			RequestID: req.ID,
			Error:     fmt.Errorf("user limits exceeded"),
		}, fmt.Errorf("user limits exceeded")
	}

	tokensInPrompt := s.tokenizer.CountTokens(req.Prompt)

	delay := time.Duration(10+s.rand.Intn(91)) * time.Millisecond
	time.Sleep(delay)

	content, tokensUsed, err := s.llm.GenerateResponse(ctx, req.Prompt, req.MaxTokens)
	if err != nil {
		return models.LLMResponse{
			RequestID: req.ID,
			Error:     fmt.Errorf("LLM generation failed: %w", err),
		}, err
	}

	totalTokens := tokensInPrompt + tokensUsed
	err = s.userManager.UpdateUserStats(req.UserID, totalTokens)
	if err != nil {
		return models.LLMResponse{
			RequestID: req.ID,
			Error:     fmt.Errorf("failed to update user stats: %w", err),
		}, err
	}

	return models.LLMResponse{
		RequestID:  req.ID,
		Content:    content,
		TokensUsed: totalTokens,
		Error:      nil,
	}, nil
}

func (s *llmService) GetServiceStats() models.ServiceStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return *s.stats
}

type LLMProvider interface {
	GenerateResponse(ctx context.Context, prompt string, maxTokens int) (string, int, error)
}
