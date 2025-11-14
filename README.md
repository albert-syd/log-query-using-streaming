# Streaming Log Query Tool

A memory-efficient command-line tool for querying and filtering JSON log files from microservices. Built with Go, demonstrating streaming architecture, custom heap implementation, and functional programming patterns.

## Features

- **Concurrent File Processing**: Worker pool pattern with goroutines for parallel log file loading (up to 10 workers)
- **Streaming Architecture**: Processes log files line-by-line using `bufio.Scanner` to avoid loading entire datasets into memory
- **Thread-Safe Operations**: Uses `sync.Mutex` to protect shared heap and counters from concurrent access
- **Flexible Filtering**: Query logs by any JSON field with AND/OR logic (OR within fields via comma separation, AND between fields)
- **Chronological Sorting**: Uses a custom min-heap implementation (`container/heap`) for efficient O(n log n) sorting
- **Time Range Queries**: Filter logs by timestamp ranges with RFC3339 format support
- **Graceful Error Handling**: Skips malformed JSON entries and continues processing
- **Zero Runtime Dependencies**: Pure Go standard library for production code

## Architecture

The tool is organized into three core packages:

```
internal/
├── parser/       # Streaming log file loader with callback pattern
├── filter/       # Dynamic field filtering and timestamp range logic
└── model/        # Min-heap implementation for chronological ordering
```

### Key Design Patterns

**1. Concurrent Worker Pool**
- Spawns up to 10 goroutines to process log files in parallel
- Uses buffered channel (`fileChan`) for work distribution
- Implements `sync.WaitGroup` for coordinated shutdown
- Each worker processes files independently until channel is closed

**2. Thread-Safe Shared State**
- Protects heap operations with `sync.Mutex` to prevent data races
- Guards counter increments (`totalCount`, `matchCount`) with mutex locks
- Demonstrates proper synchronization in concurrent environments
- Verified race-free with Go's race detector (`go run -race`)

**3. Streaming with Callbacks**
- Uses `LogProcessor` function type for producer-consumer pattern
- Processes entries as they're read, avoiding memory bloat
- Implements `defer` for proper resource cleanup

**4. Custom Heap Implementation**
- Implements Go's `container/heap` interface with `LogEntryHeap`
- Provides efficient chronological sorting without full in-memory sort
- Demonstrates interface compliance: `Len()`, `Less()`, `Swap()`, `Push()`, `Pop()`

**5. Dynamic Type Handling**
- Uses `map[string]interface{}` for schema-free log entry representation
- Supports filtering on arbitrary fields without struct definitions
- Type assertions with safety checks (`ok` pattern)

**6. Functional Composition**
- First-class functions with `LogProcessor` type
- Callback-based filtering pipeline
- Clean separation of concerns between parsing, filtering, and output

## Installation

```bash
# Clone the repository
git clone <repository-url>
cd log-query-using-streaming

# Build the binary
go build -o logquery main.go

# Or run directly
go run main.go <log-folder> [filter=value...]
```

## Usage

### Basic Queries

```bash
# Filter by service
go run main.go ./data service=auth

# Filter by log level
go run main.go ./data level=error

# Multiple filters (AND logic between different fields)
go run main.go ./data service=auth level=warning

# Filter by any custom field
go run main.go ./data region=us-east-1 environment=production
```

### OR Queries (Comma-separated values)

Use comma-separated values within a single filter to apply OR logic:

```bash
# Find logs from auth OR api services
go run main.go ./data service=auth,api

# Find error OR warning level logs
go run main.go ./data level=error,warning

# Multiple services OR multiple levels
go run main.go ./data service=auth,api,payments level=error,critical

# Complex query: (auth OR api) AND (error OR warning) AND us-east-1
go run main.go ./data service=auth,api level=error,warning region=us-east-1
```

**Query Logic:**
- **Within a filter** (comma-separated): **OR** logic - matches ANY of the values
- **Between filters**: **AND** logic - ALL filter conditions must match

**Examples:**
- `service=auth,api` → matches logs where service is "auth" **OR** "api"
- `service=auth level=error` → matches logs where service is "auth" **AND** level is "error"
- `service=auth,api level=error,warning` → matches logs where (service is "auth" **OR** "api") **AND** (level is "error" **OR** "warning")

