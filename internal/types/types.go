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
	API1Response     APIResponse   `json:"api1_response"`
	API2Response     APIResponse   `json:"api2_response"`
	StatusMatch      bool          `json:"status_match"`
	BodyMatch        bool          `json:"body_match"`
	LatencyDiff      time.Duration `json:"latency_diff"`
	LambdaProcessing time.Duration `json:"lambda_processing_time"`
	Timestamp        time.Time     `json:"timestamp"`
}

// Request represents an incoming request to compare APIs
type Request struct {
	Method  string            `json:"method,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}
