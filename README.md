# Core SDK

> Shared Go infrastructure library for AWS, messaging, observability and reusable backend components.

## Overview

Core SDK is a reusable Go library created to centralize common infrastructure components used across backend services.

The goal is to reduce code duplication, standardize integrations and provide consistent building blocks for Go-based applications, particularly services running in cloud-native and distributed environments.

The SDK provides components for:

- AWS configuration
- Amazon SNS
- Amazon SQS
- Structured logging (Zap and OpenTelemetry/slog)
- OpenTelemetry instrumentation and lifecycle
- Distributed tracing
- Environment configuration
- Expression evaluation
- Common reusable services and utilities

## Architecture

The project follows a modular package-oriented structure, exposing reusable components through the `pkg` directory while keeping internal implementation details under `internal`.

```text
core-sdk/
├── internal/
│   └── request/            # x-cid / x-tenant / x-caller headers and request context
├── pkg/
│   ├── auth/               # trusted-header / tenant isolation middleware
│   ├── aws/                # shared config and credentials (config.go, interfaces.go)
│   │   ├── sns/            # config, publisher, Event
│   │   └── sqs/            # config, producer, consumer, Message
│   ├── commons/            # DecimalMap SQL driver helpers
│   ├── env/                # environment variable names and getters
│   ├── expression/         # decimal expression evaluation
│   ├── otel/
│   │   ├── echo/           # HTTP server metrics middleware
│   │   ├── httpclient/     # outgoing request trace-context injection
│   │   ├── logger/         # slog/otelslog bridge and logging middleware
│   │   ├── meter/          # OTLP meter provider and resource
│   │   └── tracer/         # OTLP tracer provider, spans and middleware
│   └── zap/
│       └── logger/         # Zap logger and logging middleware
├── go.mod
└── go.sum
```

Anything under `internal/` cannot be imported by consumer services; `pkg/` is the supported public surface.

## Components

### Authentication and Tenant Isolation

`pkg/auth` provides an Echo middleware for defense in depth behind an API gateway. It does not validate tokens: the gateway (Kong, Traefik, Envoy, ...) remains responsible for JWT/OIDC and is the only entry point. The middleware enforces that the trusted `x-tenant` header is present (401), that `TenantParam` matches the tenant in the route when set (403), and that `TenantBodyField` matches the tenant when the request body carries that top-level JSON field (403), preventing cross-tenant access (BOLA/IDOR). The body is restored after inspection, and bodies above `MaxBodySize` are left for the handler to bind. `SkipPaths` covers health checks and unauthenticated adapters such as MCP; `AllowMissingTenant` exists only for gradual rollouts. Use `InterceptorWithConfig` to set the scoped param (for example `orgID` in `balances-api`) and the skip paths.

### AWS

Provides common AWS configuration and credential handling based on the AWS SDK for Go v2. `pkg/aws.NewCustomConfig` loads a config with a fixed region, base endpoint and static credentials; `NewCustomCredentials` returns a cached provider that fails when either key is empty.

The configuration abstraction supports:

- AWS Region
- Custom AWS endpoint
- Access Key ID
- Secret Access Key

Custom endpoints also make the package suitable for local development environments using AWS-compatible services (for example LocalStack).

### Amazon SNS

Provides a reusable publisher abstraction for publishing application events to Amazon SNS topics.

`Event` carries an ID, type, payload and timestamp, and `ToMessage()` serializes it to JSON. `Publisher.Emit` publishes to the configured topic; `Publisher.Health` checks topic attributes.

### Amazon SQS

Provides reusable producers and consumers for Amazon SQS.

The consumer supports:

- Long polling
- Configurable visibility timeout
- Configurable message batch size
- Concurrent workers using goroutines
- Message handlers
- Dead Letter Queue (DLQ) handling
- Receive-count based retry handling
- Structured logging

The producer exposes `Send` for a single message and `SendBatch` for up to 10 messages per call. Both producer and consumer provide `Health()` checks against the queue.

