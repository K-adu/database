# Demo Database Makefile

# Binary name
BINARY_NAME=demo_database

# Build directory
BUILD_DIR=./build

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

.PHONY: all build clean test deps run dev install

all: clean deps build

# Build the binary
build:
	@echo "🔨 Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) -v .
	@echo "✅ Build complete! Binary located at $(BUILD_DIR)/$(BINARY_NAME)"

# Build for multiple platforms
build-all: clean deps
	@echo "🔨 Building for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	
	@echo "Building for Linux..."
	@GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .
	
	@echo "Building for Windows..."
	@GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe .
	
	@echo "Building for macOS..."
	@GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 .
	@GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 .
	
	@echo "✅ Multi-platform build complete!"

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	@$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@echo "✅ Clean complete!"

# Download dependencies
deps:
	@echo "📦 Downloading dependencies..."
	@$(GOMOD) download
	@$(GOMOD) tidy
	@echo "✅ Dependencies ready!"

# Run tests
test:
	@echo "🧪 Running tests..."
	@$(GOTEST) -v ./...

# Run the application in development mode
dev: deps
	@echo "🚀 Starting development server..."
	@$(GOCMD) run . serve

# Run the built binary
run: build
	@echo "🚀 Starting $(BINARY_NAME)..."
	@$(BUILD_DIR)/$(BINARY_NAME)

# Install the binary to GOPATH/bin
install: deps
	@echo "📦 Installing $(BINARY_NAME)..."
	@$(GOCMD) install .
	@echo "✅ $(BINARY_NAME) installed!"

# Create a demo setup with sample data
demo: build
	@echo "🎯 Setting up demo database..."
	@$(BUILD_DIR)/$(BINARY_NAME) create-table users "id:int,name:string,email:string,age:int"
	@$(BUILD_DIR)/$(BINARY_NAME) create-table posts "id:int,user_id:int,title:string,content:string"
	@$(BUILD_DIR)/$(BINARY_NAME) insert users '{"id":1,"name":"Alice","email":"alice@example.com","age":30}'
	@$(BUILD_DIR)/$(BINARY_NAME) insert users '{"id":2,"name":"Bob","email":"bob@example.com","age":25}'
	@$(BUILD_DIR)/$(BINARY_NAME) insert posts '{"id":1,"user_id":1,"title":"Hello World","content":"This is my first post!"}'
	@$(BUILD_DIR)/$(BINARY_NAME) index create users id btree
	@$(BUILD_DIR)/$(BINARY_NAME) index create users email hash
	@echo "✅ Demo data loaded!"
	@echo "🌐 Start the web UI with: make serve"

# Start the web server
serve: build
	@echo "🌐 Starting web server..."
	@$(BUILD_DIR)/$(BINARY_NAME) serve

# Show help
help:
	@echo "📚 Demo Database - Available Commands:"
	@echo ""
	@echo "Build Commands:"
	@echo "  make build      - Build the binary"
	@echo "  make build-all  - Build for multiple platforms"
	@echo "  make install    - Install to GOPATH/bin"
	@echo ""
	@echo "Development Commands:"
	@echo "  make dev        - Run in development mode"
	@echo "  make run        - Run the built binary"
	@echo "  make serve      - Start web server"
	@echo ""
	@echo "Database Commands:"
	@echo "  make demo       - Set up demo data"
	@echo ""
	@echo "Utility Commands:"
	@echo "  make deps       - Download dependencies"
	@echo "  make test       - Run tests"
	@echo "  make clean      - Clean build artifacts"
	@echo "  make help       - Show this help"
	@echo ""
	@echo "📖 Usage Examples:"
	@echo "  ./build/demo_database help                              # Show CLI help"
	@echo "  ./build/demo_database create-table users \"id:int,name:string\""
	@echo "  ./build/demo_database insert users '{\"id\":1,\"name\":\"Alice\"}'"
	@echo "  ./build/demo_database select users"
	@echo "  ./build/demo_database txn begin"
	@echo "  ./build/demo_database serve                             # Start web UI"

# Default target
.DEFAULT_GOAL := help 