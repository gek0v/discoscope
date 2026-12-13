[English](README.md) | [Español](README.es.md)

# DiscoScope

[![Go Version](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![CI](https://github.com/gek0v/discoscope/actions/workflows/ci.yml/badge.svg)](https://github.com/gek0v/discoscope/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/gek0v/discoscope?display_name=tag)](https://github.com/gek0v/discoscope/releases)
[![Zero-CGO](https://img.shields.io/badge/CGO-disabled-success)](#matriz-de-compatibilidad-y-soporte-por-so)

**DiscoScope** es un analizador de espacio en disco y monitor de operaciones de entrada/salida (I/O) en tiempo real, concebido bajo los principios de **ultraligereza, consumo mínimo de recursos (<50 MB RAM) y nula fricción de despliegue (cero dependencias externas / binario único autosuficiente sin CGO)**.

La herramienta indexa sistemas de archivos a máxima velocidad mediante un motor de escaneo concurrente con pools de workers acotados y deduplicación de hardlinks, expone un servidor HTTP/WebSocket embebido (`//go:embed`) y proyecta la jerarquía de directorios en tres vistas interactivas renderizadas en HTML5 Canvas 2D a 60 FPS (**Bubble Tree Graph**, **Squarified Treemap** y **Sunburst Radial**). Al mismo tiempo, recopila y transmite telemetría periódica del kernel del sistema operativo con el desglose del consumo de E/S por proceso activo.

![Demo de DiscoScope](docs/demo.gif)

---

## Características Principales

- **Velocidad Extrema e Indexación Concurrente:**
  - Pool de workers acotado (32-64 goroutines configurables) con enumeración rápida nativa (`FindFirstFileW`/`FindNextFileW` en Windows; `os.ReadDir` + `Stat_t` en POSIX).
  - **Deduplicación de Hardlinks (POSIX y NTFS):** Rastrea inodos (`Dev`/`Ino`) y `VolumeSerialNumber`/`FileIndex` para no inflar el tamaño físico reportado cuando existen múltiples enlaces duros al mismo archivo.
  - **Clasificación de Reparse Points en Windows:** Distingue entre symlinks, junctions/mount points y placeholders en la nube (OneDrive, etc.).
- **Visualización Interactiva Zero-Bloat (HTML5 2D Canvas a 60 FPS):**
  - Renderizado nativo en Canvas 2D en JavaScript vanilla sin frameworks pesados (sin React, Vue, D3 ni WebGL).
  - **3 Vistas Sincronizadas:**
    - **Bubble Tree Graph:** Grafo circular con física de resortes, radio proporcional a `log10(size)`, gradiente semántico por peso, *lazy loading* por clic (`/api/node?depth=1`), pan, zoom semántico y arrastre de nodos.
    - **Squarified Treemap:** Mapa rectangular jerárquico con niveles de profundidad configurables (`L2`/`L3`/`L4`), filtro de micro-archivos (`> 50 MB`) y *drill-down* directo.
    - **Sunburst Radial:** Partición radial concéntrica con modo `360°` o abanico `180°`, niveles `L2`/`L3`/`L4` y etiquetas dinámicas.
  - **Inspector Contextual Flotante:** Ventana modal arrastrable con el desglose del directorio/archivo, subdirectorios más pesados y acceso rápido para fijar raíz o copiar ruta.
- **Telemetría de I/O en Tiempo Real por Proceso:**
  - Emisión vía WebSocket (`/ws/io-stream`) a 1 Hz con *backpressure* y descarte de clientes lentos.
  - Dashboard lateral reactivo con KPIs de lectura/escritura total y picos, agrupación por ejecutable o vista individual por PID, porcentaje de I/O y filtro de búsqueda en vivo.
- **Exportación Headless y Binario Único Autosuficiente:**
  - Compilación estática pura en Go (`CGO_ENABLED=0`) con frontend web embebido vía `//go:embed`.
  - Modo `--headless` para automatización y CI/CD con exportación a **JSON estructurado** (`--export-json`) y **CSV tabular** (`--export-csv`).
- **Modo para Agentes de IA (`--json`, `discoscope mcp` y `SKILL.md`):**
  - Salida JSON compacta directa a `stdout` (`--json --top 20 --io-snapshot 2s`) con detección en solo lectura de `cache_candidates` (`node_modules`, `target`, `.venv`, etc.).
  - Servidor MCP nativo JSON-RPC 2.0 sobre `stdio` (`discoscope mcp`) y skill oficial incluida en [`.agents/skills/discoscope/SKILL.md`](.agents/skills/discoscope/SKILL.md).

---

## Matriz de Compatibilidad y Soporte por SO

DiscoScope está implementado en Go 100% puro (`CGO_ENABLED=0`), lo que permite una compilación cruzada limpia sin toolchains de C/C++.

| Sistema Operativo | Arquitectura | Escaneo de Disco, Hardlinks, UI Web y Export Headless | Telemetría I/O en Tiempo Real por PID | Mecanismo / Estado |
| :--- | :--- | :---: | :---: | :--- |
| **Windows** | `amd64` (x86_64) | ✅ Soportado | ✅ Soportado | Win32 API (`CreateToolhelp32Snapshot`, `GetProcessIoCounters`) |
| **Linux** | `amd64`, `arm64` | ✅ Soportado | ✅ Soportado | Kernel `procfs` (`/proc/[pid]/io`, `/proc/[pid]/comm`) |
| **macOS (Darwin)** | `arm64`, `amd64` | ✅ Soportado | ⏳ Próximamente (stub) | Escaneo POSIX + UI web + export headless operativos; `collector_darwin.go` devuelve lista vacía mientras se implementa `proc_pidinfo` sin CGO |

> **Nota sobre macOS:** Todas las funciones de análisis de disco (escaneo concurrente, deduplicación de hardlinks, detección de ciclos en symlinks, interfaz web con Bubble Tree / Treemap / Sunburst y exportación `--headless` JSON/CSV) funcionan de forma nativa en macOS. El panel lateral de telemetría I/O por proceso mostrará estado vacío hasta que se implemente el colector nativo `proc_pidinfo`.

---

## Instalación Rápida

### Descarga desde GitHub Releases

Descarga el archivo precompilado correspondiente a tu plataforma desde la página de [Releases](https://github.com/gek0v/discoscope/releases):

#### Linux / macOS (1 comando):
```bash
# Linux amd64 (sustituye linux-amd64 por linux-arm64, darwin-arm64 o darwin-amd64)
curl -fsSL https://github.com/gek0v/discoscope/releases/latest/download/discoscope-linux-amd64.tar.gz | tar -xz && ./discoscope --path .
```

#### Windows (PowerShell):
```powershell
Invoke-WebRequest -Uri "https://github.com/gek0v/discoscope/releases/latest/download/discoscope-windows-amd64.zip" -OutFile "discoscope.zip"
Expand-Archive discoscope.zip -DestinationPath .\discoscope
.\discoscope\discoscope.exe --path C:\
```

### Mediante `go install` (requiere Go 1.25+):
```bash
CGO_ENABLED=0 go install github.com/gek0v/discoscope@latest
```

---

## Uso Rápido

### En Windows:
```cmd
:: Analizar el disco C:\ o la ruta deseada
discoscope.exe --path C:\

:: O ejecutar directamente desde el código fuente
go run . --path C:\Users
```

### En Linux / macOS:
```bash
chmod +x ./discoscope
./discoscope --path /var/log

# O analizar el directorio actual
./discoscope --path .
```

Al iniciar sin `--headless`, DiscoScope abrirá automáticamente el navegador web predeterminado en `http://localhost:8080`.

---

## Parámetros de la Línea de Comandos (CLI Flags)

| Flag | Tipo | Valor por Defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `--path` | `string` | `"."` (directorio actual) | Ruta del sistema de archivos a indexar y analizar inicialmente. |
| `--port` | `int` | `8080` | Puerto TCP en el que escuchará el servidor HTTP y WebSocket embebido. |
| `--workers` | `int` | `32` | Número de goroutines en el pool de trabajadores del escáner concurrente. |
| `--no-browser` | `bool` | `false` | Desactiva el lanzamiento automático del navegador web al iniciar el servicio. |
| `--headless` | `bool` | `false` | Ejecuta el escaneo y exportación sin levantar el servidor web ni abrir navegador. |
| `--json` | `bool` | `false` | Emite un resumen JSON compacto por `stdout` para agentes y scripts (implica `--headless`). |
| `--top` | `int` | `20` | Límite de elementos por lista en modo `--json` (`top_dirs`, `top_files`, `cache_candidates`, `top_io_processes`). |
| `--io-snapshot` | `duration` | `0` | Ventana de muestreo diferencial de I/O por proceso en modo `--json` (ej. `2s`, `3s`). |
| `--export-json` | `string` | `""` | Ruta de salida para exportar el árbol jerárquico completo en JSON. |
| `--export-csv` | `string` | `""` | Ruta de salida para exportar el informe tabular en CSV. |

Subcomando: `discoscope mcp [--workers 32]` inicia el servidor MCP sobre `stdio`.

### Ejemplos de Invocación Avanzada:

```bash
# Servir en puerto alternativo sin abrir navegador automáticamente:
./discoscope --path /home/usuario --port 9090 --no-browser

# Escaneo ultra-rápido en NVMe con 64 trabajadores concurrentes:
./discoscope --path D:\Proyectos --workers 64

# Exportación headless a JSON y CSV para auditorías o pipelines CI/CD:
./discoscope --path /var/log --headless --export-json report.json --export-csv report.csv

# Resumen compacto para agentes en stdout con muestra de I/O de 2 segundos:
./discoscope --path . --headless --json --top 20 --io-snapshot 2s

# Iniciar el servidor MCP nativo sobre stdio:
./discoscope mcp
```

---

## Agentes de IA, Servidor MCP y Skill

Para evitar que los agentes de código consuman miles de tokens ejecutando `du`, `find` o `Get-ChildItem`, DiscoScope ofrece integración directa:

- **CLI JSON Compacto (`--json`):** Emite totales deduplicados, `top_dirs`, `top_files`, `cache_candidates` y `top_io_processes` por `stdout`.
- **Servidor MCP Nativo (`discoscope mcp`):** Expone 3 herramientas de solo lectura sobre JSON-RPC 2.0 `stdio` (`scan_disk_usage`, `find_heavy_dirs`, `get_process_io`).
- **Skill Oficial:** Disponible en [`.agents/skills/discoscope/SKILL.md`](.agents/skills/discoscope/SKILL.md).

Consulta la guía completa de configuración para Antigravity, Claude Code, Cursor, Zed y OpenClaw en [docs/AGENTS.md](docs/AGENTS.md).

---

## Guía de Compilación y Automatización

### Compilación Local Rápida:
```bash
CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o discoscope .
```

### Script de Automatización para Windows (`build.bat`):
```cmd
build.bat           :: Compilar binario local optimizado (discoscope.exe)
build.bat vet       :: Ejecutar análisis estático (go vet)
build.bat test      :: Ejecutar la suite completa de tests con -race
build.bat release   :: Generar binarios multiplataforma en bin/
build.bat clean     :: Limpiar binarios y carpetas generadas
build.bat all       :: Ejecutar clean, vet, test, build y release completo
```

### Makefile para Entornos POSIX / CI/CD:
```bash
make build     # Compilar binario local (CGO_ENABLED=0)
make vet       # Ejecutar go vet ./...
make test      # Ejecutar tests con detección de condiciones de carrera (-race)
make release   # Generar binarios estáticos multi-OS (Linux, macOS, Windows)
make clean     # Limpieza de artefactos
make all       # Flujo completo
```

---

## Pruebas Unitarias y Arquitectura

El proyecto incluye pruebas unitarias y de concurrencia para el escáner, manejo de symlinks/hardlinks, reparse points de Windows, servidor HTTP/WebSocket, exportación JSON/CSV, CLI y colector diferencial de I/O:

```bash
go vet ./...
go test -v -race ./...
```

Para más detalles sobre las decisiones técnicas y evolución del proyecto:
- [ARCHITECTURE.md — Decisiones Arquitectónicas y Pipeline de Datos](ARCHITECTURE.md)
- [ROADMAP.md — Especificación de Ingeniería y Evolución de Arquitectura](ROADMAP.md)
- [DESIGN.md — Especificación de Diseño y UI](DESIGN.md)
