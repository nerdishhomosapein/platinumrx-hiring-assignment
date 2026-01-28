package config

import (
	"time"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
)

// Config represents the application configuration.
type Config struct {
	Server   ServerConfig
	Gateways []domain.Gateway
	Logging  LoggingConfig
}

// ServerConfig represents server configuration.
type ServerConfig struct {
	Host            string
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// LoggingConfig represents logging configuration.
type LoggingConfig struct {
	Level       string
	ServiceName string
}

// LoadConfig loads the application configuration.
// In a real application, this would load from environment variables or config files.
func LoadConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:            "0.0.0.0",
			Port:            "8080",
			ReadTimeout:     10 * time.Second,
			WriteTimeout:    10 * time.Second,
			ShutdownTimeout: 30 * time.Second,
		},
		Gateways: []domain.Gateway{
			{
				Name:             domain.GatewayRazorpay,
				Weight:           60, // 60% of traffic
				Enabled:          true,
				BaseURL:          "https://api.razorpay.com",
				SuccessThreshold: 0.90, // 90% success rate threshold
				WindowDuration:   15 * time.Minute,
				CooldownDuration: 30 * time.Minute,
			},
			{
				Name:             domain.GatewayPayU,
				Weight:           30, // 30% of traffic
				Enabled:          true,
				BaseURL:          "https://secure.payu.in",
				SuccessThreshold: 0.90,
				WindowDuration:   15 * time.Minute,
				CooldownDuration: 30 * time.Minute,
			},
			{
				Name:             domain.GatewayCashfree,
				Weight:           10, // 10% of traffic
				Enabled:          true,
				BaseURL:          "https://api.cashfree.com",
				SuccessThreshold: 0.90,
				WindowDuration:   15 * time.Minute,
				CooldownDuration: 30 * time.Minute,
			},
		},
		Logging: LoggingConfig{
			Level:       "info",
			ServiceName: "payment-gateway-router",
		},
	}
}
