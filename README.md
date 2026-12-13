[English](README.md) | [Español](README.es.md)

# DiscoScope

[![Go Version](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![CI](https://github.com/gek0v/discoscope/actions/workflows/ci.yml/badge.svg)](https://github.com/gek0v/discoscope/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/gek0v/discoscope?display_name=tag)](https://github.com/gek0v/discoscope/releases)
[![License](https://img.shields.io/github/license/gek0v/discoscope)](https://github.com/gek0v/discoscope)

**DiscoScope** is an ultra-lightweight, single-binary disk space analyzer and real-time per-process disk I/O monitor built in pure Go (`CGO_ENABLED=0`).

It indexes directories at SSD/NVMe speed using a bounded worker pool with hardlink deduplication, embeds its zero-dependency web UI via `//go:embed`, and renders your filesystem at **60 FPS** in HTML5 Canvas 2D across three interactive views (**Bubble Tree Graph**, **Squarified Treemap**, and **Radial Sunburst**) alongside a **1 Hz WebSocket live process I/O telemetry** sidebar.

![DiscoScope Demo](docs/demo.gif)

---

## Why DiscoScope?

- **Single Static Binary (< 8 MB), Zero Runtime Dependencies:** Built with `CGO_ENABLED=0` and `-ldflags="-s -w" -trimpath`. Web assets (`HTML/CSS/JS`) are embedded directly inside the executable via `//go:embed`.
- **Ultra-Low Footprint (< 50 MB RAM):** Designed for fast local diagnostics and remote servers alike without Electron, Node.js, or heavy runtimes.
- **60 FPS Zero-Bloat Canvas 2D UI (No Frameworks):** Vanilla JS + Canvas 2D (no React, Vue, D3, or WebGL):
  - **Bubble Tree Graph:** Force-directed circular layout with `log10(size)` node scaling, semantic size coloring (`<500 MB` emerald, `500 MB–5 GB` blue, `5 GB–20 GB` amber, `>20 GB` crimson), spatial hit-testing, pan, semantic zoom, node dragging, and click-to-expand lazy loading (`/api/node?depth=1`).
  - **Squarified Treemap:** Nested proportional rectangles with configurable depth (`L2`/`L3`/`L4`), micro-file filtering (`>50 MB`), and instant drill-down.
  - **Concentric Sunburst:** `360°` full ring or `180°` fan geometry, `L2`/`L3`/`L4` ring depth, toggleable radial labels, and parent-directory ascent.
  - **Floating Contextual Inspector:** Draggable glassmorphism card showing exact size, item counts, heaviest subdirectories, and one-click root focus or path copy.
- **High-Throughput Concurrent Scanner:**
  - Bounded worker pool (`--workers`, default `32`) saturating SSD/NVMe queues without exhausting file descriptors.
  - Platform-native fast directory enumeration (`FindFirstFileW`/`FindNextFileW` on Windows; `os.ReadDir` + `Stat_t` on Linux/macOS).
  - **Hardlink Deduplication (POSIX & NTFS):** Tracks `(Dev, Ino)` on POSIX and `(VolumeSerialNumber, FileIndex)` on NTFS so multi-linked files are not double-counted.
  - **Windows Reparse Point Classification:** Safely distinguishes NTFS symlinks, junctions/mount points, WOF compressed files, and dehydrated cloud placeholders (e.g. OneDrive).
  - **Symlink Cycle Guard:** Prevents infinite loops on cyclic links.
- **Real-Time Per-Process Disk I/O Telemetry:**
  - Streams live read/write rates (`B/s`, `KB/s`, `MB/s`), peak throughput, and `% I/O` share over `WS /ws/io-stream` at `1 Hz` with slow-client backpressure handling.
  - Supports grouping by executable name or viewing individual PIDs, with live search filtering and column sorting.
- **Headless Automation Mode (`--headless`):**
  - Export complete directory trees directly to structured JSON (`--export-json`) or tabular CSV (`--export-csv`) without launching the web server or browser.
- **AI Agent Mode (`--json`, `discoscope mcp`, & `SKILL.md`):**
  - Emit token-efficient compact JSON summaries directly to `stdout` (`--json --top 20 --io-snapshot 2s`) with read-only `cache_candidates` detection (`node_modules`, `target`, `.venv`, etc.).
  - Includes a zero-dependency JSON-RPC 2.0 `stdio` MCP server (`discoscope mcp`) and a ready-to-use agent skill ([`.agents/skills/discoscope/SKILL.md`](.agents/skills/discoscope/SKILL.md)).

---

## OS Support Matrix

DiscoScope is written in 100% pure Go (`CGO_ENABLED=0`) for effortless cross-compilation across platforms:

| Operating System | Architecture | Disk Scan, Hardlink Dedup, Web UI & Headless Export | Real-Time Per-PID I/O Telemetry | Implementation / Notes |
| :--- | :--- | :---: | :---: | :--- |
| **Windows** | `amd64` (x86_64) | ✅ Supported | ✅ Supported | Win32 API (`CreateToolhelp32Snapshot`, `GetProcessIoCounters`) |
| **Linux** | `amd64`, `arm64` | ✅ Supported | ✅ Supported | Kernel `procfs` (`/proc/[pid]/io`, `/proc/[pid]/comm`) |
| **macOS (Darwin)** | `arm64` (Apple Silicon), `amd64` (Intel) | ✅ Supported | ⏳ Coming soon (stub) | Disk scan, hardlink dedup, web UI & headless export fully supported; `internal/telemetry/collector_darwin.go` currently returns an empty slice until CGO-free `proc_pidinfo` collection is implemented |

> **macOS note:** Disk space scanning, Bubble Tree / Treemap / Sunburst visualizations, and `--headless` JSON/CSV exports work natively on both Apple Silicon and Intel Macs. Real-time per-PID I/O telemetry currently operates on Linux and Windows, with macOS support tracked in [ROADMAP.md](ROADMAP.md).

---

## Installation

### Quick Install (Prebuilt Binaries from GitHub Releases)

Download the archive for your OS/architecture from [GitHub Releases](https://github.com/gek0v/discoscope/releases):

#### Linux / macOS (one-liner)
```bash
# Linux amd64 (swap linux-amd64 for linux-arm64, darwin-arm64, or darwin-amd64)
curl -fsSL https://github.com/gek0v/discoscope/releases/latest/download/discoscope-linux-amd64.tar.gz | tar -xz && ./discoscope --path .
```

#### Windows (PowerShell)
```powershell
Invoke-WebRequest -Uri "https://github.com/gek0v/discoscope/releases/latest/download/discoscope-windows-amd64.zip" -OutFile "discoscope.zip"
Expand-Archive discoscope.zip -DestinationPath .\discoscope
.\discoscope\discoscope.exe --path C:\
```

### Install with Go (`Go 1.25+`)
```bash
CGO_ENABLED=0 go install github.com/gek0v/discoscope@latest
```

### Build from Source
```bash
git clone https://github.com/gek0v/discoscope.git
cd discoscope
CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o discoscope .
```

---

## Usage

```bash
# Scan the current directory and open the web UI at http://localhost:8080
./discoscope --path .

# Scan a large directory with 64 concurrent workers on a custom port without auto-opening a browser
./discoscope --path /var/log --port 9090 --workers 64 --no-browser

# Headless CI/server audit: scan and export JSON + CSV without starting the HTTP server
./discoscope --path /srv/data --headless --export-json tree.json --export-csv report.csv

# Agent / script compact summary directly to stdout (top 20 dirs/files/caches + 2s I/O snapshot)
./discoscope --path . --headless --json --top 20 --io-snapshot 2s

# Start the native JSON-RPC 2.0 stdio MCP server for AI agents
./discoscope mcp
```

On Windows:
```cmd
discoscope.exe --path C:\Users
```

### CLI Flags

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `--path` | `string` | `"."` | Target filesystem path to index and analyze. |
| `--port` | `int` | `8080` | TCP port for the embedded HTTP and WebSocket server. |
| `--workers` | `int` | `32` | Number of concurrent scanner worker goroutines. |
| `--no-browser` | `bool` | `false` | Disable automatic default browser launch on startup. |
| `--headless` | `bool` | `false` | Run scan and exports without starting the web server. |
| `--json` | `bool` | `false` | Emit compact agent-friendly JSON summary to `stdout` (implies `--headless`). |
| `--top` | `int` | `20` | Maximum items per list in `--json` mode (`top_dirs`, `top_files`, `cache_candidates`, `top_io_processes`). |
| `--io-snapshot` | `duration` | `0` | Differential process I/O sampling window in `--json` mode (e.g. `2s`, `3s`). |
| `--export-json` | `string` | `""` | Output path for the structured JSON directory tree. |
| `--export-csv` | `string` | `""` | Output path for the tabular CSV report. |

Subcommand: `discoscope mcp [--workers 32]` starts the stdio MCP server.

---

## AI Agents, MCP Server & Skill

Instead of burning thousands of tokens running recursive `du`, `find`, or `Get-ChildItem` commands, AI coding agents (Antigravity, Claude Code, Codex, Cursor, Zed, OpenClaw) can query DiscoScope directly:

- **Compact CLI JSON (`--json`):** Outputs `physical_bytes`, `apparent_bytes`, `hardlink_saved_bytes`, `top_dirs`, `top_files`, `cache_candidates`, and `top_io_processes` directly to `stdout` (logs go to `stderr`).
- **Native MCP Server (`discoscope mcp`):** Exposes 3 read-only tools over JSON-RPC 2.0 `stdio`:
  - `scan_disk_usage` — full compact summary (`top_dirs`, `top_files`, `cache_candidates`)
  - `find_heavy_dirs` — heaviest subdirectories and safe-to-inspect cache candidates
  - `get_process_io` — live differential per-PID read/write throughput snapshot
- **Agent Skill:** Included at [`.agents/skills/discoscope/SKILL.md`](.agents/skills/discoscope/SKILL.md) (automatically discovered by `.agents/skills/`-compatible agents).

For MCP client configs (`mcpServers`, `claude mcp add`, Zed `context_servers`) and JSON schemas, see [docs/AGENTS.md](docs/AGENTS.md).

---

## Architecture Overview

```
┌──────────────────────────────────────────────────────────────────────┐
│  DiscoScope Single Binary (Go 1.25+, CGO_ENABLED=0, //go:embed)      │
├─────────────────────────────────┬────────────────────────────────────┤
│  Concurrent Scanner             │  1 Hz Differential I/O Telemetry   │
│  • Bounded Worker Pool (32-64)  │  • Windows: Win32 ProcessIoCounters│
│  • Fast native dir enumeration  │  • Linux:   /proc/[pid]/io         │
│  • Hardlink & symlink guards    │  • macOS:   stub (planned)         │
│  • Post-order size aggregation  │  • WebSocket Fan-Out Hub           │
├─────────────────────────────────┴────────────────────────────────────┤
│  Embedded HTTP / WebSocket Server (net/http + coder/websocket)       │
│  • GET /api/scan   • GET /api/node?depth=1   • GET /api/stats        │
│  • GET /api/export • WS  /ws/io-stream       • //go:embed web/*      │
└─────────────────────────────────┬────────────────────────────────────┘
                                  │
                                  ▼
┌──────────────────────────────────────────────────────────────────────┐
│  Zero-Bloat Frontend (Vanilla JS + HTML5 Canvas 2D @ 60 FPS)         │
│  • Bubble Tree Graph   • Squarified Treemap   • Radial Sunburst      │
└──────────────────────────────────────────────────────────────────────┘
```

For deep-dive architectural decisions and upcoming milestones:
- [ARCHITECTURE.md](ARCHITECTURE.md) — Architecture Decision Records & data pipeline
- [ROADMAP.md](ROADMAP.md) — Engineering roadmap (macOS `proc_pidinfo`, live FS watching, eBPF/ETW, TUI)
- [DESIGN.md](DESIGN.md) — UI & design system specification

---

## Development, Testing & Cross-Compilation

Run static analysis and the test suite (with `-race` on POSIX / MinGW):

```bash
go vet ./...
go test -v -race ./...
```

Build scripts are provided for both POSIX and Windows:

```bash
# POSIX / macOS / Linux
make test
make build
make release   # Cross-compiles all 5 targets into bin/
```

```cmd
:: Windows
build.bat test
build.bat
build.bat release
```
