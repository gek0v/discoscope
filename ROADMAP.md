# Roadmap Técnico de DiscoScope — Especificación de Ingeniería y Evolución de Arquitectura

## 1. Declaración de Misión y Filosofía Arquitectónica

DiscoScope es un analizador de espacio en disco y motor de observabilidad de entrada/salida (I/O) en tiempo real concebido para ofrecer telemetría profunda con **nula fricción de despliegue**. A diferencia de herramientas tradicionales de visualización de disco o suites de monitorización pesadas basadas en agentes, DiscoScope opera bajo directrices de diseño innegociables:

1. **Zero-CGO (`CGO_ENABLED=0`):** Compilación 100% Go puro. No depende de toolchains de C/C++, ni de `glibc`/`musl` dinámico. El acceso a llamadas del sistema o interfaces de kernel se realiza mediante paquetes estándar (`syscall`, `golang.org/x/sys/windows`, `golang.org/x/sys/unix`) o manipulación de pseudo-sistemas de archivos (`/proc`, `/sys`).
2. **Zero-Bloat Frontend:** Frontend autónomo embebido vía `//go:embed`. Prohibido el uso de frameworks SPA pesados (React, Angular, Vue), empaquetadores complejos o librerías gráficas invasivas (D3, Three.js, WebGL). El renderizado visual descansa exclusivamente en **HTML5 Canvas 2D acelerado por hardware, SVG inline matemático y Vanilla JS**.
3. **Presupuesto Estricto de Recursos (Resource Budgets):**
   - **Binario final estático:** $\le 15\text{ MB}$ con flags de stripping (`-ldflags="-s -w" -trimpath`).
   - **Memoria RAM en reposo:** $\le 30\text{ MB}$; $\le 100\text{ MB}$ durante el indexado de árboles con $>1.000.000$ de nodos.
   - **Carga de CPU:** Colector diferencial I/O a 1 Hz con sobrecarga de procesamiento del kernel $\le 1.5\%$ de un núcleo CPU.

---

## 2. Matriz de Fases y Horizontes de Entrega

```
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                                 DiscoScope Lifecyle                                    │
└───────────────────────────────────┬────────────────────────────────────────────────────┘
                                    │
       ┌────────────────────────────┼────────────────────────────┐
       ▼                            ▼                            ▼
┌──────────────────────────┐ ┌──────────────────────────┐ ┌──────────────────────────┐
│ FASE 1: v1.5.0           │ │ FASE 2: v2.0.0           │ │ FASE 3: v2.5.0+          │
│ Precisión y Compatibilidad│ │ Reactividad y Deduplicac.│ │ Kernel Profundo y TUI    │
├──────────────────────────┤ ├──────────────────────────┤ ├──────────────────────────┤
│ • Dedup de Hardlinks     │ │ • FS Watching Reactivo   │ │ • Trazabilidad eBPF      │
│ • Reparse Points Windows │ │ • Detección Duplicados   │ │ • Windows ETW I/O Tracing│
│ • Telemetría Real macOS  │ │ • Sparklines Temporales  │ │ • Consola TUI Ratón/Tecl.│
│ • Heatmap de Antigüedad  │ │ • Exporter Prometheus    │ │ • Kubernetes Sidecar     │
│ • Exportación Headless   │ │ • Contenedor Scratch     │ │ • Instantáneas VSS/ZFS   │
└──────────────────────────┘ └──────────────────────────┘ └──────────────────────────┘
```

---

## 3. Especificación Técnica por Fase

### Fase 1 (v1.4.x / v1.5.0) — Precisión del Sistema de Archivos y Cobertura Multiplataforma

> **Estado actual:** Los puntos **1.1 (Deduplicación de Hardlinks)**, **1.2 (Reparse Points en Windows)** y **1.5 (Exportación Headless JSON/CSV)** ya están implementados en el código base. Siguen pendientes **1.3 (Telemetría real de I/O por PID en macOS)** y **1.4 (Heatmap cromático de antigüedad)**.

