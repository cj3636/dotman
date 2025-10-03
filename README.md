# DotMan

Bare-bones Go API + CLI utility for managing and synchronizing host/user dotfiles (e.g. `.zshrc`, `oh-my-zsh`, `nanorc`, etc.) across servers.

## Features
- File organization: `data/hosts/<hostname>/root/` and `data/hosts/<hostname>/home/<user>/`.
- Configurable managed users (default: `root`, `cjserver`).
- Simple HTTP JSON API (intended for LAN use or protected behind a reverse proxy).
- Optional token header / query (`X-Token:` or `?token=`) for lightweight access control.
- Status endpoint `/api/status` gives health, uptime, counts, memory & config snapshot.
- CRUD style endpoints:
  - List hosts/users/files
  - Upload single or multiple files (newline normalization & size limits enforced)
  - Download individual files
  - Compare local vs server snapshot (by SHA256)
  - Delete paths, purge host, purge everything (with confirmation gates & dry-run)
  - Backup (tar.gz) + automatic pruning, always keep at least one
  - Restore backups
- Periodic automatic backups (interval configurable).
- Safety limits: per-file size (`max_file_size_bytes`), per-request aggregate size (`max_request_size_bytes`).
- Newline normalization (CRLF / CR -> LF) for all text files (disable via `DOTMAN_DISABLE_NEWLINE_NORMALIZE=true`).
- CLI wrappers for all API actions plus smart `publish` (upload only missing/modified) and `install` (download only missing/modified).
- Dry-run mode for `upload`, `publish`, `install`, and `delete`.
- Local-only backup/restore commands for arbitrary directories.
- Self-contained `launch.sh` script for Ubuntu deployment.
- Persistent CLI authentication (login/logout commands, stored in user config dir).

## CLI Authentication
A lightweight shared token (if configured on the server) can be stored locally so you don't need to pass `-token` each time.

Commands:
```
# Store credentials (token optional; you'll be prompted if omitted)
./dotman login -base http://myhost:8787 -token my-secret-token

# Show masked stored credentials
./dotman auth-info

# Remove stored credentials
./dotman logout
```
Storage location:
- Linux/macOS: `~/.config/dotman/auth.json`
- Windows: `%AppData%/dotman/auth.json` (resolved via `os.UserConfigDir()`)

Precedence when resolving base URL & token for commands:
1. Explicit command flags `-base`, `-token`
2. Environment variable `DOTMAN_TOKEN` (for token only)
3. Stored credentials from `auth.json`
4. Default base `http://localhost:8787`

If you change servers, re-run `login` with the new `-base` (and optionally new token). If the server runs without a token, you can still store just the base URL; token may be empty.

Security notes:
- Token is stored in plain JSON (permissions 0600). For higher security, consider file system encryption or using a stronger auth scheme (future enhancement).
- Avoid committing `auth.json` to version control.

## Quick Start

### Build
```
go build ./cmd/dotman
```

### Sample Config (`dotman.json`)
```json
{
  "data_dir": "data",
  "port": 8787,
  "host_users": ["root", "cjserver"],
  "include_patterns": [".zshrc", ".nanorc", ".zprofile", ".zlogin", ".zlogout", ".oh-my-zsh"],
  "token": "changeme-token-or-empty",
  "backup_interval": 21600000000000,
  "max_backups": 5,
  "max_file_size_bytes": 2097152,
  "max_request_size_bytes": 10485760,
  "disable_newline_normalize": false
}
```
If you omit the file, defaults are used. You can also set environment variables (see `docs/server.env.example`).

### Run Server (config file)
```
./dotman serve -config dotman.json
```
### Run Server (environment only, via script)
```
chmod +x launch.sh
./launch.sh
```

### Login + Status
```
./dotman login -base http://localhost:8787 -token mytoken
./dotman status
```
(After login the `status` command discovers stored base+token automatically.)

### Status / Health
```
curl http://localhost:8787/health
curl http://localhost:8787/api/status | jq
./dotman status
```

### List Hosts / Users / Files
```
./dotman list
./dotman list -host myhost
./dotman list -host myhost -user root
```

### Upload (all files from local dir)
```
./dotman upload -host myhost -user root -dir ./my-local-dotfiles
```
Dry run:
```
./dotman upload -host myhost -user root -dir ./my-local-dotfiles -dry-run
```

