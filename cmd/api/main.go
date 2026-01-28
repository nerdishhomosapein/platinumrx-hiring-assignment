package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/config"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/handlers"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/telemetry"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/router"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/services"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/storage"
	"github.com/nerdishhomosapein/payment-gateway-router/pkg/gateway"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Setup logger
	log := logger.New(
		os.Stdout,
		logger.LevelInfo,
		cfg.Logging.ServiceName,
		logger.GetTraceID,
	)

	ctx := context.Background()
	log.Info(ctx, "starting payment gateway router service",
		"port", cfg.Server.Port,
		"gateways", len(cfg.Gateways),
	)

	// Print build info
	log.BuildInfo(ctx)

	// Initialize telemetry provider (placeholder for now)
	telemetryProvider := telemetry.NewNoOpProvider()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := telemetryProvider.Shutdown(shutdownCtx); err != nil {
			log.Error(shutdownCtx, "failed to shutdown telemetry", "error", err)
		}
	}()

	// Initialize storage
	transactionStore := storage.NewInMemoryTransactionStore(log)

	// Initialize gateway implementations
	gatewayImpls := make(map[domain.GatewayName]gateway.Gateway)
	gatewayConfigs := make([]*domain.Gateway, 0, len(cfg.Gateways))

	for i := range cfg.Gateways {
		gw := &cfg.Gateways[i]
		gatewayConfigs = append(gatewayConfigs, gw)

		switch gw.Name {
		case domain.GatewayRazorpay:
			gatewayImpls[gw.Name] = gateway.NewRazorpayGateway(gw, log)
		case domain.GatewayPayU:
			gatewayImpls[gw.Name] = gateway.NewPayUGateway(gw, log)
		case domain.GatewayCashfree:
			gatewayImpls[gw.Name] = gateway.NewCashfreeGateway(gw, log)
		default:
			log.Warn(ctx, "unknown gateway in configuration", "gateway", gw.Name)
		}
	}

	// Initialize health tracker
	healthTracker := services.NewHealthTracker(gatewayConfigs, log)
	healthTracker.Start(ctx)

	// Initialize gateway router
	gatewayRouter := services.NewGatewayRouter(gatewayImpls, gatewayConfigs, healthTracker, log)

	// Initialize transaction service
	transactionService := services.NewTransactionService(transactionStore, gatewayRouter, healthTracker, log)

	// Initialize handlers
	transactionHandler := handlers.NewTransactionHandler(transactionService, gatewayRouter, log)

	// Setup router
	r := router.Setup(transactionHandler, log)

	// Create HTTP server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	server := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Channel to listen for errors from the server
	serverErrors := make(chan error, 1)

	// Start HTTP server in a goroutine
	go func() {
		log.Info(ctx, "starting HTTP server", "address", addr)
		serverErrors <- server.ListenAndServe()
	}()

	// Channel to listen for interrupt signals
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Block until we receive a signal or server error
	select {
	case err := <-serverErrors:
		log.Error(ctx, "server error", "error", err)
		os.Exit(1)

	case sig := <-shutdown:
		log.Info(ctx, "shutdown signal received", "signal", sig)

		// Create context with timeout for graceful shutdown
		shutdownCtx, cancel := context.WithTimeout(ctx, cfg.Server.ShutdownTimeout)
		defer cancel()

		// Shutdown HTTP server
		log.Info(shutdownCtx, "shutting down HTTP server")
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Error(shutdownCtx, "error during HTTP server shutdown", "error", err)
			if err := server.Close(); err != nil {
				log.Error(shutdownCtx, "error closing HTTP server", "error", err)
			}
		}

		// Shutdown health tracker
		log.Info(shutdownCtx, "shutting down health tracker")
		if err := healthTracker.Shutdown(shutdownCtx); err != nil {
			log.Error(shutdownCtx, "error during health tracker shutdown", "error", err)
		}

		log.Info(shutdownCtx, "graceful shutdown completed")
	}
}