#### 1.1 Deduplicación de Hardlinks (POSIX y NTFS) — `[Implementado]`
- **Problema:** Actualmente, si un archivo de 2 GB posee múltiples hardlinks o enlaces rígidos en la estructura, cada enlace se computa como un archivo independiente, inflando de manera artificial el volumen reportado del disco (muy frecuente en entornos Git, Node.js pnpm, Docker overlays y backups locales).
- **Diseño Técnico:**
  - **Estructura en memoria:** Se integrará una tabla hash concurrente `inodeIndex` que asocie identificadores únicos de inodo a un registro liviano.
  - **POSIX (Linux / macOS):** Inspección de `syscall.Stat_t`:
    ```go
    type InodeKey struct {
        Dev uint64
        Ino uint64
    }
    ```
    Si `nlink > 1`, se consulta `inodeIndex`. La primera referencia acumula el peso del tamaño del archivo (`Stat_t.Size`); las referencias subsiguientes marcan la entrada como enlace duro secundario con tamaño físico atribuido $0\text{ B}$ (pero conservando su tamaño aparente para inspección contextual).
  - **Windows (NTFS / ReFS):** Utilización de `windows.GetFileInformationByHandle` obteniendo `FileIndexHigh`, `FileIndexLow` y `VolumeSerialNumber`:
    ```go
    type NTFSFileID struct {
        VolumeSerial uint32
        FileIndex    uint64 // (High << 32) | Low
    }
    ```
- **Métricas:** Detección y reporte explícito en cabecera: *"Espacio ahorrado por enlaces duros: X.XX GB"*.

#### 1.2 Clasificación Selectiva de Reparse Points en Windows — `[Implementado]`
- **Problema:** `scanner_windows.go` clasifica cualquier entrada con el atributo `FILE_ATTRIBUTE_REPARSE_POINT` como un symlink opaco. Esto provoca que Junctions de sistema (`C:\Users\...\Application Data`), AppExecLinks de Windows 10/11 y archivos deshidratados de OneDrive/Dropbox (cloud placeholders) produzcan lecturas erráticas o ciclos falsos.
- **Diseño Técnico:**
  - Consulta de la etiqueta de reparse point (`WIN32_FIND_DATA.dwReserved0`):
    - `IO_REPARSE_TAG_MOUNT_POINT` ($0\text{A0000003}$): Tratado como Junction/Mount Point. Se valida contra la tabla de ciclos canónicos sin descartar si apunta a un volumen local desmontado.
    - `IO_REPARSE_TAG_SYMLINK` ($0\text{A000000C}$): Evaluado como enlace simbólico estándar.
    - `IO_REPARSE_TAG_FILE_PLACEHOLDER` ($0\text{80000014}$): Marcado como *Cloud Stored*. El tamaño físico asignado en disco (`AllocationSize` o clusters reales) se calcula independientemente de la longitud lógica del flujo de datos, evitando sumar petabytes fantasma.

#### 1.3 Implementación del Colector Nativo para macOS (Darwin) — `[Pendiente]`
- **Estado actual:** `internal/telemetry/collector_darwin.go` es actualmente un stub seguro que retorna `[]RawProcessIO{}`. En macOS funcionan al 100% el escaneo concurrente, la deduplicación de hardlinks, la interfaz web (Bubble Tree, Treemap, Sunburst) y la exportación headless; únicamente la telemetría I/O por PID está pendiente.
- **Diseño Técnico:**
  - Acceso directo a `proc_pidinfo` y `proc_pidrusage` mediante llamadas al sistema BSD utilizando `syscall.Syscall6` sin CGO:
    ```go
    // sys_proc_pidinfo flavor PROC_PIDLISTFDS y PROC_PIDTASKINFO
    const PROC_PIDTASKINFO = 4
    type ProcTaskInfo struct {
        VirtualSize    uint64
        ResidentSize   uint64
        TotalUserTime  uint64
        TotalSysTime   uint64
        TotalReadBytes  uint64 // Disk I/O bytes read
        TotalWriteBytes uint64 // Disk I/O bytes written
    }
    ```
  - Empleo de `kern.proc.all` vía `sysctl` para enumeración eficiente de PIDs activos en el sistema operativo, cerrando la brecha de telemetría de I/O en hardware Apple Silicon (M1/M2/M3/M4) e Intel.

