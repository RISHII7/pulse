<div align="center">

<br />

# P U L S E

**Coming soon.**

<br />

[![Status](https://img.shields.io/badge/status-coming%20soon-7c3aed?style=for-the-badge)](#status)
[![Built with Go](https://img.shields.io/badge/built%20with-Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev)
[![PostgreSQL](https://img.shields.io/badge/data-PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org)
[![License](https://img.shields.io/badge/license-proprietary-ef4444?style=for-the-badge)](LICENSE)

<br />

*A backend platform, built carefully, one small service at a time.*

<br />

</div>

---

## Status

Pulse is **under active development and is not released yet.**

Nothing here is ready to run, deploy, or depend on. The `main` branch holds this
page and the project's governance files, and it will get code only when a
release is ready. Watch the repository to hear when that happens.

| | |
|:--|:--|
| **Release** | Not yet. Coming soon. |
| **Current work** | The *Foundations* epic: the shared base every service is built on. |
| **Next** | The first services, built on top of Foundations. |

## What to expect

Pulse is written in **Go** and stores its data in **PostgreSQL**. It is split
into small services, each owning one job and its own database:

| Service | Purpose |
|:--|:--|
| **identity** | Users, organizations, and who may do what. |
| **monitor** | Planned. |
| **billing** | Planned. |

Every service shares one platform layer: typed configuration from the
environment, structured JSON logs, a hardened HTTP server with health checks
and graceful shutdown, and a Postgres connection pool.

## How this repository is organized

Work moves through four kinds of branch, and code reaches `main` last.

| Branch | Role |
|:--|:--|
| `main` | Released code only. Until the first release it holds just this README and the governance files. |
| `develop` | Integration branch. Finished epics are merged here. |
| `epic/*` | One large body of work, such as `epic/foundations`. Finished features are merged here through pull requests. |
| `feature/*` | One focused change, branched from its epic, with small and detailed commits. |

Every change is made through a pull request, and every change is recorded in the
[CHANGELOG](CHANGELOG.md).

## Project files

| File | What it is |
|:--|:--|
| [LICENSE](LICENSE) | The terms that apply to this code. |
| [CHANGELOG.md](CHANGELOG.md) | A detailed record of every change, with links. |
| [.github/CODEOWNERS](.github/CODEOWNERS) | Who must review changes. |

## License

Pulse is **proprietary software. All rights reserved.** The code is visible, but
it is not open source: you may not use, copy, modify, or distribute it. Read the
full [LICENSE](LICENSE) before doing anything with it.

---

<div align="center">

**Pulse** · Coming soon

Built by [RISHII7](https://github.com/RISHII7)

</div>