`NewConsumer` takes its queue, DLQ URL and receive-count limit from the `Config` interface; functional options (`WithMaxMessages`, `WithWaitTime`, `WithVisibilityTimeout`, `WithWorkers`, `WithDLQ`) override those values. `Start()` blocks until its context is cancelled.

#### SQS Consumer Architecture

```text
                  ┌──────────────┐
                  │   SQS Queue  │
                  └──────┬───────┘
                         │
                   Long Polling
                         │
                  ┌──────▼───────┐
                  │ SQS Consumer │
                  └──────┬───────┘
                         │
               ┌─────────┼─────────┐
               │         │         │
           ┌───▼───┐ ┌──▼────┐ ┌──▼────┐
           │Worker │ │Worker │ │Worker │
           │  #1   │ │  #2   │ │  #N   │
           └───┬───┘ └──┬────┘ └──┬────┘
               │         │         │
               └─────────┼─────────┘
                         │
                  Message Handler
                         │
                  ┌──────▼───────┐
                  │   Success?   │
                  └──────┬───────┘
                     ┌───┴───┐
                    YES      NO
                     │        │
                  Delete    Retry
                               │
                        Max attempts?
                          ┌────┴────┐
                         NO         YES
                         │           │
                       Retry        DLQ
```

A failed handler does not delete the message or move it to the DLQ immediately. The message becomes visible again after the visibility timeout, and the retry decision uses the SQS `ApproximateReceiveCount` attribute.

The consumer implements concurrent message processing using Go goroutines while providing configurable retry and failure handling.

### Structured Logging

There are two independent logging stacks; both expose `Info`, `Warn`, `Error`, `Fatal` and a `Fields` map, so check the import path:

- `pkg/zap/logger` — JSON logs via Uber Zap, installed as the global Zap logger at import time. Its Echo middleware logs method, path, status, duration, query and path params, with optional request/response body capture and configurable skip paths (`/health/live` and `/health/ready` by default).
- `pkg/otel/logger` — logs via `log/slog` bridged to OpenTelemetry logs (`otelslog`). Call `InitLogger(ctx, otlpUrl)` before using its helpers: the underlying `slog.Logger` is only assigned there. It provides a similar Echo middleware without health-path skipping.

Both middlewares can read and restore the request body for POST/PUT/PATCH. See "Known Trade-offs" for redaction status.

### OpenTelemetry

`otel.Start(ctx)` initializes the global tracer and meter providers using OTLP/gRPC exporters, applies W3C trace context + baggage propagation, and starts runtime metrics collection with a 15-second interval. `otel.Shutdown(ctx)` shuts down both providers. Call `Shutdown` with a context that outlives in-flight telemetry.

Instrumentation packages:

- `pkg/otel/echo` — server middleware emitting `http.server.requests.total` and `http.server.responses.total` counters, skipping `/health/live` and `/health/ready` by default. Use `InterceptorWithConfig` to change counts or skip paths.
- `pkg/otel/httpclient` — `Client()` / `Transport` inject the active trace context into outgoing request headers.
- `pkg/otel/tracer` — provider setup, span helpers and an Echo middleware that extracts the incoming trace context and attaches the request context.
- `pkg/otel/logger` — OTel log bridge described above; `otel.Start` does not initialize it.

### Distributed Tracing

The tracing package provides a higher-level abstraction over OpenTelemetry spans.

It supports:

- Span creation
- Custom attributes
- Events
- Error recording
- Trace ID and Span ID access
- Correlation identifiers
- Integration between tracing and structured logging

Application context such as correlation and organization identifiers can be associated with spans. The Echo middleware in `pkg/otel/tracer` extracts `traceparent`/`tracestate` and populates the internal request context from `x-cid`, `x-tenant` and `x-caller` headers.

### Environment Configuration

