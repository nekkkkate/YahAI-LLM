package limits

import (
	"errors"
	"llm-service-lab/internal/models"
)

type UserManager interface {
	GetUser(userID string) (*models.User, error)

	UpdateUserStats(userID string, tokensUsed int) error

	GetUserStats(userID string) (models.UserStats, error)

	CheckLimits(userID string) (bool, error)

	ResetDailyLimits() error
}

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrLimitExceeded = errors.New("limit exceeded")
	ErrInvalidUser   = errors.New("invalid user")
)
