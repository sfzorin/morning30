#!/usr/bin/env bash
# Dev helper for the "morning" doors app.
# Usage: ./dev.sh gen | build | run | tidy | all | app-content
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export PATH="$ROOT/.tooling/bin:/opt/homebrew/bin:$PATH"
export GOFLAGS=-mod=mod
cd "$ROOT"
# Local secrets (AI_API_KEY …) live in .env, which git ignores.
if [ -f .env ]; then set -a; . ./.env; set +a; fi

gen() {
  # Regenerate all .x.go from .gox (gox gen recurses from the given dir).
  gox gen .
}

cmd="${1:-all}"
case "$cmd" in
  gen)   gen ;;
  tidy)  go mod tidy ;;
  build) gen && go build ./... ;;
  run)   gen && go run . ;;
  all)   gen && go build ./... && echo "BUILD OK" ;;
  # Everything the phone app carries inside itself, written from this code.
  app-content) go run ./cmd/appcontent -out apps/flutter/assets/content -fixtures apps/flutter/test/fixtures ;;
  *) echo "unknown command: $cmd"; exit 1 ;;
esac
