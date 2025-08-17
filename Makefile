.DEFAULT_GOAL := help
.PHONY: help build clean deploy package create-role create-function setup get-account-id destroy destroy-force fmt test test-local

# === HELP ===
help: ## 📋 Display this help message with all available commands
	@echo ""
	@echo "🚀 API Comparator Lambda - Makefile Commands"
	@echo "============================================="
	@echo ""
	@echo "📦 BUILD & TEST:"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*?## 📦/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo ""
	@echo "🚀 DEPLOYMENT:"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*?## 🚀/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo ""
	@echo "⚙️  SETUP & CONFIGURATION:"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*?## ⚙️/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo ""
	@echo "🗑️  CLEANUP:"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*?## 🗑️/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo ""
	@echo "🔧 UTILITIES:"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*?## 🔧/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo ""
	@echo "💡 QUICK START:"
	@echo "  1️⃣  First time setup:    make setup"
	@echo "  2️⃣  Update function:     make deploy"
	@echo "  3️⃣  Test locally:        make test-local"
	@echo "  4️⃣  Complete cleanup:    make destroy"
	@echo ""
	@echo "📖 For more details, see README.md"
	@echo ""

# === BUILD & TEST ===
build: ## 📦 Build Lambda binary for Linux (required for deployment)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap ./cmd/api-comparator

test: ## 📦 Run all Go tests
	go test ./...

fmt: ## 📦 Format Go code using go fmt
	go fmt ./...

lint: ## 📦 Run all Go linters
	golangci-lint run ./...

package: build ## 📦 Package Lambda binary into deployment ZIP
	zip api-comparator.zip bootstrap

# === DEPLOYMENT ===
deploy: package ## 🚀 Update existing Lambda function code (requires function to exist)
	aws lambda update-function-code \
		--function-name api-comparator \
		--zip-file fileb://api-comparator.zip

setup: create-role create-function ## 🚀 Complete first-time setup (creates role + function)

create-function: package ## 🚀 Create Lambda function (first-time deployment only)
	$(eval ACCOUNT_ID := $(shell aws sts get-caller-identity --query Account --output text))
	aws lambda create-function \
		--function-name api-comparator \
		--runtime provided.al2 \
		--role arn:aws:iam::$(ACCOUNT_ID):role/minimal-lambda-execution-role \
		--handler bootstrap \
		--zip-file fileb://api-comparator.zip \
		--timeout 30 \
		--memory-size 128 \
		--tracing-config Mode=Active \
		--environment Variables='{POWERTOOLS_SERVICE_NAME=api-comparator,POWERTOOLS_METRICS_NAMESPACE=APIComparator}'
	@echo ""
	@echo "✅ Function created successfully!"
	@echo "📋 To enable JSON log parsing in CloudWatch:"
	@echo "   1. Upgrade AWS CLI: make upgrade-aws-cli && make enable-json-logging"
	@echo "   2. Or use AWS Console: Lambda → api-comparator → Configuration → Monitoring → Edit → Log format: JSON"

# === SETUP & CONFIGURATION ===
create-role: ## ⚙️ Create IAM role with required policies for Lambda execution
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

check-aws-cli: ## ⚙️ Check AWS CLI version and JSON logging compatibility
	@echo "Current AWS CLI version:"
	@aws --version
	@echo ""
	@echo "For JSON logging support, you need AWS CLI v2.4.0+."
	@echo "To upgrade, run: make upgrade-aws-cli"

upgrade-aws-cli: ## ⚙️ Upgrade AWS CLI to latest version (macOS)
	@echo "Upgrading AWS CLI to latest version..."
	curl "https://awscli.amazonaws.com/AWSCLIV2.pkg" -o "AWSCLIV2.pkg"
	sudo installer -pkg AWSCLIV2.pkg -target /
	rm AWSCLIV2.pkg
	@echo "Upgrade complete! New version:"
	@aws --version

enable-json-logging: ## ⚙️ Enable JSON log format in CloudWatch (requires AWS CLI v2.4.0+)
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

# === CLEANUP ===
clean: ## 🗑️ Remove local build artifacts (bootstrap, ZIP files)
	rm -f bootstrap api-comparator.zip

