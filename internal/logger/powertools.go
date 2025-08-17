package logger

import (
	"context"

	"github.com/aws/aws-lambda-go/lambdacontext"
	"github.com/sirupsen/logrus"
)

// PowerToolsLogger provides PowerTools-style structured logging
type PowerToolsLogger struct {
	*logrus.Logger
	serviceName string
}

// New creates a new PowerTools-style logger
func New(serviceName string) *PowerToolsLogger {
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

// WithService adds the service name to the log entry
func (l *PowerToolsLogger) WithService() *logrus.Entry {
	return l.WithField("service", l.serviceName)
}

// WithCorrelationID adds correlation ID and request ID from Lambda context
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