### Time Range Queries

```bash
# Query logs within a specific time range
go run main.go ./data from=2025-10-28T10:00:00Z to=2025-10-31T11:00:00Z

# Combine time range with field filters
go run main.go ./data service=payments from=2025-10-28T10:00:00Z to=2025-10-28T12:00:00Z
```

### Expected Log Format

The tool expects JSON log files with this structure:

```json
{"timestamp":"2025-10-28T10:00:00Z","service":"auth","level":"error","message":"Invalid token"}
{"timestamp":"2025-10-28T10:00:01Z","service":"payments","level":"info","message":"Payment completed"}
```

## Testing

The project includes comprehensive table-driven tests with parallel execution:

```bash
# Run all tests
go test ./...

# Run with coverage report
go test -cover ./...

# Run with race detector (verify thread safety)
go test -race ./...

# Run the tool with race detector
go run -race main.go ./data service=auth

# Run specific package tests
go test ./internal/filter -v
go test ./internal/parser -v
```

**Test Features:**
- Table-driven test design with named scenarios
- Parallel execution using `t.Parallel()`
- Temporary file isolation with `t.TempDir()`
- Deep equality checks using `github.com/google/go-cmp`
- Race condition testing with `-race` flag
- Coverage: ~71.8% filter package, ~60.6% parser package

## Design Decisions

### Intentional Simplifications

**Simplified Query Language**
- OR logic is only supported within a single filter via comma-separated values
- No support for complex parenthetical grouping like `(service=auth OR level=error) AND region=us-east-1`
- Between different filters, only AND logic is applied
- Future enhancement: full boolean expression parser with parentheses

**Exact String Matching**
- Field values use case-insensitive exact matching
- Future enhancement: regex pattern support

**In-Memory Processing**
- All matching entries are held in the heap before output
- Suitable for filtered result sets up to tens of thousands of entries
- For larger datasets, consider streaming output directly

**Single-level Directory Search**
- Glob pattern `*.log` only searches the specified directory
- Future enhancement: recursive directory traversal

**Worker Pool Size Limit**
- Maximum 10 concurrent workers regardless of file count
- Prevents excessive goroutine creation for directories with hundreds of files
- Configurable via `numWorkers` variable

### Engineering Trade-offs

The implementation prioritizes:
- **Concurrency** for I/O-bound file loading (parallel reads improve throughput)
- **Code clarity** over maximum performance (mutex locks are simple and correct)
- **Memory efficiency** for input (streaming) over output (heap)
- **Robustness** with graceful error handling over strict validation
- **Flexibility** with `map[string]interface{}` over type safety with structs
- **Safety** with explicit locking over lock-free data structures

## Technical Highlights

This project demonstrates proficiency with:

- **Concurrency Patterns**: Worker pool with goroutines, channels, and WaitGroups
- **Thread Safety**: Mutex-based synchronization to prevent data races
- **Memory Management**: Streaming input to avoid loading large files entirely
- **Data Structures**: Custom heap implementation with standard library interfaces
- **Error Handling**: Graceful degradation with informative logging
- **Testing Best Practices**: Parallel, isolated, table-driven tests with race detection
- **Functional Patterns**: Callbacks and higher-order functions
- **Standard Library Mastery**: `bufio`, `encoding/json`, `container/heap`, `filepath`, `time`, `sync`
- **Package Design**: Clean separation with internal packages

## Future Enhancements

- [x] ~~Parallel file loading with goroutine worker pools~~ ✅ Implemented
- [x] ~~OR logic within filters (comma-separated values)~~ ✅ Implemented
- [ ] Streaming output mode for unbounded result sets
- [ ] Advanced query expression parsing with NOT operators and parenthetical grouping
- [ ] Regular expression support for field matching
- [ ] Recursive directory traversal
- [ ] Output formatting options (table, colored, compact)
- [ ] Performance benchmarks and profiling
- [ ] Support for compressed log files (.gz)

## License

MIT License - feel free to use and modify for your projects.
