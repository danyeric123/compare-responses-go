package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"api-comparator/internal/comparator"
	"api-comparator/internal/logger"
	"api-comparator/internal/metrics"
	"api-comparator/internal/types"

	"github.com/aws/aws-lambda-go/events"
	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/aws/aws-xray-sdk-go/xray"
	"github.com/sirupsen/logrus"
)

// LambdaHandler handles AWS Lambda requests
type LambdaHandler struct {
	logger     *logger.PowerToolsLogger
	metrics    *metrics.PowerToolsMetrics
	comparator *comparator.Service
}

// New creates a new Lambda handler
func New(logger *logger.PowerToolsLogger, metrics *metrics.PowerToolsMetrics, comparator *comparator.Service) *LambdaHandler {
	return &LambdaHandler{
		logger:     logger,
		metrics:    metrics,
		comparator: comparator,
	}
}

// HandleSQS processes SQS events with multiple comparison requests
func (h *LambdaHandler) HandleSQS(ctx context.Context, sqsEvent events.SQSEvent) (types.BatchResult, error) {
	// Add X-Ray tracing for the main handler
	ctx, seg := xray.BeginSegment(ctx, "api-comparator-sqs-handler")
	defer seg.Close(nil)

	batchStart := time.Now()
	totalMessages := len(sqsEvent.Records)

	h.logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
		"total_messages": totalMessages,
		"batch_size":     totalMessages,
	}).Info("Processing SQS batch")

	// X-Ray annotation errors are non-critical, just log them
	if err := seg.AddAnnotation("totalMessages", totalMessages); err != nil {
		h.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for totalMessages")
	}

	// Limit processing to 10 messages as requested
	maxMessages := 10
	if totalMessages > maxMessages {
		h.logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
			"total_messages": totalMessages,
			"max_messages":   maxMessages,
		}).Warn("Batch size exceeds maximum, processing first 10 messages")
		totalMessages = maxMessages
	}

	// Process messages concurrently
	var wg sync.WaitGroup
	resultsChan := make(chan types.ComparisonResult, totalMessages)
	errorsChan := make(chan types.FailedMessage, totalMessages)

	for i := 0; i < totalMessages; i++ {
		wg.Add(1)
		go func(record events.SQSMessage) {
			defer wg.Done()
			h.processMessage(ctx, record, resultsChan, errorsChan)
		}(sqsEvent.Records[i])
	}

	// Wait for all goroutines to complete
	wg.Wait()
	close(resultsChan)
	close(errorsChan)

	// Collect results
	var successfulResults []types.ComparisonResult
	var failedMessages []types.FailedMessage

	for result := range resultsChan {
		successfulResults = append(successfulResults, result)
	}

	for failed := range errorsChan {
		failedMessages = append(failedMessages, failed)
	}

	processingTime := time.Since(batchStart)

	batchResult := types.BatchResult{
		TotalMessages:     totalMessages,
		SuccessfulResults: successfulResults,
		FailedMessages:    failedMessages,
		ProcessingTime:    processingTime,
		Timestamp:         time.Now(),
	}

	// Publish batch metrics
	h.publishBatchMetrics(ctx, batchResult)

	// Log batch completion
	h.logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
		"total_messages":     totalMessages,
		"successful_results": len(successfulResults),
		"failed_messages":    len(failedMessages),
		"processing_time_ms": processingTime.Milliseconds(),
	}).Info("SQS batch processing completed")

	// X-Ray annotation errors are non-critical, just log them
	if err := seg.AddAnnotation("successfulResults", len(successfulResults)); err != nil {
		h.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for successfulResults")
	}
	if err := seg.AddAnnotation("failedMessages", len(failedMessages)); err != nil {
		h.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for failedMessages")
	}
	if err := seg.AddAnnotation("processingTimeMs", processingTime.Milliseconds()); err != nil {
		h.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for processingTimeMs")
	}

	return batchResult, nil
}

