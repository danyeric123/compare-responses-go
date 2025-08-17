package comparator

import (
	"context"
	"testing"
	"time"

	"api-comparator/internal/client"
	"api-comparator/internal/logger"
	"api-comparator/internal/metrics"
	"api-comparator/internal/types"
)

func TestServiceCreation(t *testing.T) {
	// Create test dependencies
	log := logger.New("test-service")
	met := metrics.New(nil, "test-namespace", "test-service") // nil CloudWatch client for testing
	apiClient := client.New(log)

	service := New(log, met, apiClient)

	if service == nil {
		t.Fatal("Expected service to be created, got nil")
	}

	// Test that service has all required dependencies
	if service.logger == nil {
		t.Error("Service logger is nil")
	}
	if service.metrics == nil {
		t.Error("Service metrics is nil")
	}
	if service.apiClient == nil {
		t.Error("Service apiClient is nil")
	}
}

func TestPublishMetrics(t *testing.T) {
	log := logger.New("test-service")
	met := metrics.New(nil, "test-namespace", "test-service")
	apiClient := client.New(log)

	service := New(log, met, apiClient)

	result := types.ComparisonResult{
		API1Response: types.APIResponse{
			StatusCode: 200,
			Latency:    100 * time.Millisecond,
		},
		API2Response: types.APIResponse{
			StatusCode: 200,
			Latency:    150 * time.Millisecond,
		},
		StatusMatch:      true,
		BodyMatch:        false,
		LambdaProcessing: 5 * time.Millisecond,
	}

	// This should not panic
	service.publishMetrics(context.Background(), result)
}
