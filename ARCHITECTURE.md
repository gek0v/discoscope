# Architecture Decision Record (ADR) - DiscoScope

## 1. Visión del Sistema
**DiscoScope** es un analizador de disco y monitor de operaciones de entrada/salida (E/S) en tiempo real, concebido bajo los principios de **ultraligereza, consumo mínimo de recursos (<50 MB RAM) y nula fricción de despliegue (cero dependencias externas / binario único autosuficiente)**.

El sistema indexa sistemas de archivos a máxima velocidad mediante escaneo concurrente y saturación controlada del ancho de banda de almacenamiento, genera una representación jerárquica agregada en memoria y sirve una interfaz web interactiva que proyecta el árbol de directorios como un grafo circular (bubble tree) interactivo renderizado en Canvas 2D. Simultáneamente, recopila y transmite por WebSocket la telemetría de I/O por proceso activo del sistema operativo.

---

## 2. Matriz de Decisiones Arquitectónicas Clave

| # | Decisión Arquitectónica | Estado | Contexto y Justificación | Decisión Técnica | Consecuencias y Trade-offs |
|---|--------------------------|--------|--------------------------|-------------------|----------------------------|
| **1** | **Backend Runtime & Language** | **Aprobado** | Se evaluaron Rust y Go. Rust ofrece control milimétrico de memoria pero incrementa el tiempo de compilación y la complejidad de abstracción multi-OS. Go ofrece goroutines nativas con overhead de ~2KB por stack, recolector de basura de baja latencia (<1ms) y empaquetado directo con `//go:embed`. | **Go (1.25+)** con Concurrencia Nativa (Goroutines + Worker Pool) y compilación estática que incluye frontend vía `//go:embed`. | **Positivo:** Binario único portable, desarrollo ágil, excelente portabilidad Windows/Linux/macOS.<br>**Trade-off:** Recolector de basura requiere controlar asignaciones de memoria en escaneos masivos. |
| **2** | **Directory Scanning Engine & Memory Hierarchy** | **Aprobado** | Un recorrido recursivo ingenuo crea goroutines ilimitadas agotando descriptores de archivo (`EMFILE`/`WSAEMFILE`) y memoria. | **Bounded Worker Pool (32-64 workers)** alimentado por un canal de tareas (`workQueue`) con contadores atómicos de tareas en vuelo y estructura de datos de árbol en memoria (`Node`) con agregación bottom-up post-orden. | **Positivo:** Consumo acotado de descriptores, saturación óptima de SSDs/NVMe, detección segura de fin de escaneo sin deadlocks.<br>**Trade-off:** La agregación de tamaños requiere completar el post-orden antes de reflejar el peso total de carpetas raíz. |
| **3** | **I/O Metrics Capture & Telemetry Subsystem** | **Aprobado** | La telemetría de disco por proceso es altamente dependiente del kernel (`procfs` en Linux, `GetProcessIoCounters` en Windows, `proc_pidinfo` planificado en macOS). Depender de CGO rompe la compilación cruzada. | **Abstracción nativa desacoplada por build tags** (`_windows.go`, `_linux.go`, `_darwin.go`) en Go puro sin CGO, calculando deltas de lectura/escritura (`read_bytes_sec`, `write_bytes_sec`) con un ticker en memoria. Actualmente Linux y Windows recopilan métricas reales del kernel; `_darwin.go` opera como stub seguro (retorna lista vacía) mientras se implementa `proc_pidinfo` sin CGO. | **Positivo:** Compilación cruzada trivial sin toolchains C/C++, cero dependencias dinámicas.<br>**Trade-off:** Implementaciones separadas por sistema operativo que deben mantenerse sincronizadas bajo una interfaz común (y macOS actualmente solo expone escaneo de disco, UI y export headless sin telemetría I/O por PID). |
| **4** | **Frontend Rendering & Visualization Engine** | **Aprobado** | Grafos DOM/SVG (ej. D3 con SVG o React) colapsan el navegador con >5.000 nodos debido al overhead del árbol DOM. WebGL añade peso excesivo (Three.js/Pixi.js > 500KB). | **HTML5 2D Canvas optimizado con física jerárquica en JavaScript Vanilla (zero-bloat)**, viewport adaptativo (culling), pan, zoom semántico y expansión diferida. | **Positivo:** Cero dependencias npm, payload HTTP ínfimo (<50KB), 60 FPS estables con miles de nodos circulares.<br>**Trade-off:** Toda la interactividad (hit-testing, tooltips, drag & drop) debe gestionarse matemáticamente en coordenadas de canvas. |
| **5** | **Embedded HTTP Server & WebSocket Streaming Layer** | **Aprobado** | El backend debe servir tanto la API REST para los nodos como el canal en tiempo real para las métricas de I/O sin dependencias externas pesadas. | **`net/http` estándar de Go (con routing moderno Go 1.22+) + `nhooyr.io/websocket` / `coder/websocket`** con un **Fan-Out Hub** desacoplado que emite deltas periódicos (1 Hz) a múltiples clientes conectados. | **Positivo:** Mínimo footprint de dependencias, concurrencia segura con canales Go, desconexión limpia sin fugas de goroutines.<br>**Trade-off:** Requiere gestión de backpressure y descarte de clientes lentos en el Hub. |
| **6** | **Data Loading, Tree Pagination & Memory Scalability** | **Aprobado** | En sistemas de archivos con >500.000 elementos, serializar y transferir el árbol completo en un único JSON satura la memoria del cliente y bloquea la red local. | **Escaneo asíncrono con índice en memoria (`ScanSession`) + Entrega progresiva por profundidad (`depth=1..2`) y carga bajo demanda (`/api/node?path=...&depth=1`)** usando DTOs limpios sin ciclos. | **Positivo:** Tiempo hasta primer renderizado (TTFR) inferior a 200 ms, payload JSON ligero por solicitud, escalabilidad a millones de archivos.<br>**Trade-off:** El cliente consulta niveles adicionales al expandir nodos en vez de disponer de todo el grafo instantáneamente en RAM local. |

