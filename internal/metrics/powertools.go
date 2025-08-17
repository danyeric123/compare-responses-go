package metrics

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/sirupsen/logrus"
)

// PowerToolsMetrics provides PowerTools-style metrics publishing
type PowerToolsMetrics struct {
	cwClient    *cloudwatch.Client
	namespace   string
	serviceName string
}

// New creates a new PowerTools-style metrics client
func New(cwClient *cloudwatch.Client, namespace, serviceName string) *PowerToolsMetrics {
	return &PowerToolsMetrics{
		cwClient:    cwClient,
		namespace:   namespace,
		serviceName: serviceName,
	}
}

// AddMetric publishes a custom metric to CloudWatch
func (m *PowerToolsMetrics) AddMetric(ctx context.Context, metricName string, value float64, unit types.StandardUnit, dimensions map[string]string) {
	if m.cwClient == nil {
		return
	}

	var dims []types.Dimension
	// Always add service dimension
	dims = append(dims, types.Dimension{
		Name:  aws.String("Service"),
		Value: aws.String(m.serviceName),
	})

	// Add custom dimensions
	for k, v := range dimensions {
		dims = append(dims, types.Dimension{
			Name:  aws.String(k),
			Value: aws.String(v),
		})
	}

	_, err := m.cwClient.PutMetricData(ctx, &cloudwatch.PutMetricDataInput{
		Namespace: aws.String(m.namespace),
		MetricData: []types.MetricDatum{
			{
				MetricName: aws.String(metricName),
				Value:      aws.Float64(value),
				Unit:       unit,
				Dimensions: dims,
				Timestamp:  aws.Time(time.Now()),
			},
		},
	})

	if err != nil {
		// Log error but don't fail the function
		logrus.WithError(err).Error("Failed to publish metric")
	}
}
