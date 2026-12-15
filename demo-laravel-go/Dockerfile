# Build context is the REPO ROOT: docker build -f demo-laravel-go/Dockerfile .
FROM golang:1.27-bookworm AS build
WORKDIR /repo/demo-laravel-go
COPY demo-laravel-go/go.mod demo-laravel-go/go.sum ./
RUN go mod download
COPY demo-laravel-go/ ./
# The framework's SQLite driver is pure Go, so no C compiler is involved.
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o laravel-go .

# ../test.sh laravel-go: runs the endpoint tests against this container's own copy of the dataset.
FROM build AS test
COPY demo.sqlite /repo/demo.sqlite
CMD ["go", "test", "-count=1", "./tests/..."]

FROM debian:bookworm-slim
WORKDIR /app/demo-laravel-go
COPY demo-laravel-go/run.sh ./run.sh
COPY --from=build /repo/demo-laravel-go/laravel-go ./laravel-go
COPY demo.sqlite /app/demo.sqlite
EXPOSE 8086
CMD ["./run.sh", "start"]
