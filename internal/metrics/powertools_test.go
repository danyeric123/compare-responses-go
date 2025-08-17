package metrics

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
)

func TestNew(t *testing.T) {
	namespace := "test-namespace"
	serviceName := "test-service"

	// Test with nil CloudWatch client (for testing)
	metrics := New(nil, namespace, serviceName)

	if metrics == nil {
		t.Fatal("Expected metrics to be created, got nil")
	}

	if metrics.namespace != namespace {
		t.Errorf("Expected namespace %s, got %s", namespace, metrics.namespace)
	}

	if metrics.serviceName != serviceName {
		t.Errorf("Expected service name %s, got %s", serviceName, metrics.serviceName)
	}

	if metrics.cwClient != nil {
		t.Error("Expected CloudWatch client to be nil for testing, got non-nil")
	}
}

func TestAddMetric(t *testing.T) {
	namespace := "test-namespace"
	serviceName := "test-service"
	metrics := New(nil, namespace, serviceName) // nil client for testing

	ctx := context.Background()

	// Test basic metric addition (should not panic with nil client)
	metrics.AddMetric(ctx, "TestMetric", 1.0, types.StandardUnitCount, nil)

	// Test metric with dimensions
	dimensions := map[string]string{
		"Environment": "test",
		"Version":     "1.0",
	}
	metrics.AddMetric(ctx, "TestMetricWithDimensions", 42.5, types.StandardUnitMilliseconds, dimensions)

	// If we get here without panicking, the test passes
	// In a real implementation, you'd mock the CloudWatch client to verify calls
}
