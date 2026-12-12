---
description: Run the deterministic invariant checks
allowed-tools: Bash(bash scripts/check.sh)
---

Run `bash scripts/check.sh`.

Report only what failed, with the file and line. If everything passed, say so in one line.

If a check failed, fix the cause rather than the symptom. Edit `scripts/check.sh` only when
the check itself is wrong, and say so.
