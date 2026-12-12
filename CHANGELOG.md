# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.2] - 2026-12-12

### Fixed (platform phase-114d)

- The peer lookup ends by the next scan (`PING_INTERVAL`): a DNS server that never answered held the ping loop past the next tick and past shutdown, because the lookup took no context.
- A peer lookup that fails sets `telemetry_mesh_peers_discovered` and `telemetry_mesh_cluster_healthy` to 0: no peer was checked, and before, the gauges kept the last good scan.
- The gRPC listener is opened through `net.ListenConfig`, with the same behaviour.
  Both sites are what the shared `noctx` rule reports, which `go-ci-reusable.yml` now runs.

### Changed (platform phase-108a)

- `.github/workflows/ci.yml` passes the reusable CI workflow only `GH_PAT` (to fetch the private `go-platform` module) instead of `secrets: inherit`, so the workflow no longer receives every repository secret.

### Changed (platform phase-104)

- `.github/workflows/ci.yml` is a short caller of `chalupa-infra/.github/workflows/go-ci-reusable.yml` instead of a copied file.
  The jobs are the same plus `go test -race` and a golangci-lint job; the required checks are now `ci / Build & Test` and `ci / Enforce Changelog`.
- Fixed the findings golangci-lint reported on the existing code (unchecked errors on Close, Drain, Ack and similar calls, and unused code), so the new `ci / Lint` job starts green. No behaviour change.

## [0.3.1] - 2026-12-05

### Fixed
- Adopts `go-platform` v0.4.1: the admin server gives a client 5 s to send request headers again, as this service's own server did before v0.3.0.

## [0.3.0] - 2026-12-04

### Changed
- Telemetry moves from `github.com/Chalupa-Tech/go-telemetry` v0.2.0 to `github.com/Chalupa-Tech/go-platform/telemetry` v0.4.0.
- The HTTP admin server (`/healthz`, `/readyz`, `/metrics`) is now `telemetry.NewServer`; the local `NewHTTPMux` is removed.
  The paths, methods and readiness behaviour are unchanged; requests now also produce server spans, and the 5 s `ReadHeaderTimeout` is no longer set.
  go-platform v0.4.1 restores a header timeout for every service (platform phase-102c); the admin port is cluster-internal meanwhile.
- Release workflow synced to standard template: chained build-push + deploy job, removed separate build-push.yml
- CI: align git insteadOf config with peer repos (cosmetic, no behavior change)

## [0.2.1] - 2026-03-26

### Fixed
- Release workflow now correctly extracts semver from CHANGELOG, skipping `[Unreleased]`
- Dockerfile: add git, GOPRIVATE, and GITHUB_PAT for private module fetch during container build

## [0.2.0] - 2026-03-25

### Added
- `node_name` field in PingResponse proto — peers now identify themselves by K8s node name.
- OpenTelemetry SDK initialization via `go-telemetry` v0.2.0 — links gRPC traces to log lines with `trace_id`/`span_id`
- Migrated all slog calls in mesh client to context-aware variants for trace correlation

### Fixed
- Removed unused GOPRIVATE/GITHUB_PAT auth block from Dockerfile that caused build-push failure (git not in Alpine image).
- `target_node` metric label now uses node name from gRPC response instead of pod IP.

### Changed
- Upgraded Go to 1.25, OTel dependencies to v1.42.0
- Dockerfile builder image updated to golang:1.25-alpine

## [0.1.0] - 2026-03-25

### Added
- gRPC mesh probe server with DNS-based peer discovery via headless Service.
- HTTP server: `/metrics` (Prometheus), `/healthz`, `/readyz`.
- Prometheus metrics: probe duration histogram, probe/error counters, peer gauge, cluster health gauge.
- OpenTelemetry gRPC instrumentation.
- `build-push.yml` workflow for Gitea container image CD via chalupa-infra reusable workflow.
- Dockerfile with multi-arch buildx support and GOPRIVATE config.

### Changed
- `release.yml` updated to template standard: module tidy verification, test gate, release notes extraction.

### Fixed
- Initial scaffold created from `go-repo-template`.
- Renamed from `gemini-mesh` to `go-telemetry-mesh` per ADR 019 update.
