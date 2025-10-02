# DotMan

Bare-bones Go API + CLI utility for managing and synchronizing host/user dotfiles (e.g. `.zshrc`, `oh-my-zsh`, `nanorc`, etc.) across servers.

## Features
- File organization: `data/hosts/<hostname>/root/` and `data/hosts/<hostname>/home/<user>/`.
- Configurable managed users (default: `root`, `cjserver`).
- Simple HTTP JSON API (intended for LAN use or protected behind a reverse proxy).
- Optional token header / query (`X-Token:` or `?token=`) for lightweight access control.
- CRUD style endpoints:
  - List hosts/users/files
  - Upload single or multiple files
  - Download individual files
  - Compare local vs server snapshot (by SHA256)
  - Delete paths, purge host, purge everything (with confirmation gates)
  - Backup (tar.gz) + automatic pruning, always keep at least one
  - Restore from selected backup (pre-restore backup taken automatically)
- Periodic automatic backups (interval configurable).
- CLI wrappers for all API actions plus smart `publish` (upload only missing/modified) and `install` (download only missing/modified).
- Local-only backup/restore commands for arbitrary directories.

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
  "backup_interval": 21600000000000,  // 6h in ns (JSON duration as Go `time.Duration` serialized)
  "max_backups": 5
}
```
If you omit the file, defaults are used. You can also set environment variable `DOTMAN_TOKEN`.

### Run Server
```
./dotman serve -config dotman.json
```
Without a token you'll see a warning. Provide `-port` or `-data` to override.

### Health
```
curl http://localhost:8787/health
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

### Smart Publish (only missing / modified)
```
./dotman publish -host myhost -user root -dir ./my-local-dotfiles
```

### Smart Install (only missing / modified downloaded)
```
./dotman install -host myhost -user root -dir ./my-local-dotfiles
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
| /api/hosts | GET | List hosts | |
| /api/hosts/{host}?backup=1 | POST | Create backup | Returns backup name |
| /api/hosts/{host}?backups=1 | GET | List backups | |
| /api/hosts/{host}?confirm=yes | DELETE | Purge single host | Confirmation required |
| /api/purge?confirm=YES_ERASE_ALL | DELETE | Purge all data | High-risk, gated |
| /api/hosts/{host}/users | GET | List users | |
| /api/hosts/{host}/users/{user} | GET | List user files | |
| /api/hosts/{host}/users/{user}/files?upload=1 | POST | Upload files | Body: {"files":[{path,content(base64 skipped here)}]} |
| /api/hosts/{host}/users/{user}/files?compare=1 | POST | Compare | Body: {"files":[{path,sha256}]} |
| /api/hosts/{host}/users/{user}/files/{path...} | GET | Download one file | Binary payload |

Auth: supply `X-Token: <token>` header or `?token=<token>` if a token is configured.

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
