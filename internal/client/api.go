package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"api-comparator/internal/logger"
	"api-comparator/internal/types"

	"github.com/aws/aws-xray-sdk-go/xray"
)

// APIClient handles HTTP requests to external APIs
type APIClient struct {
	logger *logger.PowerToolsLogger
	client *http.Client
}

// New creates a new API client with X-Ray instrumentation
func New(logger *logger.PowerToolsLogger) *APIClient {
	return &APIClient{
		logger: logger,
		client: xray.Client(&http.Client{
			Timeout: 30 * time.Second,
		}),
	}
}

// Call makes an HTTP request to the specified URL with the given request parameters
func (c *APIClient) Call(ctx context.Context, url string, req types.Request) (types.APIResponse, error) {
	// Add X-Ray tracing for API calls
	ctx, seg := xray.BeginSubsegment(ctx, "callAPI")
	defer seg.Close(nil)

	// X-Ray annotation errors are non-critical, just log them
	if err := seg.AddAnnotation("url", url); err != nil {
		c.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for URL")
	}
	if err := seg.AddAnnotation("method", req.Method); err != nil {
		c.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for method")
	}
	start := time.Now()

	var body io.Reader
	if req.Body != "" {
		body = strings.NewReader(req.Body)
	}

	method := req.Method
	if method == "" {
		method = "GET"
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		// X-Ray error logging is non-critical, but log if it fails
		if xrayErr := seg.AddError(err); xrayErr != nil {
			c.logger.WithCorrelationID(ctx).WithError(xrayErr).Debug("Failed to add error to X-Ray segment")
		}
		c.logger.WithCorrelationID(ctx).WithError(err).Error("Failed to create HTTP request")
		return types.APIResponse{}, fmt.Errorf("creating request: %w", err)
	}

	// Add headers
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := c.client.Do(httpReq)
	if err != nil {
		// X-Ray error logging is non-critical, but log if it fails
		if xrayErr := seg.AddError(err); xrayErr != nil {
			c.logger.WithCorrelationID(ctx).WithError(xrayErr).Debug("Failed to add error to X-Ray segment")
		}
		c.logger.WithCorrelationID(ctx).WithError(err).Error("HTTP request failed")
		return types.APIResponse{}, fmt.Errorf("making request: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			c.logger.WithCorrelationID(ctx).WithError(closeErr).Debug("Failed to close response body")
		}
	}()

	latency := time.Since(start)

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		// X-Ray error logging is non-critical, but log if it fails
		if xrayErr := seg.AddError(err); xrayErr != nil {
			c.logger.WithCorrelationID(ctx).WithError(xrayErr).Debug("Failed to add error to X-Ray segment")
		}
		c.logger.WithCorrelationID(ctx).WithError(err).Error("Failed to read response body")
		return types.APIResponse{}, fmt.Errorf("reading response body: %w", err)
	}

	// Add X-Ray annotations - errors are non-critical
	if err := seg.AddAnnotation("statusCode", resp.StatusCode); err != nil {
		c.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for status code")
	}
	if err := seg.AddAnnotation("latencyMs", latency.Milliseconds()); err != nil {
		c.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for latency")
	}

	c.logger.WithCorrelationID(ctx).WithFields(map[string]interface{}{
		"url":         url,
		"method":      method,
		"status_code": resp.StatusCode,
		"latency_ms":  latency.Milliseconds(),
	}).Debug("API call completed")

	return types.APIResponse{
		StatusCode: resp.StatusCode,
		Body:       string(bodyBytes),
		Headers:    resp.Header,
		Latency:    latency,
	}, nil
}
