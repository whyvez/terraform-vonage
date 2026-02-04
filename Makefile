# OpenTofu Provider for Vonage
# Makefile for development tasks

default: build

# Build the provider
build:
	go build -o terraform-provider-vonage

# Install the provider locally for development (supports both OpenTofu and Terraform)
install: build
	mkdir -p ~/.local/share/opentofu/plugins/registry.opentofu.org/keelco/vonage/0.0.1/$$(go env GOOS)_$$(go env GOARCH)
	cp terraform-provider-vonage ~/.local/share/opentofu/plugins/registry.opentofu.org/keelco/vonage/0.0.1/$$(go env GOOS)_$$(go env GOARCH)/
	mkdir -p ~/.terraform.d/plugins/registry.opentofu.org/keelco/vonage/0.0.1/$$(go env GOOS)_$$(go env GOARCH)
	cp terraform-provider-vonage ~/.terraform.d/plugins/registry.opentofu.org/keelco/vonage/0.0.1/$$(go env GOOS)_$$(go env GOARCH)/

# Run acceptance tests
testacc:
	TF_ACC=1 go test ./... -v $(TESTARGS) -timeout 120m

# Run unit tests
test:
	go test ./... -v $(TESTARGS)

# Generate documentation
docs:
	go generate ./...

# Format code
fmt:
	gofmt -s -w .

# Lint code
lint:
	golangci-lint run ./...

# Clean build artifacts
clean:
	rm -f terraform-provider-vonage
	rm -rf ~/.local/share/opentofu/plugins/registry.opentofu.org/keelco/vonage
	rm -rf ~/.terraform.d/plugins/registry.opentofu.org/keelco/vonage

# Tidy dependencies
tidy:
	go mod tidy

# Download dependencies
deps:
	go mod download

.PHONY: build install testacc test docs fmt lint clean tidy deps
