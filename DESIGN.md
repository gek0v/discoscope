# DESIGN SYSTEM & UI SPECIFICATION: DiscoScope Pro Edition
**Document Version:** 1.0.0  
**Project:** DiscoScope (Real-Time Disk Space Analyzer & Kernel I/O Engine)  
**Target Platform:** Desktop Web Application / Native Embedded Webview (Go `//go:embed`, Zero-CGO)  
**Screens Documented:**
- `Screen 1`: **Grafo de Nodos (Modern Desktop - Bubble Tree Graph)** (`{{DATA:SCREEN:SCREEN_7}}`)
- `Screen 2`: **Treemap View (Squarified Hierarchy)** (`{{DATA:SCREEN:SCREEN_5}}`)
- `Screen 3`: **Sunburst View (Concentric Radial Partition)** (`{{DATA:SCREEN:SCREEN_3}}`)

---

## 1. Visión y Filosofía de Diseño

DiscoScope Pro Edition está diseñado bajo la filosofía **"Observability & High-Density Engineering Tool"**, inspirándose en el estándar visual de herramientas profesionales de vanguardia para ingenieros y DevOps (*Raycast, Linear, Datadog, Grafana y Vercel*).

### Principios Fundamentales:
1. **Densidad de Datos sin Fricción:** Proporcionar la máxima cantidad de telemetría útil por pulgada cuadrada sin saturar visualmente al usuario, apoyándose en micro-tipografías monoespaciadas y jerarquías milimétricas.
2. **Estética Obsidian / Dark Console:** Una paleta oscura profunda y descansada que minimiza la fatiga visual en sesiones prolongadas de depuración de almacenamiento.
3. **Semántica Cromática Universal:** Escala de color térmica unificada (`Rojo > Ámbar > Azul > Esmeralda`) que mapea el peso físico de directorios a lo largo de las 3 vistas de visualización.
4. **Respeto a la Accesibilidad (WCAG 2.1 AA):** Ratios de contraste de texto garantizados (≥4.5:1), soporte explícito de foco visible (`:focus-visible` celeste eléctrico) y semántica ARIA para regiones y controles interactivos.

---

## 2. Paleta de Color y Tokens Semánticos

### 2.1 Colores de Fondo y Superficie (Dark Foundation)
| Token | Hex / Valor | Uso |
| :--- | :--- | :--- |
| `--bg-canvas` | `#080b10` / `#0b0e14` | Fondo principal del lienzo infinito y micro-retícula |
| `--bg-panel` | `#0f141c` | Fondo de paneles laterales, encabezado e inspectores flotantes |
| `--bg-surface-elevated`| `#161f2e` | Tarjetas modales, tooltips e inspectores con glassmorphism |
| `--border-subtle` | `#1e293b` (Slate-800) | Divisores secundarios y bordes estructurales estándar |
| `--border-high-contrast`| `#334155` (Slate-700) | Bordes de celdas Treemap y delimitadores de foco accesible |

### 2.2 Escala Cromática de Capacidad de Almacenamiento
La severidad de tamaño es idéntica en el Grafo de Nodos, Treemap y Sunburst:
| Nivel de Severidad | Rango de Peso | Color Primario | Halo / Glow | Código Hex |
| :--- | :--- | :--- | :--- | :--- |
| **Crítico / Alerta** | `> 20 GB` | Rojo Carmesí / Coral | `rgba(244, 63, 94, 0.25)` | `#f43f5e` / `#ef4444` |
| **Alto** | `5 GB – 20 GB` | Ámbar Técnico | `rgba(245, 158, 11, 0.20)` | `#f59e0b` / `#fbbf24` |
| **Medio** | `500 MB – 5 GB`| Azul Eléctrico / Zafiro | `rgba(59, 130, 246, 0.20)` | `#3b82f6` / `#38bdf8` |
| **Bajo / Ligero** | `< 500 MB` | Verde Esmeralda / Cian | `rgba(16, 185, 129, 0.15)` | `#10b981` / `#34d399` |

### 2.3 Tipografía y Contraste (WCAG AA Validated)
| Token | Hex / Valor | Rol | Ratio vs `#0b0e14` |
| :--- | :--- | :--- | :--- |
| `--text-primary` | `#f8fafc` (Slate-50) | Títulos, pesos numéricos clave, PIDs | **15.8:1** (AAA) |
| `--text-secondary` | `#cbd5e1` (Slate-300) | Rutas, encabezados de columnas, KPIs | **9.2:1** (AAA) |
| `--text-tertiary` | `#94a3b8` (Slate-400) | Metadatos técnicos, unidades, placeholders | **5.4:1** (AA) |
| `--accent-focus` | `#38bdf8` (Sky-400) | Anillo de `:focus-visible` (2px), active tabs | N/A (Interactividad) |

