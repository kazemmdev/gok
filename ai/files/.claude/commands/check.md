---
description: Run the deterministic invariant checks
allowed-tools: Bash(bash scripts/check.sh)
---

Run `bash scripts/check.sh`.

Report only what failed, with the file and line. If everything passed,
say so in one line — do not summarise the checks that passed.

If a check failed, fix the cause rather than the symptom, and never edit
`scripts/check.sh` to make a failure go away unless the check itself is
genuinely wrong.