#### 1.4 Heatmap Cromático de Antigüedad (ModTime / AccessTime) — `[Pendiente]`
- **Frontend Canvas 2D:**
  - Incorporación de un nuevo modo cromático conmutador en la barra HUD: `[Modo: Tamaño | Antigüedad]`.
  - Escala de gradiente térmico de antigüedad basada en la marca de tiempo de última modificación (`ModTime`):
    - $< 7\text{ días}$: Azul eléctrico (#00e5ff) — Archivos en desarrollo/activos.
    - $7 - 90\text{ días}$: Verde esmeralda (#10b981) — Uso reciente.
    - $90 - 365\text{ días}$: Ámbar (#f59e0b) — Inactivos.
    - $> 365\text{ días}$: Rojo carmín (#f43f5e) — *Cold storage* candidato a purga.

#### 1.5 Modo de Exportación Headless desde CLI — `[Implementado]`
- Soporte para generar informes sin inicializar el servidor web ni abrir navegador:
  ```bash
  discoscope --path /var/log --export-json reporte.json --headless
  discoscope --path C:\Users --export-csv salida.csv --headless
  ```

---

### Fase 2 (v2.0.0) — Reactividad en Tiempo Real, Análisis de Duplicados y Métricas

#### 2.1 File System Watching Reactivo (Live Dynamic Tree)
- **Objetivo:** Transformar DiscoScope de una herramienta de análisis estático (*one-shot*) a un observador dinámico en tiempo real que refleje descargas, compilaciones o purgas de archivos sin re-escanear todo el árbol.
- **Diseño Técnico:**
  - Registro de monitores de sistema de archivos tras el escaneo inicial:
    - **Windows:** Bucle concurrente con `ReadDirectoryChangesW` con buffer de eventos de $64\text{ KB}$ (`FILE_NOTIFY_CHANGE_FILE_NAME`, `FILE_NOTIFY_CHANGE_SIZE_NAME`).
    - **Linux:** `sys_inotify_init1(IN_CLOEXEC)` y asignación de descriptores con `IN_CREATE | IN_DELETE | IN_MODIFY | IN_MOVED_FROM | IN_MOVED_TO`.
    - **macOS:** Instancia de `kqueue` con filtros `EVFILT_VNODE` y flags `NOTE_WRITE | NOTE_DELETE | NOTE_RENAME`.
  - **Propagación Bottom-Up Diferencial:** Al crearse un archivo de $250\text{ MB}$, el evento localiza el nodo padre en tiempo $O(\text{profundidad})$ y suma incrementalmente el delta hacia la raíz, notificando al cliente web por WebSocket con el payload `{ op: "upsert_node", path: "...", size_delta: 262144000 }` para animar el Canvas suavemente.

#### 2.2 Detección Rápida de Archivos Duplicados por Streaming
- **Fase de Prefiltrado:**
  1. *Agrupación por tamaño exacto:* Los archivos con tamaño único se descartan de inmediato.
  2. *Sparse Hash:* Para colisiones de tamaño $\ge 1\text{ MB}$, se calculan los hashes de los primeros $4\text{ KB}$ de cabecera y $4\text{ KB}$ de cola.
  3. *Full Streaming Hash:* Solo para candidatos idénticos en sparse hash, se ejecuta un hash completo mediante `xxHash64` o `BLAKE3` (implementaciones en Go ensamblador sin CGO).
- **Visualización:**
  - Nueva pestaña en el Inspector Contextual: *"Duplicados de este archivo"* con botón para revelar instancias dispersas en el disco.

#### 2.3 Sparklines de Telemetría e Histórico Temporal
- **Backend:** `RingBuffer` circular en memoria fija para cada proceso activo ($180$ muestras a 1 Hz, equivalentes a 3 minutos).
- **Frontend:** Renderizado de micro-gráficos SVG sparklines en cada fila de la tabla de procesos, ilustrando picos de escritura o ráfagas de lectura sin sobrecargar el DOM.

#### 2.4 Exportador Prometheus y Distribución en Contenedor `scratch`
- **Métricas Oficiales:** Endpoint `/metrics` con contadores estándar:
  - `discoscope_indexed_bytes{path="..."}`
  - `discoscope_indexed_files{path="..."}`
  - `discoscope_io_read_bytes_total{pid="...",process="..."}`
  - `discoscope_io_write_bytes_total{pid="...",process="..."}`
- **Docker Scratch:** Imagen de producción de solo $\sim 12\text{ MB}$, multi-arquitectura (`linux/amd64`, `linux/arm64`).

---

### Fase 3 (v2.5.0+) — Trazabilidad de Kernel Profundo y Modo TUI Terminal

#### 3.1 Trazabilidad I/O por Archivo Exacto (eBPF en Linux / ETW en Windows)
- **Problema Actual:** La telemetría actual informa de que `node.exe` escribe a $45\text{ MB/s}$, pero no indica **qué archivos concretos** del disco están absorbiendo dicho tráfico.
- **Implementación Linux con eBPF Puro (sin clang en runtime):**
  - Utilización de la librería `cilium/ebpf` en Go puro.
  - Carga de bytecode CO-RE (*Compile Once - Run Everywhere*) precompilado acoplado a tracepoints:
    - `sys_enter_vfs_write`, `sys_enter_vfs_read`.
  - Captura del struct de descriptor de archivo del kernel (`struct file*`), extrayendo el path canónico `dentry->d_name` y resolviendo la correlación entre PID, nombre de proceso y ruta de archivo exacta.
- **Implementación Windows con ETW (Event Tracing for Windows):**
  - Consumo en vivo de la sesión de rastreo `NT Kernel Logger` con las banderas `EVENT_TRACE_FLAG_DISK_FILE_IO`.
  - Registro de eventos `FileIo_Name`, `FileIo_Create`, `FileIo_Write` para asociar bytes de I/O por offset de fichero.

#### 3.2 Modo TUI Interactivo de Terminal (Headless / SSH)
- Interfaz basada en terminal ANSI interactiva para diagnósticos remotos mediante SSH sin requerir navegador web.
- Soporte para ratón en terminal (gpm/xterm mouse tracking), atajos de teclado Vim (`h, j, k, l`), visualización treemap en bloques de caracteres unicode (`█`, `▓`, `▒`, `░`) y medidores I/O en vivo.

---

## 4. Presupuesto de Complejidad y Matriz de Riesgos

| Desafío Técnico | Severidad | Mitigación Arquitectónica |
| :--- | :---: | :--- |
| **Agotamiento de file descriptors en inotify** | Alta | Monitorizar recursivamente únicamente los primeros $N$ niveles de directorios, o aplicar agregación dinámica basada en eventos de carpetas de alto nivel. |
| **Sobrecarga de CPU en trazado eBPF/ETW** | Media | Muestreo dinámico adaptativo (filtro por encima de un umbral de transferencia, ej. $>64\text{ KB}$ por llamada I/O). |
| **Consumo de memoria en árboles de $>5M$ archivos** | Alta | Reemplazo del struct `Node` por almacenamiento indexado plano en slices orientadas a columnas (*Data-Oriented Design* / DoD) reduciendo el overhead de punteros en un 65%. |
| **Bloqueo por permisos de administrador** | Baja | Degradación elegante: si el usuario carece de permisos para eBPF/ETW, la herramienta opera automáticamente en modo de contadores de proceso estándar. |

---

## 5. Control de Calidad y Criterios de Aceptación

1. **Rendimiento de Compilación:** Compilación cruzada completa para `windows/amd64`, `linux/amd64`, `linux/arm64` y `darwin/arm64` en $< 10$ segundos.
2. **Determinismo Concurrente:** Ausencia absoluta de carreras de datos certificada mediante `go test -race ./...`.
3. **Fidelidad Visual a 60 FPS:** Las animaciones del Canvas y el arrastre manual (*click & grab*) del Inspector Contextual deben sostener una tasa constante de 60 fotogramas por segundo bajo cargas de más de 5.000 nodos visibles.
