# ==================================================================================== #
# HELPERS
# ==================================================================================== #

## help: print this help message
.PHONY: help
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

## critic: run gocritic
.PHONY: critic
critic:
	@echo "Running gocritic..."
	@gocritic check -enableAll ./...

## security: run gosec
.PHONY: security
security:
	@echo "Running gosec..."
	@gosec -exclude-dir=ent ./...

# ==================================================================================== #
# DEVELOPMENT
# ==================================================================================== #

## install: install dependencies and tools
.PHONY: install
install:
	@echo "Installing..."
	@go install github.com/air-verse/air@latest
	@go install github.com/securego/gosec/v2/cmd/gosec@latest
	@go install github.com/go-critic/go-critic/cmd/gocritic@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@go mod download -x

## build: build the server
.PHONY: build
build:
	@echo "Building server..."
	@mkdir -p bin
	@go build -o bin/main .

## schema: generate ent schema/code
.PHONY: schema
schema:
	@echo "Generating ent schema..."
	@go generate ./ent

## run: run the application with hot reload
.PHONY: run
run:
	@echo "Running application..."
	@air

## test: run tests
.PHONY: test
test:
	@echo "Testing..."
	@go test ./... -v