---

## 3. Tipografía y Sistema de Fuentes

- **Fuente de Interfaz Principal:** `Inter`, `-apple-system`, `BlinkMacSystemFont`, `sans-serif`.
  - Peso 400 (Regular) para etiquetas y textos descriptivos.
  - Peso 500 (Medium) y 600 (Semi-Bold) para botones, títulos de tarjeta y pestañas.
- **Fuente Técnica / Telemetría (Datos y Números):** `JetBrains Mono`, `Fira Code`, `ui-monospace`, `monospace`.
  - Aplicada a: tasas de transferencia (`34.2 MB/s`), contadores de nodos (`81.4k`), inodos (`148,290`), comandos CLI, PIDs y rutas de archivo.
  - Característica requerida: `font-variant-numeric: tabular-nums` para evitar saltos en cifras oscilantes de WebSocket.

---

## 4. Arquitectura de Pantallas y Shell Persistente

Todas las vistas de DiscoScope Pro Edition comparten un **App Shell de grado escritorio** dividido en tres zonas funcionales:

```
+---------------------------------------------------------------------------------------------------+
|  [⚡ DiscoScope v1.4]  [Breadcrumbs: /Volumes/NVMe-Dev/Developer/Projects ⌘K]  [KPIs] [Export] [Reindex]|  <- Header Técnico
+-----------------------------------------------------------------------------+---------------------+
|  [View Switcher: Grafo | Treemap | Sunburst] [View-Specific Controls]       |  TELEMETRÍA I/O     |
+-----------------------------------------------------------------------------+  (1.0 Hz Live WS)   |
|                                                                             |  Lectura: 34.2 MB/s |
|                                                                             |  Escritura: 8.4 MB/s|
|                           ÁREA DE RENDERIZADO PRINCIPAL                      |  -----------------  |
|                                                                             |  Tabla Procesos:    |
|               (Grafo de Nodos 2D / Treemap Squarified / Sunburst 360°)      |  - git-lfs          |
|                                                                             |  - postgres         |
|                          + [Inspector Flotante Glassmorphism]               |  - rust-analyzer    |
|                                                                             |  - vite:build       |
+-----------------------------------------------------------------------------+  -----------------  |
|  [Leyenda Cromática: >20GB, 5-20GB, ...] [Estadísticas de Lienzo]           |  NVMe 4.0 APFS 59%  |
+-----------------------------------------------------------------------------+---------------------+
```

### 4.1 Header Superior (Global Navigation & Engine Status)
1. **Identidad de Producto:**
   - Logotipo vectorizado de radar con halo azul y chip de versión: `v1.4.0 • Zero-CGO (Go)`.
   - Indicador de conexión WebSocket: pulsador verde `● WS 60fps`.
2. **Barra de Ruta y Navegación Espacial:**
   - Selector interactivo de unidad de almacenamiento (`/Volumes/NVMe-Dev`) con desplegable.
   - Breadcrumbs interactivos navegables (`/ Developer / Projects`) y atajo `⌘K` para salto rápido.
3. **Métricas de Salud del Motor (Hot Telemetry):**
   - `INDEXADO`: Tamaño total acumulado (`412.8 GB / 1.25M archivos`).
   - `LATENCIA ESCANEO`: Tiempo de respuesta del colector concurrent pool (`18.4 ms`).
   - `RAM BACKEND`: Huella en memoria ultraligera del ejecutable compilado (`24.8 MB`).
4. **Acciones Primarias:**
   - Botón secundario `[Exportar]` (JSON/CSV) y botón de acento azul `[Re-indexar]`.

### 4.2 Panel Lateral Derecho (Live Process I/O Telemetry)
- **Frecuencia de Actualización:** Transmisión continua a 1.0 Hz vía `/ws/io-stream`.
- **KPI Cards Superiores:**
  - `LECTURA TOTAL`: Valor en grande (`34.2 MB/s`) con flecha hacia abajo (`↓`) e indicador de pico (`Pico: 248.6 MB/s • Cache 94%`).
  - `ESCRITURA TOTAL`: Valor en grande (`8.4 MB/s`) con flecha hacia arriba (`↑`) y estado de búfer NVMe.
- **Buscador Reactivo de Procesos:**
  - Input con icono de lupa y texto: `Filtrar por proceso, binario o PID...`.