// processMessage processes a single SQS message
func (h *LambdaHandler) processMessage(ctx context.Context, record events.SQSMessage, resultsChan chan<- types.ComparisonResult, errorsChan chan<- types.FailedMessage) {
	// Add X-Ray tracing for individual message processing
	ctx, seg := xray.BeginSubsegment(ctx, "process-message")
	defer seg.Close(nil)

	// X-Ray annotation errors are non-critical, just log them
	if err := seg.AddAnnotation("messageID", record.MessageId); err != nil {
		h.logger.WithCorrelationID(ctx).WithError(err).Debug("Failed to add X-Ray annotation for messageID")
	}

	// Parse the message body to get comparison request
	var comparisonReq types.ComparisonRequest
	if err := json.Unmarshal([]byte(record.Body), &comparisonReq); err != nil {
		h.logger.WithCorrelationID(ctx).WithError(err).WithFields(logrus.Fields{
			"message_id": record.MessageId,
			"body":       record.Body,
		}).Error("Failed to parse message body")

		// X-Ray error logging is non-critical, but log if it fails
		if xrayErr := seg.AddError(err); xrayErr != nil {
			h.logger.WithCorrelationID(ctx).WithError(xrayErr).Debug("Failed to add error to X-Ray segment")
		}
		errorsChan <- types.FailedMessage{
			MessageID: record.MessageId,
			ProductID: "unknown",
			Error:     fmt.Sprintf("Failed to parse message body: %v", err),
		}
		return
	}

	// Set default method if not provided
	if comparisonReq.Method == "" {
		comparisonReq.Method = "GET"
	}

	h.logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
		"message_id": record.MessageId,
		"product_id": comparisonReq.ProductID,
		"method":     comparisonReq.Method,
	}).Info("Processing comparison request")

	// Perform the product comparison
	result, err := h.comparator.CompareProduct(ctx, record.MessageId, comparisonReq.ProductID, comparisonReq)
	if err != nil {
		h.logger.WithCorrelationID(ctx).WithError(err).WithFields(logrus.Fields{
			"message_id": record.MessageId,
			"product_id": comparisonReq.ProductID,
		}).Error("Failed to compare product")

		// X-Ray error logging is non-critical, but log if it fails
		if xrayErr := seg.AddError(err); xrayErr != nil {
			h.logger.WithCorrelationID(ctx).WithError(xrayErr).Debug("Failed to add error to X-Ray segment")
		}
		errorsChan <- types.FailedMessage{
			MessageID: record.MessageId,
			ProductID: comparisonReq.ProductID,
			Error:     err.Error(),
		}
		return
	}

	resultsChan <- result
}

// publishBatchMetrics publishes batch processing metrics
func (h *LambdaHandler) publishBatchMetrics(ctx context.Context, result types.BatchResult) {
	h.metrics.AddMetric(ctx, "BatchSize", float64(result.TotalMessages), cwtypes.StandardUnitCount, nil)
	h.metrics.AddMetric(ctx, "SuccessfulMessages", float64(len(result.SuccessfulResults)), cwtypes.StandardUnitCount, nil)
	h.metrics.AddMetric(ctx, "FailedMessages", float64(len(result.FailedMessages)), cwtypes.StandardUnitCount, nil)
	h.metrics.AddMetric(ctx, "BatchProcessingTime", float64(result.ProcessingTime.Milliseconds()), cwtypes.StandardUnitMilliseconds, nil)

	// Calculate success rate
	if result.TotalMessages > 0 {
		successRate := float64(len(result.SuccessfulResults)) / float64(result.TotalMessages) * 100
		h.metrics.AddMetric(ctx, "BatchSuccessRate", successRate, cwtypes.StandardUnitPercent, nil)
	}
}

// Handle processes Lambda requests and compares APIs (legacy method for backward compatibility)
func (h *LambdaHandler) Handle(ctx context.Context, req types.Request) (types.ComparisonResult, error) {
	// This method is kept for backward compatibility but will be deprecated
	h.logger.WithCorrelationID(ctx).Warn("Using deprecated Handle method, consider migrating to SQS events")

	// Add X-Ray tracing for the main handler
	ctx, seg := xray.BeginSegment(ctx, "api-comparator-handler-legacy")
	defer seg.Close(nil)

	// Use DummyJSON endpoints as default
	api1URL := "https://dummyjson.com/products/1"
	api2URL := "https://dummyjson.com/products/2"

	return h.comparator.Compare(ctx, api1URL, api2URL, req)
}
