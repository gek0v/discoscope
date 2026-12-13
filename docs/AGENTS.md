# DiscoScope para Agentes de IA (CLI JSON, MCP y Skill)

DiscoScope incluye soporte de primera clase para agentes de IA (Antigravity, Claude Code, Codex, Cursor, Zed, OpenClaw) manteniendo su arquitectura **100% Go puro (`CGO_ENABLED=0`)** y un binario único ligero sin dependencias externas.

---

## 1. Modo CLI Compacto para Agentes (`--json`, `--top`, `--io-snapshot`)

En lugar de ejecutar comandos recursivos verbosos (`du`, `find`, `Get-ChildItem -Recurse`) que consumen miles de tokens o generan archivos temporales, los agentes pueden consumir un resumen JSON compacto directamente por `stdout`.

### Flags Disponibles

| Flag | Tipo | Defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `--json` | `bool` | `false` | Emite un resumen JSON compacto por `stdout` (implica modo headless; logs y avisos van a `stderr`). |
| `--top` | `int` | `20` | Número máximo de elementos en `top_dirs`, `top_files`, `cache_candidates` y `top_io_processes`. |
| `--io-snapshot` | `duration` | `0` | Ventana de muestreo diferencial de I/O por proceso (ej. `2s`, `3s`). |
| `--headless` | `bool` | `false` | Ejecuta escaneo sin iniciar servidor HTTP ni abrir navegador. |
| `--path` | `string` | `"."` | Ruta del sistema de archivos a analizar. |
| `--workers` | `int` | `32` | Número de workers concurrentes del escáner. |

> Se mantiene retrocompatibilidad total con `--headless`, `--export-json <ruta>` y `--export-csv <ruta>`.

### Ejemplos de Uso

```bash
# Resumen rápido de espacio y candidatos de caché en el directorio actual
discoscope --path . --headless --json --top 20

# Diagnóstico completo de disco + I/O en vivo durante 2 segundos
discoscope --path /var/log --headless --json --top 15 --io-snapshot 2s
```

### Estructura de la Salida JSON

```json
{
  "root_path": "/workspace/my-app",
  "apparent_bytes": 1845493760,
  "physical_bytes": 1610612736,
  "hardlink_saved_bytes": 234881024,
  "total_files": 42310,
  "total_dirs": 4812,
  "scan_duration_ms": 184,
  "top_dirs": [
    {
      "path": "/workspace/my-app/node_modules",
      "name": "node_modules",
      "physical_bytes": 912345600,
      "apparent_bytes": 1147226624,
      "percent": 56.65,
      "file_count": 31200,
      "dir_count": 3900
    }
  ],
  "top_files": [
    {
      "path": "/workspace/my-app/dist/bundle.js.map",
      "name": "bundle.js.map",
      "physical_bytes": 45120000,
      "apparent_bytes": 45120000,
      "percent": 2.8
    }
  ],
  "cache_candidates": [
    {
      "path": "/workspace/my-app/node_modules",
      "name": "node_modules",
      "kind": "dependencies",
      "physical_bytes": 912345600,
      "apparent_bytes": 1147226624,
      "percent": 56.65,
      "file_count": 31200
    }
  ],
  "io_telemetry_supported": true,
  "io_sample_duration_ms": 2001,
  "top_io_processes": [
    {
      "pid": 18420,
      "name": "node",
      "read_bytes_sec": 1048576,
      "write_bytes_sec": 4194304,
      "read_mb_s": 1.0,
      "write_mb_s": 4.0,
      "total_read_bytes": 125829120,
      "total_write_bytes": 524288000,
      "percent_io": 82.4
    }
  ]
}
```

### Notas de Plataforma y Seguridad

