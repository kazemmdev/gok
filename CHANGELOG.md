# Changelog

## Unreleased

- Add the gok logo, in the docs and in the terminal (`gok help`, `gok list`, `gok serve`).
- `gok version` also shows the Go version and platform. A service binary answers `--version`.
- The version comes from the GitHub release gok was installed from. `gok.Version` is now a variable that includes the `v`.
- Fix: new services require the gok release that created them. The v0.1.1 CLI still pinned v0.1.0.
- Add CI.
- The Claude Code setup for services builds test first: `/task` has `tester` write failing tests, then `builder` makes them pass with `gok make:model ... -m -c`.

## v0.1.1 (2026-12-10)

- Add the `auth` package (JWT, password hashing) and the default user module (`gok make:auth`).
- Fix: `web.APIKeyFromEnv` reads the key from `.env`.
- Fix: ship the Claude Code agents and commands with gok.

## v0.1.0 (2026-12-10)

- First release.
