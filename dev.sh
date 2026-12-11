#!/usr/bin/env bash
# Dev helper for the morning30 Go web server.
# Usage: ./dev.sh build | run | test | tidy | all | app-content
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export PATH="$ROOT/.tooling/bin:/opt/homebrew/bin:$PATH"
export GOFLAGS=-mod=mod
cd "$ROOT"
# Local secrets (AI_API_KEY …) live in .env, which git ignores.
if [ -f .env ]; then set -a; . ./.env; set +a; fi

cmd="${1:-all}"
case "$cmd" in
  tidy)  go mod tidy ;;
  build) go build ./... ;;
  test)  go test ./... ;;
  run)   go run . ;;
  all)   go build ./... && echo "BUILD OK" ;;
  # Everything the phone app carries inside itself, written from this code.
  app-content) go run ./cmd/appcontent -out apps/flutter/assets/content -fixtures apps/flutter/test/fixtures ;;
  *) echo "unknown command: $cmd"; exit 1 ;;
esac
