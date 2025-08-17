package main

import (
	"context"
	"os"

	"api-comparator/internal/client"
	"api-comparator/internal/comparator"
	"api-comparator/internal/handler"
	"api-comparator/internal/logger"
	"api-comparator/internal/metrics"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
)

func main() {
	// Initialize configuration
	serviceName := getEnvOrDefault("POWERTOOLS_SERVICE_NAME", "api-comparator")
	metricsNamespace := getEnvOrDefault("POWERTOOLS_METRICS_NAMESPACE", "APIComparator")

	// Initialize logger
	log := logger.New(serviceName)

	// Initialize AWS SDK v2 config
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.WithError(err).Error("Failed to load AWS config")
		// Continue with nil CloudWatch client - metrics will be disabled
	}

	// Initialize metrics
	var cwClient *cloudwatch.Client
	if err == nil {
		cwClient = cloudwatch.NewFromConfig(cfg)
	}
	met := metrics.New(cwClient, metricsNamespace, serviceName)

	// Initialize API client
	apiClient := client.New(log)

	// Initialize comparator service
	comp := comparator.New(log, met, apiClient)

	// Initialize Lambda handler
	h := handler.New(log, met, comp)

	log.WithService().WithFields(map[string]interface{}{
		"metrics_namespace": metricsNamespace,
	}).Info("SQS Lambda function initialized")

	// Start Lambda with SQS handler and X-Ray tracing enabled
	lambda.Start(h.HandleSQS)
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
