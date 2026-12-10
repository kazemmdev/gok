#!/usr/bin/env bash
# Point git at the tracked hooks directory. Run once per clone.
set -euo pipefail
cd "$(dirname "$0")/.."
git config core.hooksPath .githooks
chmod +x .githooks/* 2>/dev/null || true
echo "core.hooksPath = .githooks — pre-commit now runs scripts/check.sh"
