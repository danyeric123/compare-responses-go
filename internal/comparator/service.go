package comparator

import (
	"context"
	"fmt"
	"time"

	"api-comparator/internal/client"
	"api-comparator/internal/logger"
	"api-comparator/internal/metrics"
	"api-comparator/internal/types"

	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/aws/aws-xray-sdk-go/xray"
	"github.com/sirupsen/logrus"
)

// Service handles the core API comparison logic
type Service struct {
	logger    *logger.PowerToolsLogger
	metrics   *metrics.PowerToolsMetrics
	apiClient *client.APIClient
}

// New creates a new comparator service
func New(logger *logger.PowerToolsLogger, metrics *metrics.PowerToolsMetrics, apiClient *client.APIClient) *Service {
	return &Service{
		logger:    logger,
		metrics:   metrics,
		apiClient: apiClient,
	}
}

// Compare compares responses from two API endpoints
func (s *Service) Compare(ctx context.Context, api1URL, api2URL string, req types.Request) (types.ComparisonResult, error) {
	// Add X-Ray tracing for the comparison
	ctx, seg := xray.BeginSubsegment(ctx, "compare-apis")
	defer seg.Close(nil)

	lambdaStart := time.Now()

	s.logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
		"api1_url": api1URL,
		"api2_url": api2URL,
		"method":   req.Method,
	}).Info("Starting API comparison")

	// Call both APIs concurrently
	type apiResult struct {
		response types.APIResponse
		err      error
	}

	api1Chan := make(chan apiResult, 1)
	api2Chan := make(chan apiResult, 1)

	// Track processing time before API calls
	preAPIProcessing := time.Since(lambdaStart)

	go func() {
		resp, err := s.apiClient.Call(ctx, api1URL, req)
		api1Chan <- apiResult{resp, err}
	}()

	go func() {
		resp, err := s.apiClient.Call(ctx, api2URL, req)
		api2Chan <- apiResult{resp, err}
	}()

	// Wait for both responses
	api1Result := <-api1Chan
	api2Result := <-api2Chan

	if api1Result.err != nil {
		s.logger.WithCorrelationID(ctx).WithError(api1Result.err).Error("API1 call failed")
		// X-Ray error logging is non-critical, but log if it fails
		if xrayErr := seg.AddError(api1Result.err); xrayErr != nil {
			s.logger.WithCorrelationID(ctx).WithError(xrayErr).Debug("Failed to add error to X-Ray segment")
		}
		s.metrics.AddMetric(ctx, "API1CallFailure", 1, cwtypes.StandardUnitCount, nil)
		return types.ComparisonResult{}, fmt.Errorf("API1 call failed: %w", api1Result.err)
	}

	if api2Result.err != nil {
		s.logger.WithCorrelationID(ctx).WithError(api2Result.err).Error("API2 call failed")
		// X-Ray error logging is non-critical, but log if it fails
		if xrayErr := seg.AddError(api2Result.err); xrayErr != nil {
			s.logger.WithCorrelationID(ctx).WithError(xrayErr).Debug("Failed to add error to X-Ray segment")
		}
		s.metrics.AddMetric(ctx, "API2CallFailure", 1, cwtypes.StandardUnitCount, nil)
		return types.ComparisonResult{}, fmt.Errorf("API2 call failed: %w", api2Result.err)
	}

	// Track processing time after API calls
	postAPIStart := time.Now()

	// Compare responses
	statusMatch := api1Result.response.StatusCode == api2Result.response.StatusCode
	bodyMatch := api1Result.response.Body == api2Result.response.Body
	latencyDiff := api1Result.response.Latency - api2Result.response.Latency

	// Calculate total lambda processing time (excluding actual API network time)
	postAPIProcessing := time.Since(postAPIStart)
	lambdaProcessingTime := preAPIProcessing + postAPIProcessing

	result := types.ComparisonResult{
		API1Response:     api1Result.response,
		API2Response:     api2Result.response,
		StatusMatch:      statusMatch,
		BodyMatch:        bodyMatch,
		LatencyDiff:      latencyDiff,
		LambdaProcessing: lambdaProcessingTime,
		Timestamp:        time.Now(),
	}

	// Publish metrics
	s.publishMetrics(ctx, result)

	// Add annotations to X-Ray - errors are non-critical
	if err := seg.AddAnnotation("statusMatch", statusMatch); err != nil {
		s.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for statusMatch")
	}
	if err := seg.AddAnnotation("bodyMatch", bodyMatch); err != nil {
		s.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for bodyMatch")
	}
	if err := seg.AddAnnotation("api1Status", api1Result.response.StatusCode); err != nil {
		s.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for api1Status")
	}
	if err := seg.AddAnnotation("api2Status", api2Result.response.StatusCode); err != nil {
		s.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for api2Status")
	}

	// Structured logging
	s.logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
		"status_match":         statusMatch,
		"body_match":           bodyMatch,
		"api1_latency_ms":      api1Result.response.Latency.Milliseconds(),
		"api2_latency_ms":      api2Result.response.Latency.Milliseconds(),
		"latency_diff_ms":      latencyDiff.Milliseconds(),
		"lambda_processing_us": lambdaProcessingTime.Microseconds(),
		"api1_status":          api1Result.response.StatusCode,
		"api2_status":          api2Result.response.StatusCode,
	}).Info("API comparison completed")

	// Success metric
	s.metrics.AddMetric(ctx, "ComparisonSuccess", 1, cwtypes.StandardUnitCount, nil)

	return result, nil
}

