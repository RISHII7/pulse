# Changelog

All notable changes to **Pulse** are recorded in this file.

The format follows [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/),
and Pulse will follow [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html)
once it has a first release.

## How this file is kept

- Every change is recorded here **in the pull request that makes it**, with links
  to its commits and to the pull request.
- Entries are grouped under `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`
  and `Security`.
- Each entry names the change, says why it was made, and links its commits.
- Unreleased work lives under **Unreleased**. At release time it moves under a
  new version heading with a date.
- Commit and pull request links point at <https://github.com/RISHII7/pulse>.

## [Unreleased]

Pulse has no release yet. The `main` branch holds only the project's front-door
and governance files. Code arrives with the first release, after the
`epic/foundations` branch is finished and merged through `develop`.

### Added

#### Repository setup

- **README** announcing that Pulse is coming soon, with a status section, the
  planned stack and services, the branching model and a license notice.
  ([`9d97944`](https://github.com/RISHII7/pulse/commit/9d97944))
- **LICENSE**: the Pulse Proprietary Source-Available License v1.0. All rights
  reserved. Viewing is the only permission granted. Use, copying, modification,
  distribution, commercial use, machine learning training and competing
  products are forbidden, and every contribution is assigned to the owner.
  ([`a463d03`](https://github.com/RISHII7/pulse/commit/a463d03))
- **CODEOWNERS** naming `@RISHII7` as the sole owner of every file, with the
  governance files listed explicitly so a later, broader rule cannot take them
  over.
  ([`7f2026d`](https://github.com/RISHII7/pulse/commit/7f2026d))
- **CHANGELOG** (this file), in the Keep a Changelog format, with the rules for
  how it is maintained.
  ([`553e181`](https://github.com/RISHII7/pulse/commit/553e181))

#### Foundations epic (`epic/foundations`)

Work in progress on the shared base every Pulse service is built on. It reaches
`develop` when the whole epic is finished.

##### Project scaffold: [#1](https://github.com/RISHII7/pulse/pull/1) (`feature/project-scaffold`)

- **Go module** `github.com/RISHII7/pulse` targeting Go 1.27.4, with no
  dependencies yet. Each change adds the dependencies it imports.
  ([`dde565b`](https://github.com/RISHII7/pulse/commit/dde565b))
- **`.gitignore`** covering build output, Go tooling files, secrets and keys,
  local infrastructure state, logs and temporary files, editor and OS files, and
  AI tool state. The `/logs/`, `/tmp/` and `/temp/` rules are anchored to the
  repository root so they cannot hide the `internal/platform/logs` package.
  ([`238b18f`](https://github.com/RISHII7/pulse/commit/238b18f))

[Unreleased]: https://github.com/RISHII7/pulse/commits/main
