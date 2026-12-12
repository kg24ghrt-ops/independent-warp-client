# Independent Cloudflare WARP Client

An independent, open-source VPN client supporting Cloudflare WARP connectivity,
implemented from protocol specifications without copying AGPL-licensed Aether code.

## Architecture

- `core/` — shared Go networking engine (tunnel interfaces, diagnostics)
- `cloudflare/` — WARP registration and Cloudflare integration
- `discovery/` — endpoint catalogue and health checking
- `transport/` — protocol implementations (WireGuard, MASQUE)
- `config/` — configuration management
- `security/` — encrypted credential storage
- `diagnostics/` — connection diagnostics reporting
- `tests/` — automated tests
- `android/` — Kotlin native Android VPNService + Go mobile binding
- `desktop/` — Tauri desktop application with Go backend sidecar

## License

GPL-2.0-only. See `LICENSE`.

## Technology

- Networking engine: Go
- Android: Kotlin, Android VPNService, gomobile Go binding
- Desktop: Tauri (Rust shell + TypeScript frontend), Go backend sidecar

No local builds. All compilation and testing runs in GitHub Actions.