// CompareProduct compares a specific product between two DummyJSON endpoints
func (s *Service) CompareProduct(ctx context.Context, messageID, productID string, req types.ComparisonRequest) (types.ComparisonResult, error) {
	// Add X-Ray tracing for the product comparison
	ctx, seg := xray.BeginSubsegment(ctx, "compare-product")
	defer seg.Close(nil)

	// X-Ray annotation errors are non-critical, just log them
	if err := seg.AddAnnotation("messageID", messageID); err != nil {
		s.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for messageID")
	}
	if err := seg.AddAnnotation("productID", productID); err != nil {
		s.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for productID")
	}

	lambdaStart := time.Now()

	// Build URLs for DummyJSON API endpoints
	api1URL := fmt.Sprintf("https://dummyjson.com/products/%s", productID)
	api2URL := fmt.Sprintf("https://dummyjson.com/products/%s", productID) // Same endpoint for demo

	s.logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
		"message_id": messageID,
		"product_id": productID,
		"api1_url":   api1URL,
		"api2_url":   api2URL,
		"method":     req.Method,
	}).Info("Starting product comparison")

	// Convert ComparisonRequest to legacy Request format
	legacyReq := types.Request{
		Method:  req.Method,
		Headers: req.Headers,
		Body:    req.Body,
	}

	// Call both APIs concurrently
	type apiResult struct {
		response types.APIResponse
		err      error
	}

	api1Chan := make(chan apiResult, 1)
	api2Chan := make(chan apiResult, 1)

	// Track processing time before API calls
	preAPIProcessing := time.Since(lambdaStart)

	go func() {
		resp, err := s.apiClient.Call(ctx, api1URL, legacyReq)
		api1Chan <- apiResult{resp, err}
	}()

	go func() {
		resp, err := s.apiClient.Call(ctx, api2URL, legacyReq)
		api2Chan <- apiResult{resp, err}
	}()

	// Wait for both responses
	api1Result := <-api1Chan
	api2Result := <-api2Chan

	if api1Result.err != nil {
		s.logger.WithCorrelationID(ctx).WithError(api1Result.err).WithFields(logrus.Fields{
			"message_id": messageID,
			"product_id": productID,
		}).Error("API1 call failed")
		// X-Ray error logging is non-critical, but log if it fails
		if xrayErr := seg.AddError(api1Result.err); xrayErr != nil {
			s.logger.WithCorrelationID(ctx).WithError(xrayErr).Debug("Failed to add error to X-Ray segment")
		}
		s.metrics.AddMetric(ctx, "API1CallFailure", 1, cwtypes.StandardUnitCount, map[string]string{
			"ProductID": productID,
		})
		return types.ComparisonResult{}, fmt.Errorf("API1 call failed for product %s: %w", productID, api1Result.err)
	}

	if api2Result.err != nil {
		s.logger.WithCorrelationID(ctx).WithError(api2Result.err).WithFields(logrus.Fields{
			"message_id": messageID,
			"product_id": productID,
		}).Error("API2 call failed")
		// X-Ray error logging is non-critical, but log if it fails
		if xrayErr := seg.AddError(api2Result.err); xrayErr != nil {
			s.logger.WithCorrelationID(ctx).WithError(xrayErr).Debug("Failed to add error to X-Ray segment")
		}
		s.metrics.AddMetric(ctx, "API2CallFailure", 1, cwtypes.StandardUnitCount, map[string]string{
			"ProductID": productID,
		})
		return types.ComparisonResult{}, fmt.Errorf("API2 call failed for product %s: %w", productID, api2Result.err)
	}

	// Track processing time after API calls
	postAPIStart := time.Now()

	// Compare responses
	statusMatch := api1Result.response.StatusCode == api2Result.response.StatusCode
	bodyMatch := api1Result.response.Body == api2Result.response.Body
	latencyDiff := api1Result.response.Latency - api2Result.response.Latency

	// Calculate total lambda processing time (excluding actual API network time)
	postAPIProcessing := time.Since(postAPIStart)
	lambdaProcessingTime := preAPIProcessing + postAPIProcessing

	result := types.ComparisonResult{
		MessageID:        messageID,
		ProductID:        productID,
		API1Response:     api1Result.response,
		API2Response:     api2Result.response,
		StatusMatch:      statusMatch,
		BodyMatch:        bodyMatch,
		LatencyDiff:      latencyDiff,
		LambdaProcessing: lambdaProcessingTime,
		Timestamp:        time.Now(),
	}

	// Publish metrics with product dimension
	s.publishProductMetrics(ctx, result)

	// Add annotations to X-Ray - errors are non-critical
	if err := seg.AddAnnotation("statusMatch", statusMatch); err != nil {
		s.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for statusMatch")
	}
	if err := seg.AddAnnotation("bodyMatch", bodyMatch); err != nil {
		s.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for bodyMatch")
	}
	if err := seg.AddAnnotation("api1Status", api1Result.response.StatusCode); err != nil {
		s.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for api1Status")
	}
	if err := seg.AddAnnotation("api2Status", api2Result.response.StatusCode); err != nil {
		s.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for api2Status")
	}

	// Structured logging
	s.logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
		"message_id":           messageID,
		"product_id":           productID,
		"status_match":         statusMatch,
		"body_match":           bodyMatch,
		"api1_latency_ms":      api1Result.response.Latency.Milliseconds(),
		"api2_latency_ms":      api2Result.response.Latency.Milliseconds(),
		"latency_diff_ms":      latencyDiff.Milliseconds(),
		"lambda_processing_us": lambdaProcessingTime.Microseconds(),
		"api1_status":          api1Result.response.StatusCode,
		"api2_status":          api2Result.response.StatusCode,
	}).Info("Product comparison completed")

	// Success metric
	s.metrics.AddMetric(ctx, "ComparisonSuccess", 1, cwtypes.StandardUnitCount, map[string]string{
		"ProductID": productID,
	})

	return result, nil
}

