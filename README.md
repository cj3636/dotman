
# DotMan

Minimal Go API + CLI to manage and synchronize dotfiles per host/user. Single binary design; API and CLI share core logic. All config and credentials are managed via encrypted YAML files (`server.yaml`, `client.yaml`).

[![pipeline status](https://img.shields.io/gitlab/pipeline/cj3636/dotman/master?gitlab_url=https://git.tyss.io&style=for-the-badge)](https://git.tyss.io/cj3636/dotman/-/pipelines)
[![coverage](https://img.shields.io/gitlab/coverage/cj3636/dotman/master?gitlab_url=https://git.tyss.io&style=for-the-badge)](https://git.tyss.io/cj3636/dotman/-/commits/master)
[![release](https://img.shields.io/gitlab/v/release/cj3636/dotman?gitlab_url=https://git.tyss.io&style=for-the-badge)](https://git.tyss.io/cj3636/dotman/-/releases)

[![Go Report Card](https://goreportcard.com/badge/git.tyss.io/cj3636/dotman?style=for-the-badge)](https://goreportcard.com/report/git.tyss.io/cj3636/dotman)
![License: MIT](https://img.shields.io/badge/License-MIT-green.svg?style=for-the-badge)


## Highlights

- Data layout: `data/hosts/<host>/root|home/<user>/...`, backups in `data/backups/<host>/...`
Token auth via `X-Token` header or `?token` query
All credentials and config are stored in encrypted YAML files:
  - `server.yaml` (server config, encrypted at rest)
  - `client.yaml` (client config, encrypted at rest)
Newline normalization to LF (default; configurable)
Request safety limits (max file/aggregate sizes)
Dry-run flags for destructive actions
Backups: always keep at least one; manual and periodic
Readiness endpoint `/ready` for probes; simple `/health`
Cross-platform (Linux/macOS/Windows CLI)

## Install

Build from source:

```bash
go build ./cmd/dotman
```

## Quick start

Start the server:

```bash
./dotman serve -config server.yaml
```


## Credential management

All client commands use credentials from encrypted `client.yaml` in your home directory. Use the following commands to manage credentials:

```bash
./dotman login -base http://localhost:8787 -token MY_TOKEN   # stores base URL and token in encrypted client.yaml
./dotman auth-info                                          # shows stored base/token (token masked)
./dotman logout                                             # removes stored credentials
./dotman status                                             # queries server status using stored credentials
```

## Usage



### Command usage quick reference

### upload

```sh
dotman upload DIR HOST USER [--dry-run]
# Uploads files from DIR to HOST/USER. Requires all three args.
```

### publish

```sh
dotman publish DIR HOST USER [--dry-run]
# Compares and uploads missing/changed files. Requires all three args.
```

### install

```sh
dotman install DIR HOST USER [--dry-run]
# Downloads files for HOST/USER to DIR. Requires all three args.
```

### compare

```sh
dotman compare DIR HOST USER
# Compares local files to server. Requires all three args.
```

### download

```sh
dotman download DIR HOST USER
# Downloads files for HOST/USER to DIR. Requires all three args.
```

### backup

```sh
dotman backup HOST
# Triggers a backup for HOST.
```

### restore

```sh
dotman restore HOST NAME
# Restores backup NAME for HOST.
```

### delete

```sh
dotman delete HOST [REL] [--purge] [--dry-run]
# Deletes a file (REL) or purges a host. Requires HOST and either REL or --purge.
```

### purge-all

```sh
dotman purge-all -confirm
# Purges all hosts. Requires -confirm flag.
```

### local-backup

```sh
dotman local-backup DIR [OUT] [NAME]
# Creates a local tar backup of DIR.
```

### local-restore

```sh
dotman local-restore FILE DIR
# Restores a local tar backup to DIR.
```

### status

```sh
dotman status
# Queries server status using stored or overridden credentials.
```

Positional-first grammar (preferred):

- upload: `dotman upload <dir> <host> <user> [--dry-run]`
- publish: `dotman publish <dir> <host> <user> [--dry-run]`
- install: `dotman install <dir> <host> <user> [--dry-run]`
- compare: `dotman compare <dir> <host> <user>`
- download: `dotman download <dir> <host> <user>`
- backup: `dotman backup <host>`
- restore: `dotman restore <host> <name>`
- delete: `dotman delete <host> [rel] [--purge] [--dry-run]`
- purge-all: `dotman purge-all -confirm`
- local-backup: `dotman local-backup <dir> [out] [name]`
- local-restore: `dotman local-restore <file> <dir>`

Global flags can be used with any command:

- `--base <url>`: Override server base URL
- `--token <secret>`: Override token
- `--dry-run`: Simulate destructive actions

Legacy per-command flags (`-host`, `-user`, `-dir`, etc.) still work and are used when a positional argument is omitted. These flags are deprecated and will be removed in a future release.

Manage files (positional-first; legacy flags still accepted):

```bash
./dotman upload  ./my-dotfiles myhost root
./dotman publish ./my-dotfiles myhost root
./dotman install ./my-dotfiles myhost root
./dotman compare ./my-dotfiles myhost root
./dotman download ./out myhost root
```

Backups:

```bash
./dotman backup  myhost
./dotman restore myhost 20250101-010203.tar.gz
```

Delete and purge:

```bash
./dotman delete myhost home/cjserver/.zshrc --dry-run
./dotman delete myhost --purge -confirm
./dotman purge-all -confirm
```

Local-only helpers:

```bash
./dotman local-backup  ./my-dotfiles ./backups
./dotman local-restore ./backups/20250101-010203.tar.gz ./my-dotfiles

Global flags and precedence:

- `--base`, `--token`, and `--dry-run` are global flags that can be provided before the command or before positional args. These take precedence over values stored in encrypted `client.yaml`.
- Legacy per-command flags (`-host`, `-user`, `-dir`, etc.) are still accepted but deprecated; they are only used when the corresponding positional argument is not provided.
- Credential resolution order: global flags > legacy flags > encrypted client.yaml.
```


## Config system


DotMan uses **encrypted YAML config files** for all settings and credentials:

- `server.yaml` (encrypted): Located next to the binary. Contains server settings (hostname, port, token, backup interval, max backups, max file/request size).
- `client.yaml` (encrypted): Located in your home directory. Contains client settings (server host, token, backup dir, max file/request size).

**Encryption:**

- **Linux:** Configs are encrypted using your system GPG keyring (first secret key fingerprint). No manual key management required.
- **Windows:** Configs are encrypted using DPAPI (machine scope). No keys or passphrases to manage; decrypted transparently on the same machine.

**Plaintext fallback:**

- By default, if decryption fails, DotMan will attempt to load configs as plaintext YAML. This is useful for development and testing, especially on platforms where encryption is unavailable or not desired.
- You can disable this fallback by setting `config.PlaintextFallback = false` in your code before loading configs. In production, it is recommended to disable plaintext fallback for security.


**Init command:**
Generate encrypted configs and a documented server.env file:

```bash
./dotman init --target all
```

**EOL normalization:**

- All file content is normalized to LF (`\n`) on upload/download, regardless of OS. This is always enforced.


**Example server.yaml:**

```yaml
hostname: "myhost"
port: 8787
token: "CHANGE_ME_TOKEN"
backup_interval: "6h"
max_backups: 5
max_file_size: 2097152
max_request_size: 10485760
```


**Example client.yaml:**

```yaml
server_host: "http://localhost:8787"
token: "CHANGE_ME_TOKEN"
backup_dir: "./backups"
max_file_size: 2097152
max_request_size: 10485760
```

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


Auth: `X-Token` header or `?token` query. All client commands use the token from encrypted `client.yaml` unless overridden by flag.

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

```text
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


See `copilot-instructions.md` for conventions and project-specific guidance.
