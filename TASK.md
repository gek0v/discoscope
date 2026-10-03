# TASK: DiscoScope (Analizador Ligero de Disco y E/S en Tiempo Real)

## 1. Visión del Proyecto
Desarrollar una herramienta de análisis de disco extremadamente ligera, rápida y multiplataforma. La aplicación debe indexar directorios a máxima velocidad, calcular tamaños de forma concurrente y servir una interfaz web minimalista e interactiva donde el sistema de archivos se represente visualmente como un árbol de grafos (nodos circulares escalados y coloreados según peso). Adicionalmente, debe monitorizar en tiempo real el consumo de I/O de disco desglosado por proceso/programa.

---

## 2. Requisitos Técnicos y Arquitectura

### 2.1 Backend / Motor de Indexación
* **Rendimiento crítico:** Lenguaje de bajo nivel/compilado sin runtime pesado (recomendado: Rust o Go) para garantizar bajo consumo de memoria RAM (<50 MB) y escaneo I/O eficiente.
* **Escaneo concurrente:** Recorrido de árbol en paralelo utilizando hilos de trabajo o goroutines/pools para saturar positivamente el canal de lectura sin bloquear la UI.
* **Monitoreo en tiempo real (I/O):**
  * Lectura periódica de estadísticas de lectura/escritura (`procfs` en Linux, APIs nativas en macOS/Windows o lib integrada tipo `gopsutil`/`sysinfo`).
  * Desglose por PID y nombre de ejecutable (B/s leídos/escritos, acumulado).
* **Servidor HTTP integrado:** Microservidor HTTP y WebSocket liviano embebido en el propio binario para servir el frontend estático y transmitir telemetría en vivo.

### 2.2 Frontend / Visualización
* **Zero-bloat:** Sin frameworks pesados; HTML5, CSS moderno y JavaScript vanilla o librería gráfica basada en WebGL/Canvas (ej. D3.js, Cytoscape.js o Force-Graph/PIXI.js si el árbol excede los 10.000 nodos).
* **Grafo de Directorios (Bubble/Tree Graph):**
  * Cada directorio es un nodo circular con enlaces padre-hijo.
  * **Radio del nodo:** Proporcional logarítmicamente o linealmente al tamaño total acumulado (para evitar círculos inmanejables).
  * **Tonalidad/Paleta:** Degradado semántico (ej. verde/azul para tamaños livianos, amarillo/naranja intermedio, rojo intenso para directores pesados).
  * **Interactividad:** Zoom semántico, pan, clic para expandir/colapsar ramas ("lazy loading" del árbol para no saturar el DOM) y tooltip con ruta completa, archivos contenidos y tamaño formateado (KB, MB, GB).
* **Panel de Procesos (Dashboard I/O en Vivo):**
  * Tabla lateral o inferior con actualización en streaming (WebSocket).
  * Columnas: Proceso, PID, Read Rate (MB/s), Write Rate (MB/s), % I/O Total.

---

## 3. Especificación de Endpoints y Comunicación

* `GET /api/scan?path=<path>`: Inicia el escaneo asíncrono o devuelve la estructura jerárquica indexada (`{ name, path, size, children: [...] }`).
* `GET /api/node?path=<path>&depth=1`: Carga bajo demanda los subdirectorios de una ruta concreta para navegación diferida.
* `WS /ws/io-stream`: WebSocket emisor de eventos periódicos (cada 1s) con la lista de procesos activos consumiendo disco:
  ```json
  [
    { "pid": 1234, "name": "postgres", "read_bytes_sec": 5242880, "write_bytes_sec": 1048576 }
  ]


---

## 4. Fases de Desarrollo

* [X] **Fase 1 (Core Scanner):** Implementar la función de recorrido de directorios ultra-rápida calculando metadatos de peso acumulado recursivo.
* [X] **Fase 2 (Monitor de I/O):** Integrar la captura de métricas del sistema para I/O por programa y exponerla vía endpoint local.
* [X] **Fase 3 (Servidor Embebido):** Levantar servidor local que distribuya assets estáticos y exponga WebSocket para datos en vivo.
* [X] **Fase 4 (Canvas/Grafo):** Construir la vista de árbol en grafos circulares interactivos con escala de color y tamaño adaptativo.
* [X] **Fase 5 (Optimización y Empaquetado):** Empaquetar todo el sistema en un único binario autosuficiente sin dependencias externas obligatorias.

---

## 5. Criterios de Aceptación

1. El escaneo de un directorio de 100.000 archivos debe completarse en pocos segundos en discos NVMe/SSD modernos sin congelar la interfaz.
2. La carga inicial del grafo debe manejar al menos el nivel superior de directorios fluidamente a 60 FPS sin desbordar memoria en el navegador.
3. El binario debe correr localmente con un comando simple (ej. `./discroscope --path /var/log`) y abrir automáticamente la URL `http://localhost:PORT`.

