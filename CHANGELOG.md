# Changelog

All notable changes to avdm are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

### Added
- Initial project scaffold: Go module, directory structure, Makefile
- `internal/version` package with build-time version injection via ldflags
- `internal/sdk` package: shared types (`AVD`, `Device`, `SDKPaths`) and SDK auto-detection logic
- `internal/config` package: persistent JSON configuration at `~/.config/avdm/config.json`
- `internal/doctor` package: `CheckResult`, `Report`, and `Status` types for environment health checks
- `cmd/avdm`: entry point with `version`, `doctor`, and `help` subcommand stubs
- GitHub Actions CI workflow: lint (golangci-lint) and tests (macOS + Linux, race detector)
- GitHub Actions release workflow: cross-platform binary builds triggered on semver tags
- golangci-lint configuration (`.golangci.yml`)
- Unit tests for all initial packages

---

<!-- Releases appear below this line, newest first. -->

[Unreleased]: https://github.com/koechian/headless-avd-manager/compare/HEAD...HEAD
