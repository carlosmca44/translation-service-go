package server

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimiter_Disabled(t *testing.T) {
	rl := NewRateLimiter(0)
	assert.Nil(t, rl)

	// A nil rate limiter should allow all
	allowed := true
	if rl != nil {
		allowed = rl.Allow()
	}
	assert.True(t, allowed)
}

func TestRateLimiter_Allowed(t *testing.T) {
	rl := NewRateLimiter(5)
	require.NotNil(t, rl)

	for i := 0; i < 5; i++ {
		assert.True(t, rl.Allow(), "request %d should be allowed", i)
	}
}

func TestRateLimiter_Denied(t *testing.T) {
	rl := NewRateLimiter(5)
	require.NotNil(t, rl)

	// Consume all 5 tokens
	for i := 0; i < 5; i++ {
		rl.Allow()
	}

	// 6th should be denied
	assert.False(t, rl.Allow())
}

func TestRateLimiter_Refill(t *testing.T) {
	rl := NewRateLimiter(10)
	require.NotNil(t, rl)

	// Consume all tokens
	for i := 0; i < 10; i++ {
		rl.Allow()
	}

	// Wait for refill (at least 100ms for 1 token)
	time.Sleep(200 * time.Millisecond)

	// Should have at least 1 token now
	assert.True(t, rl.Allow())
}

func TestRateLimiter_MaxTokens(t *testing.T) {
	rl := NewRateLimiter(5)
	require.NotNil(t, rl)

	// Consume all tokens
	for i := 0; i < 5; i++ {
		rl.Allow()
	}

	assert.False(t, rl.Allow())
}

func TestRateLimiter_ConcurrentSafety(t *testing.T) {
	rl := NewRateLimiter(1000)
	require.NotNil(t, rl)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rl.Allow()
		}()
	}
	wg.Wait()
	// If we get here without data races, the test passes
}

func TestRateLimiter_NewRateLimiter_Nil(t *testing.T) {
	assert.Nil(t, NewRateLimiter(0))
	assert.Nil(t, NewRateLimiter(-1))
	assert.NotNil(t, NewRateLimiter(1))
}

func TestRateLimiter_ZeroTokens(t *testing.T) {
	rl := NewRateLimiter(1)
	require.NotNil(t, rl)

	assert.True(t, rl.Allow())
	assert.False(t, rl.Allow())
}

func TestRateLimiter_100RPS(t *testing.T) {
	rl := NewRateLimiter(100)
	require.NotNil(t, rl)

	allowed := 0
	for i := 0; i < 150; i++ {
		if rl.Allow() {
			allowed++
		}
	}
	assert.Equal(t, 100, allowed)
}
