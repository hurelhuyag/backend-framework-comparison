#!/usr/bin/env bash
# Rust / Laravel for Rust (beta). Customize by editing the vars below or exporting them.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(dirname "$HERE")"
DEMO_DB="${DEMO_DB:-$ROOT/demo.sqlite}"

NAME="${NAME:-laravel-rust}"
STACK="${STACK:-Rust1.100/LaravelRust0.3}"
PORT="${PORT:-8087}"
BENCH_PATH="${BENCH_PATH:-/api/contents?size=20}"
LIST_PATH="${LIST_PATH-}"
[ -n "$LIST_PATH" ] || LIST_PATH='/api/contents?size={size}'
ITEM_PATH="${ITEM_PATH-}"
[ -n "$ITEM_PATH" ] || ITEM_PATH='/api/contents/{id}'
CATEGORIES_PATH="${CATEGORIES_PATH-}"
[ -n "$CATEGORIES_PATH" ] || CATEGORIES_PATH='/api/categories'
NOTES="${NOTES-}"
[ -n "$NOTES" ] || NOTES='full ORM; built on Axum; batched loads, up to 4 queries/read'

case "${1:-start}" in
    meta)
        printf 'NAME=%s\nSTACK=%s\nPORT=%s\nBENCH_PATH=%s\n' "$NAME" "$STACK" "$PORT" "$BENCH_PATH"
        printf 'LIST_PATH=%s\nITEM_PATH=%s\nCATEGORIES_PATH=%s\n' "$LIST_PATH" "$ITEM_PATH" "$CATEGORIES_PATH"
        printf 'NOTES=%s\n' "$NOTES"
        ;;
    check)
        command -v "${CARGO:-cargo}" >/dev/null 2>&1 || { echo "cargo not found (set CARGO=)" >&2; exit 1; }
        ;;
    build)
        cd "$HERE" && "${CARGO:-cargo}" build --release
        ;;
    start)
        cd "$HERE"
        # APP_URL: in production Laravel answers only requests for this host.
        # SERVER_MAX_CONNECTIONS: the default of 8192 is below the highest benchmark level.
        # synchronous=full: this driver defaults to NORMAL, which is less durable than the other demos.
        exec env APP_ENV=production APP_DEBUG=false APP_URL="${APP_URL:-http://127.0.0.1}" \
            LOG_LEVEL="${LOG_LEVEL:-warn}" \
            SERVER_HOST=0.0.0.0 SERVER_PORT="$PORT" SERVER_MAX_CONNECTIONS="${SERVER_MAX_CONNECTIONS:-16384}" \
            DB_CONNECTION=sqlite DATABASE_URL="sqlite://$DEMO_DB?synchronous=full" \
            DB_MAX_CONNECTIONS="${DB_MAX_CONNECTIONS:-16}" \
            ./target/release/demo-laravel-rust
        ;;
    *)
        echo "usage: $0 {meta|check|build|start}" >&2; exit 2
        ;;
esac
