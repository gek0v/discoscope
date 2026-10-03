# DiscoScope

**DiscoScope** es un analizador de espacio en disco y monitor de operaciones de entrada/salida (I/O) en tiempo real, concebido bajo los principios de **ultraligereza, consumo mínimo de recursos (<50 MB RAM) y nula fricción de despliegue (cero dependencias externas / binario único autosuficiente sin CGO)**.

La herramienta indexa sistemas de archivos a máxima velocidad mediante un motor de escaneo concurrente con pools de workers acotados, expone un servidor HTTP/WebSocket embebido (`//go:embed`) y proyecta la jerarquía de directorios como un grafo circular interactivo (*Bubble Tree Graph*) renderizado en HTML5 Canvas a 60 FPS. Al mismo tiempo, recopila y transmite telemetría periódica del kernel del sistema operativo con el desglose del consumo de E/S por proceso activo.

---

## Características Principales

- **Velocidad Extrema e Indexación Concurrente:** Bounded Worker Pool (32-64 goroutines configurables) que satura positivamente el canal de lectura en SSD/NVMe sin agotar descriptores de archivo ni bloquear la interfaz.
- **Grafo Circular Interactivo (HTML5 2D Canvas - Zero-Bloat):**
  - Renderizado nativo en Canvas 2D en JavaScript vanilla sin dependencias de frameworks externos (sin React, Vue ni librerías pesadas tipo D3 o WebGL).
  - Radio de nodos proporcional al logaritmo del tamaño acumulado (`log10(size)`), evitando colisiones desproporcionadas.
  - Tonalidad semántica: gradiente dinámico desde verde (archivos ligeros <1 MB), cyan/azul, amarillo/naranja, hasta rojo intenso (>10 GB).
  - **Hit-testing geométrico espacial**, zoom semántico, panning suave, drag-and-drop de nodos y tooltip enriquecido con detalles completos de ruta, tamaño formateado y recuento de subelementos.
  - **Lazy Loading (Carga Bajo Demanda):** Expansión/colapso con un clic para explorar subdirectorios profundos sin sobrecargar la memoria del navegador.
- **Telemetría de I/O en Tiempo Real por Proceso:**
  - Emisión vía WebSocket (`/ws/io-stream`) a 1 Hz con backpressure y descarte de clientes lentos.
  - Dashboard lateral reactivo con tasas de lectura/escritura (`MB/s`), porcentaje de I/O acumulado respecto al total del sistema y filtro de búsqueda por PID o nombre de ejecutable.
- **Binario Único Autosuficiente:**
  - Compilación estática pura en Go sin runtime CGO.
  - Frontend web completamente embebido en el ejecutable final con directivas `//go:embed`.
  - Apertura automática del navegador predeterminado al iniciar.

---

## Matriz de Compatibilidad y Arquitectura Sin CGO

DiscoScope está implementado en Go 100% puro, lo que garantiza una **compilación cruzada instantánea y limpia** hacia cualquier arquitectura sin requerir toolchains externos de C/C++ ni bibliotecas dinámicas compartidas.

| Sistema Operativo | Arquitectura | Mecanismo de Telemetría I/O | Binario Compilado | Dependencia CGO |
| :--- | :--- | :--- | :--- | :--- |
| **Windows** | `amd64` (x86_64) | Win32 API (`GetProcessIoCounters`, `CreateToolhelp32Snapshot`) | `bin/discoscope-windows-amd64.exe` | **No (CGO=0)** |
| **Linux** | `amd64` (x86_64) | Kernel `procfs` (`/proc/[pid]/io`, `/proc/[pid]/stat`, `/proc/[pid]/cmdline`) | `bin/discoscope-linux-amd64` | **No (CGO=0)** |
| **Linux** | `arm64` (AArch64) | Kernel `procfs` (`/proc/[pid]/io`) | `bin/discoscope-linux-arm64` | **No (CGO=0)** |
| **macOS (Darwin)**| `arm64` (Apple Silicon) | Colector nativo sin CGO / métricas de sistema | `bin/discoscope-darwin-arm64` | **No (CGO=0)** |
| **macOS (Darwin)**| `amd64` (Intel) | Colector nativo sin CGO / métricas de sistema | `bin/discoscope-darwin-amd64` | **No (CGO=0)** |

