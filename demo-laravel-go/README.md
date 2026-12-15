# demo-laravel-go

[Laravel for Go](https://laravel.com/go), the official Go framework from the Laravel team (beta, first
released in December 2026; this demo uses v0.3.0). Not to be confused with Goravel, a community project.

Laid out like the official `laravel/go` application skeleton, cut down to its API part (no Inertia
frontend, sessions, queues or mail):

```
main.go               starts the application
bootstrap/app.go      application options: routes, database driver
routes/api.go         routes, served under /api
handlers/contents/    contents handlers and their input rules
handlers/categories/  categories handler
models/               ORM models and relationships
responses/            response shapes, mapped from models
tests/                endpoint tests over the real application
```

There is no service or repository layer on purpose: the skeleton's own conventions ask for lean
handlers that query models directly.

| Concern      | What is used                                         |
|--------------|------------------------------------------------------|
| HTTP         | the framework's router, on `net/http`                |
| ORM          | `go.laravel.com/model`                               |
| SQLite       | `modernc.org/sqlite`, pure Go (the framework's only SQLite driver) |
| Validation   | `go.laravel.com/validation`                          |

## Choices worth knowing

- **Up to 4 queries per read.** `With("category.parent.parent")` runs one batched `IN (...)` query per level.
- **Strict paging.** The framework replaces an invalid query parameter with its default. This repo's
  contract wants a 4xx, so `listQuery` marks the parameters a client sent as required.
- **`APP_URL`** must name the host: in production Laravel answers other hosts with a 400.
- **`SERVER_MAX_CONNECTIONS=16384`**, because the default of 8192 is below the 10000 level.

Environment: `PORT` (8086), `DEMO_DB`, `LOG_LEVEL` (warning), `DB_MAX_CONNECTIONS` (16).

```sh
./run.sh build && ./run.sh start     # needs Go 1.27
../test.sh laravel-go                # the 16 endpoint tests, in a container
```
