package handler

import (
	"context"
	"testing"

	"api-comparator/internal/client"
	"api-comparator/internal/comparator"
	"api-comparator/internal/logger"
	"api-comparator/internal/metrics"
	"api-comparator/internal/types"

	"github.com/aws/aws-lambda-go/events"
)

func TestNew(t *testing.T) {
	// Create test dependencies
	log := logger.New("test-service")
	met := metrics.New(nil, "test-namespace", "test-service")
	apiClient := client.New(log)
	comp := comparator.New(log, met, apiClient)

	handler := New(log, met, comp)

	if handler == nil {
		t.Fatal("Expected handler to be created, got nil")
	}

	if handler.logger == nil {
		t.Error("Handler logger is nil")
	}
	if handler.metrics == nil {
		t.Error("Handler metrics is nil")
	}
	if handler.comparator == nil {
		t.Error("Handler comparator is nil")
	}
}

func TestHandleLegacyMethod(t *testing.T) {
	// Create test dependencies
	log := logger.New("test-service")
	met := metrics.New(nil, "test-namespace", "test-service")
	apiClient := client.New(log)
	comp := comparator.New(log, met, apiClient)

	handler := New(log, met, comp)

	ctx := context.Background()
	req := types.Request{
		Method: "GET",
	}

	// The legacy Handle method now uses DummyJSON endpoints by default
	result, err := handler.Handle(ctx, req)

	// We expect this to work (calling DummyJSON API)
	if err != nil {
		t.Errorf("Expected legacy handle to work with DummyJSON, got error: %v", err)
	}

	// Should have valid result structure
	if result.API1Response.StatusCode == 0 {
		t.Error("Expected valid API1 response status code")
	}
	if result.API2Response.StatusCode == 0 {
		t.Error("Expected valid API2 response status code")
	}
}

func TestHandleWithValidConfig(t *testing.T) {
	// This test is simplified since we now use DummyJSON by default
	log := logger.New("test-service")
	met := metrics.New(nil, "test-namespace", "test-service")
	apiClient := client.New(log)
	comp := comparator.New(log, met, apiClient)

	handler := New(log, met, comp)

	ctx := context.Background()
	req := types.Request{
		Method: "GET",
	}

	// The Handle method now uses DummyJSON endpoints and should work
	result, err := handler.Handle(ctx, req)

	if err != nil {
		t.Errorf("Expected Handle to work with DummyJSON, got error: %v", err)
	}

	// Verify we got valid responses
	if result.API1Response.StatusCode == 0 {
		t.Error("Expected valid API1 response")
	}
	if result.API2Response.StatusCode == 0 {
		t.Error("Expected valid API2 response")
	}
}

func TestHandleSQS(t *testing.T) {
	// Create test dependencies
	log := logger.New("test-service")
	met := metrics.New(nil, "test-namespace", "test-service")
	apiClient := client.New(log)
	comp := comparator.New(log, met, apiClient)

	handler := New(log, met, comp)

	// Create a mock SQS event with 3 product requests
	sqsEvent := events.SQSEvent{
		Records: []events.SQSMessage{
			{
				MessageId: "msg-001",
				Body:      `{"product_id":"1","method":"GET","headers":{"Content-Type":"application/json"}}`,
				Attributes: map[string]string{
					"ApproximateReceiveCount": "1",
				},
			},
			{
				MessageId: "msg-002",
				Body:      `{"product_id":"2","method":"GET","headers":{"Content-Type":"application/json"}}`,
				Attributes: map[string]string{
					"ApproximateReceiveCount": "1",
				},
			},
			{
				MessageId: "msg-003",
				Body:      `{"product_id":"3","method":"GET","headers":{"Content-Type":"application/json"}}`,
				Attributes: map[string]string{
					"ApproximateReceiveCount": "1",
				},
			},
		},
	}

	ctx := context.Background()
	result, err := handler.HandleSQS(ctx, sqsEvent)

	if err != nil {
		t.Fatalf("Expected SQS handler to work, got error: %v", err)
	}

	// Verify batch results
	if result.TotalMessages != 3 {
		t.Errorf("Expected 3 total messages, got %d", result.TotalMessages)
	}

	if len(result.SuccessfulResults) == 0 {
		t.Error("Expected at least some successful results")
	}

	// Verify each successful result has required fields
	for _, successResult := range result.SuccessfulResults {
		if successResult.MessageID == "" {
			t.Error("Expected message ID in result")
		}
		if successResult.ProductID == "" {
			t.Error("Expected product ID in result")
		}
		if successResult.API1Response.StatusCode == 0 {
			t.Error("Expected valid API1 status code")
		}
		if successResult.API2Response.StatusCode == 0 {
			t.Error("Expected valid API2 status code")
		}
	}
}
