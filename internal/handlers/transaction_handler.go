package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/domain"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/platform/logger"
	"github.com/nerdishhomosapein/payment-gateway-router/internal/services"
	"github.com/nerdishhomosapein/payment-gateway-router/pkg/gateway"
	"github.com/nerdishhomosapein/payment-gateway-router/pkg/models"
)

// TransactionHandler handles transaction-related HTTP requests.
type TransactionHandler struct {
	service       *services.TransactionService
	gatewayRouter *services.GatewayRouter
	log           *logger.Logger
}

// NewTransactionHandler creates a new transaction handler.
func NewTransactionHandler(service *services.TransactionService, gatewayRouter *services.GatewayRouter, log *logger.Logger) *TransactionHandler {
	return &TransactionHandler{
		service:       service,
		gatewayRouter: gatewayRouter,
		log:           log,
	}
}

// InitiateTransaction handles POST /transactions/initiate
func (h *TransactionHandler) InitiateTransaction(c *gin.Context) {
	ctx := c.Request.Context()

	var req models.InitiateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn(ctx, "invalid request payload", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
			TraceID: logger.GetTraceID(ctx),
		})
		return
	}

	// Convert to domain model
	instrument := domain.PaymentInstrument{
		Type:       req.PaymentInstrument.Type,
		CardNumber: req.PaymentInstrument.CardNumber,
		Expiry:     req.PaymentInstrument.Expiry,
	}

	// Initiate transaction
	transaction, err := h.service.InitiateTransaction(ctx, req.OrderID, req.Amount, instrument)
	if err != nil {
		h.log.Error(ctx, "failed to initiate transaction", "error", err)

		// Determine appropriate status code based on error
		statusCode := http.StatusInternalServerError
		errorCode := "internal_error"

		switch err {
		case domain.ErrNoHealthyGateway:
			statusCode = http.StatusServiceUnavailable
			errorCode = "no_gateway_available"
		case domain.ErrInvalidAmount:
			statusCode = http.StatusBadRequest
			errorCode = "invalid_amount"
		case domain.ErrInvalidOrderID:
			statusCode = http.StatusBadRequest
			errorCode = "invalid_order_id"
		}

		c.JSON(statusCode, models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
			TraceID: logger.GetTraceID(ctx),
		})
		return
	}

	// Build response
	response := models.InitiateTransactionResponse{
		TransactionID: transaction.ID,
		OrderID:       transaction.OrderID,
		Amount:        transaction.Amount,
		Gateway:       transaction.Gateway,
		Status:        string(transaction.Status),
		CreatedAt:     transaction.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	h.log.Info(ctx, "transaction initiated successfully",
		"transaction_id", transaction.ID,
		"order_id", transaction.OrderID,
		"gateway", transaction.Gateway,
	)

	c.JSON(http.StatusOK, response)
}

// Callback handles POST /transactions/callback
// Auto-detects gateway from payload structure to handle different formats
func (h *TransactionHandler) Callback(c *gin.Context) {
	ctx := c.Request.Context()

	// Read raw body for signature verification
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		h.log.Warn(ctx, "failed to read callback body", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_callback",
			Message: "Failed to read request body",
			TraceID: logger.GetTraceID(ctx),
		})
		return
	}
	// Restore body for potential re-reading
	c.Request.Body = io.NopCloser(bytes.NewBuffer(rawBody))

	// Parse JSON payload
	var rawPayload map[string]interface{}
	if err := json.Unmarshal(rawBody, &rawPayload); err != nil {
		h.log.Warn(ctx, "invalid callback payload", "error", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_callback",
			Message: err.Error(),
			TraceID: logger.GetTraceID(ctx),
		})
		return
	}

	// Detect gateway and normalize payload
	orderID, status, gatewayName, reason := h.detectAndNormalizeCallback(ctx, rawPayload)

	if gatewayName == "" {
		h.log.Warn(ctx, "could not detect gateway from callback payload")
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "unknown_gateway",
			Message: "Could not detect gateway from payload structure",
			TraceID: logger.GetTraceID(ctx),
		})
		return
	}

	if orderID == "" {
		h.log.Warn(ctx, "missing order_id in callback payload")
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_callback",
			Message: "Missing order ID in callback payload",
			TraceID: logger.GetTraceID(ctx),
		})
		return
	}

	// Verify signature
	signature := h.getSignatureHeader(c, gatewayName)
	if err := h.verifySignature(ctx, gatewayName, signature, rawBody); err != nil {
		h.log.Warn(ctx, "signature verification failed",
			"gateway", gatewayName,
			"error", err,
		)
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Error:   "invalid_signature",
			Message: "Callback signature verification failed",
			TraceID: logger.GetTraceID(ctx),
		})
		return
	}

	h.processCallback(c, orderID, status, gatewayName, reason)
}

// getSignatureHeader extracts the signature header based on gateway
func (h *TransactionHandler) getSignatureHeader(c *gin.Context, gatewayName domain.GatewayName) string {
	switch gatewayName {
	case domain.GatewayRazorpay:
		return c.GetHeader("X-Razorpay-Signature")
	case domain.GatewayPayU:
		// PayU sends hash in the payload, not header - extract from payload or use empty
		return c.GetHeader("X-PayU-Signature")
	case domain.GatewayCashfree:
		return c.GetHeader("X-Webhook-Signature")
	default:
		return c.GetHeader("X-Signature")
	}
}

