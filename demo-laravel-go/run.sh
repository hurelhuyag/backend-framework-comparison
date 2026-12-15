#!/usr/bin/env bash
# Go / Laravel for Go (beta). Customize by editing the vars below or exporting them.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(dirname "$HERE")"
DEMO_DB="${DEMO_DB:-$ROOT/demo.sqlite}"

NAME="${NAME:-laravel-go}"
STACK="${STACK:-Go1.27/LaravelGo0.3}"
PORT="${PORT:-8086}"
BENCH_PATH="${BENCH_PATH:-/api/contents?size=20}"
LIST_PATH="${LIST_PATH-}"
[ -n "$LIST_PATH" ] || LIST_PATH='/api/contents?size={size}'
ITEM_PATH="${ITEM_PATH-}"
[ -n "$ITEM_PATH" ] || ITEM_PATH='/api/contents/{id}'
CATEGORIES_PATH="${CATEGORIES_PATH-}"
[ -n "$CATEGORIES_PATH" ] || CATEGORIES_PATH='/api/categories'
NOTES="${NOTES-}"
[ -n "$NOTES" ] || NOTES='full ORM; pure-Go SQLite driver; batched loads, up to 4 queries/read'

case "${1:-start}" in
    meta)
        printf 'NAME=%s\nSTACK=%s\nPORT=%s\nBENCH_PATH=%s\n' "$NAME" "$STACK" "$PORT" "$BENCH_PATH"
        printf 'LIST_PATH=%s\nITEM_PATH=%s\nCATEGORIES_PATH=%s\n' "$LIST_PATH" "$ITEM_PATH" "$CATEGORIES_PATH"
        printf 'NOTES=%s\n' "$NOTES"
        ;;
    check)
        command -v go >/dev/null 2>&1 || { echo "go not found" >&2; exit 1; }
        ;;
    build)
        cd "$HERE" && CGO_ENABLED=0 go build -ldflags="-s -w" -o laravel-go .
        ;;
    start)
        cd "$HERE"
        # APP_URL: in production Laravel answers only requests for this host.
        # SERVER_MAX_CONNECTIONS: the default of 8192 is below the highest benchmark level.
        exec env APP_ENV=production APP_DEBUG=false APP_URL="${APP_URL:-http://127.0.0.1}" \
            LOG_LEVEL="${LOG_LEVEL:-warning}" \
            SERVER_HOST=0.0.0.0 SERVER_PORT="$PORT" SERVER_MAX_CONNECTIONS="${SERVER_MAX_CONNECTIONS:-16384}" \
            DATABASE_URL="sqlite://$DEMO_DB" DB_MAX_CONNECTIONS="${DB_MAX_CONNECTIONS:-16}" \
            ./laravel-go
        ;;
    *)
        echo "usage: $0 {meta|check|build|start}" >&2; exit 2
        ;;
esac