---

## Uso Rápido

### En Windows:
```cmd
:: Ejecutar directamente el binario compilado analizando el disco C:\ o la ruta deseada
discoscope.exe --path C:\

:: O mediante el código fuente con Go instalado
go run . --path C:\Users
```

### En Linux / macOS:
```bash
# Asignar permisos de ejecución y analizar directorios del sistema
chmod +x ./discoscope
./discoscope --path /var/log

# O analizar el directorio actual
./discoscope --path .
```

Al iniciar, DiscoScope lanzará automáticamente el navegador web predeterminado en `http://localhost:8080`.

---

## Parámetros de la Línea de Comandos (CLI Flags)

| Flag | Tipo | Valor por Defecto | Descripción |
| :--- | :--- | :--- | :--- |
| `--path` | `string` | `"."` (directorio actual) | Ruta del sistema de archivos a indexar y analizar inicialmente. |
| `--port` | `int` | `8080` | Puerto TCP en el que escuchará el servidor HTTP y WebSocket embebido. |
| `--workers` | `int` | `32` | Número de goroutines en el pool de trabajadores del escáner concurrente. |
| `--no-browser` | `bool` | `false` | Desactiva el lanzamiento automático del navegador web al iniciar el servicio. |

### Ejemplos de Invocación Avanzada:

```bash
# Servir en puerto alternativo sin abrir navegador automáticamente:
./discoscope --path /home/usuario --port 9090 --no-browser

# Escaneo ultra-rápido en NVMe con 64 trabajadores concurrentes:
./discoscope --path D:\Proyectos --workers 64
```

---

## Manual de la Interfaz Web

La interfaz de usuario está optimizada para maximizar la densidad de información y mantener una tasa constante de 60 fotogramas por segundo:

```
+-----------------------------------------------------------------------------------+
|  [DiscoScope] [Ruta: C:\...] [Tamaño: 42.8 GB] [Items: 104,230]  (● WS: LIVE)      |
+------------------------------------------------------------+----------------------+
|                                                            |  LIVE I/O MONITOR    |
|                                                            +----------------------+
|                     ( Subdir A )                           | Total R: 14.2 MB/s   |
|                         /                                  | Total W: 2.1 MB/s    |
|       ( Subdir B ) --- ( RAIZ ) --- ( Subdir C )           +----------------------+
|                          \                                 | PID  | Name   | R/W  |
|                       ( Archivo )                          | 1240 | chrome | 8.2M |
|                                                            | 4512 | code   | 3.1M |
|  [+] [-] [Fit] [Física: ON] [Archivos: ON]                 | 8890 | mongod | 1.8M |
+------------------------------------------------------------+----------------------+
```

### 1. Navegación en el Grafo (Canvas 2D)
- **Pan (Desplazamiento):** Haga clic con el botón principal (o arrastre el fondo) para desplazar el visor libremente por el plano cartesiano infinito.
- **Zoom Semántico:**
  - Gire la rueda del ratón hacia adelante/atrás para acercar o alejar la vista centrada en el puntero.
  - Utilice los controles flotantes `[+]` y `[-]` o presione `[Fit]` para reencuadrar automáticamente todo el grafo visible.
- **Física de Partículas y Disposición:**
  - Los nodos interactúan mediante un modelo de resortes (*spring-repel*) que disipa energía hasta alcanzar el equilibrio visual.
  - El botón `[Física]` permite pausar o reactivar la simulación de fuerzas.
  - El botón `[Archivos]` permite ocultar o mostrar archivos individuales para centrarse únicamente en la estructura de carpetas.

