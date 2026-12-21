# OpenCode CLI

Open-source coding agent terminal. Policy berbasis allow/deny, bukan `--allowedTools` seperti Claude Code.

## Install & Update

```bash
# Instal via npm (paket: @opencode/cli)
npm install -g @opencode/cli

# Upgrade (alias: update, atau `opencode update`)
opencode upgrade [target]
opencode upgrade --method npm        # curl | npm | pnpm | bun | yarn | vp | brew | winget

# Cek versi
opencode --version
```

## CLI Flags

```bash
opencode <subcommand> [flags] [directory]
opencode                                 # Interactive (start service)

--standalone            # Private server, bukan background service
--server <url>          # Konek ke server URL tertentu
--auto                  # Auto-approve permission yang tidak di-deny
--continue, -c          # Continue session terakhir
--session, -s <id>      # Lanjut/ buat session dengan ID
--prompt, -p <text>     # Prompt untuk dipakai

GLOBAL FLAGS
--help, -h
--version, -v
--wizard
--completions <bash|zsh|fish|powershell|sh|pwsh>
--log-level <all|trace|debug|info|warn|error|fatal|none>
--print-logs
```

## Subcommands

```bash
opencode run [flags] [message...]        # Run dengan pesan
opencode session list                    # Session di project (terbaru dulu)
opencode session delete <id>             # Hapus session + child
opencode session export <id>             # Export JSON
opencode session import <file|url>       # Import JSON
opencode auth list|login|logout|switch   # Integrasi & kredensial
opencode auth export|import              # Backup kredensial
opencode mcp list                        # MCP server + status
opencode mcp add                         # Tambah MCP server
opencode mcp auth <name>                 # OAuth ke remote MCP
opencode mcp logout <name>               # Hapus OAuth credential
opencode models                          # List model tersedia
opencode models --refresh                # Refresh cache model
opencode plugin                          # Manage plugin
opencode debug                           # Troubleshooting tools
opencode api                             # Request ke server yang jalan
opencode stats                           # Usage statistics
opencode mini                            # Minimal interactive interface
opencode service                         # Manage background server
opencode reload                          # Reload config
opencode machine                         # Manage remote machines
opencode pair                            # Link sekali pakai ke browser/app
opencode serve                           # Start v2 API + web server
opencode acp                             # Agent Client Protocol server
opencode uninstall                       # Uninstall (data dipertahankan)
```

## Flags `opencode run`

```bash
opencode run "message"
opencode run -c                          # Continue session terakhir
opencode run -s <id>                     # Session ID (buat kalau belum ada)
opencode run --fork                      # Fork sebelum continue
opencode run -w, --worktree [=name]      # Sesi baru di git worktree
opencode run -m, --model <provider/model#variant>
opencode run --agent <agent>
opencode run --format default|json       # Output format
opencode run -f, --file <path>           # File lampiran
opencode run --title <title>             # Judul session
opencode run --archived                  # Sembunyikan dari list (CI/script)
opencode run --thinking                  # Tampilkan thinking block
opencode run --auto                      # Auto-approve
```

## Headless / Scripting

```bash
# Query tunggal dengan output JSON
opencode run "Buat function sort array di Go" --format json

# Non-interaktif dengan model tertentu
opencode run -m anthropic/claude-sonnet-5-5 "Generate README" --format json

# Pipe output
opencode run "Generate docker-compose.yml" --format default | tee docker-compose.yml

# Continue session di CI (arsipkan dari list)
opencode run -c --archived --auto "Fix lint error"
```

## Config Locations

```text
~/.config/opencode/opencode.json    # Config global (XDG)
<project>/opencode.json             # Config project
~/.local/share/opencode/            # Session & state (XDG)
```

## Contoh Penggunaan

```bash
# Review diff
opencode run "Review diff dan saran perbaikan" --auto

# Generate dokumentasi
opencode run "Generate README.md untuk project ini"

# Cek status MCP server
opencode mcp list

# Lihat model yang tersedia
opencode models

# Upgrade ke versi tertentu
opencode upgrade 2.6.0
```

## Referensi Cepat

| Tipe | Perintah |
|------|----------|
| Instal | `npm install -g @opencode/cli` |
| Upgrade | `opencode upgrade [target]` |
| Mode | `--continue/-c` / `--session/-s` / `--prompt/-p` |
| Model | `-m, --model <provider/model#variant>` |
| Permission | `--auto` (allow/deny via config) |
| Output | `run --format default\|json` |
| Subcommand | `run`, `session`, `auth`, `mcp`, `models`, `plugin`, `serve`, `debug` |
| Completions | `--completions bash\|zsh\|fish\|powershell\|sh\|pwsh` |
