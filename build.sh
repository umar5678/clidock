#!/usr/bin/env bash
# Build the UI, then the app, into build/bin/clidock.
# Needs Go, pnpm, and on Linux the GTK 3 and WebKitGTK 4.1 dev packages.
set -euo pipefail
cd "$(dirname "$0")"
(cd frontend && pnpm -s install --frozen-lockfile && pnpm -s build)
# Wails needs cgo. The tags are the ones `wails build` sets.
CGO_ENABLED=1 go build -tags desktop,production,webkit2_41 -ldflags "-s -w" -o build/bin/clidock .
echo "built build/bin/clidock"
