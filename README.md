Got it ✅ — here’s a **fully revised, production-ready `README.md`** for DotMan.
I’ve polished it for clarity, structure, and GitHub-style presentation, added badges, and included separate **Quick Start guides for developers and end-users**.

---

````markdown
# DotMan

[![Go Reference](https://pkg.go.dev/badge/github.com/cj3636/dotman.svg?style=for-the-badge)](https://pkg.go.dev/github.com/cj3636/dotman)
[![Go Report Card](https://goreportcard.com/badge/github.com/cj3636/dotman?style=for-the-badge)](https://goreportcard.com/report/github.com/cj3636/dotman)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg?style=for-the-badge)](LICENSE)
[![Build](https://img.shields.io/github/actions/workflow/status/cj3636/dotman/go.yml?style=for-the-badge)](https://github.com/cj3636/dotman/actions)

Bare-bones **Go API + CLI utility** for managing and synchronizing host/user dotfiles (e.g. `.zshrc`, `oh-my-zsh`, `nanorc`) across servers.  
Minimal, safe, and LAN-first by design.

---

## ✨ Features

- **File organization** under `data/hosts/<hostname>/root/` and `data/hosts/<hostname>/home/<user>/`.
- **Configurable managed users** (default: `root`, `cjserver`).
- **Simple JSON API** (lightweight, LAN-oriented).
- **Optional token auth** via `X-Token` header or `?token=` query param.
- **Rich CLI wrappers** for all API actions.
- **Safety controls**:
  - Newline normalization (CRLF/CR → LF, toggleable).
  - Per-file & aggregate request size limits.
  - Dry-run support for risky operations.
- **Backups**:
  - Periodic automatic backups (tar.gz).
  - Always keep at least one.
  - Manual backup/restore supported.
- **Deployment**:
  - Single self-contained `launch.sh` script for Ubuntu.
  - Works with config file *or* environment variables.
- **Cross-platform** (Linux, macOS, Windows CLI).

---

## 📦 Installation

### Prebuilt Binaries
Prebuilt binaries are available under [Releases](https://github.com/cj3636/dotman/releases).  
Download for your OS, place in `PATH`, and run `dotman`.

### From Source
```bash
git clone https://github.com/cj3636/dotman.git
cd dotman
go build ./cmd/dotman
````

---
# DotMan

Minimal Go API + CLI to manage and synchronize dotfiles per host/user. Single binary design; API and CLI share core logic.

## Highlights

- Data layout: `data/hosts/<host>/root|home/<user>/...`, backups in `data/backups/<host>/...`
- Token auth via `X-Token` header or `?token` query
- Newline normalization to LF (default; configurable)
- Request safety limits (max file/aggregate sizes)
- Dry-run flags for destructive actions
- Backups: always keep at least one; manual and periodic
- Readiness endpoint `/ready` for probes; simple `/health`
- Cross-platform (Linux/macOS/Windows CLI)

## Install

Build from source:

```bash
go build ./cmd/dotman
```

## Quick start

Start the server:

```bash
./dotman serve -config dotman.json
```

Store credentials and query status:

```bash
./dotman login -base http://localhost:8787 -token MY_TOKEN
./dotman status
```

Manage files:

```bash
./dotman upload  -host myhost -user root -dir ./my-dotfiles
./dotman publish -host myhost -user root -dir ./my-dotfiles
./dotman install -host myhost -user root -dir ./my-dotfiles
./dotman compare -host myhost -user root -dir ./my-dotfiles
./dotman download -host myhost -user root -dir ./out
```

Backups:

```bash
./dotman backup  -host myhost
./dotman restore -host myhost -name 20250101-010203.tar.gz
```

Delete and purge:

```bash
./dotman delete -host myhost -rel home/cjserver/.zshrc --dry-run
./dotman delete -host myhost --purge -confirm
./dotman purge-all -confirm
```

Local-only helpers:

```bash
./dotman local-backup  -dir ./my-dotfiles -out ./backups
./dotman local-restore -file ./backups/20250101-010203.tar.gz -dir ./my-dotfiles
```

## Config

`dotman.json` keys (snake_case):

```json
{
  "data_dir": "data",
  "port": 8787,
  "host_users": ["root", "cjserver"],
  "include_patterns": [".zshrc", ".nanorc", ".oh-my-zsh"],
  "token": "",
  "backup_interval": 21600000000000,
  "max_backups": 5,
  "max_file_size_bytes": 2097152,
  "max_request_size_bytes": 10485760,
  "disable_newline_normalize": false
}
```

Environment variables (see `docs/server.env.example` and `docs/client.env.example`) override config.

## API overview

- `GET  /api/status`
- `GET  /api/hosts`
- `POST /api/hosts/{host}?backup=1`
- `GET  /api/hosts/{host}?backups=1`
- `GET  /api/hosts/{host}/users`
- `GET  /api/hosts/{host}/users/{user}`
- `POST /api/hosts/{host}/users/{user}/files?upload=1` body `{files:[{path,content}]}` with dry-run support
- `POST /api/hosts/{host}/users/{user}/files?compare=1` body `{files:[{path,sha256}]}`
- `GET  /api/hosts/{host}/users/{user}/files/{path}`
- `DELETE /api/hosts/{host}?confirm=yes` (purge single host)
- `DELETE /api/purge?confirm=YES_ERASE_ALL` (purge all)
- `GET /health`, `GET /ready`

Auth: `X-Token` header or `?token` query.

## Testing & coverage

- Unit and integration tests: `go test ./...`
- CLI e2e tests build a temp binary, start a server, and exercise client commands
- Fuzzing: `FuzzExtractTar` and `FuzzExtractTarMulti` for tar extraction safety
- Coverage profile:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

## CI (GitLab)

- Lint, test with coverage, fuzz stage, build artifact, coverage gate, release placeholder (see `.gitlab-ci.yml`)

## Security notes

- Token is a shared secret; avoid logging it
- For WAN, front with TLS proxy and restrict IPs
- Operations keep safety defaults and dry-run support

## Data layout

```
<data_dir>
  hosts/
    <hostname>/
      root/
      home/
        <user>/
  backups/
    <hostname>/
      <timestamp>.tar.gz
```

## Contributing

- Keep API & CLI parity, share core logic
- Respect config and env var precedence
- Preserve newline normalization behavior
- Add tests where behavior changes

See `copilot-instructions.md` for conventions.
---
