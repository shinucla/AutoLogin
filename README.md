# AutoLogin (WOTLK 3.3.5a)

Small Go program that launches your local **World of Warcraft 3.3.5a** client on Windows, logs into a **private realm** with credentials from `config.json`, enters each configured character, then immediately logs out. Intended for cycling through your own accounts on a home/private server.

Develop on **Linux/WSL**, build a Windows `.exe` with the Makefile, copy `dist/autologin.exe` and `config.json` to Windows, and run there.

## Build (WSL / Linux)

```bash
make windows
```

Output: `dist/autologin.exe` (GOOS=windows, GOARCH=amd64, CGO_ENABLED=0).

Validate config parsing on Linux:

```bash
go test ./...
go run ./cmd/autologin -dry-run -config config.json.example
```

## Configure

Copy the example and edit paths and credentials:

```bash
cp config.json.example config.json
```

| Field | Meaning |
|-------|---------|
| `wow_exe` | Full path to `Wow.exe` on Windows |
| `window_title` | Substring matched against the game window title |
| `ui.change_realm_client_x/y` | Client-area click for **Change Realm** button |
| `timing.after_username_sec` | Pause after username before password (default 2) |
| `timing.after_password_sec` | Pause after password before Change Realm (default 2) |
| `timing.after_change_realm_click_sec` | Pause after Change Realm click (default 5) |
| `timing.after_realm_select_sec` | Pause after double-clicking realm (default 5) |
| `accounts[].servers[].realm_click_x/y` | Double-click position for that realm in the realm list |
| `accounts[].servers[].characters[]` | `name`, `click_x`, `click_y`; optional `logouttime` (seconds after `/logout`+Enter, before `after_logout_sec`); use `[]` to **skip** a realm |

The runner processes: **every account → every server → every character**.

- **Switching accounts:** closes and relaunches `Wow.exe`.
- **Switching servers (realms) on the same account:** stays in the client — Change Realm → double-click next realm → double-click character.
- **Switching characters on the same server:** `/logout` → double-click next character (no realm change).

## Run (Windows)

Build in WSL:

```bash
make windows          # → dist/autologin.exe
make deploy           # also copies to C:\AutoLogin (when /mnt/c exists)
```

Run on Windows from **`C:\AutoLogin`** (not `\\wsl.localhost\...`, which can show a stale exe):

```powershell
cd C:\AutoLogin
.\autologin.exe -version
.\autologin.exe -help
```

WSL path of the built file: `~/projects/wow-lua-addons/AutoLogin/dist/autologin.exe`

Config paths are resolved **next to `autologin.exe`**, not the current directory — so double-clicking the exe works even when Windows starts it from `System32`.

```cmd
cd D:\AutoLogin
autologin.exe -validate
autologin.exe
```

Or double-click **`run.bat`** (validates config, runs, pauses on error).

Dry-run (list targets only):

```cmd
autologin.exe -dry-run
```

### Record click coordinates (`-coord`)

Records mouse positions as **client-area pixels** (relative to the WoW window) and writes `coords.txt` next to the exe.

Requires `config.json` with `wow_exe` and the **first account** username/password (click targets not required).

```cmd
autologin.exe -coord
```

Flow:

1. Launch WoW, type username/password (with configured pauses), then **Enter**.
2. **Change Realm** — 6s countdown → record cursor.
3. **Realm selection** — 3 slots, 6s countdown each.
4. **Character selection** — 10 slots, 6s countdown each.

Copy values from `coords.txt` into `config.json`. WoW is left running when recording finishes.

Optional: `autologin.exe -coord -coord-out D:\AutoLogin\my-coords.txt`

### If it exits immediately

1. Run from **Command Prompt** or use **`run.bat`** so error text stays visible.
2. Confirm **`config.json`** sits in the **same folder** as `autologin.exe`.
3. Run **`autologin.exe -validate`** — common failures:
   - `read config: ...` → missing `config.json`
   - `multiple servers require ui.change_realm_client_x/y` → add `ui` block or use one server per account
   - `wow exe not found` → fix `wow_exe` path (use `\\` backslashes in JSON)

## How automation works

1. Launch `wow_exe` (once per account)
2. Type username → wait 2s → Tab → password → wait 2s → **Enter** → wait (`after_login_submit_sec`)
3. Click **Change Realm** → wait 5s → double-click realm → wait 5s → double-click character
4. Type `/logout` + Enter
5. Next character on same realm: double-click character only
6. Next realm: full step 3 again (Change Realm + realm + character)

WOTLK UI varies by client patch and private-server launcher. If steps do not match your screen, adjust `timing` in `config.json` first. Further customization lives in `internal/wow/client_windows.go`.

## Security

`config.json` holds plaintext passwords. Keep it on your private machine only; do not commit real credentials.

## License

Use at your own risk, only on servers you control.
