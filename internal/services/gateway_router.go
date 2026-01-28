package services

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
	"github.com/nerdishhomosapein/payment-gateway-router/pkg/gateway"
)

var (
	rngOnce sync.Once
	rng     *rand.Rand
)

func init() {
	rngOnce.Do(func() {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	})
}

// GatewayRouter handles intelligent routing of transactions to payment gateways.
type GatewayRouter struct {
	gateways      map[domain.GatewayName]gateway.Gateway
	gatewayConfigs map[domain.GatewayName]*domain.Gateway
	healthTracker *HealthTracker
	log           *logger.Logger
}

// NewGatewayRouter creates a new gateway router.
func NewGatewayRouter(
	gateways map[domain.GatewayName]gateway.Gateway,
	gatewayConfigs []*domain.Gateway,
	healthTracker *HealthTracker,
	log *logger.Logger,
) *GatewayRouter {
	configMap := make(map[domain.GatewayName]*domain.Gateway)
	for _, config := range gatewayConfigs {
		configMap[config.Name] = config
	}

	return &GatewayRouter{
		gateways:       gateways,
		gatewayConfigs: configMap,
		healthTracker:  healthTracker,
		log:            log,
	}
}

// SelectGateway selects a gateway based on load distribution and health status.
func (gr *GatewayRouter) SelectGateway(ctx context.Context) (domain.GatewayName, error) {
	// Get all gateway health statuses
	healthStatuses := gr.healthTracker.GetAllHealth()

	// Filter healthy and enabled gateways
	var healthyGateways []domain.GatewayName
	var weights []int

	for name, config := range gr.gatewayConfigs {
		if !config.Enabled {
			gr.log.Debug(ctx, "gateway disabled", "gateway", name)
			continue
		}

		health := healthStatuses[name]
		if health != nil && health.IsHealthy {
			healthyGateways = append(healthyGateways, name)
			weights = append(weights, config.Weight)
			gr.log.Debug(ctx, "gateway available for routing",
				"gateway", name,
				"weight", config.Weight,
				"success_rate", health.SuccessRate,
			)
		} else {
			gr.log.Debug(ctx, "gateway unhealthy",
				"gateway", name,
				"health", health,
			)
		}
	}

	// If no healthy gateways available, return error
	if len(healthyGateways) == 0 {
		gr.log.Error(ctx, "no healthy gateways available")
		return "", domain.ErrNoHealthyGateway
	}

	// Select gateway using weighted random selection
	selected := gr.weightedRandomSelection(healthyGateways, weights)

	gr.log.Info(ctx, "gateway selected",
		"gateway", selected,
		"available_gateways", len(healthyGateways),
	)

	return selected, nil
}

// weightedRandomSelection performs weighted random selection.
// Example: weights = [60, 30, 10] means 60%, 30%, 10% probability
func (gr *GatewayRouter) weightedRandomSelection(gateways []domain.GatewayName, weights []int) domain.GatewayName {
	if len(gateways) == 0 {
		return ""
	}

	if len(gateways) == 1 {
		return gateways[0]
	}

	// Calculate total weight
	totalWeight := 0
	for _, w := range weights {
		totalWeight += w
	}

	// Guard against zero total weight - fall back to uniform selection
	if totalWeight <= 0 {
		return gateways[rng.Intn(len(gateways))]
	}

	// Generate random number in range [0, totalWeight)
	randNum := rng.Intn(totalWeight)

	// Find which gateway this random number maps to
	cumulative := 0
	for i, weight := range weights {
		cumulative += weight
		if randNum < cumulative {
			return gateways[i]
		}
	}

	// Fallback (should never reach here)
	return gateways[0]
}

// GetGateway returns the gateway implementation by name.
func (gr *GatewayRouter) GetGateway(name domain.GatewayName) (gateway.Gateway, error) {
	gw, exists := gr.gateways[name]
	if !exists {
		return nil, fmt.Errorf("%w: %s", domain.ErrGatewayNotFound, name)
	}
	return gw, nil
}

// GetAllGateways returns all gateway implementations.
func (gr *GatewayRouter) GetAllGateways() map[domain.GatewayName]gateway.Gateway {
	return gr.gateways
}

// GetGatewayConfig returns the configuration for a gateway.
func (gr *GatewayRouter) GetGatewayConfig(name domain.GatewayName) (*domain.Gateway, error) {
	config, exists := gr.gatewayConfigs[name]
	if !exists {
		return nil, fmt.Errorf("%w: %s", domain.ErrGatewayNotFound, name)
	}
	return config, nil
}
