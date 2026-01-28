package models

// InitiateTransactionRequest represents the request to initiate a transaction.
type InitiateTransactionRequest struct {
	OrderID           string            `json:"order_id" binding:"required"`
	Amount            float64           `json:"amount" binding:"required,gt=0"`
	PaymentInstrument PaymentInstrument `json:"payment_instrument" binding:"required"`
}

// PaymentInstrument represents the payment method details.
type PaymentInstrument struct {
	Type       string `json:"type" binding:"required,oneof=card upi netbanking wallet"`
	CardNumber string `json:"card_number,omitempty"`
	Expiry     string `json:"expiry,omitempty"`
	// Add more fields as needed
}

// InitiateTransactionResponse represents the response for transaction initiation.
type InitiateTransactionResponse struct {
	TransactionID string  `json:"transaction_id"`
	OrderID       string  `json:"order_id"`
	Amount        float64 `json:"amount"`
	Gateway       string  `json:"gateway"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
}

// CallbackRequest represents the generic callback request from gateways.
// Each gateway can have different payload structures.
type CallbackRequest struct {
	OrderID string `json:"order_id" binding:"required"`
	Status  string `json:"status" binding:"required,oneof=success failure"`
	Gateway string `json:"gateway" binding:"required"`
	Reason  string `json:"reason,omitempty"` // Optional, included on failure
}

// RazorpayCallbackRequest represents Razorpay-specific callback.
type RazorpayCallbackRequest struct {
	OrderID         string `json:"order_id" binding:"required"`
	PaymentID       string `json:"payment_id" binding:"required"`
	Status          string `json:"status" binding:"required"`
	Amount          int64  `json:"amount"` // in paise
	Currency        string `json:"currency"`
	ErrorCode       string `json:"error_code,omitempty"`
	ErrorDescription string `json:"error_description,omitempty"`
}

// PayUCallbackRequest represents PayU-specific callback.
type PayUCallbackRequest struct {
	MerchantOrderID string `json:"txnid" binding:"required"` // PayU calls it txnid
	PaymentStatus   string `json:"status" binding:"required"`
	Amount          string `json:"amount"`
	ProductInfo     string `json:"productinfo"`
	Hash            string `json:"hash"`
	ErrorMessage    string `json:"error_Message,omitempty"`
}

// CashfreeCallbackRequest represents Cashfree-specific callback.
type CashfreeCallbackRequest struct {
	OrderID       string `json:"orderId" binding:"required"`
	OrderStatus   string `json:"orderStatus" binding:"required"`
	ReferenceID   string `json:"referenceId"`
	OrderAmount   string `json:"orderAmount"`
	TxStatus      string `json:"txStatus"`
	TxMsg         string `json:"txMsg,omitempty"`
	TransactionID string `json:"transactionId"`
}

// CallbackResponse represents the response for callback.
type CallbackResponse struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Message       string `json:"message"`
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	TraceID string `json:"trace_id,omitempty"`
}
