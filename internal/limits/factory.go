package limits

import (
	"llm-service-lab/internal/models"
	"sync"
)

func NewUserManager() UserManager {
	return &MyUserManager{
		userMap:      make(map[string]*models.User),
		userStatsMap: make(map[string]*models.UserStats),
	}
}

type MyUserManager struct {
	mu           sync.Mutex
	userMap      map[string]*models.User
	userStatsMap map[string]*models.UserStats
}

func (um *MyUserManager) GetUser(userID string) (*models.User, error) {
	um.mu.Lock()
	defer um.mu.Unlock()
	user, ok := um.userMap[userID]
	if ok {
		return user, nil
	}

	newUser := &models.User{
		ID:           userID,
		Plan:         models.PlanFree,
		TokenLimit:   1000,
		RequestLimit: 100,
	}
	newUserStats := &models.UserStats{
		UserID:             userID,
		TokensUsed:         0,
		TokensRemaining:    1000,
		RequestsToday:      0,
		RequestsThisMinute: 0,
	}
	um.userMap[userID] = newUser
	um.userStatsMap[userID] = newUserStats
	return newUser, nil
}

func (um *MyUserManager) UpdateUserStats(userID string, tokensUsed int) error {
	um.mu.Lock()
	defer um.mu.Unlock()

	user, ok := um.userMap[userID]
	if !ok {
		return ErrUserNotFound
	}
	stats, _ := um.userStatsMap[userID]
	//вторая проверка бессмысленна - тк мы одновременно создаем юзера и его статистику -> если юзер нашелся, то и статистика будет:)

	stats.TokensUsed += tokensUsed
	if stats.TokensUsed > user.TokenLimit {
		stats.TokensRemaining = 0
	} else {
		stats.TokensRemaining = user.TokenLimit - stats.TokensUsed
	}
	stats.RequestsToday++
	stats.RequestsThisMinute++

	return nil
}

func (um *MyUserManager) GetUserStats(userID string) (models.UserStats, error) {
	um.mu.Lock()
	defer um.mu.Unlock()

	stats, statsExists := um.userStatsMap[userID]
	if !statsExists {
		return models.UserStats{}, ErrUserNotFound
	}

	return *stats, nil
}

func (um *MyUserManager) CheckLimits(userID string) (bool, error) {
	um.mu.Lock()
	defer um.mu.Unlock()

	user, ok := um.userMap[userID]
	if !ok {
		return false, ErrUserNotFound
	}

	stats, _ := um.userStatsMap[userID]

	if stats.TokensUsed >= user.TokenLimit {
		return false, ErrLimitExceeded
	}
	if stats.RequestsToday >= user.RequestLimit {
		return false, ErrLimitExceeded
	}
	return true, nil
}

func (um *MyUserManager) ResetDailyLimits() error {
	um.mu.Lock()
	defer um.mu.Unlock()

	for _, stats := range um.userStatsMap {
		stats.RequestsToday = 0
		stats.RequestsThisMinute = 0
	}
	return nil
}
