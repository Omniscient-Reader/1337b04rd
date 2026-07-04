# 📟 1337b04rd (Anonymous Hacker Imageboard)

An anonymous, lightweight imageboard text forum built entirely in Go using **Hexagonal Architecture (Ports & Adapters)**. This project implements automatic thread cleanup, cookie-based tracking tied to external universe character variables, multi-bucket file persistence, and concurrent data workers without relying on third-party frameworks.

---

## 🚀 Learning Objectives Met

* **Hexagonal Architecture:** Complete separation of business rules from databases, S3 file handlers, and external HTTP layers.
* **Authentication & Session State:** Ephemeral tracking utilizing secure cookie validation loops.
* **SQL Data Persistence:** Raw parameter structures interfacing with PostgreSQL.
* **S3 Integration:** Direct multi-bucket image storage streams natively handling upload files.
* **Concurrency Elementary:** Independent time-multiplexed sweeping routines enforcing strict archival deadlines.

---

## 🛠️ Architecture Overview

The system isolates domain rules inside independent tracking interfaces (`ports`), allowing external infrastructure platforms to act as modular plugins (`adapters`).

```text
1337b04rd/
├── cmd/
│   └── 1337b04rd/
│       └── main.go           # CLI interpretation & engine bootstrapping
├── internal/
│   ├── domain/
│   │   └── models.go         # Pure core business models 
│   ├── ports/
│   │   └── interfaces.go     # Structural boundaries (DB, S3, API contracts)
│   └── adapters/
│       ├── db/
│       │   └── postgres.go   # PostgreSQL persistence implementation
│       ├── s3/
│       │   └── s3.go         # Multi-bucket object storage integration
│       ├── rmapi/
│       │   └── client.go     # External Rick and Morty API integration
│       └── http/
│           ├── handler.go    # Template rendering & structural routers
```

## ⚙️ Operational Mechanics

### 1. Anonymous Identity Distribution

There is no registration or registration forms. Upon a client's initialization phase, the session middleware detects the absence of tracking data, automatically requests a random identity structure vector from The Rick and Morty API, and returns a highly secure cookie token valid for 1 week.

### 2. Strict Chronological Thread Lifetimes

An internal background worker tracks structural updates concurrently and pushes expired data elements to the history index according to precise operational triggers:

* Threads without comments: Automatically archived exactly 10 minutes past creation.
* Active threads with replies: Automatically archived exactly 15 minutes past the newest reply vector entry.
* Archived threads transition into a Read-Only schema; they can be viewed but reject new form submittals.

## 💻 Technical Commands Reference

### Compilation

The application compiles natively into a singular portable binary target via standard build paths matching rigorous execution standards:

```bash
go build -o 1337b04rd ./cmd/1337b04rd
```

### Displaying Options

Print built-in program parameters and instructions directly via CLI commands:

```bash
./1337b04rd --help
```

### Initializing Locally

Set your runtime environment strings to map your PostgreSQL instance credentials and execute the tracking thread directly:

```bash
DATABASE_URL="postgres://localhost:5432/board?sslmode=disable" ./1337b04rd --port 8080
```

### Testing Strategy

To run verification routines and confirm unit test target parameters satisfy the 20% coverage threshold:

```bash
go test -v ./...
```

## 📜 License

This software configuration is released as open-source under the MIT License.
