package handler

import (
	"context"
	"os"
	"testing"

	"api-comparator/internal/client"
	"api-comparator/internal/comparator"
	"api-comparator/internal/logger"
	"api-comparator/internal/metrics"
	"api-comparator/internal/types"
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

func TestHandleConfigurationError(t *testing.T) {
	// Create test dependencies
	log := logger.New("test-service")
	met := metrics.New(nil, "test-namespace", "test-service")
	apiClient := client.New(log)
	comp := comparator.New(log, met, apiClient)

	handler := New(log, met, comp)

	// Ensure environment variables are not set
	os.Unsetenv("API1_ENDPOINT")
	os.Unsetenv("API2_ENDPOINT")

	ctx := context.Background()
	req := types.Request{
		Method: "GET",
	}

	_, err := handler.Handle(ctx, req)

	if err == nil {
		t.Error("Expected configuration error when environment variables are missing, got nil")
	}

	expectedError := "missing required environment variables: API1_ENDPOINT and/or API2_ENDPOINT"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s', got '%s'", expectedError, err.Error())
	}
}

func TestHandleWithValidConfig(t *testing.T) {
	// Create test dependencies
	log := logger.New("test-service")
	met := metrics.New(nil, "test-namespace", "test-service")
	apiClient := client.New(log)
	comp := comparator.New(log, met, apiClient)

	handler := New(log, met, comp)

	// Set valid environment variables (these will fail HTTP calls, but config should pass)
	os.Setenv("API1_ENDPOINT", "http://test-api-1.example.com")
	os.Setenv("API2_ENDPOINT", "http://test-api-2.example.com")
	defer func() {
		os.Unsetenv("API1_ENDPOINT")
		os.Unsetenv("API2_ENDPOINT")
	}()

	ctx := context.Background()
	req := types.Request{
		Method: "GET",
	}

	// This will fail due to invalid URLs, but should pass configuration validation
	_, err := handler.Handle(ctx, req)

	// We expect an error due to invalid URLs, but NOT a configuration error
	if err == nil {
		t.Error("Expected HTTP error with invalid URLs, got nil")
	}

	// Should not be a configuration error
	if err.Error() == "missing required environment variables: API1_ENDPOINT and/or API2_ENDPOINT" {
		t.Error("Got configuration error when environment variables were set")
	}
}