destroy: ## 🗑️ Interactively destroy ALL AWS resources with confirmation (prevents charges)
	@echo "⚠️  WARNING: This will delete ALL AWS resources for api-comparator!"
	@echo "   - Lambda function: api-comparator"
	@echo "   - IAM role: minimal-lambda-execution-role"
	@echo "   - CloudWatch log group: /aws/lambda/api-comparator"
	@echo "   - All CloudWatch metrics in APIComparator namespace"
	@echo "   - X-Ray traces (will stop collecting new traces)"
	@echo ""
	@read -p "Are you sure you want to proceed? (type 'yes' to confirm): " confirm && [ "$$confirm" = "yes" ] || (echo "Aborted." && exit 1)
	@echo ""
	@echo "🗑️  Starting resource cleanup..."
	@echo ""
	@echo "1️⃣  Deleting Lambda function..."
	-aws lambda delete-function --function-name api-comparator 2>/dev/null && echo "✅ Lambda function deleted" || echo "ℹ️  Lambda function not found or already deleted"
	@echo ""
	@echo "2️⃣  Deleting CloudWatch log group..."
	-aws logs delete-log-group --log-group-name /aws/lambda/api-comparator 2>/dev/null && echo "✅ CloudWatch log group deleted" || echo "ℹ️  Log group not found or already deleted"
	@echo ""
	@echo "3️⃣  Detaching IAM policies from role..."
	-aws iam detach-role-policy --role-name minimal-lambda-execution-role --policy-arn arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole 2>/dev/null && echo "✅ AWSLambdaBasicExecutionRole detached" || echo "ℹ️  Policy not attached or role not found"
	-aws iam detach-role-policy --role-name minimal-lambda-execution-role --policy-arn arn:aws:iam::aws:policy/AWSXRayDaemonWriteAccess 2>/dev/null && echo "✅ AWSXRayDaemonWriteAccess detached" || echo "ℹ️  Policy not attached or role not found"
	-aws iam detach-role-policy --role-name minimal-lambda-execution-role --policy-arn arn:aws:iam::aws:policy/CloudWatchAgentServerPolicy 2>/dev/null && echo "✅ CloudWatchAgentServerPolicy detached" || echo "ℹ️  Policy not attached or role not found"
	@echo ""
	@echo "4️⃣  Deleting IAM role..."
	-aws iam delete-role --role-name minimal-lambda-execution-role 2>/dev/null && echo "✅ IAM role deleted" || echo "ℹ️  IAM role not found or already deleted"
	@echo ""
	@echo "5️⃣  Cleaning up local build artifacts..."
	-rm -f bootstrap api-comparator.zip 2>/dev/null && echo "✅ Local build artifacts cleaned" || echo "ℹ️  No local artifacts to clean"
	@echo ""
	@echo "🎉 Resource cleanup complete!"
	@echo ""
	@echo "📋 Notes:"
	@echo "   • X-Ray traces: Existing traces will expire automatically after 30 days"
	@echo "   • CloudWatch metrics: Existing metrics will expire automatically after 15 months"
	@echo "   • No new charges will be incurred for this Lambda function"
	@echo "   • You can safely run 'make setup' again to recreate everything"

destroy-force: ## 🗑️ Non-interactively destroy all AWS resources without confirmation (for automation)
	@echo "🗑️  Force destroying all api-comparator resources..."
	-aws lambda delete-function --function-name api-comparator 2>/dev/null
	-aws logs delete-log-group --log-group-name /aws/lambda/api-comparator 2>/dev/null
	-aws iam detach-role-policy --role-name minimal-lambda-execution-role --policy-arn arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole 2>/dev/null
	-aws iam detach-role-policy --role-name minimal-lambda-execution-role --policy-arn arn:aws:iam::aws:policy/AWSXRayDaemonWriteAccess 2>/dev/null
	-aws iam detach-role-policy --role-name minimal-lambda-execution-role --policy-arn arn:aws:iam::aws:policy/CloudWatchAgentServerPolicy 2>/dev/null
	-aws iam delete-role --role-name minimal-lambda-execution-role 2>/dev/null
	-rm -f bootstrap api-comparator.zip 2>/dev/null
	@echo "✅ Force destroy complete"

# === UTILITIES ===
get-account-id: ## 🔧 Display your AWS account ID
	@aws sts get-caller-identity --query Account --output text

test-local: ## 🔧 Test Lambda function locally using SAM CLI
	sam local invoke -e test-event.json