---

## 3. Diagrama de Flujo Arquitectónico

```mermaid
graph TD
    subgraph OS_Layer [Sistema Operativo y Almacenamiento]
        FS[(Filesystem / Discos)]
        KernelIO[Kernel I/O Telemetry: procfs / Win32 / darwin]
    end

    subgraph Backend_Go [DiscoScope Backend - Go 1.25+]
        subgraph Scanner_Subsystem [Motor de Escaneo Concurrente]
            ScanMgr[Scan Manager / Session]
            WorkQueue[Task Queue: Directory Tasks]
            WorkerPool[Bounded Worker Pool: 32-64 Goroutines]
            CycleGuard[Cycle & Symlink Detector]
            Aggregator[Bottom-Up Post-Order Aggregator]
            TreeMem[In-Memory Hierarchical Tree: Node]
        end

        subgraph Telemetry_Subsystem [Monitor de E/S en Tiempo Real]
            Ticker[Periodic Ticker: 1s Interval]
            OSAdapter[Native OS Adapter: _windows / _linux / _darwin]
            DiffEngine[Differential Calculator: Bytes/s per PID]
            TelemetryHub[WebSocket Fan-Out Hub]
        end

        subgraph Server_Subsystem [Servidor HTTP & Streaming]
            Router[net/http Modern ServeMux]
            APIScan["GET /api/scan (async start & root summary)"]
            APINode["GET /api/node (lazy load with depth filter)"]
            WSStream["WS /ws/io-stream (real-time telemetry)"]
            StaticAssets["//go:embed Static Web Assets (HTML/CSS/JS)"]
        end
    end

    subgraph Frontend_Client [Navegador Web - Zero Bloat]
        CanvasEngine[HTML5 2D Canvas Engine]
        Physics[Hierarchical Bubble Physics & Culling]
        UIController[Interaction: Zoom, Pan, Lazy Expand]
        WSClient[WebSocket Receiver]
        IOTable[Live Process I/O Dashboard]
    end

    %% Relaciones Scanner
    ScanMgr -->|Despacha tareas raíz| WorkQueue
    WorkQueue --> WorkerPool
    WorkerPool -->|Lstat / ReadDir| FS
    WorkerPool -->|Verifica loops| CycleGuard
    WorkerPool -->|Genera nodos hijo| Aggregator
    Aggregator -->|Construye y calcula peso| TreeMem

    %% Relaciones Telemetría
    Ticker --> OSAdapter
    OSAdapter -->|Consulta contadores| KernelIO
    OSAdapter --> DiffEngine
    DiffEngine --> TelemetryHub
    TelemetryHub --> WSStream

    %% Relaciones Servidor
    TreeMem --> APIScan
    TreeMem --> APINode
    Router --> APIScan
    Router --> APINode
    Router --> WSStream
    Router --> StaticAssets

    %% Relaciones Frontend
    StaticAssets -.->|Carga inicial HTML/JS/CSS| CanvasEngine
    APIScan -->|Raíz depth=1..2| UIController
    APINode -->|Sub-árbol bajo demanda| UIController
    UIController --> Physics
    Physics --> CanvasEngine
    WSStream -->|Streaming JSON 1Hz| WSClient
    WSClient --> IOTable
```

---

## 4. Pipeline de Datos y Flujo de Vida de una Sesión de Escaneo

1. **Invocación:** El usuario ejecuta `./discoscope --path <ruta>` o realiza `GET /api/scan?path=<ruta>`.
2. **Inicialización Concurrente:** El `Scanner` inicializa el canal de tareas con búfer y lanza el pool de workers (por defecto 32 goroutines). Se registra la tarea raíz con tracking de tareas en vuelo (`sync.WaitGroup` o `sync/atomic`).
3. **Exploración de Directorios:**
   - Cada worker extrae un directorio, lee sus entradas con `os.ReadDir` o enumeración de bajo nivel.
   - Detecta y previene ciclos en symlinks mediante comparación de rutas canónicas o IDs de inodo/dispositivo.
   - Clasifica archivos y subdirectorios.
   - Encola nuevos subdirectorios en el canal si no hay saturación o resuelve recursión local para optimizar throughput.
4. **Cálculo Bottom-Up (Post-Orden):**
   - Una vez finalizada la exploración de un subárbol, se computan recursivamente las sumas exactas de `Size`, `FileCount` y `DirCount`.
   - Se ordenan los hijos de forma descendente por `Size` para optimizar la visualización inmediata.
5. **Exposición Progresiva:**
   - El cliente obtiene el nivel superior mediante `/api/scan`.
   - El usuario interactúa con la burbuja de un directorio; el frontend solicita `/api/node?path=...&depth=1` y fusiona el sub-árbol en el canvas sin recargar la página.
6. **Telemetría Concurrente Paralela:**
   - De forma independiente al escáner, el subsistema de telemetría sondea periódicamente el kernel del SO, computa la tasa de transferencia por proceso y la emite a todos los navegadores conectados por WebSocket.
