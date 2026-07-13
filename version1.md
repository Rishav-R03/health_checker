# Health Checker

A concurrent HTTP health monitoring system built in Go to learn backend engineering fundamentals through hands-on implementation.

This project is intentionally developed in multiple versions, with each version introducing production-grade concepts used in real-world distributed systems.

Current versions implemented:

* Version 1 — Concurrent Worker Pool Architecture
* Version 2 — Context Propagation & Cancellation

---

## Project Goal

Most tutorials teach Go syntax.

This project focuses on learning how backend services are actually built by implementing:

* Concurrency
* Worker Pools
* Goroutines
* Channels
* HTTP Clients
* Context Propagation
* Graceful Shutdown
* Aggregation Pipelines
* CSV Persistence
* Structured Project Layout

The objective is to understand not only **how** something works, but also **why production systems are designed this way**.

---

# Architecture

```text
                    +------------------+
                    |    urls.txt      |
                    +--------+---------+
                             |
                             v

                    +------------------+
                    | Job Producer     |
                    +--------+---------+
                             |
                             v

                      Jobs Channel
                             |
        ------------------------------------------------
        |                |                |            |
        v                v                v            v

     Worker-1        Worker-2        Worker-3     Worker-N

        |                |                |            |
        ------------------------------------------------
                             |
                             v

                    Results Channel
                             |
                             v

                       Aggregator
                             |
                 -----------------------
                 |                     |
                 v                     v

              Console              CSV Writer
```

---

# Project Structure

```text
health_checker/

├── cmd/
│   └── health_checker/
│       └── main.go
│
├── internal/
│   ├── model/
│   │   └── result.go
│   │
│   ├── producer/
│   │   └── producer.go
│   │
│   ├── worker/
│   │   └── worker.go
│   │
│   ├── aggregator/
│   │   └── aggregator.go
│   │
│   └── storage/
│       └── csv_writer.go
│
├── data/
│   └── urls.txt
│
├── output/
│   └── results.csv
│
├── go.mod
└── README.md
```

---

# Version 1 — Concurrent Worker Pool

## Problem

Monitoring URLs sequentially is inefficient.

```text
URL-1 -> wait
URL-2 -> wait
URL-3 -> wait
...
```

With hundreds or thousands of URLs, response times become unacceptable.

---

## Solution

A worker pool architecture was implemented.

```text
Jobs
  |
  +------ Worker-1
  |
  +------ Worker-2
  |
  +------ Worker-3
  |
  +------ Worker-N
```

Workers consume jobs concurrently and publish results through a shared results channel.

---

## Key Concepts Learned

### Goroutines

Lightweight concurrent execution units.

```go
go worker.StartWorker(...)
```

---

### Channels

Used for communication between independent components.

```go
jobs := make(chan model.Job)

results := make(chan model.Result)
```

---

### WaitGroups

Used to coordinate worker completion and prevent premature application shutdown.

```go
var wg sync.WaitGroup
```

---

### Shared HTTP Client

A single reusable HTTP client is used across all workers.

Benefits:

* Connection pooling
* Keep-alive support
* Reduced TCP handshakes
* Lower resource consumption

---

### Aggregation Pipeline

Workers only collect data.

The aggregator owns:

* Result processing
* Console output
* CSV persistence

This separation keeps responsibilities clear and maintainable.

---

## Output Example

```csv
timestamp,url,status_code,latency_ms,error

2026-07-12T11:25:18+05:30,https://www.google.com,200,320,
2026-07-12T11:25:18+05:30,https://www.github.com,200,740,
2026-07-12T11:25:18+05:30,https://www.netflix.com,200,1850,
```

---

## Sample Run

> Placeholder for terminal screenshots

```text
[ INSERT TERMINAL SCREENSHOT ]
```

---

# Version 2 — Context Propagation & Cancellation

## Why Context?

Concurrency solves:

> How do we start work efficiently?

Context solves:

> How do we stop work safely?

Without cancellation support, workers continue running even when the application is shutting down.

---

## Context Flow

```text
main
 |
 +------ Context
          |
          +------ Worker-1
          |
          +------ Worker-2
          |
          +------ Worker-3
```

When cancellation is triggered:

```go
cancel()
```

all workers receive the signal simultaneously.

---

## Worker Lifecycle

```text
Worker
   |
   +---- Wait For Job
   |
   +---- Execute Request
   |
   +---- Publish Result
   |
   +---- Listen For Cancellation
```

---

## Context-Aware HTTP Requests

Requests are now created using:

```go
http.NewRequestWithContext(...)
```

This allows in-flight HTTP requests to terminate immediately when cancellation occurs.

---

## Benefits

### Graceful Shutdown

Workers stop accepting new work.

### Request Cancellation

Long-running requests are aborted.

### Resource Efficiency

No wasted network calls after shutdown begins.

### Production Readiness

Matches patterns used by:

* Kubernetes workloads
* REST APIs
* Database clients
* Microservices

---

## Cancellation Demo

> Placeholder for cancellation demonstration screenshot

```text
[ INSERT CANCELLATION DEMO ]
```

---

# Engineering Decisions

## Why Worker Pool Instead Of One Goroutine Per URL?

### Alternative

```go
for _, url := range urls {
    go check(url)
}
```

### Problems

* Unbounded goroutines
* Uncontrolled memory growth
* Excessive network connections

### Chosen Approach

Fixed worker pool.

Benefits:

* Predictable memory usage
* Predictable concurrency
* Easier monitoring
* Production-friendly

---

## Why Shared HTTP Client?

Creating a new client per request prevents connection reuse.

A shared client enables:

* Connection pooling
* Keep-alive support
* Better performance

---

## Why Context?

Context provides a standard mechanism for:

* Cancellation
* Deadlines
* Timeouts
* Request-scoped lifecycle management

This pattern is widely used throughout the Go ecosystem.

---

# Metrics

## Current Metrics

> Placeholder

| Metric            | Value    |
| ----------------- | -------- |
| Total URLs Tested | [INSERT] |
| Worker Count      | [INSERT] |
| Average Latency   | [INSERT] |
| Maximum Latency   | [INSERT] |
| Minimum Latency   | [INSERT] |
| Success Rate      | [INSERT] |

---

# Future Roadmap

## Version 3 — Retry Engine

* Exponential Backoff
* Configurable Retry Policies
* Transient Failure Recovery

---

## Version 4 — Periodic Monitoring

* Scheduler
* Time Tickers
* Continuous Health Checks

---

## Version 5 — Statistics Engine

* Average Latency
* P95 Latency
* P99 Latency
* Success Percentage
* Failure Percentage

---

## Version 6 — REST API

Endpoints:

```http
GET /results

GET /metrics

GET /health
```

---

## Version 7 — Persistent Storage

Replace CSV storage with:

* SQLite
* PostgreSQL

---

## Version 8 — Observability

* Structured Logging
* Prometheus Metrics
* Grafana Dashboards

---

# Learning Outcomes

Through this project I explored:

* Concurrent Programming in Go
* Goroutines
* Channels
* Worker Pools
* WaitGroups
* HTTP Client Internals
* Context Propagation
* Graceful Shutdown
* Aggregation Pipelines
* Project Structuring
* Production-Oriented Design Decisions

The focus of this project is not merely to build a health checker, but to understand the engineering principles behind scalable backend systems.

---

## Author

**Name:** [INSERT NAME]

**GitHub:** [INSERT GITHUB PROFILE]

**LinkedIn:** [INSERT LINKEDIN PROFILE]
