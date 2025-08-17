package types

import "time"

// APIResponse represents the response from an API call
type APIResponse struct {
	StatusCode int                 `json:"status_code"`
	Body       string              `json:"body"`
	Headers    map[string][]string `json:"headers"`
	Latency    time.Duration       `json:"latency"`
}

// ComparisonResult represents the result of comparing two API responses
type ComparisonResult struct {
	MessageID        string        `json:"message_id"` // SQS message ID for tracking
	ProductID        string        `json:"product_id"` // Product ID being compared
	API1Response     APIResponse   `json:"api1_response"`
	API2Response     APIResponse   `json:"api2_response"`
	StatusMatch      bool          `json:"status_match"`
	BodyMatch        bool          `json:"body_match"`
	LatencyDiff      time.Duration `json:"latency_diff"`
	LambdaProcessing time.Duration `json:"lambda_processing_time"`
	Timestamp        time.Time     `json:"timestamp"`
}

// ComparisonRequest represents a single comparison request from SQS
type ComparisonRequest struct {
	ProductID string            `json:"product_id"`
	Method    string            `json:"method,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Body      string            `json:"body,omitempty"`
}

// BatchResult represents the result of processing a batch of SQS messages
type BatchResult struct {
	TotalMessages     int                `json:"total_messages"`
	SuccessfulResults []ComparisonResult `json:"successful_results"`
	FailedMessages    []FailedMessage    `json:"failed_messages"`
	ProcessingTime    time.Duration      `json:"processing_time"`
	Timestamp         time.Time          `json:"timestamp"`
}

// FailedMessage represents a message that failed to process
type FailedMessage struct {
	MessageID string `json:"message_id"`
	ProductID string `json:"product_id"`
	Error     string `json:"error"`
}

// Request represents an incoming request to compare APIs (legacy - kept for backward compatibility)
type Request struct {
	Method  string            `json:"method,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}