- **Tabla de Procesos con Métricas en Vivo:**
  - Columnas: `PROCESO / PID`, `LECTURA`, `ESCRITURA`, `% I/O`.
  - Cada fila incluye nombre del binario (`git-lfs`, `postgres`, `rust-analyzer`, `vite:build`), subcomando o estado del hilo (`fetch`, `WAL sync`, `index`, `bundle`), tasas numéricas e indicador de barra porcentual coloreada según carga.
- **Card de Diagnóstico NVMe (Pie de Barra Lateral):**
  - Barra de progreso de partición APFS/NTFS (`587 GB disp. de 1.0 TB`).
  - Diagnóstico de salud SMART: `Salud: 100% SMART`.

---

## 5. Especificación Detallada por Vista

---

### Vista 1: Grafo de Nodos (Modern Desktop - Bubble Tree Graph)
*Referencia:* `{{DATA:SCREEN:SCREEN_7}}`

#### Propósito:
Visualización no lineal de topología orgánica de carpetas basada en física de partículas (*force-directed spring-repel*), proyectando la relación de proximidad y tamaño relativo.

#### Componentes Clave:
1. **Lienzo Infinito (Canvas 2D):**
   - Fondo con micro-cuadrícula punteada técnica de espaciado regular (patrón de puntos grises sobre `#0b0e14`).
   - Soporte para eventos de panning suave mediante arrastre y zoom semántico con rueda o controles flotantes `[+]` `[-]`.
2. **Nodos de Directorio (Bubbles):**
   - **Radio Logarítmico:** Radio calculado proporcional a `log10(size)`, evitando que carpetas gigantescas como `Projects` (184.2 GB) absorban o eclipsen subdirectorios livianos como `vendor` (4.2 GB).
   - **Codificación por Color:** Anillos perimetrales luminosos con grosor de 2px según la escala cromática (rojo para `checkpoints`, azul para `Projects`, verde para `public`).
   - **Tipografía en Nodo:** Nombre del directorio en negrita centrado y tamaño formateado debajo en fuente monoespaciada de alto contraste.
   - **Enlaces de Bézier:** Conexiones curvas sutiles entre nodos padre e hijo (`#334155` con opacidad calibrada).
3. **Barra de Herramientas de Grafo:**
   - Conmutador de física: Botón `[Física: ON/OFF]` para congelar el cálculo de fuerzas cuando se requiere inspección fija.
   - Conmutador de archivos: Botón `[Archivos: ON/OFF]` para ocultar archivos sueltos y centrarse exclusivamente en ramas de carpetas.
   - Botón `[Centrar / Fit]` para encuadre automático del grafo en pantalla.

---

### Vista 2: Treemap View (Squarified Hierarchy)
*Referencia:* `{{DATA:SCREEN:SCREEN_5}}`

#### Propósito:
Visualización rectangular exhaustiva del 100% del espacio en disco proyectado en un plano 2D euclidiano, optimizada para detectar rápidamente "monstruos de almacenamiento" (*space hogs*).

#### Componentes Clave:
1. **Algoritmo de Mosaico (Tessellation Engine):**
   - Implementación del algoritmo `Squarified` (*Bruls-Huizing-van Wijk*) para preservar relaciones de aspecto cercanas a 1:1 (cuadrados) y evitar rectángulos alargados difíciles de rotular.
   - Opciones secundarias en toolbar: `Dice` y `Binary`.
2. **Jerarquía Visual de Celdas:**
   - **Bordado de Contenedores:** Los contenedores principales (`ml-models 78.5 GB`, `frontend 62.4 GB`) cuentan con una cabecera con icono de carpeta, porcentaje relativo (`42.6%`, `33.8%`) y recuento de sub-módulos.
   - **Sub-bloques Anidados:** Cada subcarpeta (`checkpoints 52.1 GB`, `dataset_raw 24.2 GB`, `node_modules 28.4 GB`, `.next 18.1 GB`) se empaqueta proporcionalmente dentro de su celda madre.
   - **Separadores y Bordes:** Líneas de separación de 1px a 2px en `#1e293b` y `#334155` que garantizan un contraste superior a 3.0:1 para elementos gráficos esenciales.
3. **Barra de Filtros del Treemap:**
   - Selector cromático: `Heatmap (Tamaño)` o por tipo de archivo.
   - Control de profundidad: `Nivel: 3` con selectores `+` y `-`.
   - Umbral de visibilidad: Chip interactivo `> 50 MB` para podar micro-archivos que generen ruido visual.

---

### Vista 3: Sunburst View (Concentric Radial Partition)
*Referencia:* `{{DATA:SCREEN:SCREEN_3}}`

#### Propósito:
Visualización concéntrica multinivel en coordenadas polares que muestra con máxima elegancia la profundidad del árbol de directorios y el balance angular de las ramas del sistema de archivos.

