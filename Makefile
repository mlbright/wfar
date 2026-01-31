BINARY := wfar
GO := go

# Build
build:
	$(GO) build -o $(BINARY) .

# Run tests
test:
	$(GO) test -v ./...

# Run tests with coverage
test-coverage:
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

# Format code
fmt:
	$(GO) fmt ./...

# Lint code (requires golangci-lint)
lint:
	golangci-lint run

# Vet code
vet:
	$(GO) vet ./...

# Clean build artifacts
clean:
	rm -f $(BINARY)
	rm -f coverage.out coverage.html

# Install to GOPATH/bin
install:
	$(GO) install .

# Run all checks
check: fmt vet test

.PHONY: build test test-coverage fmt lint vet clean install check
