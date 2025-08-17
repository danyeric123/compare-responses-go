package logger

import (
	"context"
	"testing"

	"github.com/aws/aws-lambda-go/lambdacontext"
)

func TestNew(t *testing.T) {
	serviceName := "test-service"
	logger := New(serviceName)

	if logger == nil {
		t.Fatal("Expected logger to be created, got nil")
	}

	if logger.serviceName != serviceName {
		t.Errorf("Expected service name %s, got %s", serviceName, logger.serviceName)
	}
}

func TestWithService(t *testing.T) {
	serviceName := "test-service"
	logger := New(serviceName)

	entry := logger.WithService()

	if entry == nil {
		t.Fatal("Expected log entry to be created, got nil")
	}

	// Check that the service field is set
	if entry.Data["service"] != serviceName {
		t.Errorf("Expected service field to be %s, got %v", serviceName, entry.Data["service"])
	}
}

func TestWithCorrelationID(t *testing.T) {
	serviceName := "test-service"
	logger := New(serviceName)

	t.Run("without lambda context", func(t *testing.T) {
		ctx := context.Background()
		entry := logger.WithCorrelationID(ctx)

		if entry == nil {
			t.Fatal("Expected log entry to be created, got nil")
		}

		// Should have unknown values when no lambda context
		if entry.Data["correlation_id"] != "unknown" {
			t.Errorf("Expected correlation_id to be 'unknown', got %v", entry.Data["correlation_id"])
		}
		if entry.Data["request_id"] != "unknown" {
			t.Errorf("Expected request_id to be 'unknown', got %v", entry.Data["request_id"])
		}
	})

	t.Run("with lambda context", func(t *testing.T) {
		// Create a mock lambda context
		lc := &lambdacontext.LambdaContext{
			AwsRequestID: "test-request-id-123",
		}
		ctx := lambdacontext.NewContext(context.Background(), lc)

		entry := logger.WithCorrelationID(ctx)

		if entry == nil {
			t.Fatal("Expected log entry to be created, got nil")
		}

		// Should extract request ID from lambda context
		if entry.Data["correlation_id"] != "test-request-id-123" {
			t.Errorf("Expected correlation_id to be 'test-request-id-123', got %v", entry.Data["correlation_id"])
		}
		if entry.Data["request_id"] != "test-request-id-123" {
			t.Errorf("Expected request_id to be 'test-request-id-123', got %v", entry.Data["request_id"])
		}
	})
}
