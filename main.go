package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-lambda-go/lambdacontext"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/aws/aws-xray-sdk-go/xray"
	"github.com/sirupsen/logrus"
)

type APIResponse struct {
	StatusCode int                 `json:"status_code"`
	Body       string              `json:"body"`
	Headers    map[string][]string `json:"headers"`
	Latency    time.Duration       `json:"latency"`
}

type ComparisonResult struct {
	API1Response     APIResponse   `json:"api1_response"`
	API2Response     APIResponse   `json:"api2_response"`
	StatusMatch      bool          `json:"status_match"`
	BodyMatch        bool          `json:"body_match"`
	LatencyDiff      time.Duration `json:"latency_diff"`
	LambdaProcessing time.Duration `json:"lambda_processing_time"`
	Timestamp        time.Time     `json:"timestamp"`
}

type Request struct {
	Method  string            `json:"method,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

// PowerTools-style structured logger
type PowerToolsLogger struct {
	*logrus.Logger
	serviceName string
}

func NewPowerToolsLogger(serviceName string) *PowerToolsLogger {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyTime:  "timestamp",
			logrus.FieldKeyLevel: "level",
			logrus.FieldKeyMsg:   "message",
		},
	})
	logger.SetLevel(logrus.InfoLevel)

	return &PowerToolsLogger{
		Logger:      logger,
		serviceName: serviceName,
	}
}

func (l *PowerToolsLogger) WithService() *logrus.Entry {
	return l.WithField("service", l.serviceName)
}

func (l *PowerToolsLogger) WithCorrelationID(ctx context.Context) *logrus.Entry {
	correlationID := "unknown"
	requestID := "unknown"

	// Extract request ID from Lambda context
	if lc, ok := lambdacontext.FromContext(ctx); ok {
		requestID = lc.AwsRequestID
		correlationID = lc.AwsRequestID
	}

	return l.WithFields(logrus.Fields{
		"service":        l.serviceName,
		"correlation_id": correlationID,
		"request_id":     requestID,
	})
}

// PowerTools-style metrics
type PowerToolsMetrics struct {
	cwClient    *cloudwatch.Client
	namespace   string
	serviceName string
}

func NewPowerToolsMetrics(cwClient *cloudwatch.Client, namespace, serviceName string) *PowerToolsMetrics {
	return &PowerToolsMetrics{
		cwClient:    cwClient,
		namespace:   namespace,
		serviceName: serviceName,
	}
}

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

var (
	logger  *PowerToolsLogger
	metrics *PowerToolsMetrics
)

func init() {
	// Initialize PowerTools-style components
	serviceName := getEnvOrDefault("POWERTOOLS_SERVICE_NAME", "api-comparator")
	metricsNamespace := getEnvOrDefault("POWERTOOLS_METRICS_NAMESPACE", "APIComparator")

	logger = NewPowerToolsLogger(serviceName)

	// Initialize AWS SDK v2 config
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		logger.WithError(err).Error("Failed to load AWS config")
		metrics = NewPowerToolsMetrics(nil, metricsNamespace, serviceName)
	} else {
		cwClient := cloudwatch.NewFromConfig(cfg)
		metrics = NewPowerToolsMetrics(cwClient, metricsNamespace, serviceName)
	}

	logger.WithService().WithFields(logrus.Fields{
		"metrics_namespace": metricsNamespace,
	}).Info("Lambda function initialized")
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func callAPI(ctx context.Context, url string, req Request) (APIResponse, error) {
	// Add X-Ray tracing for API calls
	ctx, seg := xray.BeginSubsegment(ctx, "callAPI")
	defer seg.Close(nil)

	seg.AddAnnotation("url", url)
	seg.AddAnnotation("method", req.Method)
	start := time.Now()

	var body io.Reader
	if req.Body != "" {
		body = strings.NewReader(req.Body)
	}

	method := req.Method
	if method == "" {
		method = "GET"
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		seg.AddError(err)
		logger.WithCorrelationID(ctx).WithError(err).Error("Failed to create HTTP request")
		return APIResponse{}, fmt.Errorf("creating request: %w", err)
	}

	// Add headers
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}

	// Use X-Ray instrumented HTTP client
	client := xray.Client(&http.Client{
		Timeout: 30 * time.Second,
	})

	resp, err := client.Do(httpReq)
	if err != nil {
		seg.AddError(err)
		logger.WithCorrelationID(ctx).WithError(err).Error("HTTP request failed")
		return APIResponse{}, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	latency := time.Since(start)

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		seg.AddError(err)
		logger.WithCorrelationID(ctx).WithError(err).Error("Failed to read response body")
		return APIResponse{}, fmt.Errorf("reading response body: %w", err)
	}

	// Add X-Ray annotations
	seg.AddAnnotation("statusCode", resp.StatusCode)
	seg.AddAnnotation("latencyMs", latency.Milliseconds())

	logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
		"url":         url,
		"method":      method,
		"status_code": resp.StatusCode,
		"latency_ms":  latency.Milliseconds(),
	}).Debug("API call completed")

	return APIResponse{
		StatusCode: resp.StatusCode,
		Body:       string(bodyBytes),
		Headers:    resp.Header,
		Latency:    latency,
	}, nil
}

func handler(ctx context.Context, req Request) (ComparisonResult, error) {
	// Add X-Ray tracing for the main handler
	ctx, seg := xray.BeginSegment(ctx, "api-comparator-handler")
	defer seg.Close(nil)

	lambdaStart := time.Now()

	api1URL := os.Getenv("API1_ENDPOINT")
	api2URL := os.Getenv("API2_ENDPOINT")

	if api1URL == "" || api2URL == "" {
		err := fmt.Errorf("missing required environment variables: API1_ENDPOINT and/or API2_ENDPOINT")
		logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
			"api1_url_set": api1URL != "",
			"api2_url_set": api2URL != "",
		}).Error("Configuration error")
		seg.AddError(err)
		metrics.AddMetric(ctx, "ConfigurationError", 1, types.StandardUnitCount, nil)
		return ComparisonResult{}, err
	}

	logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
		"api1_url": api1URL,
		"api2_url": api2URL,
		"method":   req.Method,
	}).Info("Starting API comparison")

	// Call both APIs concurrently
	type apiResult struct {
		response APIResponse
		err      error
	}

	api1Chan := make(chan apiResult, 1)
	api2Chan := make(chan apiResult, 1)

	// Track processing time before API calls
	preAPIProcessing := time.Since(lambdaStart)

	go func() {
		resp, err := callAPI(ctx, api1URL, req)
		api1Chan <- apiResult{resp, err}
	}()

	go func() {
		resp, err := callAPI(ctx, api2URL, req)
		api2Chan <- apiResult{resp, err}
	}()

	// Wait for both responses
	api1Result := <-api1Chan
	api2Result := <-api2Chan

	if api1Result.err != nil {
		logger.WithCorrelationID(ctx).WithError(api1Result.err).Error("API1 call failed")
		seg.AddError(api1Result.err)
		metrics.AddMetric(ctx, "API1CallFailure", 1, types.StandardUnitCount, nil)
		return ComparisonResult{}, fmt.Errorf("API1 call failed: %w", api1Result.err)
	}

	if api2Result.err != nil {
		logger.WithCorrelationID(ctx).WithError(api2Result.err).Error("API2 call failed")
		seg.AddError(api2Result.err)
		metrics.AddMetric(ctx, "API2CallFailure", 1, types.StandardUnitCount, nil)
		return ComparisonResult{}, fmt.Errorf("API2 call failed: %w", api2Result.err)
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

	result := ComparisonResult{
		API1Response:     api1Result.response,
		API2Response:     api2Result.response,
		StatusMatch:      statusMatch,
		BodyMatch:        bodyMatch,
		LatencyDiff:      latencyDiff,
		LambdaProcessing: lambdaProcessingTime,
		Timestamp:        time.Now(),
	}

	// Add custom metrics (PowerTools pattern)
	metrics.AddMetric(ctx, "API1Latency", float64(api1Result.response.Latency.Milliseconds()), types.StandardUnitMilliseconds, nil)
	metrics.AddMetric(ctx, "API2Latency", float64(api2Result.response.Latency.Milliseconds()), types.StandardUnitMilliseconds, nil)
	metrics.AddMetric(ctx, "LambdaProcessingTime", float64(lambdaProcessingTime.Microseconds()), types.StandardUnitMicroseconds, nil)

	// Status and body match metrics
	statusMatchValue := 0.0
	if statusMatch {
		statusMatchValue = 1.0
	}
	metrics.AddMetric(ctx, "StatusMatch", statusMatchValue, types.StandardUnitCount, nil)

	bodyMatchValue := 0.0
	if bodyMatch {
		bodyMatchValue = 1.0
	}
	metrics.AddMetric(ctx, "BodyMatch", bodyMatchValue, types.StandardUnitCount, nil)

	// Add annotations to X-Ray
	seg.AddAnnotation("statusMatch", statusMatch)
	seg.AddAnnotation("bodyMatch", bodyMatch)
	seg.AddAnnotation("api1Status", api1Result.response.StatusCode)
	seg.AddAnnotation("api2Status", api2Result.response.StatusCode)

	// Structured logging (PowerTools pattern)
	logger.WithCorrelationID(ctx).WithFields(logrus.Fields{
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
	metrics.AddMetric(ctx, "ComparisonSuccess", 1, types.StandardUnitCount, nil)

	return result, nil
}

func main() {
	// Start Lambda with X-Ray tracing enabled
	lambda.Start(handler)
}
