package handler

import (
	"context"
	"fmt"
	"os"

	"api-comparator/internal/comparator"
	"api-comparator/internal/logger"
	"api-comparator/internal/metrics"
	"api-comparator/internal/types"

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

// Handle processes Lambda requests and compares APIs
func (h *LambdaHandler) Handle(ctx context.Context, req types.Request) (types.ComparisonResult, error) {
	// Add X-Ray tracing for the main handler
	ctx, seg := xray.BeginSegment(ctx, "api-comparator-handler")
	defer seg.Close(nil)

	api1URL := os.Getenv("API1_ENDPOINT")
	api2URL := os.Getenv("API2_ENDPOINT")

	if api1URL == "" || api2URL == "" {
		err := fmt.Errorf("missing required environment variables: API1_ENDPOINT and/or API2_ENDPOINT")
		h.logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
			"api1_url_set": api1URL != "",
			"api2_url_set": api2URL != "",
		}).Error("Configuration error")
		seg.AddError(err)
		h.metrics.AddMetric(ctx, "ConfigurationError", 1, cwtypes.StandardUnitCount, nil)
		return types.ComparisonResult{}, err
	}

	return h.comparator.Compare(ctx, api1URL, api2URL, req)
}