- **Telemetría I/O:** En Windows y Linux la telemetría por proceso es nativa (`io_telemetry_supported: true`). En plataformas sin colector nativo (como el stub actual de macOS en `collector_darwin.go`), `--io-snapshot` devuelve `"io_telemetry_supported": false` y `"top_io_processes": []` sin fallar.
- **Deduplicación de hardlinks:** `physical_bytes` refleja el consumo real deduplicando hardlinks; `apparent_bytes` conserva la suma nominal.
- **`cache_candidates` de solo lectura:** Detecta directorios habituales (`node_modules`, `target`, `.venv`, `venv`, `dist`, `build`, `.next`, `.gradle`, `__pycache__`, `.cache`, `.git`, etc.) sin borrar nunca nada.

---

## 2. Servidor MCP Nativo (`discoscope mcp`)

DiscoScope expone un servidor **MCP (Model Context Protocol) JSON-RPC 2.0 sobre `stdio`** sin dependencias externas ni CGO.

```bash
discoscope mcp [--workers 32]
```

### Herramientas Expuestas (Read-Only)

1. **`scan_disk_usage`**
   - Argumentos: `path` (string, defecto `"."`), `top_n` (int `1..200`, defecto `20`), `max_depth` (int `>= 0`, defecto `0` = sin límite), `workers` (int `1..128`, defecto `32`).
   - Devuelve totales (`apparent_bytes`, `physical_bytes`, `total_files`, `total_dirs`, `scan_duration_ms`), `top_dirs`, `top_files` y `cache_candidates`.
2. **`find_heavy_dirs`**
   - Argumentos: `path`, `top_n`, `max_depth`, `workers`.
   - Devuelve `top_dirs` y `cache_candidates` dentro de `path`.
3. **`get_process_io`**
   - Argumentos: `sample_ms` (int `50..30000`, defecto `1500`), `top_n` (int `1..200`, defecto `20`).
   - Devuelve `os`, `io_telemetry_supported`, `sample_duration_ms` y `top_io_processes`.

---

## 3. Configuración en Clientes MCP

> Sustituye `/ruta/absoluta/a/discoscope` (o `C:\\ruta\\a\\discoscope.exe` en Windows) por la ubicación del binario compilado, o usa `discoscope` si está en tu `PATH`.

### Antigravity / Claude Desktop / Cursor (`mcpServers` JSON)

En Antigravity (`~/.gemini/antigravity/mcp_config.json`), Claude Desktop (`claude_desktop_config.json`) o Cursor (`.cursor/mcp.json`):

```json
{
  "mcpServers": {
    "discoscope": {
      "command": "discoscope",
      "args": ["mcp"]
    }
  }
}
```

### Claude Code (`claude mcp add`)

```bash
claude mcp add --transport stdio discoscope -- discoscope mcp
```

### Zed (`settings.json`)

```json
{
  "context_servers": {
    "discoscope": {
      "command": "discoscope",
      "args": ["mcp"]
    }
  }
}
```

### OpenClaw / Clientes JSON-RPC stdio Genéricos

Configura el comando `discoscope` con argumentos `["mcp"]` usando transporte `stdio` (mensajes JSON-RPC 2.0 delimitados por salto de línea; logs emitidos únicamente a `stderr`).

---

## 4. Instalación y Uso de la Skill (`SKILL.md`)

El repositorio incluye la skill oficial lista para usar en:

- [`.agents/skills/discoscope/SKILL.md`](../.agents/skills/discoscope/SKILL.md)

### Cómo habilitarla

- **Nivel de proyecto (automático):** Los agentes compatibles con `.agents/skills/` (Antigravity, Codex, OpenClaw, etc.) detectan automáticamente `.agents/skills/discoscope/SKILL.md` al abrir este repositorio.
- **Nivel global de usuario:** Copia la carpeta `.agents/skills/discoscope` a tu directorio global de skills:
  - Antigravity / Codex: `~/.agents/skills/discoscope/` (o `%USERPROFILE%\.agents\skills\discoscope\`)
  - Claude Code: `~/.claude/skills/discoscope/`

La skill instruye al agente para diagnosticar problemas de espacio y cuello de botella I/O usando `discoscope` antes de ejecutar recorridos recursivos costosos, y exige pedir confirmación explícita antes de borrar cualquier directorio listado en `cache_candidates`.