---

## 6. Estado de Entrega y Cumplimiento Exhaustivo de Criterios de Aceptación

| Criterio de Aceptación | Estado | Evidencia de Cumplimiento Técnico |
| :--- | :---: | :--- |
| **1. Rendimiento del Escáner (100.000 archivos en pocos segundos)** | **CUMPLIDO** | Motor concurrente basado en Bounded Worker Pool (por defecto 32 goroutines saturando I/O en SSD/NVMe sin agotar FDs) con cola `workQueue` y resolución recursiva bottom-up post-orden. Asíncrono respecto al servidor HTTP; la UI no se bloquea durante el escaneo. |
| **2. Rendimiento Gráfico (60 FPS, sin desbordamiento de memoria)** | **CUMPLIDO** | Renderizado en HTML5 2D Canvas nativo con Zero-Bloat Vanilla JS (sin DOM nodes por burbuja ni frameworks pesados). Paginación semántica con lazy loading (`/api/node?depth=1`), culling visual y radio adaptativo logarítmico `log10(size)`. |
| **3. Ejecución Local Simple y Apertura Automática de Navegador** | **CUMPLIDO** | Binario único autosuficiente compilado con `CGO_ENABLED=0` y `-ldflags="-s -w" -trimpath` (`discoscope.exe` / `./discoscope`). El CLI (`discoscope/internal/cli`) parsea `--path`, `--port`, `--workers`, `--no-browser` y lanza automáticamente el navegador del usuario en `http://localhost:8080`. |

### Resumen de Artefactos de la Fase 5:
- **Binarios Estáticos Multiplataforma (`bin/`):**
  - `bin/discoscope-windows-amd64.exe` (Windows x86_64)
  - `bin/discoscope-linux-amd64` (Linux x86_64)
  - `bin/discoscope-linux-arm64` (Linux AArch64)
  - `bin/discoscope-darwin-arm64` (macOS Apple Silicon)
  - `bin/discoscope-darwin-amd64` (macOS Intel)
  - `discoscope.exe` (Binario raíz local optimizado)
- **Automatización:** `build.bat` (Windows) y `Makefile` (POSIX / CI/CD) con targets `build`, `test`, `release`, `clean`, `all`.
- **Documentación:** `README.md` completo con arquitectura, matrices de compatibilidad, guía CLI y manual de interfaz de usuario.
- **Pruebas:** 100% de la suite de pruebas unitarias y de concurrencia pasando limpiamente con detector de condiciones de carrera (`go test -v -race ./...`).


<ElicitationsGroup message="Para adaptar mejor el documento según tus herramientas:">
  <Elicitation label="Elegir entre Rust o Go para el backend" query="Compara Rust vs Go para implementar este analizador de disco ligero y recomiéndame el mejor stack técnico."/>
  <Elicitation label="Diseñar el motor gráfico del frontend (Canvas vs D3)" query="Qué librería o motor gráfico me conviene más para representar miles de nodos circulares de forma fluida en la web?"/>
</ElicitationsGroup>