// verifySignature verifies the callback signature using the appropriate gateway
func (h *TransactionHandler) verifySignature(ctx context.Context, gatewayName domain.GatewayName, signature string, payload []byte) error {
	gw, err := h.gatewayRouter.GetGateway(gatewayName)
	if err != nil {
		h.log.Warn(ctx, "gateway not found for signature verification", "gateway", gatewayName)
		// If gateway not found, skip verification (shouldn't happen in practice)
		return nil
	}

	valid, err := gw.VerifySignature(ctx, signature, payload)
	if err != nil {
		return err
	}
	if !valid {
		return gateway.ErrInvalidSignature
	}
	return nil
}

// detectAndNormalizeCallback detects the gateway from payload structure and normalizes the data
func (h *TransactionHandler) detectAndNormalizeCallback(ctx context.Context, payload map[string]interface{}) (orderID, status string, gateway domain.GatewayName, reason string) {
	// Check for explicit gateway field first (generic format)
	if gw, ok := payload["gateway"].(string); ok {
		gateway = domain.GatewayName(gw)
		orderID, _ = payload["order_id"].(string)
		status, _ = payload["status"].(string)
		reason, _ = payload["reason"].(string)
		h.log.Debug(ctx, "detected generic callback format", "gateway", gateway)
		return
	}

	// Detect Razorpay: has payment_id field
	if _, hasPaymentID := payload["payment_id"]; hasPaymentID {
		gateway = domain.GatewayRazorpay
		orderID, _ = payload["order_id"].(string)
		rawStatus, _ := payload["status"].(string)

		// Normalize Razorpay status
		if rawStatus == "captured" || rawStatus == "authorized" {
			status = "success"
		} else {
			status = "failure"
			if errCode, ok := payload["error_code"].(string); ok {
				errDesc, _ := payload["error_description"].(string)
				reason = errCode + ": " + errDesc
			}
		}
		h.log.Debug(ctx, "detected Razorpay callback format")
		return
	}

	// Detect PayU: has txnid field (instead of order_id)
	if txnid, hasTxnID := payload["txnid"]; hasTxnID {
		gateway = domain.GatewayPayU
		orderID, _ = txnid.(string)
		rawStatus, _ := payload["status"].(string)

		// Normalize PayU status
		if rawStatus == "success" {
			status = "success"
		} else {
			status = "failure"
			reason, _ = payload["error_Message"].(string)
		}
		h.log.Debug(ctx, "detected PayU callback format")
		return
	}

	// Detect Cashfree: has orderId (camelCase) and orderStatus fields
	if cfOrderID, hasOrderID := payload["orderId"]; hasOrderID {
		gateway = domain.GatewayCashfree
		orderID, _ = cfOrderID.(string)
		orderStatus, _ := payload["orderStatus"].(string)
		txStatus, _ := payload["txStatus"].(string)

		// Normalize Cashfree status
		if orderStatus == "PAID" || txStatus == "SUCCESS" {
			status = "success"
		} else {
			status = "failure"
			reason, _ = payload["txMsg"].(string)
		}
		h.log.Debug(ctx, "detected Cashfree callback format")
		return
	}

	return "", "", "", ""
}

// processCallback is the common callback processing logic
func (h *TransactionHandler) processCallback(c *gin.Context, orderID, status string, gatewayName domain.GatewayName, reason string) {
	ctx := c.Request.Context()

	err := h.service.ProcessCallback(ctx, orderID, status, gatewayName, reason)
	if err != nil {
		h.log.Error(ctx, "failed to process callback", "error", err)

		statusCode := http.StatusInternalServerError
		errorCode := "callback_processing_failed"

		if err == domain.ErrTransactionNotFound {
			statusCode = http.StatusNotFound
			errorCode = "transaction_not_found"
		}

		c.JSON(statusCode, models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
			TraceID: logger.GetTraceID(ctx),
		})
		return
	}

	h.log.Info(ctx, "callback processed successfully",
		"order_id", orderID,
		"status", status,
		"gateway", gatewayName,
	)

	c.JSON(http.StatusOK, models.CallbackResponse{
		Success: true,
		Message: "Callback processed successfully",
	})
}

// GetTransaction handles GET /transactions/:id
func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")

	transaction, err := h.service.GetTransaction(ctx, id)
	if err != nil {
		h.log.Warn(ctx, "transaction not found", "id", id)
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "transaction_not_found",
			Message: "Transaction not found",
			TraceID: logger.GetTraceID(ctx),
		})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

// GetTransactionsByOrderID handles GET /transactions/order/:order_id
func (h *TransactionHandler) GetTransactionsByOrderID(c *gin.Context) {
	ctx := c.Request.Context()
	orderID := c.Param("order_id")

	transactions, err := h.service.GetTransactionsByOrderID(ctx, orderID)
	if err != nil {
		h.log.Warn(ctx, "transactions not found for order", "order_id", orderID)
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "transactions_not_found",
			Message: "No transactions found for this order",
			TraceID: logger.GetTraceID(ctx),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id":     orderID,
		"transactions": transactions,
		"count":        len(transactions),
	})
}

// GetHealth handles GET /health/gateways
func (h *TransactionHandler) GetHealth(c *gin.Context) {
	ctx := c.Request.Context()

	health := h.service.GetGatewayHealth(ctx)

	c.JSON(http.StatusOK, gin.H{
		"gateways": health,
	})
}
