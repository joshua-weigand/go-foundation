#!/usr/bin/env bash
set -euo pipefail

echo "🔄 Initializing go-foundation Local Development Workspace..."

# 1. Clear out any old workspace configurations
rm -f go.work go.work.sum

# 2. Automatically find all directories containing a go.mod file
echo "🔍 Scanning for Go modules..."
MODULE_PATHS=$(find . -name "go.mod" -not -path "*/.*" | sed 's|/go.mod||g' | sort)

# 3. Initialize the Go Workspace using the discovered paths
echo "💼 Rebuilding go.work..."
go work init

for mod_path in $MODULE_PATHS; do
    echo "➕ Adding module: $mod_path"
    go work use "$mod_path"
done

echo "✅ Workspace initialized successfully! You are ready to develop locally."