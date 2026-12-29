# Claude Code CLI

Coding agent terminal dari Anthropic. Interactive session default, `-p/--print` untuk output non-interaktif.

## Install & Update

```bash
# Instal global via npm
npm install -g @anthropic-ai/claude-code

# Update (alias: update / upgrade)
claude update

# Cek health instalasi
claude doctor
```

## CLI Flags

```bash
claude                                   # Interactive session
claude "prompt"                          # Prompt sebagai argumen
claude -p "prompt"                       # Print response, exit
claude --print "prompt"                  # Sama dengan -p
claude -c                                # Continue conversation terakhir
claude -r "session-id"                   # Resume session by ID/name

--model <model>                          # 'fable' | 'opus' | 'sonnet' | nama penuh
--effort <level>                         # low | medium | high | xhigh | max
--permission-mode <mode>                 # acceptEdits | auto | bypassPermissions
                                         # | manual | dontAsk | plan
--dangerously-skip-permissions           # Bypass semua permission check
--allowedTools, --allowed-tools <tools>  # "Bash(git *) Edit"
--disallowedTools, --disallowed-tools <tools>
--tools <tools>                          # "" none, "default", atau nama tool
--add-dir <directories...>               # Directory tambahan
--append-system-prompt <prompt>          # Tambah teks ke system prompt
--system-prompt <prompt>                 # Ganti system prompt sesi
--output-format <format>                 # text | json | stream-json (butuh -p)
--input-format <format>                  # text | stream-json (butuh -p)
--max-budget-usd <amount>                # Batas biaya (butuh -p)
--json-schema <schema>                   # Structured output validation (butuh -p)
--agent <agent>                          # Agent untuk sesi ini
--agents <json-or-file>                  # Custom agent definitions
--mcp-config <configs...>                # Load MCP server dari JSON
--settings <file-or-json>                # Settings tambahan
--setting-sources <sources>              # user, project, local
--plugin-dir <path>                      # Plugin lokal untuk sesi ini
--bg, --background                       # Sesi background, print id
--worktree, -w [name]                    # Sesi dalam git worktree
--bare                                   # Minimal mode
--safe-mode                              # Semua customization dimatikan
--verbose                                # Verbose output
-d, --debug [filter]                     # Debug (--debug=hooks,mcp)
-v, --version                            # Versi CLI
-h, --help                               # Bantuan
```

## Subcommands

```bash
claude mcp add <name> <commandOrUrl> [args...]   # Tambah MCP server
claude mcp add-json <name> <json>                # Tambah via JSON string
claude mcp list                                  # Daftar MCP server
claude mcp get <name>                            # Detail satu server
claude mcp remove <name>                         # Hapus server
claude mcp login <name>                          # Auth OAuth (HTTP/SSE)
claude mcp logout <name>                         # Clear kredensial OAuth

claude agents                            # Manage background agents
claude attach <id|name>                  # Buka background session
claude logs <id|name>                    # Output terminal background session
claude stop <id>                         # Stop (alias: kill)
claude rm <id>                           # Hapus dari daftar

claude auth                              # Manage authentication
claude setup-token                       # Long-lived auth token
claude install [target]                  # Install native build
claude update                            # Check & install update
claude doctor                            # Health check
claude plugin                            # Manage plugins
claude purge [path]                      # Hapus data project
claude respawn [id]                      # Restart background session
claude import [source]                   # Import config agent lain
claude ultrareview [target]              # Cloud multi-agent code review
```

## Slash Commands (Interaktif)

```bash
/help        # Bantuan
/clear       # Bersihkan chat
/compact     # Ringkas konteks
/config      # Setting
/model       # Ganti model
/cost        # Penggunaan cost
/context     # Context window
/doctor      # Diagnostik
/init        # Inisialisasi CLAUDE.md
/memory      # Kelola memory
/mcp         # MCP config
/permissions # Permission mode
/resume      # Resume session
/rewind      # Rewind session
/status      # Status session
/usage       # Penggunaan token
/todos       # Todo list
```

## Headless / Scripting

```bash
# Query tunggal, output JSON
claude -p "Buat function sort array di Go" --output-format json

# Pipe output
claude -p "Generate docker-compose.yml" --output-format text | tee docker-compose.yml

# Resume session lalu lanjut
claude -r "session-abc123" -p "Lanjutkan pekerjaan tadi"

# Batasi biaya dan tool
claude -p "Commit perubahan" \
  --allowedTools "Bash(git *)" \
  --max-budget-usd 0.50 \
  --output-format text
```

## Setting Files Locations

```text
~/.claude/settings.json           # Global settings
.claude/settings.json             # Project settings
.claude/settings.local.json       # Local override (gitignored)
~/.claude.json                    # Global config alternatif
~/.claude/skills/                 # Skills
~/.claude/agents/                 # Agents
~/.claude/hooks/                  # Hooks
~/.claude/commands/               # Custom commands
~/.claude/plugins/                # Plugins
```

## Contoh Penggunaan

```bash
# List file di repo
claude -p "List semua file di directory ini" --output-format text

# Commit dengan pesan otomatis
claude -p "Commit: fix bug login page" --allowedTools "Bash(git *)" --output-format text

# Fix error pakai mode bypass (sandbox saja)
claude -p "Fix error di main.go" --dangerously-skip-permissions

# Streaming JSON untuk integrasi
claude -p "Refactor tui.go" --output-format stream-json --verbose
```

## Referensi Cepat

| Tipe | Perintah |
|------|----------|
| Instal | `npm install -g @anthropic-ai/claude-code` |
| Update | `claude update` |
| Mode | `-p/--print` / `-c/--continue` / `-r/--resume` |
| Model | `--model "fable\|opus\|sonnet"` |
| Effort | `--effort "low\|medium\|high\|xhigh\|max"` |
| Permission | `--permission-mode "acceptEdits\|auto\|bypassPermissions\|manual\|dontAsk\|plan"` |
| Tools | `--allowedTools`, `--disallowedTools`, `--tools` |
| Output | `--output-format "text\|json\|stream-json"` |
| Subcommand | `mcp`, `agents`, `auth`, `doctor`, `update`, `install`, `plugin` |
