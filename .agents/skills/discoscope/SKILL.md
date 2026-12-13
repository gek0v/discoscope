---
name: discoscope
description: Fast, zero-CGO disk usage analyzer and live process I/O telemetry for AI agents. Use BEFORE running recursive du, find, or Get-ChildItem commands when diagnosing "disk full", "what is taking up space?", "why is the disk or build slow?", or locating heavy node_modules, target, .venv, dist, build, or .git directories. Supports compact JSON CLI (--headless --json --top 20 --io-snapshot 2s) and native MCP stdio tools (scan_disk_usage, find_heavy_dirs, get_process_io).
---

# DiscoScope Agent Skill

Use `discoscope` as your first-line tool for filesystem space analysis and process disk I/O diagnostics. It runs a concurrent Go scanner with hardlink deduplication and emits compact JSON instead of flooding your context window with thousands of lines from `du`, `find`, `ls -R`, or `Get-ChildItem -Recurse`.

## When to Use This Skill

Trigger `discoscope` whenever the user asks:
- *"Disk is full"* / *"El disco está lleno"* / *"I'm running out of space"*
- *"What's taking up so much space?"* / *"¿Qué ocupa tanto?"*
- *"Why is the build or disk so slow right now?"* / *"¿Por qué va lento el build o el disco?"*
- *"Find heavy folders, caches, or `node_modules` / `target` / `.venv` directories"*

**Rule of thumb:** Always prefer `discoscope` (via MCP or `--headless --json`) over recursive shell directory listings that burn thousands of tokens.

## Preferred Workflows

### Option A: Native MCP Server (`discoscope mcp`)

If `discoscope` is configured as an MCP server, call its read-only tools directly:

1. **`scan_disk_usage`**:
   - Parameters: `path` (default `"."`), `top_n` (default `20`), `max_depth` (optional `0` = unlimited), `workers` (default `32`).
   - Returns: `apparent_bytes`, `physical_bytes` (hardlink-deduplicated), `hardlink_saved_bytes`, `total_files`, `total_dirs`, `top_dirs`, `top_files`, and `cache_candidates`.
2. **`find_heavy_dirs`**:
   - Parameters: `path`, `top_n`, `max_depth`, `workers`.
   - Returns: `top_dirs` and `cache_candidates` (`node_modules`, `target`, `.venv`, `venv`, `dist`, `build`, `.next`, `.gradle`, `__pycache__`, `.cache`, `.git`, etc.).
3. **`get_process_io`**:
   - Parameters: `sample_ms` (default `1500`), `top_n` (default `20`).
   - Returns: `os`, `io_telemetry_supported`, and `top_io_processes` (`pid`, `name`, `read_bytes_sec`, `write_bytes_sec`, `read_mb_s`, `write_mb_s`, `percent_io`).

### Option B: Compact JSON CLI (`stdout`)

Run headless summary mode without writing temporary files or launching a web server:

```bash
# Quick space & cache diagnostic on a directory
discoscope --path . --headless --json --top 20

# Full disk + live process I/O diagnostic (recommended for "why is it slow?" or "disk full")
discoscope --path /path/to/inspect --headless --json --top 20 --io-snapshot 2s
```

On Windows PowerShell:

```powershell
discoscope.exe --path C:\Projects --headless --json --top 20 --io-snapshot 2s
```

Notes for CLI parsing:
- `stdout` contains **only** a single compact JSON object (`--json` suppresses banners and sends diagnostics to `stderr`).
- `--io-snapshot <duration>` samples real OS process I/O counters on Windows and Linux. On platforms without a native collector (such as the macOS stub), `io_telemetry_supported` is `false` and `top_io_processes` is `[]` without failing.
- Keep `--top` small (`10`–`20`) to minimize token consumption; increase only if needed.

## Safety Rules (Mandatory)

1. **Read-Only Inspection:** `discoscope` never modifies or deletes files.
2. **Treat `cache_candidates` as Hints Only:** Detected folders such as `node_modules`, `target`, `.venv`, `dist`, `build`, `.next`, `.gradle`, `__pycache__`, `.cache`, or `.git` may contain active dependencies, uncommitted build outputs, or repository history (`.git`).
3. **Always Ask Before Deleting:** Present the exact paths, sizes (`physical_bytes` / `apparent_bytes`), and `kind` to the user and obtain explicit confirmation before running any deletion or cleanup command.
