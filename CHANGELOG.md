# Changelog


## [Unreleased]

## [0.2.2] - 2026-11-30


### Security

- Upload/download reject remote paths containing `..` (`ErrInvalidRemotePath`).
- Documented that the client is cleartext FTP only; production must use FTPS termination / VPN (implicit TLS not implemented).


## [0.2.1] - 2026-11-29

### Added

- AI agent scaffolding (CLAUDE.md, AGENTS.md, .claude skill, .agents, .cursor rule).

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).


All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-11-07

### Added

- FTP client with streaming upload/download, resume helpers, and large-directory listing APIs.
- Examples under `examples/basic` and `examples/resume`.
