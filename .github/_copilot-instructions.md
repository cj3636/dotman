# `copilot-instructions.md`

# DotMan AI Copilot Instructions

This guide provides conventions and expectations for AI agents contributing to DotMan.
Keep instructions succinct—refer to `README.md` for full feature details.

---

## Code Philosophy

* **Clarity over cleverness**: Prioritize readable, maintainable Go code over micro-optimizations.
* **Consistency**: Match existing structure and naming conventions.
* **Minimalism**: Keep dependencies small; prefer stdlib where possible.
* **Portability**: No OS-specific hacks; ensure Linux/macOS/Windows compatibility.

---

## Go-Specific Guidelines

* **Modules & Layout**:

  * Root Go module.
  * `cmd/dotman/` → CLI entrypoint.
  * `internal/` or `pkg/` → core logic reusable by API & CLI.
  * Keep helpers isolated in `util.go` only if broadly applicable.
* **Error Handling**: Always return and check errors. Use `fmt.Errorf("context: %w", err)` for wrapping.
* **Logging**: Use `log` or a minimal structured logger; avoid fmt.Printf for runtime logs.
* **Testing**: Add unit tests with `go test ./...`. Table-driven tests preferred.
* **Concurrency**: Use goroutines only when safe/necessary. Guard with contexts and channels, not sleeps.

---

## Project-Specific Guidelines

* **API & CLI Parity**: Every server action should have a CLI wrapper. Avoid duplicating logic; share core functions.
* **Auth**: Token header/query support only. Do not add heavier schemes unless explicitly planned.
* **Backups**: Must always keep at least one backup. Preserve safety checks when modifying backup logic.
* **Normalization**: Preserve newline normalization behavior. Default is LF unless disabled.
* **Dry-Run Mode**: Required for destructive actions (`upload`, `publish`, `install`, `delete`, purge). Always confirm it works.
* **Data Layout**: All file ops respect `data/hosts/<hostname>/root|home/…` and `data/backups/…`. Never hardcode paths.
* **Config**: Changes must respect both config file (`dotman.json`) and environment variables. Env overrides should follow README docs.

---

## Style & Naming

* **CLI flags**: `--kebab-case`.
* **Env vars**: `DOTMAN_*`.
* **Config keys**: snake_case JSON.
* **Functions**: Go standard (`MixedCase`, no underscores).
* **Files**: keep short, descriptive (`auth.go`, `backup.go`).

---

## Security & Safety

* Never log tokens or secrets.
* Confirm destructive actions (`purge`, `delete`) require explicit confirmation flags.
* Keep defaults safe: refuse oversized uploads, reject unknown users, reject malformed requests.

---

## Extending

When adding features:

1. Update both CLI and API endpoints.
2. Add docs to `README.md`.
3. Keep `copilot-instructions.md` general; project-specific detail belongs in README.
4. *If Environment Variables or Config Options are Updated*:

    - Ensure examples in `docs/server.env.example` and `docs/client.env.example` are updated. 
    - Update launch.sh to maintain parity with server.env.example variables.*

---

## References

* See `README.md` for:

  * Feature matrix
  * Config options
  * API endpoints
  * CLI usage
* See `docs/server.env.example` and `docs/client.env.example` for environment variable coverage.
