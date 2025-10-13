# DotMan AI Copilot Instructions

This guide provides conventions and expectations for AI agents contributing to DotMan.
Keep instructions succinct—refer to `README.md` for full feature details.

## Editing Guard-Rails (Must Follow)

When making changes:

1) **Scope & Size**
   - Never modify more than **200 lines** in a single file per edit.
   - If a file exceeds **1,000 lines**, restrict the edit to a **specific function/region**.
   - If the total change would exceed 200 lines, **split it into sequential patches** (part 1/2/3), and stop after each part for me to apply/commit.
   - Use `#editFiles` only with the minimal file set for each step.
   - If the working set would exceed 10 files, **stop and ask me to stage the next batch**.

2) **Unified Diff Format**
   - Always return changes as a **unified diff** with correct `@@` line ranges.
   - Include only the files you actually changed.
   - Do **not** reformat untouched regions.

3) **Patch Sentinels**
   - Wrap the diff in explicit sentinels:

     ```diff
     <<<BEGIN_PATCH
     [unified diff here]
     <<<END_PATCH
     ```

   - If you can’t confidently produce a small, correct diff, **ask to narrow scope** instead.

4) **Atomicity & Safety**
   - Prefer **function-level** edits over file-wide rewrites.
   - For multi-step refactors, **generate a plan first**, then apply **small, verifiable** steps.
   - **Never delete file contents** unless explicitly asked; favor surgical edits.

5) **Tests & Build**
   - After each patch, add/update **minimal tests** for the changed surface.
   - Run `go build ./...` and `go test ./...` and summarize results **briefly**.

## App Overview

1. **API Server**: RESTful API for managing dotfiles, authentication, backups.
2. **CLI Client**: Command-line tool for users to interact with the API.

DotMan has 2 primary features:

DotMan is a self-hosted dotfiles manager with:

- Built-in backup and restore functionality
- Dry-run mode for safe testing of destructive actions
- Configuration via JSON file (preferred over env vars)
- **Minimalism**: Keep dependencies small; prefer stdlib where possible.
- **Portability**: No OS-specific hacks; ensure Linux/macOS/Windows compatibility.

  - Root Go module.
  - `cmd/dotman/` → CLI entrypoint.
- **Concurrency**: Use goroutines only when safe/necessary. Guard with contexts and channels, not sleeps.

---

- **Auth**: Token header/query support only. Do not add heavier schemes unless explicitly planned.
- **Backups**: Must always keep at least one backup. Preserve safety checks when modifying backup logic.
- **Normalization**: Preserve newline normalization behavior. Default is LF unless disabled.
- **Dry-Run Mode**: Required for destructive actions (`upload`, `publish`, `install`, `delete`, purge). Always confirm it works.
- **Data Layout**: All file ops respect `data/hosts/<hostname>/root|home/…` and `data/backups/…`. Never hardcode paths.
- **Config**: Changes must respect both config file (`dotman.json`) and environment variables. Env overrides should follow README docs.

---

## Style & Naming

- **CLI flags**: `--kebab-case`.
- **Env vars**: `DOTMAN_*`.
- **Config keys**: snake_case JSON.
- **Functions**: Go standard (`MixedCase`, no underscores).
- **Files**: keep short, descriptive (`auth.go`, `backup.go`).

---

## Security & Safety

- Never log tokens or secrets.
- Confirm destructive actions (`purge`, `delete`) require explicit confirmation flags.
- Keep defaults safe: refuse oversized uploads, reject unknown users, reject malformed requests.

---

## Extending

When adding features:

1. Update both CLI and API endpoints.
2. Add docs to `README.md`.
3. Keep `copilot-instructions.md` general, only high-level project-specific details. Detailed feature info
   belongs in README.
4. *If Environment Variables or Config Options are Updated*:

    - Ensure examples in `docs/server.env.example` and `docs/client.env.example` are updated.
    - Update launch.sh to maintain parity with server.env.example variables.*

---

## References

- See `README.md` for:

  - Feature matrix
  - Config options
  - API endpoints
  - CLI usage
- See `docs/server.env.example` and `docs/client.env.example` for environment variable coverage.
