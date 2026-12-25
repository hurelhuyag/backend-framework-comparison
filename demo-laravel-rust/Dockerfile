# Build context is the REPO ROOT: docker build -f demo-laravel-rust/Dockerfile .
FROM rust:1-bookworm AS build
WORKDIR /repo/demo-laravel-rust
COPY demo-laravel-rust/Cargo.toml demo-laravel-rust/Cargo.lock ./
# Warm the dependency cache against stub sources so source edits do not rebuild crates.
RUN mkdir src && echo 'fn main() {}' > src/main.rs && touch src/lib.rs && cargo build --release && rm -rf src
COPY demo-laravel-rust/src ./src
RUN touch src/main.rs src/lib.rs && cargo build --release

# ../test.sh laravel-rust: runs the endpoint tests against this container's own copy of the dataset.
FROM rust:1-bookworm AS test
WORKDIR /repo/demo-laravel-rust
COPY demo-laravel-rust/Cargo.toml demo-laravel-rust/Cargo.lock ./
COPY demo-laravel-rust/src ./src
COPY demo-laravel-rust/tests ./tests
RUN cargo test --no-run
COPY demo.sqlite /repo/demo.sqlite
CMD ["cargo", "test"]

FROM debian:bookworm-slim
WORKDIR /app/demo-laravel-rust
COPY demo-laravel-rust/run.sh ./run.sh
COPY --from=build /repo/demo-laravel-rust/target/release/demo-laravel-rust ./target/release/demo-laravel-rust
COPY demo.sqlite /app/demo.sqlite
EXPOSE 8087
CMD ["./run.sh", "start"]
