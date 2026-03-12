# Job Processing Service (Go)

Job Processing Service is a backend service written in Go that demonstrates how to build a **concurrent job processor** with a **worker pool**, **retries with exponential backoff**, and **graceful shutdown**.

---

## Features

- HTTP API to create and query jobs.
- Thread‑safe in‑memory storage using `sync.RWMutex`.
- Job queue based on Go **channels**.
- Configurable **worker pool** (N concurrent workers).
- **Retries** with exponential backoff and max attempts.
- `context.Context` for **graceful shutdown** and cancellation of retries.
- Simple logging that shows processing flow and attempts.

---

## Architecture Overview

### Main components

- **HTTP API**
  - `POST /jobs` – creates a job and enqueues it.
  - `GET /jobs/:id` – returns the current status of a job.

- **In‑Memory Store**
  - Keeps jobs in a concurrency‑safe map (`map[string]*Job` + `sync.RWMutex`).
  - Stores fields like `id`, `type`, `payload`, `status`, `attempts`, `created_at`, `updated_at`.

- **Job Queue**
  - Buffered channel (`chan *Job`) used as the ready‑to‑process queue.
  - Controls backpressure between producers (API) and consumers (workers).

- **Worker Pool**
  - `workerCount` goroutines reading
