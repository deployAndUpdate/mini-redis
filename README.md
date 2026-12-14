# mini-redis

[![CI](https://github.com/deployAndUpdate/mini-redis/actions/workflows/ci.yml/badge.svg)](https://github.com/deployAndUpdate/mini-redis/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)

A small in-memory key-value store with named message queues, served over plain TCP.
It is a learning project about concurrency in Go: one goroutine per connection, shared state behind `sync.RWMutex`, and buffered channels as queues.

## Run

```bash
go run ./cmd/server        # listens on :6380
nc localhost 6380          # or: telnet localhost 6380
```

## Commands

| Command | Description |
|---------|-------------|
| `SET key value` | Store a value |
| `GET key` | Read a value, `(nil)` if missing |
| `DEL key` | Delete a key |
| `CREATECHAN name` | Create a named queue (buffer of 10 000 messages) |
| `SETTOCHAN name key value` | Push a message; creates the queue if needed, fails if full |
| `READFROMCHAN name` | Pop a message without blocking; error if empty |
| `CLOSECHAN name` | Close and remove a queue |

```text
> SET user:1 ivan
OK
> GET user:1
ivan
> SETTOCHAN jobs id 42
OK
> READFROMCHAN jobs
...
```

## Design

- `internal/store` — the data: a `map[string]string` and a map of buffered channels, both protected by one `sync.RWMutex` (readers don't block each other).
- `getOrCreateChan` uses double-checked locking: a cheap read lock first, then a write lock with a second check.
- Queue operations use `select` with `default`, so a full or empty queue returns an error instead of blocking the connection.
- `internal/server` — a line-based text protocol over TCP, one goroutine per client.

## Tests

```bash
go test -race ./...
```

## Known limitations / next steps

- `SETTOCHAN` racing with `CLOSECHAN` on the same queue can send on a closed channel and panic; the fix is to send while holding the read lock, or to mark queues as closed instead of closing the channel.
- No persistence, TTLs or RESP protocol (so `redis-cli` is not supported).
- No graceful shutdown.
