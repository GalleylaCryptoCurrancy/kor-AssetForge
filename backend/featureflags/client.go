package featureflags

import (
	"sync"
)

type FeatureFlag struct {
	Name       string
	Enabled    bool
	Percentage int // 0-100
	Users      map[string]bool
}

type FeatureFlagClient struct {
	flags map[string]*FeatureFlag
	mu    sync.RWMutex
}

func NewFeatureFlagClient() *FeatureFlagClient {
	return &FeatureFlagClient{
		flags: make(map[string]*FeatureFlag),
	}
}

func (c *FeatureFlagClient) RegisterFlag(name string, enabled bool, percentage int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.flags[name] = &FeatureFlag{
		Name:       name,
		Enabled:    enabled,
		Percentage: percentage,
		Users:      make(map[string]bool),
	}
}

func (c *FeatureFlagClient) IsEnabled(flagName string, userID string) bool {
	c.mu.RLock()
	flag, exists := c.flags[flagName]
	c.mu.RUnlock()
	
	if !exists {
		return false
	}
	
	if !flag.Enabled {
		return false
	}
	
	// Check user-specific override
	if override, hasOverride := flag.Users[userID]; hasOverride {
		return override
	}
	
	// Check percentage rollout (simple hash-based)
	hash := hashUserID(userID) % 100
	return hash < flag.Percentage
}

func (c *FeatureFlagClient) SetFlagForUser(flagName string, userID string, enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if flag, exists := c.flags[flagName]; exists {
		flag.Users[userID] = enabled
	}
}

func (c *FeatureFlagClient) ToggleFlag(flagName string, enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if flag, exists := c.flags[flagName]; exists {
		flag.Enabled = enabled
	}
}

func (c *FeatureFlagClient) SetPercentageRollout(flagName string, percentage int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if flag, exists := c.flags[flagName]; exists {
		flag.Percentage = percentage
	}
}

// Simple hash function for user ID
func hashUserID(userID string) int {
	hash := 0
	for _, char := range userID {
		hash = (hash * 31 + int(char)) % 100
	}
	return hash
}
