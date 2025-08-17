# API Comparator Lambda

A Go Lambda function that compares responses from two APIs and provides detailed comparison metrics.

## Features

- Compares two API endpoints concurrently
- Measures response latency for each API
- Tracks Lambda processing time (excluding API call time)
- **AWS PowerTools-style implementation** with:
  - Structured JSON logging with correlation IDs
  - Custom CloudWatch metrics with proper dimensions
  - AWS X-Ray distributed tracing
  - Error handling and observability best practices
- Supports different HTTP methods and custom headers
- Returns comprehensive comparison results

## Environment Variables

### Required
- `API1_ENDPOINT`: First API endpoint to compare
- `API2_ENDPOINT`: Second API endpoint to compare

### Optional (PowerTools Configuration)
- `POWERTOOLS_SERVICE_NAME`: Service name for logging and metrics (default: "api-comparator")
- `POWERTOOLS_METRICS_NAMESPACE`: CloudWatch metrics namespace (default: "APIComparator")

## Request Format

```json
{
  "method": "GET",
  "headers": {
    "Content-Type": "application/json"
  },
  "body": ""
}
```

## Response Format

```json
{
  "api1_response": {
    "status_code": 200,
    "body": "response body",
    "headers": {},
    "latency": 150000000
  },
  "api2_response": {
    "status_code": 200,
    "body": "response body", 
    "headers": {},
    "latency": 200000000
  },
  "status_match": true,
  "body_match": true,
  "latency_diff": -50000000,
  "lambda_processing_time": 5000000,
  "timestamp": "2025-01-17T10:30:00Z"
}
```

## Deployment Options

### Option 1: ZIP Deployment (Recommended)
```bash
# First time deployment
make setup  # Creates role and function

# Update existing function code
make deploy

# Check your AWS CLI version
make check-aws-cli

# Enable JSON logging (requires AWS CLI v2.4.0+)
make enable-json-logging

# If needed, upgrade AWS CLI first
make upgrade-aws-cli
```

### Option 2: Container Deployment
```bash
# Build container
docker build -t api-comparator .

# Tag for ECR
docker tag api-comparator:latest YOUR_ACCOUNT.dkr.ecr.us-east-1.amazonaws.com/api-comparator:latest

# Push to ECR
docker push YOUR_ACCOUNT.dkr.ecr.us-east-1.amazonaws.com/api-comparator:latest

# Update Lambda function
aws lambda update-function-code --function-name api-comparator --image-uri YOUR_ACCOUNT.dkr.ecr.us-east-1.amazonaws.com/api-comparator:latest
```

## Local Testing

```bash
# Install dependencies
go mod tidy

# Build
make build

# Test with sample event
make test-local
```

## Project Structure

This Lambda follows Go best practices with a clean separation of concerns:

```
api-comparator/
├── cmd/
│   └── api-comparator/
│       └── main.go              # Thin entry point
├── internal/
│   ├── types/
│   │   └── types.go             # Request/Response types
│   ├── logger/
│   │   └── powertools.go        # PowerTools logger
│   ├── metrics/
│   │   └── powertools.go        # PowerTools metrics
│   ├── client/
│   │   └── api.go               # HTTP API client
│   ├── comparator/
│   │   └── service.go           # Core comparison logic
│   └── handler/
│       └── lambda.go            # Lambda handler wrapper
├── main.go.backup               # Original monolithic version
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

### Benefits of This Structure

- **Separation of Concerns**: Each package has a single responsibility
- **Testability**: Components can be easily unit tested in isolation
- **Maintainability**: Code is organized and easy to navigate
- **Reusability**: Internal packages can be reused across functions
- **Go Conventions**: Follows standard Go project layout patterns

## PowerTools Implementation

Since AWS PowerTools for Go doesn't officially exist yet, this implementation follows PowerTools patterns using native AWS SDKs:

### Logging
- Structured JSON logging with consistent field names
- Correlation ID tracking for request tracing
- Service name and context information in all logs
- Error logging with proper context

### Metrics
- Custom CloudWatch metrics with proper dimensions
- Automatic service dimension tagging
- Latency, processing time, and comparison result metrics
- Error rate tracking

### Tracing
- AWS X-Ray integration for distributed tracing
- Automatic subsegment creation for API calls
- Annotations and metadata for better observability
- Error capture and propagation

## Performance Notes

- Lambda processing time excludes API call latency
- APIs are called concurrently for better performance
- 30-second timeout on HTTP requests
- Structured JSON logging for CloudWatch integration
- X-Ray tracing enabled for full request visibility

## Troubleshooting

### CloudWatch Logs Not Showing Structured JSON

If your CloudWatch logs show plain text instead of structured JSON, you need to enable JSON logging:

**Step 1: Check your AWS CLI version**
```bash
make check-aws-cli
```

**Step 2: Choose your approach**

**Option A: Upgrade AWS CLI (Recommended)**
```bash
make upgrade-aws-cli        # Upgrade to latest AWS CLI
make enable-json-logging    # Enable JSON parsing
```

**Option B: Use AWS Console**
1. Go to AWS Lambda Console
2. Select your `api-comparator` function
3. Configuration → Monitoring and operations tools → Edit
4. Change "Log format" from "Text" to "JSON"
5. Save changes

**Option C: Live with plain text logs**
- Your function already outputs structured JSON
- CloudWatch just won't parse it as individual fields
- You can still search the JSON content as text

**Before (Plain Text):**
```
2025-08-17T17:24:12.279Z {"correlation_id":"unknown","level":"info","message":"Starting API comparison"...
```

**After (Structured JSON):**
```json
{
  "timestamp": "2025-08-17T17:24:12.279Z",
  "level": "info",
  "message": "API comparison completed",
  "service": "api-comparator",
  "correlation_id": "40ff69d9-a74f-4274-8a2f-0fdfd3203532",
  "request_id": "40ff69d9-a74f-4274-8a2f-0fdfd3203532",
  "status_match": true,
  "body_match": false,
  "api1_latency_ms": 658,
  "api2_latency_ms": 639,
  "latency_diff_ms": 19,
  "lambda_processing_us": 88,
  "api1_status": 200,
  "api2_status": 200
}
```

### Key Features of Fixed Logging

- **Proper Lambda Context**: Extracts real AWS request ID for correlation
- **JSON Log Format**: AWS Lambda configured to parse logs as JSON objects (requires AWS CLI v2.4.0+)
- **Structured Fields**: Consistent field names following PowerTools patterns
- **Error Context**: Proper error logging with stack traces
- **Service Tagging**: All logs include service name for filtering

### AWS CLI Version Requirements

- **JSON Logging Configuration**: Requires AWS CLI v2.4.0+ for `--logging-config` parameter
- **Current Version Check**: Run `make check-aws-cli` to see your version
- **Upgrade**: Run `make upgrade-aws-cli` to get the latest version
- **Alternative**: Use AWS Console if you can't/don't want to upgrade CLI