.PHONY: build clean deploy package create-role create-function setup get-account-id

# Build for AWS Lambda (Linux)
build:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap ./cmd/api-comparator

# Clean build artifacts
clean:
	rm -f bootstrap api-comparator.zip

# Package for Lambda deployment
package: build
	zip api-comparator.zip bootstrap

# Deploy using AWS CLI (requires AWS CLI configured)
deploy: package
	aws lambda update-function-code \
		--function-name api-comparator \
		--zip-file fileb://api-comparator.zip

# Check AWS CLI version and upgrade if needed
check-aws-cli:
	@echo "Current AWS CLI version:"
	@aws --version
	@echo ""
	@echo "For JSON logging support, you need AWS CLI v2.4.0+."
	@echo "To upgrade, run: make upgrade-aws-cli"

# Upgrade AWS CLI to latest version
upgrade-aws-cli:
	@echo "Upgrading AWS CLI to latest version..."
	curl "https://awscli.amazonaws.com/AWSCLIV2.pkg" -o "AWSCLIV2.pkg"
	sudo installer -pkg AWSCLIV2.pkg -target /
	rm AWSCLIV2.pkg
	@echo "Upgrade complete! New version:"
	@aws --version

# Enable JSON logging (requires AWS CLI v2.4.0+)
enable-json-logging:
	@echo "Attempting to enable JSON logging..."
	@aws --version | grep -E "aws-cli/2\.([4-9]|[1-9][0-9])|aws-cli/[3-9]" > /dev/null && \
		aws lambda update-function-configuration \
			--function-name api-comparator \
			--logging-config LogFormat=JSON || \
		(echo "❌ Your AWS CLI version doesn't support --logging-config." && \
		 echo "📋 Options:" && \
		 echo "  1. Upgrade AWS CLI: make upgrade-aws-cli" && \
		 echo "  2. Use AWS Console: Lambda → api-comparator → Configuration → Monitoring → Edit → Log format: JSON" && \
		 echo "  3. The function already outputs JSON logs, they just won't be parsed by CloudWatch" && \
		 false)

# Create IAM role for Lambda
create-role:
	aws iam create-role \
		--role-name minimal-lambda-execution-role \
		--assume-role-policy-document file://trust-policy.json
	aws iam attach-role-policy \
		--role-name minimal-lambda-execution-role \
		--policy-arn arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole
	aws iam attach-role-policy \
		--role-name minimal-lambda-execution-role \
		--policy-arn arn:aws:iam::aws:policy/AWSXRayDaemonWriteAccess
	aws iam attach-role-policy \
		--role-name minimal-lambda-execution-role \
		--policy-arn arn:aws:iam::aws:policy/CloudWatchAgentServerPolicy
	@echo "Waiting 10 seconds for role to propagate..."
	sleep 10

# Get AWS account ID
get-account-id:
	@aws sts get-caller-identity --query Account --output text

# Create Lambda function (first time deployment)
create-function: package
	$(eval ACCOUNT_ID := $(shell aws sts get-caller-identity --query Account --output text))
	aws lambda create-function \
		--function-name api-comparator \
		--runtime provided.al2 \
		--role arn:aws:iam::$(ACCOUNT_ID):role/lambda-execution-role \
		--handler bootstrap \
		--zip-file fileb://api-comparator.zip \
		--timeout 30 \
		--memory-size 128 \
		--tracing-config Mode=Active \
		--environment Variables='{API1_ENDPOINT=https://dummyjson.com/products/1,API2_ENDPOINT=https://dummyjson.com/products/2,POWERTOOLS_SERVICE_NAME=api-comparator,POWERTOOLS_METRICS_NAMESPACE=APIComparator}'
	@echo ""
	@echo "✅ Function created successfully!"
	@echo "📋 To enable JSON log parsing in CloudWatch:"
	@echo "   1. Upgrade AWS CLI: make upgrade-aws-cli && make enable-json-logging"
	@echo "   2. Or use AWS Console: Lambda → api-comparator → Configuration → Monitoring → Edit → Log format: JSON"

# Full setup (role + function)
setup: create-role create-function

# Test locally (requires sam cli)
test-local:
	sam local invoke -e test-event.json

fmt:
	go fmt ./...