# Demo Database

A comprehensive in-memory database built from scratch in Go for educational purposes. Perfect for demonstrating advanced database concepts including transactions, Write-Ahead Logging (WAL), indexing, and more.

## 🌟 Features

- **In-Memory Storage** - Fast data operations with complete in-memory storage
- **Transaction Management** - ACID transactions with BEGIN, COMMIT support
- **Write-Ahead Logging (WAL)** - Durability and crash recovery mechanisms
- **Indexing** - B-tree and hash indexes for optimized queries
- **Real-time Web UI** - Beautiful dashboard for visualizing database operations
- **CLI Interface** - Comprehensive command-line tools for database management
- **Comprehensive Logging** - Detailed operation logs for learning and debugging

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- Make (optional, for convenience commands)

### Installation

```bash
# Clone the repository
git clone <repository-url>
cd demo_database

# Download dependencies
go mod tidy

# Build the executable
make build
# OR
go build -o build/demo_database .
```



## 📁 Project Structure

```
demo_database/
├── main.go              # Entry point
├── go.mod              # Go module definition
├── Makefile            # Build and utility commands
├── README.md           # This file
├── database/           # Core database engine
│   ├── database.go     # Main database logic
│   ├── wal.go         # Write-Ahead Log
│   └── logger.go      # Logging system
├── cmd/               # CLI commands
│   ├── root.go        # CLI root
│   ├── table.go       # Table operations
│   ├── transaction.go # Transaction management
│   ├── index.go       # Index operations
│   ├── status.go      # Status commands
│   ├── wal.go         # WAL commands
│   ├── logs.go        # Log management
│   └── serve.go       # Web server
├── web/               # Web interface
│   ├── server.go      # HTTP server and API
│   └── templates/     # HTML templates
│       └── dashboard.html
└── build/             # Built binaries
```


