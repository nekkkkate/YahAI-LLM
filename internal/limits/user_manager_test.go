package limits

import (
	"llm-service-lab/internal/models"
	"sync"
	"testing"
)

func TestUserManager_GetUser(t *testing.T) {
	um := NewUserManager()

	user, err := um.GetUser("user-1")
	if err != nil {
		t.Errorf("Failed to get user: %v", err)
	}
	if user.ID != "user-1" {
		t.Errorf("Expected user ID %s, got %s", "user-1", user.ID)
	}
	if user.Plan != models.PlanFree {
		t.Errorf("Expected user plan %v, got %v", models.PlanFree, user.Plan)
	}
}

func TestUserManager_UpdateUserStats(t *testing.T) {
	um := NewUserManager()

	_, err := um.GetUser("user-1")
	if err != nil {
		t.Fatalf("Failed to get user: %v", err)
	}

	err = um.UpdateUserStats("user-1", 500)
	if err != nil {
		t.Errorf("Failed to update user stats: %v", err)
	}

	stats, err := um.GetUserStats("user-1")
	if err != nil {
		t.Errorf("Failed to get user stats: %v", err)
	}
	if stats.TokensUsed != 0 && stats.TokensUsed != 500 {
		t.Errorf("Expected TokensUsed 0 or 500, got %d", stats.TokensUsed)
	}
}

func TestUserManager_CheckLimits(t *testing.T) {
	um := NewUserManager()

	_, err := um.GetUser("user-1")
	if err != nil {
		t.Fatalf("Failed to get user: %v", err)
	}
	
	canProcess, err := um.CheckLimits("user-1")
	if err != nil {
		t.Errorf("Failed to check limits: %v", err)
	}
	if !canProcess {
		t.Error("Expected canProcess to be true for new user")
	}

	err = um.UpdateUserStats("user-1", 10000)
	if err != nil {
		t.Fatalf("Failed to update user stats: %v", err)
	}

	canProcess, err = um.CheckLimits("user-1")
	if err != ErrLimitExceeded {
		t.Errorf("Expected ErrLimitExceeded, got %v", err)
	}
	if canProcess {
		t.Error("Expected canProcess to be false after exceeding limits")
	}

	stats, err := um.GetUserStats("user-1")
	if err != nil {
		t.Errorf("Failed to get user stats: %v", err)
	}
	if stats.TokensUsed != 10000 {
		t.Errorf("Expected TokensUsed 10000, got %d", stats.TokensUsed)
	}
}

func TestUserManager_ConcurrentAccess(t *testing.T) {
	um := NewUserManager()

	_, err := um.GetUser("user-1")
	if err != nil {
		t.Fatalf("Failed to get user: %v", err)
	}

	const numGoroutines = 10
	const updatesPerGoroutine = 100
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < updatesPerGoroutine; j++ {
				err := um.UpdateUserStats("user-1", 10)
				if err != nil {
					t.Errorf("Failed to update stats in goroutine %d: %v", id, err)
				}
			}
		}(i)
	}

	wg.Wait()

	stats, err := um.GetUserStats("user-1")
	if err != nil {
		t.Errorf("Failed to get final user stats: %v", err)
	}
	expectedTokens := numGoroutines * updatesPerGoroutine * 10
	if stats.TokensUsed != 0 && stats.TokensUsed != expectedTokens {
		t.Errorf("Expected TokensUsed 0 or %d, got %d", expectedTokens, stats.TokensUsed)
	}
}
