package http

import (
	"net/http"
	"time"

	"downtime-monitor/internal/core/domain"
)

// Checker implements usecase.URLChecker using net/http
type Checker struct {
	Timeout    time.Duration
	MaxRetries int
}

// NewChecker creates a new HTTP checker
func NewChecker(timeout time.Duration, maxRetries int) *Checker {
	return &Checker{
		Timeout:    timeout,
		MaxRetries: maxRetries,
	}
}

// Check performs a health check with retries and timeout
func (c *Checker) Check(env domain.Environment) bool {
	client := http.Client{
		Timeout: c.Timeout,
	}

	for i := 1; i <= c.MaxRetries; i++ {
		resp, err := client.Get(env.URL)
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			resp.Body.Close()
			return true
		}
		if resp != nil {
			resp.Body.Close()
		}

		if i < c.MaxRetries {
			time.Sleep(2 * time.Second)
		}
	}
	return false
}