`pkg/env` defines constants for the supported environment variable names (`OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_SERVICE_NAME`, `OTEL_SERVICE_VERSION`, `ENV`) and `GetString` / `GetInt` helpers with defaults. There is no `.env` file loading; variables must be present in the process environment. Values used by `otel`, `tracer` and `otel/logger` are captured at package initialization, so set them before the process imports those packages.

### Common Utilities

`pkg/commons.DecimalMap` is a `map[string]decimal.Decimal` implementing `driver.Valuer` and `sql.Scanner` by storing JSON. Importing this package also sets `decimal.MarshalJSONWithoutQuotes = true` globally, which changes how `shopspring/decimal` values are marshalled throughout the process.

### Expression Evaluation

Provides decimal-safe expression evaluation using the `expr` library. `Calculate(expression, amounts, fees)` exposes `Amounts` and `Fees` maps plus a `Sum` helper, and overrides `+`, `-`, `*` and `/` to operate on `decimal.Decimal` rather than float64. Compile and runtime failures return the typed errors `ErrInvalidExpression` and `ErrCalculateExpression`.

## Design Goals

The project was created around the following principles:

- **Reusability** — common infrastructure should not be duplicated across services.
- **Consistency** — services should use standardized integrations and behaviors.
- **Separation of concerns** — infrastructure details remain encapsulated.
- **Cloud-native development** — provide components commonly required by distributed backend services.
- **Observability** — logging, metrics and tracing are first-class concerns.
- **Go idioms** — keep APIs simple and leverage Go's standard patterns.

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Core language |
| AWS SDK for Go v2 | AWS integration |
| Amazon SNS | Event publishing |
| Amazon SQS | Asynchronous messaging |
| OpenTelemetry | Metrics and distributed tracing |
| OTLP | Telemetry export |
| Zap | Structured logging |
| slog / otelslog | OpenTelemetry log bridge |
| Echo | HTTP-related infrastructure |
| expr | Expression evaluation |
| shopspring/decimal | Exact decimal arithmetic |
| UUID | Event identifiers |
| Testify | Testing |

## Getting Started

### Requirements

- Go 1.26.1+ (as declared in `go.mod`)

### Clone

```bash
git clone https://github.com/clodoaldomarques/core-sdk.git
cd core-sdk
```

### Download dependencies

```bash
go mod download
```

### Run tests

```bash
go test ./...
```

`pkg/expression` and `pkg/auth` currently have tests; they are table-driven, use Testify, and need no AWS, database or other external services. To run a focused check:

```bash
go test ./pkg/expression/ -run TestCalculate
go test ./pkg/auth/
```

### Run tests with race detection

```bash
go test -race ./...
```

## Use Cases

Core SDK is particularly useful as a foundation for Go backend services that require common infrastructure such as:

- REST APIs
- Microservices
- Event-driven applications
- Asynchronous workers
- AWS integrations
- Distributed tracing
- Structured logging
- Cloud-native services

## Known Trade-offs

### SQS to DLQ

When a message is moved manually to a Dead Letter Queue, publishing to the DLQ and deleting the message from the original queue are separate operations.

If publishing succeeds but deletion fails, the original message may be processed again.

This is a distributed-systems trade-off and highlights the importance of idempotent message processing and explicit delivery-semantics decisions.

### SQS batch publishing

`Publisher.SendBatch` forwards at most 10 entries to the AWS SDK and silently drops any entries beyond the first 10. Callers that need larger batches must split them.

### Logging middleware redaction

The `RedactFields` option in both logging middlewares is currently a placeholder: request and response bodies are returned unchanged. Do not rely on it to protect sensitive data. Header filtering still masks `Authorization`.

## Project Status

This project is primarily intended as a reusable foundation for Go backend projects and as a laboratory for exploring infrastructure components and patterns commonly used in distributed systems.

## Author

**Clodoaldo Marques**

Backend Software Engineer focused on Go, Microservices, Distributed Systems and Cloud-Native architectures.

- GitHub: https://github.com/clodoaldomarques
- LinkedIn: https://www.linkedin.com/in/clodoaldomarques/
