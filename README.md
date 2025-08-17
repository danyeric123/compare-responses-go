# API Comparator Lambda

A Go Lambda function that processes SQS events to compare responses from DummyJSON API endpoints and provides detailed comparison metrics.

## Features

- **SQS Event Processing**: Processes up to 10 SQS messages concurrently
- **DummyJSON Integration**: Compares product endpoints using https://dummyjson.com/products/{id}
- **Concurrent Processing**: Handles multiple product comparisons simultaneously
- **Batch Results**: Returns comprehensive batch processing results
- **AWS PowerTools-style implementation** with:
  - Structured JSON logging with correlation IDs and message tracking
  - Custom CloudWatch metrics with product dimensions
  - AWS X-Ray distributed tracing for individual messages
  - Error handling and observability best practices
- **Backward Compatibility**: Legacy single request mode still supported
- **Performance Monitoring**: Tracks both API latency and Lambda processing time

## Environment Variables

### Optional (PowerTools Configuration)

- `POWERTOOLS_SERVICE_NAME`: Service name for logging and metrics (default: "api-comparator")
- `POWERTOOLS_METRICS_NAMESPACE`: CloudWatch metrics namespace (default: "APIComparator")

## SQS Message Format

Each SQS message body should contain a comparison request:

```json
{
  "product_id": "1",
  "method": "GET",
  "headers": {
    "Content-Type": "application/json",
    "User-Agent": "API-Comparator/1.0"
  },
  "body": ""
}
```

## Batch Response Format

The Lambda returns a batch result with all processed comparisons:

```json
{
  "total_messages": 3,
  "successful_results": [
    {
      "message_id": "msg-001",
      "product_id": "1",
      "api1_response": {
        "status_code": 200,
        "body": "{\"id\":1,\"title\":\"iPhone 9\",\"description\":\"An apple mobile...\"}",
        "headers": {},
        "latency": 150000000
      },
      "api2_response": {
        "status_code": 200,
        "body": "{\"id\":1,\"title\":\"iPhone 9\",\"description\":\"An apple mobile...\"}",
        "headers": {},
        "latency": 150000000
      },
      "status_match": true,
      "body_match": true,
      "latency_diff": 0,
      "lambda_processing_time": 5000000,
      "timestamp": "2025-01-17T10:30:00Z"
    }
  ],
  "failed_messages": [],
  "processing_time": 55000000,
  "timestamp": "2025-01-17T10:30:00Z"
}
```

## Quick Start

The Makefile provides a comprehensive help system to guide you through all available commands:

```bash
# See all available commands organized by category
make help
# or just
make
```

### First Time Setup

```bash
# Complete setup (creates IAM role and Lambda function)
make setup

# Enable structured JSON logging (optional but recommended)
make enable-json-logging
```

### Development Workflow

```bash
# Run tests
make test

# Build and deploy updates
make deploy

# Test locally
make test-local
```

### Complete Cleanup

```bash
# Remove ALL AWS resources (prevents charges)
make destroy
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

## Makefile Commands

This project includes a comprehensive, self-documenting Makefile with categorized commands:

### 📦 BUILD & TEST
- `make build` - Build Lambda binary for Linux
- `make test` - Run all Go tests  
- `make fmt` - Format Go code
- `make package` - Package binary into deployment ZIP

### 🚀 DEPLOYMENT
- `make setup` - Complete first-time setup (creates role + function)
- `make deploy` - Update existing Lambda function code
- `make create-function` - Create Lambda function (first-time only)

### ⚙️ SETUP & CONFIGURATION
- `make create-role` - Create IAM role with required policies
- `make check-aws-cli` - Check AWS CLI version compatibility
- `make upgrade-aws-cli` - Upgrade AWS CLI to latest version
- `make enable-json-logging` - Enable JSON log format in CloudWatch

### 🗑️ CLEANUP
- `make clean` - Remove local build artifacts
- `make destroy` - **Interactively destroy ALL AWS resources** (prevents charges)
- `make destroy-force` - Non-interactive destroy (for automation)

### 🔧 UTILITIES
- `make get-account-id` - Display your AWS account ID
- `make test-local` - Test Lambda function locally using SAM CLI

### Getting Help

```bash
# See all commands with descriptions
make help
# or simply
make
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

## Complete Resource Cleanup

To avoid any AWS charges, you can completely remove all resources:

```bash
# Interactive cleanup with confirmation
make destroy

# Non-interactive (for automation)
make destroy-force
```

This removes:
- Lambda function (`api-comparator`)
- IAM role (`minimal-lambda-execution-role`) 
- CloudWatch log group (`/aws/lambda/api-comparator`)
- Local build artifacts (`bootstrap`, `api-comparator.zip`)

**Note**: X-Ray traces and CloudWatch metrics expire automatically (30 days and 15 months respectively).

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
├── go.mod
├── go.sum
├── Makefile                     # Self-documenting build system
├── test-event.json              # Sample SQS event for testing
├── trust-policy.json            # IAM role trust policy
├── Dockerfile                   # Container deployment option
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
