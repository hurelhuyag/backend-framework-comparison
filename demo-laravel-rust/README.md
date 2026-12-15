# demo-laravel-rust

[Laravel for Rust](https://laravel.com/rust), the official Rust framework from the Laravel team (beta,
first released in December 2026; this demo uses v0.3.0). It is built on Axum and Tokio.

Laid out like the official `laravel/rust` application skeleton, cut down to its API part (no Inertia
frontend, sessions, queues or mail):

```
src/main.rs            starts the application, with mimalloc as the skeleton does
src/app.rs             application configuration
src/routes/api.rs      routes, served under /api
src/http/handlers/     handlers and their input rules
src/models/            ORM models and relationships
src/responses/         response shapes, mapped from models
tests/endpoints.rs     endpoint tests over the real application
```

There is no service or repository layer on purpose: the skeleton's own conventions ask for lean
handlers that query models directly.

| Concern      | What is used                                      |
|--------------|---------------------------------------------------|
| HTTP         | the framework's router, on Axum                   |
| ORM          | `laravel::model`                                  |
| SQLite       | rusqlite, through the `database-sqlite` feature   |
| Validation   | `laravel::validation`                             |

## Choices worth knowing

- **Up to 4 queries per read.** Nested `.with(...)` runs one batched `IN (...)` query per level.
- **`synchronous=full`** is set in the database URL. This driver defaults to `NORMAL`, which is less
  durable than what the other demos run with, so leaving it would flatter the writes.
- **Strict paging.** Laravel's `Query` extractor replaces an invalid parameter with its default. This
  repo's contract wants a 4xx, so `index` decodes with Axum's `Query` and then runs the same rules.
- **`APP_URL`** must name the host: in production Laravel answers other hosts with a 400.
- **`SERVER_MAX_CONNECTIONS=16384`**, because the default of 8192 is below the 10000 level.
- The release profile matches `demo-rust` (fat LTO, one codegen unit).

Environment: `PORT` (8087), `DEMO_DB`, `LOG_LEVEL` (warn), `DB_MAX_CONNECTIONS` (16).

```sh
./run.sh build && ./run.sh start     # needs Rust 1.99
../test.sh laravel-rust              # the 16 endpoint tests, in a container
```
