# Log Sweeper

**Log Sweeper** is a fast and efficient Go utility designed for parsing log files and collecting metrics. It processes the log stream concurrently using Go channels and outputs the aggregated stats into a JSON report.

## Features

- **Concurrent Pipeline**: Log reading and parsing run concurrently in separate goroutines connected by a channel.
- **Zero-Allocation Parsing**: Log string extraction is optimized using standard string slicing without regular expressions.
- **Metrics Collected**:
  - Total log count (`log_count`).
  - Total error count (`err_count`) for logs with status code >= 400.
  - Top 3 most active IP addresses (`most_active_ips`).
  - Top 3 slowest requests by latency (`slowest_ips`).

## Log Format

The utility expects a space-delimited structured log line format:
```text
[timestamp] LEVEL IP "METHOD PATH" STATUS LATENCYms
```
Example log line:
```text
[2026-07-10T10:59:47] INFO 192.168.1.10 "GET /api/v1/data" 200 45ms
```

## Getting Started

Requires Go **1.24** or higher.

### Read from File

Pass the path to your log file as the first command-line argument:
```bash
go run . access.log
```

### Read from Standard Input (stdin)

If no arguments are provided, the utility reads logs from `stdin`:
```bash
cat access.log | go run .
```

### Report Output

Upon successful execution, the tool creates a `report.json` file in the root directory:
```json
{
  "log_count": 1000,
  "err_count": 5,
  "most_active_ips": [
    "192.168.1.10",
    "10.0.0.1",
    "172.16.0.1"
  ],
  "slowest_ips": [
    "10.0.0.1",
    "192.168.1.10",
    "172.16.0.1"
  ]
}
```

## Testing & Benchmarks

### Run Unit Tests

Execute the following command to run all unit tests:
```bash
go test -v ./...
```

### Run Benchmarks

To check execution speed and memory allocations:
```bash
go test -bench="." -benchmem
```