// publishMetrics publishes comparison metrics to CloudWatch
func (s *Service) publishMetrics(ctx context.Context, result types.ComparisonResult) {
	// Latency metrics
	s.metrics.AddMetric(ctx, "API1Latency", float64(result.API1Response.Latency.Milliseconds()), cwtypes.StandardUnitMilliseconds, nil)
	s.metrics.AddMetric(ctx, "API2Latency", float64(result.API2Response.Latency.Milliseconds()), cwtypes.StandardUnitMilliseconds, nil)
	s.metrics.AddMetric(ctx, "LambdaProcessingTime", float64(result.LambdaProcessing.Microseconds()), cwtypes.StandardUnitMicroseconds, nil)

	// Match metrics
	statusMatchValue := 0.0
	if result.StatusMatch {
		statusMatchValue = 1.0
	}
	s.metrics.AddMetric(ctx, "StatusMatch", statusMatchValue, cwtypes.StandardUnitCount, nil)

	bodyMatchValue := 0.0
	if result.BodyMatch {
		bodyMatchValue = 1.0
	}
	s.metrics.AddMetric(ctx, "BodyMatch", bodyMatchValue, cwtypes.StandardUnitCount, nil)
}

// publishProductMetrics publishes comparison metrics to CloudWatch with product dimensions
func (s *Service) publishProductMetrics(ctx context.Context, result types.ComparisonResult) {
	dimensions := map[string]string{
		"ProductID": result.ProductID,
	}

	// Latency metrics
	s.metrics.AddMetric(ctx, "API1Latency", float64(result.API1Response.Latency.Milliseconds()), cwtypes.StandardUnitMilliseconds, dimensions)
	s.metrics.AddMetric(ctx, "API2Latency", float64(result.API2Response.Latency.Milliseconds()), cwtypes.StandardUnitMilliseconds, dimensions)
	s.metrics.AddMetric(ctx, "LambdaProcessingTime", float64(result.LambdaProcessing.Microseconds()), cwtypes.StandardUnitMicroseconds, dimensions)

	// Match metrics
	statusMatchValue := 0.0
	if result.StatusMatch {
		statusMatchValue = 1.0
	}
	s.metrics.AddMetric(ctx, "StatusMatch", statusMatchValue, cwtypes.StandardUnitCount, dimensions)

	bodyMatchValue := 0.0
	if result.BodyMatch {
		bodyMatchValue = 1.0
	}
	s.metrics.AddMetric(ctx, "BodyMatch", bodyMatchValue, cwtypes.StandardUnitCount, dimensions)
}