#### Componentes Clave:
1. **Estructura Concéntrica de Anillos:**
   - **Núcleo Central (Raíz):** Círculo central con icono de carpeta, nombre del directorio raíz (`Projects`), peso total (`184.2 GB`) y etiqueta `100% TOTAL`. Funciona como ancla visual.
   - **Anillo 1 (Nivel 1 de Ramas):** Arcos proporcionales correspondientes a las carpetas raíz (`ml-models` 78.5 GB en sector superior/derecho; `frontend` 62.4 GB en sector inferior/izquierdo; `design-assets` 28.5 GB; `backend-go` 14.8 GB).
   - **Anillos 2, 3 y 4 (Subdirectorios Exteriores):** Proyección radial hacia la periferia con división angular estricta preservando la suma acumulada de los arcos hijos respecto al arco padre.
2. **Barra de Parámetros Radiales:**
   - Geometría angular: Selector entre `360° Completo` (rueda completa) y `180° Semicírculo` (abanico frontal).
   - Modo de cálculo angular: Ponderación por capacidad `Bytes (Capacidad)` o por cantidad numérica de inodos.
   - Profundidad radial: Selector `Profundidad: L4` con botones de incremento/decremento.
   - Alternador de visibilidad de etiquetas radiales (`Etiquetas: ON/OFF`).

---

## 6. Inspector Contextual Flotante (Glassmorphism Modal Popover)

Presente de manera coherente en las 3 vistas al enfocar o hacer clic en un nodo (`node_modules` en los ejemplos documentados):

```
+-------------------------------------------------------------+
|  [📁] node_modules  [● Nivel 3]                   [✕ Cerrar]|
|  Ruta: .../frontend/node_modules                            |
+-------------------------------------------------------------+
|  ESPACIO OCUPADO: 28.4 GB       INODOS TOTALES: 148,290     |
|  (15.4% del volumen total)      (45.5% de frontend)         |
+-------------------------------------------------------------+
|  PAQUETES / ARCHIVOS MÁS PESADOS:                           |
|  - @tensorflow/tfjs-node .......................... 1.4 GB  |
|  - electron/dist .................................. 980 MB  |
|  - esbuild (bin-darwin) ........................... 740 MB  |
+-------------------------------------------------------------+
|  [🔍 Hacer raíz / Zoom]     [📂 En Finder]     [🗑️ Purgar]  |
+-------------------------------------------------------------+
```

### Características Técnicas del Inspector:
1. **Efecto de Superficie:** `backdrop-filter: blur(16px)`, fondo `rgba(15, 20, 28, 0.85)`, borde `1px solid rgba(255, 255, 255, 0.1)`.
2. **Acciones Operativas:**
   - `[Hacer raíz / Zoom In]`: Re-centra la vista activa estableciendo este subdirectorio como nueva raíz temporal.
   - `[En Finder / Explorador]`: Invoca la API nativa del SO para abrir la carpeta en el explorador de archivos.
   - `[Purgar]`: Acción de limpieza rápida (con estilo rojo de advertencia y confirmación modal previa para directorios temporales de dependencias o caches).

---

## 7. Requisitos de Accesibilidad (WCAG 2.1 / 2.2 AA)

1. **Navegación por Teclado:**
   - La barra de navegación de vistas implementa `role="tablist"` con pestañas `role="tab"` y estado `aria-selected="true"`.
   - Soporte para atajos de teclado globales: `⌘K` / `Ctrl+K` para buscador de rutas y `Tab` / flechas direccionales para alternar entre controles e inspectores.
2. **Foco Visible de Alto Contraste:**
   - Todos los elementos interactivos aplican una regla uniforme:
     ```css
     :focus-visible {
       outline: 2px solid #38bdf8 !important;
       outline-offset: 2px !important;
       box-shadow: 0 0 0 4px rgba(56, 189, 248, 0.25) !important;
     }
     ```
3. **Telemetría no Saturante para Lectores de Pantalla:**
   - El panel de E/S WebSocket a 1 Hz implementa `role="status"` y descripciones discretas, evitando interrupciones continuas por voz cada segundo a menos que se sobrepasen umbrales de advertencia crítica.

---

## 8. Guía de Exportación e Integración de Código

- **Frontend:** HTML5 semántico + CSS moderno (o Tailwind CSS) + Canvas 2D nativo en Vanilla JS.
- **Sin Dependencias Pesadas:** Libre de frameworks reactivos pesados o librerías gráficas de cientos de kilobytes, permitiendo una compilación directa en Go con `//go:embed` para un binario autónomo inferior a 15 MB.
