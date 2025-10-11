
# DotMan

Minimal Go API + CLI to manage and synchronize dotfiles per host/user. Single binary design; API and CLI share core logic.

[![pipeline status](https://img.shields.io/gitlab/pipeline/cj3636/dotman/master?gitlab_url=https://git.tyss.io&style=for-the-badge)](https://git.tyss.io/cj3636/dotman/-/pipelines)
[![coverage](https://img.shields.io/gitlab/coverage/cj3636/dotman/master?gitlab_url=https://git.tyss.io&style=for-the-badge)](https://git.tyss.io/cj3636/dotman/-/commits/master)
[![release](https://img.shields.io/gitlab/v/release/cj3636/dotman?gitlab_url=https://git.tyss.io&style=for-the-badge)](https://git.tyss.io/cj3636/dotman/-/releases)


![License: MIT](https://img.shields.io/badge/License-MIT-green.svg?style=for-the-badge)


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
./dotman serve -config server.yaml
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

DotMan uses **YAML-only encrypted config files**:

- `server.yaml` (encrypted): Located next to the binary. Contains server settings (hostname, port, token, backup interval, max backups, max file/request size).
- `client.yaml` (encrypted): Located in the user's home directory. Contains client settings (server host, token, backup dir, max file/request size).


**Encryption:**
- Linux: configs are encrypted using your system GPG keyring (first secret key fingerprint). No manual key management required.
- Windows: configs are encrypted using DPAPI (machine scope). No keys or passphrases to manage; decrypted transparently on the same machine.

- **Plaintext fallback:**

- By default, if decryption fails, DotMan will attempt to load configs as plaintext YAML. This is useful for development and testing, especially on platforms where encryption is unavailable or not desired.
- You can disable this fallback by setting `config.PlaintextFallback = false` in your code before loading configs. In production, it is recommended to disable plaintext fallback for security.
- By default, if decryption fails, DotMan will attempt to load configs as plaintext YAML. This is useful for development and testing, especially on platforms where encryption is unavailable or not desired.
- You can disable this fallback by setting `config.PlaintextFallback = false` in your code before loading configs. In production, it is recommended to disable plaintext fallback for security.

- Linux: configs are encrypted using your system GPG keyring (first secret key fingerprint). No manual key management required.
- Windows: configs are encrypted using DPAPI (machine scope). No keys or passphrases to manage; decrypted transparently on the same machine.

**Init command:**

- Generate configs and a documented server.env file with:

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

See `copilot-instructions.md` for conventions
