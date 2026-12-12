# Independent Cloudflare WARP Client

## Project rules

- **No local builds.** Do not compile or build locally (no `go build`, no Gradle, no Tauri/cargo, no NDK). All builds and tests run in GitHub Actions.
- **Static inspection only locally.** You may read, grep, and format source without compiling.
- **License:** GPL-2.0-only (see `LICENSE`). SPDX identifier `GPL-2.0-only` must appear in every source file. Do not invent LGPL-3.1. Do not copy AGPL-3.0 Aether code.
- **Language:** Go for the networking engine; Kotlin for Android; Rust/TypeScript only for the Tauri desktop shell (minimal).
- **Module layout:** `core/`, `cloudflare/`, `discovery/`, `transport/`, `config/`, `security/`, `diagnostics/`, `tests/`, `android/`, `desktop/`.
- **No fake networking.** Do not claim protocol support before it works. Every protocol documents implementation status, libraries, lifecycle, errors, and tests.
- **Secrets:** never hardcode credentials; never log private keys; encrypt stored credentials.
- **CI is authoritative.** Commit, push to `main`, trigger workflows, watch run IDs, fix failures.

## Required workflows

1. Go formatting and static analysis (`.github/workflows/go-lint.yml`)
2. Go unit tests (`.github/workflows/go-test.yml`)
3. Android compilation and tests (`.github/workflows/android-build.yml`)
4. Android APK artifact (`.github/workflows/android-apk.yml`)
5. Desktop Linux build (`.github/workflows/desktop-linux.yml`)
6. Windows build (`.github/workflows/desktop-windows.yml`)
7. macOS build (`.github/workflows/desktop-macos.yml`)
8. Dependency and licence checks (`.github/workflows/dependency-license.yml`)
9. Security scanning (`.github/workflows/security-scan.yml`)

## Commit style

Small, independently testable commits. Update AGENTS.md when project rules change.
