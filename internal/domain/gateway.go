package domain

import "time"

// GatewayName represents the name of a payment gateway.
type GatewayName string

const (
	GatewayRazorpay GatewayName = "razorpay"
	GatewayPayU     GatewayName = "payu"
	GatewayCashfree GatewayName = "cashfree"
)

// Gateway represents a payment gateway configuration.
type Gateway struct {
	Name             GatewayName `json:"name"`
	Weight           int         `json:"weight"`            // Weight for load distribution (percentage)
	Enabled          bool        `json:"enabled"`           // Whether gateway is currently enabled
	HealthCheckURL   string      `json:"health_check_url"`  // URL for health checks
	APIKey           string      `json:"-"`                 // API key (not exposed in JSON)
	APISecret        string      `json:"-"`                 // API secret (not exposed in JSON)
	BaseURL          string      `json:"base_url"`          // Base URL for gateway API
	SuccessThreshold float64     `json:"success_threshold"` // Minimum success rate (e.g., 0.90 for 90%)
	WindowDuration   time.Duration `json:"-"`               // Time window for success rate calculation
	CooldownDuration time.Duration `json:"-"`               // Duration to disable gateway after threshold breach
}

// GatewayHealth represents the health status of a gateway.
type GatewayHealth struct {
	Name            GatewayName   `json:"name"`
	IsHealthy       bool          `json:"is_healthy"`
	SuccessRate     float64       `json:"success_rate"`
	TotalRequests   int           `json:"total_requests"`
	SuccessRequests int           `json:"success_requests"`
	FailureRequests int           `json:"failure_requests"`
	LastFailureTime time.Time     `json:"last_failure_time,omitempty"`
	UnhealthySince  time.Time     `json:"unhealthy_since,omitempty"`
	CooldownUntil   time.Time     `json:"cooldown_until,omitempty"`
}

// TransactionResult represents the result of a transaction for health tracking.
type TransactionResult struct {
	Gateway   GatewayName
	Success   bool
	Timestamp time.Time
}
