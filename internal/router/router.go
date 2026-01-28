package router

import (
	"github.com/gin-gonic/gin"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/handlers"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/middleware"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
)

// Setup configures and returns the Gin router with all routes and middleware.
func Setup(transactionHandler *handlers.TransactionHandler, log *logger.Logger) *gin.Engine {
	// Set Gin mode (can be configured via environment)
	// gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	// Global middleware
	router.Use(middleware.TraceID())           // Attach trace ID to every request
	router.Use(middleware.Recovery(log))       // Recover from panics
	router.Use(middleware.Logger(log))         // Log all requests

	// Health check endpoint (no auth required)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"service": "payment-gateway-router",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Transaction endpoints
		transactions := v1.Group("/transactions")
		{
			transactions.POST("/initiate", transactionHandler.InitiateTransaction)
			transactions.POST("/callback", transactionHandler.Callback)
			transactions.GET("/:id", transactionHandler.GetTransaction)
			transactions.GET("/order/:order_id", transactionHandler.GetTransactionsByOrderID)
		}

		// Health endpoints for gateway status
		health := v1.Group("/health")
		{
			health.GET("/gateways", transactionHandler.GetHealth)
		}
	}

	// Debug endpoints (pprof) - consider disabling in production or adding auth
	debug := router.Group("/debug")
	{
		middleware.Pprof(debug)
	}

	return router
}