### Smart Publish (only missing / modified)
```
./dotman publish -host myhost -user root -dir ./my-local-dotfiles
./dotman publish -host myhost -user root -dir ./my-local-dotfiles -dry-run
```

### Smart Install (only missing / modified downloaded)
```
./dotman install -host myhost -user root -dir ./my-local-dotfiles
./dotman install -host myhost -user root -dir ./my-local-dotfiles -dry-run
```

### Compare Only
```
./dotman compare -host myhost -user root -dir ./my-local-dotfiles
```

### Backup & Restore
```
./dotman backup -host myhost
./dotman restore -host myhost -name 20250101-010203.tar.gz
```
List backups via:
```
curl -H "X-Token: <token>" http://localhost:8787/api/hosts/myhost?backups=1
```

### Delete / Purge
```
./dotman delete -host myhost -rel root/.zshrc
./dotman delete -host myhost -rel root/.zshrc -dry-run
./dotman delete -host myhost --purge    # removes host after confirmation flag
./dotman purge-all -confirm             # nukes everything (requires confirm)
```

### Local (Offline) Backup / Restore (no server required)
```
./dotman local-backup -dir ~/.config/zsh -out backups
./dotman local-restore -file backups/20250101-010203.tar.gz -dir ~/.config/zsh
```

## API Overview (Selected)
| Endpoint | Method | Description | Notes |
|----------|--------|-------------|-------|
| /api/status | GET | Status summary (uptime, counts, limits) | Useful for monitoring |
| /api/hosts | GET | List hosts | |
| /api/hosts/{host}?backup=1 | POST | Create backup | Returns backup name |
| /api/hosts/{host}?backups=1 | GET | List backups | |
| /api/hosts/{host}?confirm=yes | DELETE | Purge single host | Confirmation required |
| /api/purge?confirm=YES_ERASE_ALL | DELETE | Purge all data | High-risk, gated |
| /api/hosts/{host}/users | GET | List users | |
| /api/hosts/{host}/users/{user} | GET | List user files | |
| /api/hosts/{host}/users/{user}/files?upload=1 | POST | Upload files | Body: {"files":[{path,content}]} (raw bytes) |
| /api/hosts/{host}/users/{user}/files?compare=1 | POST | Compare | Body: {"files":[{path,sha256}]} |
| /api/hosts/{host}/users/{user}/files/{path...} | GET | Download one file | Binary payload |

Auth: supply `X-Token: <token>` header or `?token=<token>` if a token is configured.

## Newline Normalization
All uploaded text files have Windows (CRLF) or legacy (CR) endings converted to LF before storage (unless disabled). Binary detection uses a simple NUL-byte heuristic to avoid corrupting binary content.

## Safety Limits
- Per-file size (`max_file_size_bytes` / `DOTMAN_MAX_FILE_MB`).
- Aggregate upload request size (`max_request_size_bytes` / `DOTMAN_MAX_REQUEST_MB`).
- Dry-run query param (`dry_run=1`) or CLI `-dry-run` flag avoids mutations.

## Data Layout
```
<data_dir>
  hosts/
    <hostname>/
      root/
        .zshrc
      home/
        cjserver/
          .zshrc
  backups/
    <hostname>/
      20250101-010203.tar.gz
```

## Backups
- Rolling tar.gz archives under `data/backups/<host>/`.
- Always at least one kept.
- Automatic periodic backups via ticker (server-side) + manual trigger.
- Pre-restore backup taken automatically (best effort).

## Environment Variables (Server)
See `docs/server.env.example` for the full list (port, users, include patterns, token, backup interval, size limits, newline normalization toggle).

## Security Notes
- Token is a simple shared secret; for WAN exposure proxy behind Nginx/Caddy and add TLS + IP restrictions.
- No per-user ACL or encryption implemented (future work: mTLS, per-file signatures, etc.).

## Extending / Ideas
- Streaming tar (bulk) download & upload endpoints.
- Optional git backend or MariaDB metadata index.
- File ignore/allow patterns on server side.
- Compression algorithm toggle (zstd, lz4).
- Integrity manifest signing (age / minisign).

## Development
Run tests:
```
go test ./...
```

## Disclaimer
This is intentionally minimal and not hardened. Use caution before exposing publicly.
