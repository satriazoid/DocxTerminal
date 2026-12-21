# Hermes Agent CLI

AI assistant dengan tool-calling dari Nous Research. Python-based, bukan Go. Mode one-shot `-z/--oneshot`, bukan `--print`.

## Install & Update

```bash
# Install via git (default) — cek install method
hermes --version          # tampilkan versi, Python, install method

# Update ke versi terbaru
hermes update

# Setup wizard interaktif
hermes setup

# Cek health config dan dependency
hermes doctor
```

## CLI Flags

```bash
hermes                          # Interactive chat
hermes chat -q "Hello"          # Single query + exit
hermes -z "prompt"              # One-shot: hanya final text ke stdout
hermes -c [name]                # Resume session terakhir / by name
hermes -r <session-id>          # Resume by ID, atau 'latest'
hermes --in <dir>               # cd ke DIR sebelum start/resume

-z, --oneshot <prompt>          # Script/pipe mode, approvals auto-bypass
--usage-file <path>             # JSON usage report (oneshot only)
-m, --model <model>             # mis. anthropic/claude-sonnet-4.6
--provider <provider>           # openrouter | anthropic | ...
--reasoning <level>             # none|minimal|low|medium|high|xhigh|max|ultra
-t, --toolsets <toolsets>       # Comma-separated
-s, --skills <skills>           # Preload skill (repeat atau comma)
--worktree, -w                  # Isolated git worktree
--yolo                          # Bypass semua approval bahaya
--accept-hooks                  # Auto-approve shell hooks baru
--checkpoints                   # Checkpoint filesystem sebelum operasi destruktif
--ignore-user-config            # Pakai built-in default
--ignore-rules                  # Skip AGENTS.md, SOUL.md, .cursorrules, memory
--safe-mode                     # Semua customization off
--tui                           # TUI modern (bukan REPL klasik)
--native                        # Native scrollback, mouse tracking off
--cli                           # Paksa REPL prompt_toolkit
--dev                           # Jalankan TypeScript source via tsx
-V, --version
-h, --help
```

## Flags `hermes chat`

```bash
hermes chat -q "query"                 # Query; di TTY seed interactive, di pipe exit
hermes chat --query-file <path>        # Query dari file ('-' = stdin)
hermes chat --oneshot                  # Answer lalu exit
hermes chat --image <path>             # Attach image ke satu query
hermes chat --format text|stream-json  # Output format
hermes chat --max-turns <n>            # Batas turn
hermes chat --run-budget <seconds>     # Batas waktu run
hermes chat -Q                         # Quiet (implies oneshot)
hermes chat -v                         # Verbose
```

## Subcommands

```bash
hermes model                    # Pilih provider + model default
hermes fallback [list|add|remove|check]
hermes config show|edit|get|set|unset|path|env-path|check|migrate
hermes mcp add|remove|list|test|configure|login|reauth|catalog|install
hermes sessions list|export|delete|prune|archive|rename|stats|browse|import
hermes auth add|list|remove|reset|priority|refresh
hermes logout                   # Clear auth provider
hermes status                   # Status semua komponen
hermes logs [--since 1h] [-f]   # View/filter log
hermes skills                   # Search/install/manage skill
hermes plugins                  # Manage plugin
hermes hooks                    # Inspect shell hooks
hermes tools                    # Tool per platform
hermes memory                   # External memory provider
hermes project                  # Named multi-folder workspace
hermes gateway install|start|stop|status
hermes dashboard [--stop|--status]
hermes serve                    # Backend headless
hermes doctor                   # Check config & dependency
hermes verify                   # Detect run recipe + smoke test
hermes security                 # Supply-chain audit (OSV.dev)
hermes update
hermes uninstall
hermes profile                  # Multiple isolated instance
hermes completion bash|zsh|fish
```

## Headless / Scripting

```bash
# One-shot, hanya final text
hermes -z "Buat function sort array di Go"

# One-shot + usage report
hermes -z "Generate docker-compose.yml" --usage-file usage.json

# Pipe ke file
hermes -z "Generate README.md untuk project ini" > README.md

# Query dari stdin (aman untuk teks arbitrer)
hermes chat --query-file - --oneshot < prompt.txt

# Streaming JSON
hermes chat -q "Refactor main.go" --format stream-json
```

## Config Locations

```text
~/.hermes/config.yaml            # Config utama (Windows: %LOCALAPPDATA%\hermes)
~/.hermes/.env                   # Credential (tetap dibaca walau --ignore-user-config)
~/.hermes/skills/                # Skills
~/.hermes/plugins/               # Plugins
~/.hermes/checkpoints/           # Filesystem checkpoint
~/.hermes/state.db               # Session store (SQLite)
```

## Contoh Penggunaan

```bash
# Resume session lalu lanjut
hermes -c "my project" -z "Lanjutkan pekerjaan tadi"

# Resume session tertentu di directory lain
hermes --tui --resume latest --in ./dir

# Review diff dengan bypass approval (hati-hati)
hermes --yolo -z "Review diff dan fix error"

# Lihat status komponen
hermes status

# Lihat log 1 jam terakhir
hermes logs --since 1h

# Install MCP dari katalog
hermes mcp install deepwiki
```

## Referensi Cepat

| Tipe | Perintah |
|------|----------|
| Update | `hermes update` |
| Setup | `hermes setup` |
| Mode | `-z/--oneshot` / `-c/--continue` / `-r/--resume` |
| Model | `-m, --model <provider/model>` |
| Reasoning | `--reasoning "none\|low\|medium\|high\|max\|ultra"` |
| Toolset | `-t, --toolsets` |
| Skills | `-s, --skills` |
| Approval | `--yolo` / `--checkpoints` |
| Output | `chat --format text\|stream-json` |
| Subcommand | `chat`, `model`, `config`, `mcp`, `sessions`, `auth`, `skills`, `plugins`, `update` |
