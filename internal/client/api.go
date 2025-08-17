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

	seg.AddAnnotation("url", url)
	seg.AddAnnotation("method", req.Method)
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
		seg.AddError(err)
		c.logger.WithCorrelationID(ctx).WithError(err).Error("Failed to create HTTP request")
		return types.APIResponse{}, fmt.Errorf("creating request: %w", err)
	}

	// Add headers
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := c.client.Do(httpReq)
	if err != nil {
		seg.AddError(err)
		c.logger.WithCorrelationID(ctx).WithError(err).Error("HTTP request failed")
		return types.APIResponse{}, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	latency := time.Since(start)

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		seg.AddError(err)
		c.logger.WithCorrelationID(ctx).WithError(err).Error("Failed to read response body")
		return types.APIResponse{}, fmt.Errorf("reading response body: %w", err)
	}

	// Add X-Ray annotations
	seg.AddAnnotation("statusCode", resp.StatusCode)
	seg.AddAnnotation("latencyMs", latency.Milliseconds())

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