### 2. Hit-Testing, Tooltips e Interacción con Nodos
- **Hover:** Al pasar el ratón sobre cualquier nodo, se resalta su contorno y se despliega un tooltip enriquecido que muestra:
  - Nombre y ruta absoluta.
  - Tamaño acumulado formateado dinámicamente (`B`, `KB`, `MB`, `GB`, `TB`).
  - Número de archivos y subcarpetas contenidas.
  - Porcentaje de ocupación respecto al directorio raíz.
- **Arrastre de Nodos:** Puede pinchar y arrastrar cualquier nodo individual para reorganizar manualmente la vista.

### 3. Lazy Loading (Carga Diferida y Expansión Dinámica)
- Para evitar saturar el DOM y la memoria con árboles de cientos de miles de elementos:
  - **Clic Simple en Directorio:** Si el nodo no ha cargado sus subniveles, DiscoScope consulta `/api/node?path=<ruta>&depth=1` en segundo plano, añade asíncronamente los nodos hijos al canvas y recalcula la geometría en caliente.
  - Si el nodo ya está expandido, hacer clic colapsa temporalmente sus ramas subordinadas.

### 4. Telemetría de I/O en Tiempo Real por Proceso
- **Panel Lateral Retráctil:** Muestra una tabla ordenada en vivo con los procesos que están ejecutando operaciones de lectura o escritura en el almacenamiento local.
- **Métricas por Proceso:**
  - `PID` y nombre ejecutable (`mysqld`, `code`, `node`, `chrome.exe`, etc.).
  - `Read Rate`: Tasa de lectura instantánea formateada en `MB/s` o `KB/s`.
  - `Write Rate`: Tasa de escritura instantánea formateada en `MB/s` o `KB/s`.
  - `% I/O`: Barra proporcional de carga respecto a la suma total de I/O de la máquina.
- **Filtrado Dinámico:** Caja de búsqueda instantánea para filtrar procesos por nombre o PID en tiempo real.

---

## Guía de Compilación y Automatización

### Compilación Local Rápida:
```bash
go build -ldflags="-s -w" -trimpath -o discoscope.exe .
```

### Script de Automatización para Windows (`build.bat`):
El proyecto incluye un script por lotes completo para Windows:

```cmd
:: Compilar binario local optimizado (discoscope.exe)
build.bat

:: Ejecutar la suite completa de tests unitarios y de carrera
build.bat test

:: Generar la suite de binarios multiplataforma en bin/
build.bat release

:: Limpiar binarios y carpetas generadas
build.bat clean

:: Ejecutar clean, test, build y release completo
build.bat all
```

### Makefile para Entornos POSIX / CI/CD:
En Linux, macOS o runners de integración continua:

```bash
# Compilar binario local
make build

# Ejecutar tests con detección de condiciones de carrera (-race)
make test

# Generar binarios estáticos multi-OS (Linux, macOS, Windows)
make release

# Limpieza de artefactos
make clean

# Flujo completo
make all
```

---

## Pruebas Unitarias y de Concurrencia

El proyecto cuenta con cobertura exhaustiva de pruebas unitarias y de integración que verifican la integridad del árbol, la ausencia de ciclos ante enlaces simbólicos, la resiliencia ante clientes lentos de WebSocket y el colector diferencial de I/O:

```bash
go test -v -race ./...
```

Todas las pruebas se ejecutan con `-race` activo para certificar que la concurrencia entre el pool de workers y los colectores de métricas es 100% segura contra carreras de datos.

---

## Roadmap y Evolución de Arquitectura

Para consultar la planificación técnica detallada de las próximas versiones (deduplicación de hardlinks, FS watching en tiempo real con inotify/kqueue/ReadDirectoryChangesW, telemetría eBPF/ETW por archivo y modo TUI), consulte el documento oficial:

- [ROADMAP.md — Especificación de Ingeniería y Evolución de Arquitectura](ROADMAP.md)
