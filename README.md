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

### Running the Database

#### 1. Start Web UI (Recommended)

```bash
./build/demo_database serve
# OR
make serve
```

Access the web dashboard at `http://localhost:8080`

#### 2. CLI Commands

```bash
# Show help
./build/demo_database help

# Create a table
./build/demo_database create-table users "id:int,name:string,email:string,age:int"

# Insert data
./build/demo_database insert users '{"id":1,"name":"Alice","email":"alice@example.com","age":30}'

# Query data
./build/demo_database select users

# Transaction management
./build/demo_database txn begin
./build/demo_database txn commit <transaction-id>

# Create indexes
./build/demo_database index create users email hash

# View database status
./build/demo_database status

# View WAL entries
./build/demo_database wal status

# View logs
./build/demo_database logs recent 20
```

### Quick Demo Setup

```bash
# Set up sample data
make demo

# Start web server
make serve
```

## 📊 Web Dashboard

The web UI provides real-time visualization of:

- **Database Statistics** - Tables, transactions, WAL entries, logs
- **Table Management** - Create tables, insert data, view schemas
- **Transaction Monitoring** - Track active transactions, commit operations
- **WAL Viewer** - Browse Write-Ahead Log entries with LSN tracking
- **Live Logs** - Real-time operation logs with filtering
- **Index Management** - Create and manage database indexes

## 🔧 CLI Commands

### Table Operations

```bash
# Create table with schema
./demo_database create-table <name> "col1:type1,col2:type2"

# Insert data (JSON format)
./demo_database insert <table> '{"col1":"value1","col2":"value2"}'

# Select with conditions
./demo_database select <table> '{"col1":"value1"}'
```

### Transaction Management

```bash
# Begin transaction
./demo_database txn begin

# Insert with transaction
./demo_database insert users '{"id":1,"name":"Alice"}' --transaction txn_1

# Commit transaction
./demo_database txn commit txn_1

# View transaction status
./demo_database txn status
```

### Index Management

```bash
# Create B-tree index
./demo_database index create users id btree

# Create hash index
./demo_database index create users email hash

# List indexes
./demo_database index list users
```

### Monitoring & Debugging

```bash
# Database status
./demo_database status

# WAL operations
./demo_database wal status
./demo_database wal entries 10
./demo_database wal checkpoint

# Log management
./demo_database logs recent 20
./demo_database logs filter INFO
./demo_database logs clear
```

## 🏗️ Architecture

### Core Components

1. **Database Engine** (`database/database.go`)

   - Table management and schema validation
   - Row storage and retrieval
   - Transaction coordination

2. **Write-Ahead Log** (`database/wal.go`)

   - Operation logging with LSN (Log Sequence Numbers)
   - Crash recovery simulation
   - Checkpoint management

3. **Logger** (`database/logger.go`)

   - Comprehensive operation logging
   - Filtering and querying capabilities
   - Real-time log streaming

4. **CLI Interface** (`cmd/`)

   - Comprehensive command-line tools
   - Colorized output for better UX
   - Transaction and operation management

5. **Web Interface** (`web/`)
   - REST API for all database operations
   - WebSocket for real-time updates
   - Modern responsive dashboard

### Data Types

Supported column types:

- `string` - Text data
- `int` - Integer numbers
- `float` - Floating-point numbers
- `bool` - Boolean values

### Index Types

- `btree` - B-tree indexes for range queries
- `hash` - Hash indexes for exact matches

## 🎓 Educational Use Cases

Perfect for teaching:

- **Database Internals** - See how tables, rows, and indexes work
- **Transaction Processing** - ACID properties and transaction lifecycle
- **Write-Ahead Logging** - Durability and crash recovery
- **Concurrency Control** - Locking and transaction isolation
- **Query Processing** - How databases execute and optimize queries
- **Index Structures** - B-tree vs hash index performance
- **System Monitoring** - Database metrics and performance tracking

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

## 🛠️ Make Commands

```bash
make help       # Show all available commands
make build      # Build the binary
make build-all  # Build for multiple platforms
make dev        # Run in development mode
make demo       # Set up demo data
make serve      # Start web server
make clean      # Clean build artifacts
make test       # Run tests
```

## 🚧 Features for Advanced Learning

- **Concurrent Access** - Multiple transactions with proper locking
- **Recovery Simulation** - WAL-based crash recovery
- **Performance Metrics** - Query execution timing
- **Memory Management** - Efficient in-memory storage
- **API Design** - RESTful database API
- **Real-time Monitoring** - WebSocket-based live updates

## 📝 License

This project is created for educational purposes. Feel free to use, modify, and distribute for learning about database systems.

## 🤝 Contributing

This is an educational project. Contributions that enhance the learning experience are welcome!

---

**Perfect for database courses, system design education, and understanding how databases work under the hood!** 🎓
