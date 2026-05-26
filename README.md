# parseable-go-sdk

> A fully async, non-blocking Go SDK for [Parseable](https://www.parseable.com/) — built for high-throughput backend services that can't afford to block on logging.

---

## The Problem

The default Parseable HTTP client creates a brand-new `http.Client` for every single log event and blocks the calling goroutine until the request completes. In any high-throughput service, that means:

- A full TCP/TLS handshake on every log line
- Your main thread stalling on every network call
- Log volume directly throttling your application's throughput

This SDK fixes all of that.

---

## What's Different

**True Async Batching** — `batcher.Add()` drops a log into an in-memory channel and returns instantly. A background goroutine collects logs and flushes them in batches, triggered by either a size threshold or a time interval — whichever comes first. Zero blocking on the caller.

**Connection Pooling** — A single, persistent `http.Client` is created once and reused across all requests, eliminating redundant TCP/TLS handshakes.

**Exponential Backoff Retries** — Transient network failures are retried automatically with exponential backoff, so a brief blip doesn't silently drop your logs.

**Context Support** — All network calls accept a `context.Context`, giving you proper timeout and cancellation semantics throughout.

**Graceful Shutdown** — `batcher.Stop()` flushes whatever is left in the buffer before exiting, so no logs are lost when your service shuts down.

---

## Install

```bash
go get github.com/pratikkjadhav/parseable_go_sdk
```

Requires Go 1.21+.

---

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "time"

    parseable "github.com/pratikkjadhav/parseable_go_sdk"
)

func main() {
    // 1. Create the client — one persistent HTTP connection for the lifetime of your app.
    client := parseable.NewClient(parseable.Config{
        URL:      "http://localhost:8000",
        Username: "admin",
        Password: "admin",
        Timeout:  10 * time.Second, // optional, defaults to 10s
    })

    ctx := context.Background()

    // 2. Create your log stream (idempotent — safe to call on startup).
    if err := client.CreateStream(ctx, "mystream"); err != nil {
        fmt.Println("failed to create stream:", err)
        return
    }

    // 3. Spin up the background batcher.
    //    Flushes when it accumulates 5 logs OR 3 seconds pass — whichever is first.
    batcher := parseable.NewBatcher(client, "mystream", 5, 3*time.Second)

    // 4. Fire and forget. These return immediately.
    batcher.Add(map[string]any{"msg": "user logged in",      "level": "info",  "userId": 101})
    batcher.Add(map[string]any{"msg": "payment processed",   "level": "info",  "userId": 101})
    batcher.Add(map[string]any{"msg": "db timeout",          "level": "error"})

    // 5. Graceful shutdown — flushes remaining buffer before returning.
    time.Sleep(4 * time.Second)
    batcher.Stop()
}
```

---

## API Reference

### `NewClient(cfg Config) *Client`

Creates a new Parseable client with a shared, persistent HTTP connection pool.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `URL` | `string` | — | Base URL of your Parseable instance |
| `Username` | `string` | — | Basic auth username |
| `Password` | `string` | — | Basic auth password |
| `Timeout` | `time.Duration` | `10s` | Per-request timeout |

---

### `NewBatcher(client, stream, maxSize, flushInterval) *Batcher`

Starts a background worker that collects and ships logs in batches.

| Parameter | Type | Description |
|-----------|------|-------------|
| `client` | `*Client` | The client to flush through |
| `stream` | `string` | Target log stream name |
| `maxSize` | `int` | Flush when the buffer reaches this many logs |
| `flushInterval` | `time.Duration` | Flush at least this often, even if `maxSize` isn't reached |

#### Methods

| Method | Description |
|--------|-------------|
| `Add(log map[string]any)` | Enqueues a log entry. Non-blocking. Triggers a flush if `maxSize` is reached. |
| `Flush()` | Manually flushes the current buffer to Parseable. |
| `Stop()` | Flushes remaining logs and shuts down the background worker. Always call this on shutdown. |

---

### `client.QueryLogs(ctx, query, from, to)`

Queries logs from a stream over a time range.

```go
results, err := client.QueryLogs(
    ctx,
    "SELECT * FROM mystream WHERE level = 'error'",
    time.Now().Add(-1*time.Hour),
    time.Now(),
)
```

Returns `[]map[string]any` — one entry per log event.

---

### `client.CreateStream(ctx, streamName)`

Creates a new log stream. Safe to call on every startup — returns no error if the stream already exists.

---

### `client.InsertLogs(ctx, streamName, logs)`

Lower-level method to ship a batch of logs directly, bypassing the batcher. Useful if you need manual control over batching logic.

---

## How the Batcher Works

```
Your Goroutine          Batcher (background)        Parseable
     │                        │                         │
     │── Add(log) ──────────▶ │                         │
     │   (returns instantly)  │                         │
     │── Add(log) ──────────▶ │                         │
     │── Add(log) ──────────▶ │                         │
     │                        │                         │
     │                  [maxSize hit OR                  │
     │                   timer fires]                    │
     │                        │── InsertLogs(batch) ───▶│
     │                        │◀── 200 OK ──────────────│
     │                        │                         │
```

On a flush failure, the SDK retries with exponential backoff (1s → 2s → 4s → ...) up to the configured number of attempts before logging the error and moving on.

---

## Project Structure

```
parseable_go_sdk/
├── client.go     # Client struct, Config, HTTP connection pool setup
├── batcher.go    # Async batching logic with size + time-based flushing
├── ingest.go     # InsertLogs — the HTTP POST to Parseable's ingest API
├── stream.go     # CreateStream — stream management
├── query.go      # QueryLogs — SQL query interface
├── retry.go      # Exponential backoff helper
└── cmd/          # Example usage
```


