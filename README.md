# UTimeMaster

UTimeMaster is a distributed timer service built with Go and Kratos. It lets clients register cron-based timers and automatically sends HTTP callbacks when a timer is due.

You can think of it as a distributed alarm clock plus webhook delivery system: business services create a timer, enable it, and UTimeMaster takes care of scheduling, triggering, callback delivery, and execution record persistence.

## Features

- Cron-based timer registration
- HTTP webhook callback execution
- Timer enable and disable lifecycle
- MySQL persistence for timer definitions and execution records
- Redis Sorted Set time index for fast due-task lookup
- Minute-level sharding with configurable buckets
- Redis distributed locks to avoid duplicate execution in multi-instance deployments
- Background migrator that rolls future cron execution points into hot storage
- Worker pools based on `ants` to control scheduler and trigger concurrency
- HTTP and gRPC servers powered by Kratos

## Architecture

```text
Client
  |
  | create timer / enable timer
  v
HTTP or gRPC API
  |
  v
Service Layer
  |
  v
Biz Layer
  |---- Timer UseCase
  |---- Migrator UseCase
  |---- Scheduler UseCase
  |---- Trigger UseCase
  |---- Executor UseCase
  |
  v
Data Layer
  |---- MySQL: timer definitions and task records
  |---- Redis: time bucket indexes and distributed locks
```

### Runtime Flow

1. A client calls `createTimer` with app name, timer name, cron expression, and callback config.
2. UTimeMaster stores the timer definition in MySQL with disabled status.
3. The client calls `enableTimer`.
4. UTimeMaster marks the timer as enabled and expands upcoming cron execution times into `timer_task`.
5. The migrator writes task records to MySQL and writes hot execution indexes to Redis ZSETs.
6. The scheduler scans time buckets and uses Redis locks to ensure only one instance handles a bucket.
7. The trigger fetches due tasks from Redis, with MySQL fallback when Redis is unavailable.
8. The executor sends HTTP callbacks and updates task status, output, and cost time in MySQL.

## Tech Stack

- Go 1.21
- go-kratos/kratos
- Gin
- GORM
- MySQL
- Redis
- ants worker pool
- Wire dependency injection
- robfig/cron and gorhill/cronexpr

## Project Structure

```text
.
+-- cmd
|   +-- client          # simple client demo
|   +-- utimemaster     # service entrypoint
+-- configs             # runtime configuration
+-- internal
|   +-- biz             # core business logic
|   +-- conf            # protobuf-based config model
|   +-- data            # MySQL and Redis access
|   +-- interfaces      # Gin HTTP handlers and routes
|   +-- server          # HTTP and gRPC server setup
|   +-- service         # API service layer
|   +-- task            # background task scheduler
|   +-- utils           # cron, time, lock-key helpers
+-- sql                 # database schema
+-- openapi.yaml        # OpenAPI document
+-- Dockerfile
+-- Makefile
+-- README.md
```

## API Examples

### Create Timer

```bash
curl -X POST "http://127.0.0.1:9001/utimemaster/createTimer" \
  -H "Content-Type: application/json" \
  -d '{
    "app": "clock-app",
    "name": "daily-checkin-reminder",
    "cron": "0 30 21 * * *",
    "notifyHTTPParam": {
      "method": "POST",
      "url": "http://127.0.0.1:9001/utimemaster/callback",
      "header": {
        "Content-Type": "application/json"
      },
      "body": "{\"message\":\"time to check in\"}"
    }
  }'
```

### Enable Timer

```bash
curl "http://127.0.0.1:9001/utimemaster/enableTimer?timerId=1&app=clock-app"
```

### Disable Timer

```bash
curl "http://127.0.0.1:9001/utimemaster/disableTimer?timerId=1&app=clock-app"
```

## Configuration

Default configuration is located at:

```text
configs/config.yaml
```

Important fields:

- `server.http.addr`: HTTP listen address, default `0.0.0.0:9001`
- `server.grpc.addr`: gRPC listen address, default `0.0.0.0:9002`
- `data.database`: MySQL connection settings
- `data.redis`: Redis connection settings
- `data.scheduler.bucketsNum`: number of time buckets per minute
- `data.scheduler.tryLockSeconds`: Redis lock TTL for bucket scheduling
- `data.trigger.zrangeGapSeconds`: due-task scan interval within a minute
- `data.migrator.migrateStepMinutes`: future task migration window

Before running the service, update MySQL and Redis settings in `configs/config.yaml`.

## Database Setup

Create the database tables with:

```bash
mysql -u root -p < sql/utimemaster.sql
```

The main tables are:

- `utime_master_timer`: timer definitions
- `timer_task`: concrete execution records generated from cron expressions

## Run Locally

Install dependencies:

```bash
go mod download
```

Run tests:

```bash
go test ./...
```

Start the service:

```bash
go run ./cmd/utimemaster -conf ./configs
```

Build binary:

```bash
go build -o ./bin/utimemaster ./cmd/utimemaster
```

Run binary:

```bash
./bin/utimemaster -conf ./configs
```

On Windows PowerShell:

```powershell
go run ./cmd/utimemaster -conf ./configs
```

## Docker

Build image:

```bash
docker build -t utimemaster .
```

Run container:

```bash
docker run --rm \
  -p 9001:9001 \
  -p 9002:9002 \
  -v /path/to/configs:/data/conf \
  utimemaster
```

## Development Notes

Generate Wire code after changing dependency injection:

```bash
go generate ./cmd/utimemaster
```

Or run Wire manually:

```bash
cd cmd/utimemaster
wire
```

The public gRPC proto package is currently imported from:

```text
github.com/BitofferHub/proto_center/api/xtimer/v1
```

That external package name is kept for compatibility, even though this repository is named UTimeMaster.

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.
