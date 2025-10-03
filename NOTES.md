Implemented persistent CLI authentication.
What’s done:
Added login/logout/auth-info commands to cmd/dotman/main.go.
Credentials (base URL + optional token) are stored in a JSON file at the OS user config directory:
Linux/macOS: ~/.config/dotman/auth.json
Windows: %AppData%\dotman\auth.json
Automatic resolution precedence for every command now is:
Explicit flags: -base and -token
Environment var: DOTMAN_TOKEN (token only)
Stored credentials (auth.json)
Default base: http://localhost:8787
Updated README with full instructions.
Build and tests succeed (no failing tests; only storage package has tests and they pass).
Git commit created: feat(cli): add persistent login/logout/auth-info commands with stored base URL & token; update
README with auth docs
How to use it now:
Start server (with or without token): ./dotman serve -config dotman.json
Store credentials locally: ./dotman login -base http://myhost:8787 -token my-secret-token (If you omit -token you’ll be
prompted; you can leave it blank if server has no token.)
Check stored creds (token masked): ./dotman auth-info
Run any command (no need to pass -token/-base each time): ./dotman status ./dotman list ./dotman upload -host myhost
-user root -dir ./dotfiles
Remove stored credentials: ./dotman logout
Security notes:
Token is stored in plain text (0600 perms). For stronger security you’d need encryption or OS keyring integration (
future enhancement).
If the server rotates its token, just re-run login.
If you run a command with a different -base explicitly, that takes precedence for that invocation only unless you login
again.
Dry run support (unchanged but now benefits from stored auth):
upload / publish / install: add -dry-run
delete: add -dry-run
If you need to script against multiple servers:
Either keep separate wrapper scripts that call with explicit -base/-token
Or swap credentials by calling login before a batch of commands.
Next possible enhancements (optional future work):
Add command to switch between named profiles (multiple auth.json entries).
Encrypt token (e.g., using age or OS keyring).
Add logout --all (if profiles implemented).
Let me know if you’d like profiles, encryption, or token auto-refresh next.
