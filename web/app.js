/**
 * ============================================================================
 * DiscoScope — High-Performance Canvas Graph Engine & Telemetry Client
 * Zero-Bloat Vanilla JS (Phase 4 Implementation)
 * ============================================================================
 */
(function () {
  'use strict';

  // --- Constants & Config ---
  const KB = 1024;
  const MB = 1024 * KB;
  const GB = 1024 * MB;

  const DAMPING = 0.88;
  const SPRING_K = 0.042;
  const BASE_REPEL_K = 9500;
  const MAX_VELOCITY = 26;
  const MIN_ZOOM = 0.05;
  const MAX_ZOOM = 5.0;
  const MAX_TOP_CHILDREN = 14;

  // --- DOM References ---
  const canvas = document.getElementById('canvas');
  const ctx = canvas.getContext('2d', { alpha: false });
  const canvasPanel = document.getElementById('canvas-panel');
  const tooltip = document.getElementById('canvas-tooltip');
  const canvasOverlay = document.getElementById('canvas-overlay');
  const overlayMsg = document.getElementById('overlay-msg');
  const hudBreadcrumbs = document.getElementById('hud-breadcrumbs');
  const nodeCountEl = document.getElementById('canvas-node-count');

  // Header Badges & Inputs
  const scanInput = document.getElementById('scan-path-input');
  const btnScan = document.getElementById('btn-scan');
  const btnRescan = document.getElementById('btn-rescan');
  const hdrPath = document.getElementById('hdr-path');
  const hdrSize = document.getElementById('hdr-size');
  const hdrItems = document.getElementById('hdr-items');
  const hdrDuration = document.getElementById('hdr-duration');
  const hdrMemory = document.getElementById('hdr-memory');
  const wsPill = document.getElementById('ws-pill');
  const wsStatusText = document.getElementById('ws-status-text');

  // HUD Controls
  const btnZoomIn = document.getElementById('btn-zoom-in');
  const btnZoomOut = document.getElementById('btn-zoom-out');
  const btnFitView = document.getElementById('btn-fit-view');
  const btnTogglePhysics = document.getElementById('btn-toggle-physics');
  const btnToggleFilterFiles = document.getElementById('btn-toggle-filter-files');
  const btnExpandAll = document.getElementById('btn-expand-all');
  const btnCollapseAll = document.getElementById('btn-collapse-all');
  const physicsIcon = document.getElementById('physics-icon');
  const filterIcon = document.getElementById('filter-icon');
  const filterLabel = document.getElementById('filter-label');
  const spacingSlider = document.getElementById('spacing-slider');
  const spacingValEl = document.getElementById('spacing-val');
  const btnViewGraph = document.getElementById('btn-view-graph');
  const btnViewTreemap = document.getElementById('btn-view-treemap');
  const btnViewSunburst = document.getElementById('btn-view-sunburst');
  const btnSunburstUp = document.getElementById('btn-sunburst-up');
  const hudPhysicsDivider = document.getElementById('hud-physics-divider');
  const hudPhysicsGroup = document.getElementById('hud-physics-group');
  const hudSpacingDivider = document.getElementById('hud-spacing-divider');
  const hudSpacingGroup = document.getElementById('hud-spacing-group');
  const hudExpandDivider = document.getElementById('hud-expand-divider');
  const hudExpandGroup = document.getElementById('hud-expand-group');
  const hudGraphControls = document.getElementById('hud-graph-controls');
  const hudTreemapControls = document.getElementById('hud-treemap-controls');
  const hudSunburstControls = document.getElementById('hud-sunburst-controls');

  // Treemap Controls
  const btnTmDepth2 = document.getElementById('btn-tm-depth-2');
  const btnTmDepth3 = document.getElementById('btn-tm-depth-3');
  const btnTmDepth4 = document.getElementById('btn-tm-depth-4');
  const btnTmThreshold = document.getElementById('btn-tm-threshold');
  const tmThreshIcon = document.getElementById('tm-thresh-icon');

  // Sunburst Controls
  const btnSbGeom = document.getElementById('btn-sb-geom');
  const sbGeomLabel = document.getElementById('sb-geom-label');
  const btnSbDepth2 = document.getElementById('btn-sb-depth-2');
  const btnSbDepth3 = document.getElementById('btn-sb-depth-3');
  const btnSbDepth4 = document.getElementById('btn-sb-depth-4');
  const btnSbLabels = document.getElementById('btn-sb-labels');
  const sbLabelsLabel = document.getElementById('sb-labels-label');

  // Export Dropdown
  const btnExportToggle = document.getElementById('btn-export-toggle');
  const exportDropdownMenu = document.getElementById('export-dropdown-menu');
  const btnExportJson = document.getElementById('btn-export-json');
  const btnExportCsv = document.getElementById('btn-export-csv');

  // Floating Contextual Inspector (DESIGN.md §6)
  const contextInspector = document.getElementById('context-inspector');
  const ciHeader = document.getElementById('ci-header');
  const ciDragHandle = document.getElementById('ci-drag-handle');
  const ciIcon = document.getElementById('ci-icon');
  const ciName = document.getElementById('ci-name');
  const ciBadge = document.getElementById('ci-badge');
  const ciPath = document.getElementById('ci-path');
  const btnCiClose = document.getElementById('btn-ci-close');
  const ciSize = document.getElementById('ci-size');
  const ciSizeSub = document.getElementById('ci-size-sub');
  const ciItems = document.getElementById('ci-items');
  const ciItemsSub = document.getElementById('ci-items-sub');
  const ciTopList = document.getElementById('ci-top-list');
  const btnCiRoot = document.getElementById('btn-ci-root');
  const btnCiCopyPath = document.getElementById('btn-ci-copy-path');
  const ciCopyText = document.getElementById('ci-copy-text');
  let inspectorUserPos = null;
  let isDraggingInspector = false;
  // Telemetry KPIs & Diagnostics (DESIGN.md §4.2)
  const ioKpiReadVal = document.getElementById('io-kpi-read-val');
  const ioKpiReadPeak = document.getElementById('io-kpi-read-peak');
  const ioKpiWriteVal = document.getElementById('io-kpi-write-val');
  const ioKpiWritePeak = document.getElementById('io-kpi-write-peak');
  const diagVolumeUsage = document.getElementById('diag-volume-usage');
  const diagBarFill = document.getElementById('diag-bar-fill');

  // Sidebar Controls
  const ioSidebar = document.getElementById('io-sidebar');
  const btnToggleSidebar = document.getElementById('btn-toggle-sidebar');
  const sidebarToggleIcon = document.getElementById('sidebar-toggle-icon');
  const ioSearchInput = document.getElementById('io-search-input');
  const btnClearSearch = document.getElementById('btn-clear-search');
  const ioTbody = document.getElementById('io-tbody');
  const ioTotalRead = document.getElementById('io-total-read');
  const ioTotalWrite = document.getElementById('io-total-write');
  const ioTable = document.getElementById('io-table');
  const btnModeGrouped = document.getElementById('btn-mode-grouped');
  const btnModeIndividual = document.getElementById('btn-mode-individual');
  const thNameLabel = document.getElementById('th-name-label');
  const thPidLabel = document.getElementById('th-pid-label');
  const ttTypePill = document.getElementById('tt-type-pill');
  const ttName = document.getElementById('tt-name');
  const ttPath = document.getElementById('tt-path');
  const ttSize = document.getElementById('tt-size');
  const ttPercent = document.getElementById('tt-percent');
  const ttFiles = document.getElementById('tt-files');
  const ttDirs = document.getElementById('tt-dirs');
  const ttCellFiles = document.getElementById('tt-cell-files');
  const ttCellDirs = document.getElementById('tt-cell-dirs');
  const ttHint = document.getElementById('tt-hint');

  // --- State Variables ---
  let dpr = window.devicePixelRatio || 1;
  let viewWidth = 800;
  let viewHeight = 600;

  // Camera
  let panX = 0;
  let panY = 0;
  let zoom = 1.0;

  // Graph Data
  const nodes = new Map(); // id (path) -> Node
  let links = [];          // Array of { source, target, idealDist }
  let rootNodeId = null;
  let activeNavPath = '';
  let currentScanData = null;
  let spacingMultiplier = 1.35;

  // Simulation Flags & Physics Energy (Annealed Physics)
  let physicsEnabled = true;
  let physicsAlpha = 1.0;
  let filterSmallFiles = false;

  // View Mode Tri-Mode (DESIGN.md §4: 'graph' | 'treemap' | 'sunburst')
  let currentViewMode = 'graph';

  // Treemap Engine State (DESIGN.md §5 Vista 2)
  let treemapRootPath = null;
  let treemapData = null;
  let treemapParentPath = null;
  let treemapCells = [];
  let hoveredTreemapCell = null;
  let treemapDepth = 3;
  let treemapThresholdActive = false;
  const treemapThresholdBytes = 50 * MB;

  // Sunburst Engine State (DESIGN.md §5 Vista 3)
  let sunburstRootPath = null;
  let sunburstData = null;
  let sunburstParentPath = null;
  let sunburstAngleMode = '360'; // '360' | '180'
  let sunburstMaxDepth = 4;
  let sunburstShowLabels = true;
  const sunburstCache = new Map(); // path -> NodeDTO
  let sunburstSectors = [];
  let hoveredSector = null;
  let sunburstPanX = 0;
  let sunburstPanY = 0;
  let sunburstZoom = 1.0;

  // Inspector & Shared State
  let inspectedDto = null;
  let peakRead = 0;
  let peakWrite = 0;

  let animFrameId = null;
  let scanPollerTimer = null;
  let statsPollTimer = null;
  let isPanning = false;
  let startMouseX = 0;
  let startMouseY = 0;
  let lastMouseX = 0;
  let lastMouseY = 0;
  let hoveredNode = null;
  let draggedNode = null;
  let dragMoved = false;

  // Process Telemetry State
  let ws = null;
  let wsReconnectTimer = null;
  let wsBackoffMs = 1000;
  let processesData = [];
  const processSparkHistory = new Map(); // process key -> recent % I/O samples (for Variant 3)
  let telemetryGroupedMode = true; // true = grouped by executable (default), false = individual by PID
  let sortCol = 'percent';
  let sortAsc = false;
  let searchFilter = '';

  // Live UI Design Variant State (1-5) & Color Mode
  let currentVariant = '1';
  let colorMode = 'tiers'; // 'tiers' (absolute GB) | 'relative' (% of root)
  let userSidebarPreference = null; // null | boolean (true = collapsed)
  const VARIANT_CANVAS_THEMES = {
    '1': {
      name: 'Vivid Cockpit',
      bg: '#09090b',
      gridType: 'dots',
      gridStep: 30,
      gridColor: 'rgba(255, 255, 255, 0.08)',
      gridDotRadius: 0.9,
      linkStyle: 'bezier',
      linkBase: 'rgba(255, 255, 255, 0.14)',
      linkChild: 'rgba(56, 189, 248, 0.48)',
      linkActive: '#38bdf8',
      nodeSurface: '#121216',
      nodeActiveGlow: '#fafafa',
      labelBg: 'rgba(17, 17, 20, 0.94)',
      labelBorder: 'rgba(255, 255, 255, 0.15)',
      labelText: '#fafafa',
      labelSizeText: '#a1a1aa',
      labelRadius: 5,
      treemapGap: 1.5,
      treemapRadius: 3,
      treemapStroke: '#09090b',
      treemapHoverStroke: '#ffffff',
      treemapText: '#ffffff',
      treemapSubText: 'rgba(255, 255, 255, 0.82)',
      sunburstBorder: '#09090b',
      sunburstHoverStroke: '#ffffff',
      sunburstGuide: 'rgba(255, 255, 255, 0.06)',
      sunburstCoreBg: '#121216',
      sunburstCoreStroke: 'rgba(255, 255, 255, 0.24)',
      sunburstCoreText: '#fafafa',
      sunburstCoreSub: '#a1a1aa',
      sunburstCoreAccent: '#38bdf8',
      sunburstLabelBg: 'rgba(17, 17, 20, 0.90)',
      sunburstLabelBorder: 'rgba(255, 255, 255, 0.16)',
      sunburstLabelText: '#fafafa',
      palette: {
        light:   { dirFill: '#10b981', dirFillEnd: '#047857', dirStroke: '#6ee7b7', dirText: '#ffffff', fileFill: 'rgba(16, 185, 129, 0.72)',  fileStroke: '#6ee7b7', tmFill: '#059669', sunFill: '#10b981' },
        med:     { dirFill: '#3b82f6', dirFillEnd: '#1d4ed8', dirStroke: '#93c5fd', dirText: '#ffffff', fileFill: 'rgba(59, 130, 246, 0.72)',  fileStroke: '#93c5fd', tmFill: '#2563eb', sunFill: '#3b82f6' },
        heavy:   { dirFill: '#f59e0b', dirFillEnd: '#b45309', dirStroke: '#fde68a', dirText: '#ffffff', fileFill: 'rgba(245, 158, 11, 0.76)',  fileStroke: '#fcd34d', tmFill: '#d97706', sunFill: '#f59e0b' },
        massive: { dirFill: '#f43f5e', dirFillEnd: '#be123c', dirStroke: '#fda4af', dirText: '#ffffff', fileFill: 'rgba(244, 63, 94, 0.78)',   fileStroke: '#fda4af', tmFill: '#e11d48', sunFill: '#f43f5e' },
        cluster: { dirFill: '#475569', dirFillEnd: '#334155', dirStroke: '#94a3b8', dirText: '#f8fafc', fileFill: 'rgba(100, 116, 139, 0.65)', fileStroke: '#94a3b8', tmFill: '#334155', sunFill: '#475569' }
      }
    },
    '2': {
      name: 'Spatial Studio',
      bg: '#0b0c10',
      gridType: 'crosshair',
      gridStep: 36,
      gridColor: 'rgba(255, 255, 255, 0.08)',
      gridDotRadius: 1.0,
      linkStyle: 'bezier',
      linkBase: 'rgba(255, 255, 255, 0.16)',
      linkChild: 'rgba(96, 165, 250, 0.55)',
      linkActive: '#60a5fa',
      nodeSurface: '#13161d',
      nodeActiveGlow: '#ffffff',
      labelBg: 'rgba(18, 21, 28, 0.94)',
      labelBorder: 'rgba(255, 255, 255, 0.16)',
      labelText: '#f9fafb',
      labelSizeText: '#9ca3af',
      labelRadius: 999,
      treemapGap: 3,
      treemapRadius: 6,
      treemapStroke: 'rgba(255, 255, 255, 0.16)',
      treemapHoverStroke: '#ffffff',
      treemapText: '#ffffff',
      treemapSubText: 'rgba(255, 255, 255, 0.85)',
      sunburstBorder: '#0b0c10',
      sunburstHoverStroke: '#ffffff',
      sunburstGuide: 'rgba(255, 255, 255, 0.07)',
      sunburstCoreBg: '#13161d',
      sunburstCoreStroke: '#60a5fa',
      sunburstCoreText: '#f9fafb',
      sunburstCoreSub: '#9ca3af',
      sunburstCoreAccent: '#60a5fa',
      sunburstLabelBg: 'rgba(18, 21, 28, 0.92)',
      sunburstLabelBorder: 'rgba(255, 255, 255, 0.16)',
      sunburstLabelText: '#f9fafb',
      palette: {
        light:   { dirFill: '#14b8a6', dirFillEnd: '#0f766e', dirStroke: '#5eead4', dirText: '#ffffff', fileFill: 'rgba(20, 184, 166, 0.72)',  fileStroke: '#5eead4', tmFill: '#0d9488', sunFill: '#14b8a6' },
        med:     { dirFill: '#3b82f6', dirFillEnd: '#1e40af', dirStroke: '#93c5fd', dirText: '#ffffff', fileFill: 'rgba(59, 130, 246, 0.74)',  fileStroke: '#93c5fd', tmFill: '#2563eb', sunFill: '#3b82f6' },
        heavy:   { dirFill: '#f59e0b', dirFillEnd: '#b45309', dirStroke: '#fcd34d', dirText: '#ffffff', fileFill: 'rgba(245, 158, 11, 0.76)',  fileStroke: '#fcd34d', tmFill: '#d97706', sunFill: '#f59e0b' },
        massive: { dirFill: '#ef4444', dirFillEnd: '#b91c1c', dirStroke: '#fca5a5', dirText: '#ffffff', fileFill: 'rgba(239, 68, 68, 0.78)',   fileStroke: '#fca5a5', tmFill: '#dc2626', sunFill: '#ef4444' },
        cluster: { dirFill: '#475569', dirFillEnd: '#334155', dirStroke: '#94a3b8', dirText: '#f8fafc', fileFill: 'rgba(100, 116, 139, 0.65)', fileStroke: '#94a3b8', tmFill: '#334155', sunFill: '#475569' }
      }
    },
    '3': {
      name: 'Tri-Pane Explorer',
      bg: '#0a0d12',
      gridType: 'lines',
      gridStep: 44,
      gridColor: 'rgba(51, 65, 85, 0.24)',
      gridDotRadius: 1.0,
      linkStyle: 'taut',
      linkBase: '#334155',
      linkChild: 'rgba(34, 211, 238, 0.55)',
      linkActive: '#22d3ee',
      nodeSurface: '#0f131a',
      nodeActiveGlow: '#22d3ee',
      labelBg: 'rgba(15, 19, 26, 0.96)',
      labelBorder: '#334155',
      labelText: '#f8fafc',
      labelSizeText: '#22d3ee',
      labelRadius: 2,
      treemapGap: 1,
      treemapRadius: 0,
      treemapStroke: '#0a0d12',
      treemapHoverStroke: '#22d3ee',
      treemapText: '#ffffff',
      treemapSubText: 'rgba(255, 255, 255, 0.84)',
      sunburstBorder: '#0a0d12',
      sunburstHoverStroke: '#22d3ee',
      sunburstGuide: 'rgba(34, 211, 238, 0.12)',
      sunburstCoreBg: '#0f131a',
      sunburstCoreStroke: '#22d3ee',
      sunburstCoreText: '#f8fafc',
      sunburstCoreSub: '#94a3b8',
      sunburstCoreAccent: '#22d3ee',
      sunburstLabelBg: 'rgba(15, 19, 26, 0.94)',
      sunburstLabelBorder: '#334155',
      sunburstLabelText: '#f8fafc',
      palette: {
        light:   { dirFill: '#10b981', dirFillEnd: '#065f46', dirStroke: '#34d399', dirText: '#ffffff', fileFill: 'rgba(16, 185, 129, 0.75)', dirBar: '#10b981', fileStroke: '#34d399', tmFill: '#047857', sunFill: '#10b981' },
        med:     { dirFill: '#0ea5e9', dirFillEnd: '#0369a1', dirStroke: '#38bdf8', dirText: '#ffffff', fileFill: 'rgba(14, 165, 233, 0.75)', dirBar: '#38bdf8', fileStroke: '#7dd3fc', tmFill: '#0284c7', sunFill: '#0ea5e9' },
        heavy:   { dirFill: '#f59e0b', dirFillEnd: '#b45309', dirStroke: '#fbbf24', dirText: '#ffffff', fileFill: 'rgba(245, 158, 11, 0.78)', dirBar: '#f59e0b', fileStroke: '#fcd34d', tmFill: '#d97706', sunFill: '#f59e0b' },
        massive: { dirFill: '#f43f5e', dirFillEnd: '#9f1239', dirStroke: '#fb7185', dirText: '#ffffff', fileFill: 'rgba(244, 63, 94, 0.80)',  dirBar: '#f43f5e', fileStroke: '#fda4af', tmFill: '#be123c', sunFill: '#f43f5e' },
        cluster: { dirFill: '#475569', dirFillEnd: '#1e293b', dirStroke: '#94a3b8', dirText: '#f8fafc', fileFill: 'rgba(100, 116, 139, 0.65)', dirBar: '#64748b', fileStroke: '#94a3b8', tmFill: '#334155', sunFill: '#475569' }
      }
    },
    '4': {
      name: 'Bento Studio',
      bg: '#090d18',
      gridType: 'dots',
      gridStep: 32,
      gridColor: 'rgba(148, 163, 184, 0.16)',
      gridDotRadius: 1.0,
      linkStyle: 'bezier',
      linkBase: 'rgba(148, 163, 184, 0.25)',
      linkChild: 'rgba(125, 211, 252, 0.55)',
      linkActive: '#7dd3fc',
      nodeSurface: 'rgba(24, 31, 52, 0.85)',
      nodeActiveGlow: '#ffffff',
      labelBg: 'rgba(22, 28, 48, 0.90)',
      labelBorder: 'rgba(255, 255, 255, 0.18)',
      labelText: '#f8fafc',
      labelSizeText: '#cbd5e1',
      labelRadius: 999,
      treemapGap: 4,
      treemapRadius: 8,
      treemapStroke: 'rgba(255, 255, 255, 0.22)',
      treemapHoverStroke: '#ffffff',
      treemapText: '#ffffff',
      treemapSubText: 'rgba(255, 255, 255, 0.85)',
      sunburstBorder: 'rgba(9, 13, 24, 0.72)',
      sunburstHoverStroke: '#ffffff',
      sunburstGuide: 'rgba(255, 255, 255, 0.08)',
      sunburstCoreBg: 'rgba(24, 31, 52, 0.88)',
      sunburstCoreStroke: 'rgba(255, 255, 255, 0.28)',
      sunburstCoreText: '#f8fafc',
      sunburstCoreSub: '#cbd5e1',
      sunburstCoreAccent: '#7dd3fc',
      sunburstLabelBg: 'rgba(22, 28, 48, 0.88)',
      sunburstLabelBorder: 'rgba(255, 255, 255, 0.20)',
      sunburstLabelText: '#f8fafc',
      palette: {
        light:   { dirFill: '#34d399', dirFillEnd: '#059669', dirStroke: '#a7f3d0', dirText: '#ffffff', fileFill: 'rgba(52, 211, 153, 0.72)',  fileStroke: '#a7f3d0', tmFill: '#059669', sunFill: '#34d399' },
        med:     { dirFill: '#60a5fa', dirFillEnd: '#2563eb', dirStroke: '#bfdbfe', dirText: '#ffffff', fileFill: 'rgba(96, 165, 250, 0.74)',  fileStroke: '#bfdbfe', tmFill: '#2563eb', sunFill: '#60a5fa' },
        heavy:   { dirFill: '#fbbf24', dirFillEnd: '#d97706', dirStroke: '#fef08a', dirText: '#ffffff', fileFill: 'rgba(251, 191, 36, 0.76)',  fileStroke: '#fef08a', tmFill: '#d97706', sunFill: '#fbbf24' },
        massive: { dirFill: '#fb7185', dirFillEnd: '#e11d48', dirStroke: '#fecdd3', dirText: '#ffffff', fileFill: 'rgba(251, 113, 133, 0.78)', fileStroke: '#fecdd3', tmFill: '#e11d48', sunFill: '#fb7185' },
        cluster: { dirFill: '#64748b', dirFillEnd: '#475569', dirStroke: '#cbd5e1', dirText: '#f8fafc', fileFill: 'rgba(100, 116, 139, 0.68)', fileStroke: '#cbd5e1', tmFill: '#475569', sunFill: '#64748b' }
      }
    },
    '5': {
      name: 'Swiss Daylight Studio',
      bg: '#f1f4f8',
      gridType: 'dots',
      gridStep: 28,
      gridColor: 'rgba(100, 116, 139, 0.25)',
      gridDotRadius: 0.9,
      linkStyle: 'bezier',
      linkBase: '#94a3b8',
      linkChild: 'rgba(37, 99, 235, 0.55)',
      linkActive: '#ff4f00',
      nodeSurface: '#ffffff',
      nodeActiveGlow: '#ff4f00',
      labelBg: 'rgba(255, 255, 255, 0.97)',
      labelBorder: '#cbd5e1',
      labelText: '#0f172a',
      labelSizeText: '#475569',
      labelRadius: 4,
      treemapGap: 2,
      treemapRadius: 3,
      treemapStroke: '#ffffff',
      treemapHoverStroke: '#0f172a',
      treemapText: '#ffffff',
      treemapSubText: 'rgba(255, 255, 255, 0.88)',
      sunburstBorder: '#ffffff',
      sunburstHoverStroke: '#0f172a',
      sunburstGuide: 'rgba(15, 23, 42, 0.08)',
      sunburstCoreBg: '#ffffff',
      sunburstCoreStroke: '#0f172a',
      sunburstCoreText: '#0f172a',
      sunburstCoreSub: '#475569',
      sunburstCoreAccent: '#ff4f00',
      sunburstLabelBg: 'rgba(255, 255, 255, 0.95)',
      sunburstLabelBorder: '#cbd5e1',
      sunburstLabelText: '#0f172a',
      palette: {
        light:   { dirFill: '#10b981', dirFillEnd: '#059669', dirStroke: '#047857', dirText: '#ffffff', fileFill: '#34d399', fileStroke: '#059669', tmFill: '#10b981', sunFill: '#10b981' },
        med:     { dirFill: '#3b82f6', dirFillEnd: '#2563eb', dirStroke: '#1d4ed8', dirText: '#ffffff', fileFill: '#60a5fa', fileStroke: '#2563eb', tmFill: '#2563eb', sunFill: '#3b82f6' },
        heavy:   { dirFill: '#f59e0b', dirFillEnd: '#d97706', dirStroke: '#b45309', dirText: '#ffffff', fileFill: '#fbbf24', fileStroke: '#d97706', tmFill: '#d97706', sunFill: '#f59e0b' },
        massive: { dirFill: '#ef4444', dirFillEnd: '#dc2626', dirStroke: '#b91c1c', dirText: '#ffffff', fileFill: '#f87171', fileStroke: '#dc2626', tmFill: '#dc2626', sunFill: '#ef4444' },
        cluster: { dirFill: '#94a3b8', dirFillEnd: '#64748b', dirStroke: '#475569', dirText: '#ffffff', fileFill: '#cbd5e1', fileStroke: '#64748b', tmFill: '#64748b', sunFill: '#94a3b8' }
      }
    }
  };

  function getActiveTheme() {
    return VARIANT_CANVAS_THEMES[currentVariant] || VARIANT_CANVAS_THEMES['1'];
  }

  function updateColorLegend() {
    const l1 = document.getElementById('legend-l1');
    const l2 = document.getElementById('legend-l2');
    const l3 = document.getElementById('legend-l3');
    const l4 = document.getElementById('legend-l4');
    const btn = document.getElementById('btn-color-mode');
    const lbl = document.getElementById('color-mode-label');

    if (colorMode === 'relative') {
      if (l1) l1.textContent = '< 3%';
      if (l2) l2.textContent = '3% – 12%';
      if (l3) l3.textContent = '12% – 30%';
      if (l4) l4.textContent = '> 30%';
      if (lbl) lbl.textContent = 'Color: Relative';
      if (btn) btn.classList.add('active');
    } else {
      if (l1) l1.textContent = '< 500 MB';
      if (l2) l2.textContent = '500 MB – 5 GB';
      if (l3) l3.textContent = '5 GB – 20 GB';
      if (l4) l4.textContent = '> 20 GB';
      if (lbl) lbl.textContent = 'Color: Tiers';
      if (btn) btn.classList.remove('active');
    }
  }

  function recolorAllViews() {
    nodes.forEach(n => {
      n.color = n.isOthersCluster ? getClusterColor() : getNodeColor(n.size, n.isDir, n.parentSize);
    });
    if (currentViewMode === 'treemap') {
      buildTreemapLayout();
    } else if (currentViewMode === 'sunburst') {
      buildSunburstSectors();
    }
    renderDirRankList();
  }

  function setColorMode(mode) {
    colorMode = mode === 'relative' ? 'relative' : 'tiers';
    updateColorLegend();
    recolorAllViews();
  }

  function applyVariant(variantId, persist = true) {
    const v = /^[1-5]$/.test(String(variantId)) ? String(variantId) : '1';
    currentVariant = v;
    document.body.setAttribute('data-variant', v);

    document.querySelectorAll('.variant-pill[data-set-variant]').forEach(btn => {
      const isMatch = btn.getAttribute('data-set-variant') === v;
      btn.classList.toggle('active', isMatch);
      btn.setAttribute('aria-pressed', isMatch ? 'true' : 'false');
    });

    // Variant 2 is a 100% spatial canvas with on-demand telemetry drawer
    if (ioSidebar) {
      if (v === '2') {
        ioSidebar.classList.add('collapsed');
        if (sidebarToggleIcon) sidebarToggleIcon.textContent = '⇤';
      } else if (userSidebarPreference !== true) {
        ioSidebar.classList.remove('collapsed');
        if (sidebarToggleIcon) sidebarToggleIcon.textContent = '⇥';
      }
    }

    if (persist) {
      try {
        localStorage.setItem('discoscope-variant', v);
      } catch (_) {}
      try {
        const url = new URL(window.location.href);
        url.searchParams.set('variant', v);
        window.history.replaceState(null, '', url.toString());
      } catch (_) {}
    }

    recolorAllViews();
    requestAnimationFrame(() => {
      handleResize();
      if (currentViewMode === 'graph' && nodes.size > 0) {
        fitViewToGraph(true);
      }
      if (contextInspector && !contextInspector.classList.contains('hidden') && !inspectorUserPos) {
        const rect = contextInspector.getBoundingClientRect();
        const pos = getDefaultInspectorPos(rect.width, rect.height);
        contextInspector.style.left = `${pos.x}px`;
        contextInspector.style.top = `${pos.y}px`;
      }
    });
  }

  function initVariantSwitcher() {
    let initial = '1';
    try {
      const qp = new URLSearchParams(window.location.search).get('variant');
      if (qp && /^[1-5]$/.test(qp)) {
        initial = qp;
      } else {
        const saved = localStorage.getItem('discoscope-variant');
        if (saved && /^[1-5]$/.test(saved)) initial = saved;
      }
    } catch (_) {}

    document.querySelectorAll('.variant-pill[data-set-variant]').forEach(btn => {
      btn.addEventListener('click', () => {
        applyVariant(btn.getAttribute('data-set-variant'), true);
      });
    });

    updateColorLegend();
    applyVariant(initial, false);
  }

  function updateLinksSpacing() {
    for (const link of links) {
      link.idealDist = (link.source.radius + link.target.radius + 85) * spacingMultiplier;
    }
  }

  function setSpacingMultiplier(val) {
    spacingMultiplier = parseFloat(val);
    if (spacingValEl) {
      spacingValEl.textContent = `${spacingMultiplier.toFixed(1)}x`;
    }
    updateLinksSpacing();
    wakePhysics(0.7);
  }
  // ==========================================================================
  // Helper Utilities
  // ==========================================================================
  function formatBytes(bytes) {
    if (bytes === 0 || !bytes || isNaN(bytes)) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
    const i = Math.floor(Math.log(Math.abs(bytes)) / Math.log(k));
    const val = (bytes / Math.pow(k, i)).toFixed(2);
    return `${parseFloat(val)} ${sizes[i] || 'B'}`;
  }

  function formatRate(bytesSec) {
    return `${formatBytes(bytesSec)}/s`;
  }

  function formatNumber(num) {
    return new Intl.NumberFormat().format(num || 0);
  }

  function escapeHtml(str) {
    if (!str) return '';
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#039;');
  }

  function normalizePath(p) {
    if (!p) return '';
    return p.replace(/\\/g, '/').replace(/\/+$/, '').toLowerCase();
  }

  function findGraphNode(path) {
    if (!path) return null;
    if (nodes.has(path)) return nodes.get(path);
    const targetNorm = normalizePath(path);
    for (const n of nodes.values()) {
      if (normalizePath(n.path) === targetNorm) return n;
    }
    return null;
  }

  // Adaptive Semantic Color Palette (Color-first: Tiers or Relative Heat)
  function getSeverityTag(size, refSize) {
    if (colorMode === 'relative') {
      const rootBytes = (currentScanData && currentScanData.root && currentScanData.root.size) || refSize || size || 1;
      const pct = (size / Math.max(rootBytes, 1)) * 100;
      if (pct >= 30) return 'massive';
      if (pct >= 12) return 'heavy';
      if (pct >= 3) return 'med';
      return 'light';
    }
    if (size < 500 * MB) return 'light';
    if (size < 5 * GB) return 'med';
    if (size < 20 * GB) return 'heavy';
    return 'massive';
  }

  function getClusterColor() {
    const t = getActiveTheme();
    const p = t.palette.cluster;
    return {
      fill: p.dirFill,
      fillEnd: p.dirFillEnd,
      stroke: p.dirStroke,
      text: p.dirText,
      tmFill: p.tmFill,
      sunFill: p.sunFill,
      aura: 'rgba(148, 163, 184, 0.20)',
      tag: 'cluster'
    };
  }

  function getNodeColor(size, isDir, refSize) {
    const t = getActiveTheme();
    const tag = getSeverityTag(size, refSize);
    const p = t.palette[tag];
    return {
      fill: isDir ? p.dirFill : p.fileFill,
      fillEnd: isDir ? (p.dirFillEnd || p.dirFill) : p.fileFill,
      stroke: isDir ? p.dirStroke : p.fileStroke,
      text: p.dirText || '#ffffff',
      tmFill: p.tmFill,
      sunFill: p.sunFill,
      aura: 'rgba(56, 189, 248, 0.16)',
      tag
    };
  }

  function renderDirRankList(targetDto) {
    const listEl = document.getElementById('dir-rank-list');
    const countEl = document.getElementById('dir-rank-count');
    const pathEl = document.getElementById('dir-rank-path');
    if (!listEl) return;

    const dto = targetDto || (currentScanData && currentScanData.root);
    if (!dto || !Array.isArray(dto.children) || dto.children.length === 0) {
      if (countEl) countEl.textContent = '0 items';
      if (pathEl) pathEl.textContent = (dto && dto.path) || '-';
      listEl.innerHTML = '<div class="dir-rank-empty">No child entries</div>';
      return;
    }

    const sorted = [...dto.children].sort((a, b) => (b.size || 0) - (a.size || 0));
    const parentSize = Math.max(dto.size || 1, 1);
    if (countEl) countEl.textContent = `${sorted.length} items`;
    if (pathEl) {
      pathEl.textContent = dto.path || dto.name || '-';
      pathEl.title = dto.path || '';
    }

    let html = '';
    for (const child of sorted.slice(0, 60)) {
      const isDir = Boolean(child.is_dir !== undefined ? child.is_dir : child.isDir);
      const col = getNodeColor(child.size || 0, isDir, parentSize);
      const pct = Math.min(100, ((child.size || 0) / parentSize) * 100);
      const isActive = activeNavPath && normalizePath(activeNavPath) === normalizePath(child.path);
      html += `
        <div class="dir-rank-item ${isActive ? 'active' : ''}" data-rank-path="${escapeHtml(child.path)}" data-is-dir="${isDir ? '1' : '0'}" title="${escapeHtml(child.path)}">
          <div class="dir-rank-row">
            <span class="dir-rank-name">
              <span class="dir-rank-dot" style="background: ${col.fill};"></span>
              <span class="dir-rank-label">${escapeHtml(child.name || child.path)}</span>
            </span>
            <span class="dir-rank-size mono">${formatBytes(child.size || 0)}</span>
          </div>
          <div class="dir-rank-bar-track">
            <div class="dir-rank-bar-fill" style="width: ${Math.max(2, pct).toFixed(1)}%; background: ${col.fill};"></div>
          </div>
        </div>
      `;
    }
    listEl.innerHTML = html;
  }

  // Adaptive Node Radius Scaling
  function calculateRadius(size, isDir) {
    if (!isDir) {
      if (size <= 0) return 7;
      const r = 7 + Math.min(9, Math.log10(size / KB + 1) * 2.2);
      return Math.max(6, Math.min(16, r));
    }

    if (size <= 0) return 15;
    const mb = size / MB;
    if (mb < 5) {
      return 15 + Math.min(8, Math.log2(mb * 5 + 1) * 2.5);
    } else if (mb < 500) {
      return 24 + Math.min(11, Math.log10(mb / 5 + 1) * 5.8);
    } else if (mb < 5000) {
      return 36 + Math.min(16, Math.log10(mb / 500 + 1) * 15);
    } else {
      const gb = size / GB;
      return 52 + Math.min(18, Math.log10(gb / 5 + 1) * 16);
    }
  }

  // Coordinate Transformations
  function screenToWorld(sx, sy) {
    return {
      x: (sx - panX) / zoom,
      y: (sy - panY) / zoom
    };
  }

  function worldToScreen(wx, wy) {
    return {
      x: wx * zoom + panX,
      y: wy * zoom + panY
    };
  }

  // ==========================================================================
  // Graph Engine & Node Management
  function createGraphNode(dto, parentNode = null) {
    const isDir = Boolean(dto.is_dir !== undefined ? dto.is_dir : dto.isDir);
    const radius = dto.radius || calculateRadius(dto.size, isDir);
    const refParentSize = parentNode ? parentNode.size : (dto.parentSize || dto.size || 1);
    const color = dto.color || getNodeColor(dto.size, isDir, refParentSize);

    let x = 0;
    let y = 0;

    if (parentNode) {
      x = parentNode.x;
      y = parentNode.y;
    }

    return {
      id: dto.path,
      path: dto.path,
      name: dto.name || dto.path,
      size: dto.size || 0,
      fileCount: dto.file_count !== undefined ? dto.file_count : (dto.fileCount || 0),
      dirCount: dto.dir_count !== undefined ? dto.dir_count : (dto.dirCount || 0),
      isDir: isDir,
      isOthersCluster: Boolean(dto.isOthersCluster),
      clusterItems: Array.isArray(dto.clusterItems) ? dto.clusterItems : null,
      parentPath: parentNode ? parentNode.path : (dto.parentPath || null),
      parentSize: parentNode ? parentNode.size : (dto.parentSize || dto.size || 1),
      radius: radius,
      color: color,
      loaded: Boolean(dto.loaded),
      expanded: Boolean(dto.expanded),
      rawChildren: Array.isArray(dto.children) ? dto.children : [],
      hasMore: Boolean(dto.has_more),
      x: x,
      y: y,
      vx: 0,
      vy: 0,
      isRoot: !parentNode
    };
  }

  function addSubtreeToGraph(dto, parentNode = null) {
    let node = nodes.get(dto.path);
    if (!node) {
      node = createGraphNode(dto, parentNode);
      nodes.set(node.id, node);
    } else {
      node.size = dto.size;
      node.radius = dto.radius || calculateRadius(dto.size, node.isDir);
      node.color = dto.color || getNodeColor(dto.size, node.isDir, node.parentSize);
      node.fileCount = dto.file_count !== undefined ? dto.file_count : dto.fileCount;
      node.dirCount = dto.dir_count !== undefined ? dto.dir_count : dto.dirCount;
      if (dto.isOthersCluster) {
        node.isOthersCluster = true;
        node.clusterItems = dto.clusterItems;
      }
      if (Array.isArray(dto.children) && dto.children.length > 0) {
        node.rawChildren = dto.children;
      }
    }

    if (parentNode && !links.some(l => l.source.id === parentNode.id && l.target.id === node.id)) {
      links.push({
        source: parentNode,
        target: node,
        idealDist: Math.min(200, (parentNode.radius + node.radius + 65) * spacingMultiplier)
      });
    }

    return node;
  }

  // Unified Store: index DTO tree for fast lookup by path
  function indexDtoTree(dto, map = new Map()) {
    if (!dto || !dto.path) return map;
    map.set(dto.path, dto);
    map.set(normalizePath(dto.path), dto);
    if (Array.isArray(dto.children)) {
      for (const child of dto.children) {
        indexDtoTree(child, map);
      }
    }
    return map;
  }

  // Unified Store: Update live sizes of all loaded graph nodes and sunburst cache
  async function refreshAllLoadedNodeSizes(finalRootDto) {
    if (!finalRootDto) return;
    const dtoMap = indexDtoTree(finalRootDto);

    // 1. Update Graph nodes
    for (const node of nodes.values()) {
      if (node.isOthersCluster) continue;
      const dto = dtoMap.get(node.path) || dtoMap.get(normalizePath(node.path));
      if (dto) {
        node.size = dto.size;
        node.fileCount = dto.file_count !== undefined ? dto.file_count : dto.fileCount;
        node.dirCount = dto.dir_count !== undefined ? dto.dir_count : dto.dirCount;
        if (Array.isArray(dto.children) && dto.children.length > 0) {
          node.rawChildren = dto.children;
        }
        node.radius = calculateRadius(node.size, node.isDir);
        node.color = getNodeColor(node.size, node.isDir);
      } else if (node.isDir && node.size === 0) {
        try {
          const res = await fetch(`/api/node?path=${encodeURIComponent(node.path)}&depth=1`);
          if (res.ok) {
            const fetched = await res.json();
            node.size = fetched.size;
            node.fileCount = fetched.file_count !== undefined ? fetched.file_count : fetched.fileCount;
            node.dirCount = fetched.dir_count !== undefined ? fetched.dir_count : fetched.dirCount;
            if (Array.isArray(fetched.children) && fetched.children.length > 0) {
              node.rawChildren = fetched.children;
            }
            node.radius = calculateRadius(node.size, node.isDir);
            node.color = getNodeColor(node.size, node.isDir);
            dtoMap.set(node.path, fetched);
            dtoMap.set(normalizePath(node.path), fetched);
          }
        } catch (_) {}
      }
    }

    // 2. Update Sunburst Cache
    for (const [cachedPath] of sunburstCache.entries()) {
      const updated = dtoMap.get(cachedPath) || dtoMap.get(normalizePath(cachedPath));
      if (updated) {
        sunburstCache.set(cachedPath, updated);
      }
    }

    // 3. Refresh Active View
    if (currentViewMode === 'sunburst') {
      const target = sunburstRootPath || activeNavPath || finalRootDto.path;
      const updatedTarget = dtoMap.get(target) || dtoMap.get(normalizePath(target));
      if (updatedTarget && updatedTarget._depth3Loaded) {
        sunburstData = updatedTarget;
        buildSunburstSectors();
      } else {
        await loadSunburstData(target);
      }
    } else {
      updateLinksSpacing();
      updateNodeCountBadge();
      wakePhysics(0.4);
    }
  }

  // Sincronización robusta Sunburst -> Graph sin nodos huérfanos
  async function syncPathToGraph(targetPath) {
    if (!targetPath) return null;

    let targetNode = findGraphNode(targetPath);
    if (targetNode) {
      activeNavPath = targetNode.path;
      updateBreadcrumbs(targetNode.path);
      syncHeaderNavigation(targetNode.path, targetNode.size, targetNode.fileCount, targetNode.dirCount);
      focusOnNode(targetNode);
      wakePhysics(0.4);
      return targetNode;
    }

    if (!rootNodeId) return null;

    const chain = [];
    let curr = targetPath;
    const rootNorm = normalizePath(rootNodeId);

    while (curr) {
      chain.unshift(curr);
      if (normalizePath(curr) === rootNorm) break;
      const parent = getParentPath(curr);
      if (!parent || normalizePath(parent) === normalizePath(curr)) break;
      curr = parent;
    }

    for (let i = 0; i < chain.length - 1; i++) {
      const pPath = chain[i];
      const cPath = chain[i + 1];

      let pNode = findGraphNode(pPath);
      if (!pNode) continue;

      let cNode = findGraphNode(cPath);
      if (!cNode) {
        if (!pNode.loaded || !Array.isArray(pNode.rawChildren) || pNode.rawChildren.length === 0) {
          try {
            const res = await fetch(`/api/node?path=${encodeURIComponent(pNode.path)}&depth=1`);
            if (res.ok) {
              const dto = await res.json();
              if (Array.isArray(dto.children)) {
                pNode.rawChildren = dto.children;
              }
              pNode.loaded = true;
            }
          } catch (_) {}
        }

        const childDto = pNode.rawChildren ? pNode.rawChildren.find(c => normalizePath(c.path) === normalizePath(cPath)) : null;
        if (childDto) {
          cNode = addSubtreeToGraph(childDto, pNode);
          cNode.x = pNode.x + (Math.random() - 0.5) * 60;
          cNode.y = pNode.y + (Math.random() - 0.5) * 60;
          cNode.vx = 0;
          cNode.vy = 0;
        } else {
          try {
            const res = await fetch(`/api/node?path=${encodeURIComponent(cPath)}&depth=1`);
            if (res.ok) {
              const dto = await res.json();
              cNode = addSubtreeToGraph(dto, pNode);
              cNode.x = pNode.x + (Math.random() - 0.5) * 60;
              cNode.y = pNode.y + (Math.random() - 0.5) * 60;
              cNode.vx = 0;
              cNode.vy = 0;
            }
          } catch (_) {}
        }
      }
    }

    const finalNode = findGraphNode(targetPath);
    if (finalNode) {
      activeNavPath = finalNode.path;
      updateBreadcrumbs(finalNode.path);
      syncHeaderNavigation(finalNode.path, finalNode.size, finalNode.fileCount, finalNode.dirCount);
      focusOnNode(finalNode);
      updateNodeCountBadge();
      wakePhysics(0.6);
      return finalNode;
    }
    return null;
  }

  // Cluster children: Top-K heaviest elements + synthetic 'Otros' cluster for long tail
  function clusterChildren(childrenList, maxTop = MAX_TOP_CHILDREN, parentNode = null) {
    if (!Array.isArray(childrenList) || childrenList.length === 0) {
      return [];
    }
    // Sort descending by size
    const sorted = [...childrenList].sort((a, b) => (b.size || 0) - (a.size || 0));

    if (sorted.length <= maxTop + 2) {
      return sorted;
    }

    const topItems = sorted.slice(0, maxTop);
    const remainingItems = sorted.slice(maxTop);
    const sumRemainingSize = remainingItems.reduce((acc, c) => acc + (c.size || 0), 0);
    const sumRemainingFiles = remainingItems.reduce((acc, c) => acc + (c.file_count || c.fileCount || 0), 0);
    const sumRemainingDirs = remainingItems.reduce((acc, c) => acc + (c.dir_count || c.dirCount || 0), 0);
    const parentPath = parentNode ? parentNode.path : '';

    const clusterDto = {
      path: `${parentPath}__others__`,
      name: `Others (${remainingItems.length} items)`,
      size: sumRemainingSize,
      file_count: sumRemainingFiles,
      dir_count: sumRemainingDirs,
      is_dir: true,
      isOthersCluster: true,
      clusterItems: remainingItems,
      parentPath: parentPath,
      radius: calculateRadius(sumRemainingSize, true),
      color: getClusterColor()
    };

    return [...topItems, clusterDto];
  }

  // Expands the 'Others' cluster in-place without remote API calls
  function expandOthersCluster(node) {
    if (!node || !node.clusterItems || node.clusterItems.length === 0) return;

    const remaining = node.clusterItems;
    let toShow = [];
    let nextCluster = null;

    if (remaining.length <= 14) {
      toShow = remaining;
    } else {
      toShow = remaining.slice(0, 12);
      const rest = remaining.slice(12);
      const restSize = rest.reduce((acc, c) => acc + (c.size || 0), 0);
      const restFiles = rest.reduce((acc, c) => acc + (c.file_count || c.fileCount || 0), 0);
      const restDirs = rest.reduce((acc, c) => acc + (c.dir_count || c.dirCount || 0), 0);
      nextCluster = {
        path: `${node.path}_sub_`,
        name: `Others (${rest.length} more)`,
        size: restSize,
        file_count: restFiles,
        dir_count: restDirs,
        is_dir: true,
        isOthersCluster: true,
        clusterItems: rest,
        parentPath: node.path,
        radius: calculateRadius(restSize, true),
        color: getClusterColor()
      };
    }

    const itemsToPlace = nextCluster ? [...toShow, nextCluster] : toShow;
    const K = itemsToPlace.length;
    const orbitR = Math.min(180, node.radius + 85);

    for (let i = 0; i < K; i++) {
      const dto = itemsToPlace[i];
      const child = addSubtreeToGraph(dto, node);
      const angle = (2 * Math.PI * i) / K;
      child.x = node.x + Math.cos(angle) * orbitR;
      child.y = node.y + Math.sin(angle) * orbitR;
      child.vx = 0;
      child.vy = 0;
    }

    node.expanded = true;
    updateNodeCountBadge();
    wakePhysics(0.6);
  }

  // Initial Clean View: ONLY the root node is displayed, children are NOT automatically loaded
  function resetGraph(rootDto) {
    nodes.clear();
    links = [];
    rootNodeId = rootDto.path;
    activeNavPath = rootDto.path;

    const rootNode = createGraphNode(rootDto, null);
    rootNode.x = 0;
    rootNode.y = 0;
    rootNode.vx = 0;
    rootNode.vy = 0;
    rootNode.expanded = false;
    nodes.set(rootNode.id, rootNode);

    updateBreadcrumbs(rootNode.path);
    wakePhysics(0.5);
    fitViewToGraph(true);
    updateNodeCountBadge();
  }

  // Collapse a node: remove all its descendants and links cleanly
  function collapseNode(node) {
    if (!node) return;

    // Collect all descendant IDs recursively
    const toRemove = new Set();
    function gatherDescendants(parentPath) {
      nodes.forEach(child => {
        if (child.parentPath === parentPath) {
          toRemove.add(child.id);
          gatherDescendants(child.path);
        }
      });
    }
    gatherDescendants(node.path);

    // Delete descendant nodes
    toRemove.forEach(id => {
      nodes.delete(id);
    });

    // Remove obsolete links
    links = links.filter(l => !toRemove.has(l.source.id) && !toRemove.has(l.target.id));

    node.expanded = false;
    updateNodeCountBadge();
    wakePhysics(0.6);
  }

  // Expand a folder node with orbital placement
  async function expandNode(node) {
    if (!node || !node.isDir) return;

    // If this is an 'Otros' cluster, expand locally from its cached items
    if (node.isOthersCluster) {
      expandOthersCluster(node);
      return;
    }

    // Check if we need to fetch children from server
    let childrenList = node.rawChildren;
    if (!node.loaded || !childrenList || childrenList.length === 0) {
      showCanvasLoading(`Loading ${node.name}...`);
      try {
        const params = new URLSearchParams({ path: node.path, depth: '1' });
        const res = await fetch(`/api/node?${params.toString()}`);
        if (res.ok) {
          const nodeDto = await res.json();
          if (Array.isArray(nodeDto.children)) {
            childrenList = nodeDto.children;
            node.rawChildren = childrenList;
          }
          if (nodeDto.size) node.size = nodeDto.size;
          if (nodeDto.file_count) node.fileCount = nodeDto.file_count;
          if (nodeDto.dir_count) node.dirCount = nodeDto.dir_count;
        }
      } catch (err) {
        console.error('Failed to load children for expansion:', err);
      } finally {
        hideCanvasLoading();
      }
    }

    node.loaded = true;
    if (!childrenList || childrenList.length === 0) {
      node.expanded = true;
      updateNodeCountBadge();
      return;
    }

    // Top-K clustering: up to 14 elements + 1 cluster node for remaining
    const clustered = clusterChildren(childrenList, MAX_TOP_CHILDREN, node);
    const N = clustered.length;

    // Concentric Double-Ring Orbit layout (Strictly bounded <= 220px from parent)
    const baseR = node.radius;
    const r1 = Math.min(130, (baseR + 75) * Math.min(1.2, spacingMultiplier));
    const r2 = Math.min(215, (baseR + 150) * Math.min(1.2, spacingMultiplier));

    if (N <= 6) {
      for (let i = 0; i < N; i++) {
        const childDto = clustered[i];
        const childNode = addSubtreeToGraph(childDto, node);
        const angle = (2 * Math.PI * i) / N;
        childNode.x = node.x + Math.cos(angle) * r1;
        childNode.y = node.y + Math.sin(angle) * r1;
        childNode.vx = 0;
        childNode.vy = 0;
      }
    } else {
      const innerCount = 6;
      const outerCount = N - 6;

      for (let i = 0; i < innerCount; i++) {
        const childDto = clustered[i];
        const childNode = addSubtreeToGraph(childDto, node);
        const angle = (2 * Math.PI * i) / innerCount;
        childNode.x = node.x + Math.cos(angle) * r1;
        childNode.y = node.y + Math.sin(angle) * r1;
        childNode.vx = 0;
        childNode.vy = 0;
      }

      for (let j = 0; j < outerCount; j++) {
        const childDto = clustered[innerCount + j];
        const childNode = addSubtreeToGraph(childDto, node);
        // Interleaved angular offset to fit in gaps
        const angle = (2 * Math.PI * j) / outerCount + (Math.PI / outerCount);
        childNode.x = node.x + Math.cos(angle) * r2;
        childNode.y = node.y + Math.sin(angle) * r2;
        childNode.vx = 0;
        childNode.vy = 0;
      }
    }

    node.expanded = true;
    updateNodeCountBadge();
    wakePhysics(0.6);
  }

  function updateNodeCountBadge() {
    const nodeLabelEl = document.getElementById('canvas-node-label');
    if (currentViewMode === 'treemap') {
      const count = treemapCells ? treemapCells.length : 0;
      nodeCountEl.textContent = count;
      if (nodeLabelEl) nodeLabelEl.textContent = 'visible cells';
    } else if (currentViewMode === 'sunburst') {
      const count = sunburstSectors ? sunburstSectors.length : 0;
      nodeCountEl.textContent = count;
      if (nodeLabelEl) nodeLabelEl.textContent = 'visible sectors';
    } else {
      let count = 0;
      nodes.forEach(n => {
        if (!isNodeFiltered(n)) count++;
      });
      nodeCountEl.textContent = count;
      if (nodeLabelEl) nodeLabelEl.textContent = 'visible nodes';
    }
  }
  function isNodeFiltered(node) {
    if (filterSmallFiles && !node.isDir && node.size < 1 * MB) {
      return true;
    }
    return false;
  }

  // ==========================================================================
  // Physics Simulation Engine (Annealed Physics & Sleep)
  // ==========================================================================
  function wakePhysics(energy = 0.6) {
    physicsAlpha = Math.max(physicsAlpha, energy);
  }

  function updatePhysics() {
    if (!physicsEnabled || physicsAlpha < 0.005) {
      physicsAlpha = 0; // Simulation sleeps completely (0% CPU, 0 vibration)
      return;
    }

    const currentAlpha = physicsAlpha;

    const visibleNodes = [];
    nodes.forEach(n => {
      if (!isNodeFiltered(n)) visibleNodes.push(n);
    });

    const len = visibleNodes.length;

    // 1. Soft Positional Separation (No Velocity Injection) & Coulomb Repulsion
    for (let i = 0; i < len; i++) {
      const n1 = visibleNodes[i];
      for (let j = i + 1; j < len; j++) {
        const n2 = visibleNodes[j];

        let dx = n1.x - n2.x;
        let dy = n1.y - n2.y;
        let distSq = dx * dx + dy * dy;

        if (distSq < 1) {
          dx = (Math.random() - 0.5) * 2;
          dy = (Math.random() - 0.5) * 2;
          distSq = dx * dx + dy * dy;
        }

        const dist = Math.sqrt(distSq);
        let minDist = (n1.radius + n2.radius + 35) * spacingMultiplier;

        // Holgura vertical extra moderada para etiquetas
        if (Math.abs(dx) < Math.max(n1.radius, n2.radius, 25)) {
          minDist += 15;
        }

        if (dist < minDist) {
          // Smooth positional shift directly rather than uncontrollable acceleration
          const overlap = minDist - dist;
          const shift = (overlap * 0.45);
          const nx = (dx / dist);
          const ny = (dy / dist);

          if (n1 !== draggedNode) {
            n1.x += nx * shift * currentAlpha;
            n1.y += ny * shift * currentAlpha;
            n1.vx *= 0.75;
            n1.vy *= 0.75;
          }
          if (n2 !== draggedNode) {
            n2.x -= nx * shift * currentAlpha;
            n2.y -= ny * shift * currentAlpha;
            n2.vx *= 0.75;
            n2.vy *= 0.75;
          }
        } else if (dist < 550 * spacingMultiplier) {
          // Inverse square Coulomb-style repulsion tempered by currentAlpha
          const REPEL_K = 3800 * spacingMultiplier;
          const force = (REPEL_K / (distSq + 250)) * currentAlpha * 0.75;
          const fx = (dx / dist) * force;
          const fy = (dy / dist) * force;

          if (n1 !== draggedNode) {
            n1.vx += fx;
            n1.vy += fy;
          }
          if (n2 !== draggedNode) {
            n2.vx -= fx;
            n2.vy -= fy;
          }
        }
      }
    }

    // 2. Spring Attraction along Links scaled by currentAlpha
    for (const link of links) {
      const s = link.source;
      const t = link.target;

      if (isNodeFiltered(s) || isNodeFiltered(t)) continue;

      const dx = t.x - s.x;
      const dy = t.y - s.y;
      const dist = Math.sqrt(dx * dx + dy * dy) || 1;
      const delta = dist - link.idealDist;
      const force = delta * SPRING_K * currentAlpha;

      const fx = (dx / dist) * force;
      const fy = (dy / dist) * force;

      if (s !== draggedNode) {
        s.vx += fx;
        s.vy += fy;
      }
      if (t !== draggedNode) {
        t.vx -= fx;
        t.vy -= fy;
      }
    }

    // 3. Central Anchor Gravitation & Damping Integration
    const higherDamping = 0.82; // Higher damping for rapid stabilization
    for (let i = 0; i < len; i++) {
      const n = visibleNodes[i];
      if (n === draggedNode) continue;

      if (n.isRoot) {
        // Anchor root gently towards origin
        n.vx -= n.x * 0.03 * currentAlpha;
        n.vy -= n.y * 0.03 * currentAlpha;
      } else {
        // Subtle global center pull
        n.vx -= n.x * 0.0003 * currentAlpha;
        n.vy -= n.y * 0.0003 * currentAlpha;
      }

      // Strong damping
      n.vx *= higherDamping;
      n.vy *= higherDamping;

      // Velocity thresholding: cut off micro-jitter completely
      if (Math.abs(n.vx) < 0.02) n.vx = 0;
      if (Math.abs(n.vy) < 0.02) n.vy = 0;

      // Clamp velocity
      n.vx = Math.max(-MAX_VELOCITY, Math.min(MAX_VELOCITY, n.vx));
      n.vy = Math.max(-MAX_VELOCITY, Math.min(MAX_VELOCITY, n.vy));

      // Integrate position
      n.x += n.vx;
      n.y += n.vy;
    }

    // Annealing: decay energy in each frame
    physicsAlpha *= 0.93;
    if (physicsAlpha < 0.005) {
      physicsAlpha = 0;
      // Zero out all residual velocities for crisp crystal freeze
      for (let i = 0; i < len; i++) {
        visibleNodes[i].vx = 0;
        visibleNodes[i].vy = 0;
      }
    }
  }

  // ==========================================================================
  // Canvas Rendering Loop
  // ==========================================================================
  function render() {
    const t = getActiveTheme();
    ctx.save();
    ctx.fillStyle = t.bg;
    ctx.fillRect(0, 0, viewWidth, viewHeight);

    if (currentVariant === '4') {
      const g1 = ctx.createRadialGradient(viewWidth * 0.22, viewHeight * 0.2, 20, viewWidth * 0.22, viewHeight * 0.2, Math.max(viewWidth, viewHeight) * 0.65);
      g1.addColorStop(0, 'rgba(56, 189, 248, 0.08)');
      g1.addColorStop(1, 'rgba(8, 12, 23, 0)');
      ctx.fillStyle = g1;
      ctx.fillRect(0, 0, viewWidth, viewHeight);

      const g2 = ctx.createRadialGradient(viewWidth * 0.8, viewHeight * 0.82, 20, viewWidth * 0.8, viewHeight * 0.82, Math.max(viewWidth, viewHeight) * 0.55);
      g2.addColorStop(0, 'rgba(167, 139, 250, 0.08)');
      g2.addColorStop(1, 'rgba(8, 12, 23, 0)');
      ctx.fillStyle = g2;
      ctx.fillRect(0, 0, viewWidth, viewHeight);
    }

    if (currentViewMode === 'treemap') {
      drawTreemap();
    } else if (currentViewMode === 'sunburst') {
      drawSunburst();
    } else {
      updatePhysics();

      // Camera transform
      ctx.translate(panX, panY);
      ctx.scale(zoom, zoom);

      drawGrid();
      drawLinks();
      drawNodes();
    }

    ctx.restore();

    animFrameId = requestAnimationFrame(render);
  }

  function drawGrid() {
    const t = getActiveTheme();
    const min = screenToWorld(0, 0);
    const max = screenToWorld(viewWidth, viewHeight);

    const step = t.gridStep || 30;
    const startX = Math.floor(min.x / step) * step;
    const endX = Math.ceil(max.x / step) * step;
    const startY = Math.floor(min.y / step) * step;
    const endY = Math.ceil(max.y / step) * step;

    if (t.gridType === 'lines') {
      ctx.strokeStyle = t.gridColor;
      ctx.lineWidth = Math.max(0.6, 0.8 / zoom);
      ctx.beginPath();
      for (let x = startX; x <= endX; x += step) {
        ctx.moveTo(x, startY);
        ctx.lineTo(x, endY);
      }
      for (let y = startY; y <= endY; y += step) {
        ctx.moveTo(startX, y);
        ctx.lineTo(endX, y);
      }
      ctx.stroke();
      return;
    }

    if (t.gridType === 'crosshair') {
      ctx.strokeStyle = t.gridColor;
      ctx.lineWidth = Math.max(0.7, 0.9 / zoom);
      const arm = Math.max(1.5, 2.2 / zoom);
      ctx.beginPath();
      for (let x = startX; x <= endX; x += step) {
        for (let y = startY; y <= endY; y += step) {
          ctx.moveTo(x - arm, y);
          ctx.lineTo(x + arm, y);
          ctx.moveTo(x, y - arm);
          ctx.lineTo(x, y + arm);
        }
      }
      ctx.stroke();
      return;
    }

    ctx.fillStyle = t.gridColor;
    const dotRadius = Math.max(0.7, (t.gridDotRadius || 0.9) / zoom);
    for (let x = startX; x <= endX; x += step) {
      for (let y = startY; y <= endY; y += step) {
        ctx.beginPath();
        ctx.arc(x, y, dotRadius, 0, Math.PI * 2);
        ctx.fill();
      }
    }
  }

  function drawLinks() {
    const tCfg = getActiveTheme();
    for (const link of links) {
      const s = link.source;
      const t = link.target;

      if (isNodeFiltered(s) || isNodeFiltered(t)) continue;

      const isParentLink = (hoveredNode && t === hoveredNode);
      const isChildLink = (hoveredNode && s === hoveredNode);

      ctx.beginPath();
      ctx.moveTo(s.x, s.y);
      if (tCfg.linkStyle === 'taut') {
        ctx.lineTo(t.x, t.y);
      } else {
        const mx = (s.x + t.x) / 2;
        const my = (s.y + t.y) / 2;
        const dx = t.x - s.x;
        const dy = t.y - s.y;
        const cx = mx - dy * 0.08;
        const cy = my + dx * 0.08;
        ctx.quadraticCurveTo(cx, cy, t.x, t.y);
      }

      if (isParentLink) {
        ctx.strokeStyle = tCfg.linkActive;
        ctx.lineWidth = 2.0 / zoom;
      } else if (isChildLink) {
        ctx.strokeStyle = tCfg.linkChild;
        ctx.lineWidth = 1.4 / zoom;
      } else {
        ctx.strokeStyle = tCfg.linkBase;
        ctx.lineWidth = 1.05 / zoom;
      }
      ctx.stroke();
    }
  }

  // Vector Glyphs for Canvas 2D (Technical iconography without emojis)
  function drawFolderGlyph(ctx, x, y, size, strokeColor, fillColor) {
    const w = size;
    const h = size * 0.75;
    const left = x - w / 2;
    const top = y - h / 2;
    const tabW = w * 0.42;
    const tabH = h * 0.28;

    ctx.save();
    ctx.beginPath();
    // Folder back tab
    ctx.moveTo(left, top + tabH);
    ctx.lineTo(left, top + 2);
    ctx.arcTo(left, top, left + 2, top, 2);
    ctx.lineTo(left + tabW - 2, top);
    ctx.arcTo(left + tabW, top, left + tabW + 2, top + tabH, 2);
    ctx.lineTo(left + w - 2, top + tabH);
    ctx.arcTo(left + w, top + tabH, left + w, top + tabH + 2, 2);
    ctx.lineTo(left + w, top + h - 2);
    ctx.arcTo(left + w, top + h, left + w - 2, top + h, 2);
    ctx.lineTo(left + 2, top + h);
    ctx.arcTo(left, top + h, left, top + h - 2, 2);
    ctx.closePath();

    if (fillColor) {
      ctx.fillStyle = fillColor;
      ctx.fill();
    }
    ctx.strokeStyle = strokeColor || '#cbd5e1';
    ctx.lineWidth = Math.max(1, 1.2 / zoom);
    ctx.stroke();
    ctx.restore();
  }

  function drawDocumentGlyph(ctx, x, y, size, strokeColor, fillColor) {
    const w = size * 0.75;
    const h = size;
    const left = x - w / 2;
    const top = y - h / 2;
    const fold = w * 0.35;

    ctx.save();
    ctx.beginPath();
    ctx.moveTo(left, top + 1.5);
    ctx.arcTo(left, top, left + 1.5, top, 1.5);
    ctx.lineTo(left + w - fold, top);
    ctx.lineTo(left + w, top + fold);
    ctx.lineTo(left + w, top + h - 1.5);
    ctx.arcTo(left + w, top + h, left + w - 1.5, top + h, 1.5);
    ctx.lineTo(left + 1.5, top + h);
    ctx.arcTo(left, top + h, left, top + h - 1.5, 1.5);
    ctx.closePath();

    if (fillColor) {
      ctx.fillStyle = fillColor;
      ctx.fill();
    }
    ctx.strokeStyle = strokeColor || '#94a3b8';
    ctx.lineWidth = Math.max(1, 1.2 / zoom);
    ctx.stroke();

    // Fold crease
    ctx.beginPath();
    ctx.moveTo(left + w - fold, top);
    ctx.lineTo(left + w - fold, top + fold);
    ctx.lineTo(left + w, top + fold);
    ctx.stroke();
    ctx.restore();
  }

  function drawClusterGlyph(ctx, x, y, size, strokeColor) {
    const r = size * 0.45;
    ctx.save();
    ctx.strokeStyle = strokeColor || '#94a3b8';
    ctx.lineWidth = Math.max(1, 1.2 / zoom);

    // Concentric technical radar rings/dots
    ctx.beginPath();
    ctx.arc(x, y, r, 0, Math.PI * 2);
    ctx.stroke();

    ctx.beginPath();
    ctx.arc(x, y, r * 0.5, 0, Math.PI * 2);
    ctx.stroke();

    ctx.fillStyle = strokeColor || '#94a3b8';
    ctx.beginPath();
    ctx.arc(x, y, Math.max(1, 1.5 / zoom), 0, Math.PI * 2);
    ctx.fill();
    ctx.restore();
  }

  function drawNodes() {
    const t = getActiveTheme();
    const min = screenToWorld(0, 0);
    const max = screenToWorld(viewWidth, viewHeight);

    const renderList = [];
    nodes.forEach(n => {
      if (isNodeFiltered(n)) return;
      if (
        n.x + n.radius < min.x ||
        n.x - n.radius > max.x ||
        n.y + n.radius < min.y ||
        n.y - n.radius > max.y
      ) {
        return;
      }
      renderList.push(n);
    });

    renderList.sort((a, b) => {
      if (a === hoveredNode) return 1;
      if (b === hoveredNode) return -1;
      if (a.path === activeNavPath) return 1;
      if (b.path === activeNavPath) return -1;
      return b.radius - a.radius;
    });

    for (const node of renderList) {
      const isHovered = (node === hoveredNode);
      const isNavActive = (node.path === activeNavPath);
      const visibleR = node.radius * zoom;

      // Focus / Hover Halo Ring (Crisp hairline ring without dated neon bloom)
      if (isHovered || isNavActive) {
        ctx.beginPath();
        ctx.arc(node.x, node.y, node.radius + 4.5 / zoom, 0, Math.PI * 2);
        ctx.strokeStyle = t.nodeActiveGlow;
        ctx.lineWidth = 2.0 / zoom;
        ctx.stroke();
      }

      // Base Circle Surface + Luminous Semantic Gradient Fill + Crisp Rim
      ctx.beginPath();
      ctx.arc(node.x, node.y, node.radius, 0, Math.PI * 2);

      if (node.isDir && node.color.fillEnd && node.color.fillEnd !== node.color.fill) {
        const grad = ctx.createRadialGradient(
          node.x - node.radius * 0.28,
          node.y - node.radius * 0.28,
          node.radius * 0.12,
          node.x,
          node.y,
          node.radius
        );
        grad.addColorStop(0, node.color.fill);
        grad.addColorStop(1, node.color.fillEnd);
        ctx.fillStyle = grad;
      } else {
        ctx.fillStyle = node.color.fill;
      }
      ctx.fill();

      ctx.strokeStyle = node.color.stroke;
      ctx.lineWidth = (node.isRoot ? 2.6 : (node.isDir ? 1.8 : 1.4)) / zoom;
      ctx.stroke();

      if (node.isDir) {
        const hasChildren = node.dirCount > 0 || (node.rawChildren && node.rawChildren.length > 0) || !node.loaded;

        // Subtle dashed outer ring when directory has unexpanded children
        if (hasChildren && !node.expanded) {
          ctx.beginPath();
          ctx.arc(node.x, node.y, node.radius + 2.8 / zoom, 0, Math.PI * 2);
          ctx.strokeStyle = node.color.stroke;
          ctx.globalAlpha = 0.55;
          ctx.setLineDash([2.5 / zoom, 2.5 / zoom]);
          ctx.lineWidth = 1.1 / zoom;
          ctx.stroke();
          ctx.setLineDash([]);
          ctx.globalAlpha = 1;
        }

        // Subtle inner share arc on rich filled bubble
        if (!node.isOthersCluster && visibleR > 18) {
          const parentBytes = node.parentSize > 0 ? node.parentSize : (node.size || 1);
          const ratio = node.isRoot ? 1 : Math.min(1, Math.max(0.04, (node.size || 0) / parentBytes));
          const innerR = Math.max(4, node.radius - 4.2 / zoom);
          const startA = -Math.PI / 2;
          const endA = startA + ratio * Math.PI * 2;

          ctx.beginPath();
          ctx.arc(node.x, node.y, innerR, startA, endA);
          ctx.strokeStyle = 'rgba(255, 255, 255, 0.55)';
          ctx.lineWidth = 1.6 / zoom;
          ctx.lineCap = 'round';
          ctx.stroke();
          ctx.lineCap = 'butt';
        }

        // Compact status dot on upper-right edge
        if (hasChildren && visibleR > 12) {
          const dotR = Math.max(2.5, Math.min(4.2, 3.3 / zoom));
          const dotX = node.x + node.radius * 0.707;
          const dotY = node.y - node.radius * 0.707;
          ctx.beginPath();
          ctx.arc(dotX, dotY, dotR, 0, Math.PI * 2);
          ctx.fillStyle = node.expanded ? '#ffffff' : t.nodeSurface;
          ctx.fill();
          ctx.strokeStyle = node.color.stroke;
          ctx.lineWidth = 1.3 / zoom;
          ctx.stroke();
        }

        // Crisp high-contrast centered percentage or cluster indicator inside bubble
        if (visibleR > 22) {
          if (node.isOthersCluster) {
            drawClusterGlyph(ctx, node.x, node.y, Math.max(10, Math.min(20, node.radius * 0.62)), '#ffffff');
          } else {
            const parentBytes = node.parentSize > 0 ? node.parentSize : (node.size || 1);
            const pct = node.isRoot ? 100 : Math.min(100, (node.size / parentBytes) * 100);
            const pctLabel = pct >= 10 ? `${pct.toFixed(0)}%` : `${pct.toFixed(1)}%`;
            const innerFont = Math.max(8, Math.min(12, 10.5 / zoom));
            ctx.font = `700 ${innerFont}px "JetBrains Mono", ui-monospace, monospace`;
            ctx.textAlign = 'center';
            ctx.textBaseline = 'middle';
            ctx.fillStyle = node.color.text || '#ffffff';
            ctx.fillText(pctLabel, node.x, node.y);
          }
        }
      }
      // Labels
      const shouldDrawLabel = isHovered || isNavActive || node.isRoot || (visibleR > 13);
      if (shouldDrawLabel) {
        drawNodeLabel(node, visibleR);
      }
    }
  }

  function drawNodeLabel(node, visibleR) {
    const t = getActiveTheme();
    let label = node.name;
    if (label.length > 22) {
      label = label.slice(0, 20) + '…';
    }

    const fontSize = Math.max(9, Math.min(12.5, 11 / zoom));
    const uiFont = `${fontSize}px "Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif`;
    ctx.font = uiFont;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'top';

    const textWidth = ctx.measureText(label).width;
    const labelY = node.y + node.radius + 5;

    const showSize = visibleR > 24;
    const sizeStr = showSize ? formatBytes(node.size) : '';
    const sizeFontSize = Math.max(8, fontSize - 1.5);
    const monoFont = `500 ${sizeFontSize}px "JetBrains Mono", ui-monospace, SFMono-Regular, monospace`;

    let totalWidth = textWidth;
    if (showSize) {
      ctx.font = monoFont;
      const sizeWidth = ctx.measureText(sizeStr).width;
      totalWidth = Math.max(textWidth, sizeWidth);
    }

    const padX = 7;
    const padY = 3;
    const pillH = showSize ? (fontSize + sizeFontSize + 6 + padY * 2) : (fontSize + padY * 2);
    const pillW = totalWidth + padX * 2;
    const pillX = node.x - pillW / 2;
    const pillY = labelY - padY;
    const r = Math.min(t.labelRadius || 4, pillH / 2);

    ctx.beginPath();
    if (ctx.roundRect) {
      ctx.roundRect(pillX, pillY, pillW, pillH, r);
    } else {
      ctx.rect(pillX, pillY, pillW, pillH);
    }
    ctx.fillStyle = t.labelBg;
    ctx.fill();
    ctx.strokeStyle = t.labelBorder;
    ctx.lineWidth = 1 / zoom;
    ctx.stroke();

    ctx.font = uiFont;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'top';
    ctx.fillStyle = t.labelText;
    ctx.fillText(label, node.x, labelY);

    if (showSize) {
      ctx.font = monoFont;
      ctx.fillStyle = t.labelSizeText;
      ctx.fillText(sizeStr, node.x, labelY + fontSize + 3);
    }
  }

  // ==========================================================================
  // Hit-Testing & Interaction Controllers
  // ==========================================================================
  function hitTestNode(worldPos) {
    let closest = null;
    let minD = Infinity;

    nodes.forEach(n => {
      if (isNodeFiltered(n)) return;
      const dx = n.x - worldPos.x;
      const dy = n.y - worldPos.y;
      const dist = Math.sqrt(dx * dx + dy * dy);

      if (dist <= n.radius) {
        if (dist < minD) {
          minD = dist;
          closest = n;
        }
      }
    });

    return closest;
  }

  function updateTooltip(node, screenX, screenY) {
    if (!node) {
      tooltip.classList.add('hidden');
      return;
    }

    if (node.isOthersCluster) {
      if (ttTypePill) {
        ttTypePill.textContent = 'GROUP';
        ttTypePill.className = 'tt-type-pill mono type-cluster';
      }
      ttName.textContent = node.name;
      ttPath.textContent = `Clustered items inside ${node.parentPath || 'directory'}`;
      ttSize.textContent = formatBytes(node.size);
      ttPercent.textContent = (node.parentSize && node.parentSize > 0)
        ? `${Math.min(100, (node.size / node.parentSize) * 100).toFixed(1)}%`
        : '—';
      ttCellFiles.style.display = 'flex';
      ttCellDirs.style.display = 'flex';
      ttFiles.textContent = formatNumber(node.fileCount);
      ttDirs.textContent = formatNumber(node.dirCount);
      ttHint.textContent = node.expanded
        ? 'Click to collapse this group'
        : 'Click to expand clustered items';
    } else {
      if (ttTypePill) {
        ttTypePill.textContent = node.isDir ? 'DIR' : 'FILE';
        ttTypePill.className = node.isDir ? 'tt-type-pill mono' : 'tt-type-pill mono type-file';
      }
      ttName.textContent = node.name;
      ttPath.textContent = node.path;
      ttSize.textContent = formatBytes(node.size);

      if (node.parentSize && node.parentSize > 0) {
        const pct = Math.min(100, (node.size / node.parentSize) * 100).toFixed(1);
        ttPercent.textContent = `${pct}%`;
      } else {
        ttPercent.textContent = '100%';
      }

      if (node.isDir) {
        ttCellFiles.style.display = 'flex';
        ttCellDirs.style.display = 'flex';
        ttFiles.textContent = formatNumber(node.fileCount);
        ttDirs.textContent = formatNumber(node.dirCount);
        ttHint.textContent = node.expanded
          ? 'Click to collapse • Right-click to inspect'
          : 'Click to expand • Right-click to inspect';
      } else {
        ttCellFiles.style.display = 'none';
        ttCellDirs.style.display = 'none';
        ttHint.textContent = 'File • Right-click to inspect';
      }
    }

    tooltip.classList.remove('hidden');

    // Position tooltip clamping to viewport
    const pad = 16;
    const ttRect = tooltip.getBoundingClientRect();
    let left = screenX + 16;
    let top = screenY + 16;

    if (left + ttRect.width > viewWidth - pad) {
      left = screenX - ttRect.width - 16;
    }
    if (top + ttRect.height > viewHeight - pad) {
      top = viewHeight - ttRect.height - pad;
    }

    tooltip.style.left = `${Math.max(pad, left)}px`;
    tooltip.style.top = `${Math.max(pad, top)}px`;
  }

  // ==========================================================================
  // Treemap Engine (Squarified Hierarchy — DESIGN.md §5 Vista 2)
  // Bruls, Huizing, van Wijk (2000) Tessellation Algorithm
  // ==========================================================================
  function buildTreemapLayout() {
    treemapCells = [];
    if (!treemapData) return;

    const padX = 14;
    const topPad = currentVariant === '3' ? 44 : (currentVariant === '2' ? 58 : 56);
    const bottomPad = currentVariant === '3' ? 36 : (currentVariant === '2' ? 68 : 48);
    const startX = padX;
    const startY = topPad;
    const w = Math.max(100, viewWidth - padX * 2);
    const h = Math.max(100, viewHeight - topPad - bottomPad);

    layoutSquarified(treemapData, startX, startY, w, h, 1);
    updateNodeCountBadge();
  }

  function layoutSquarified(nodeDto, x, y, width, height, depth) {
    if (depth > treemapDepth || width <= 8 || height <= 8) return;
    const children = nodeDto.children;
    if (!Array.isArray(children) || children.length === 0) return;

    let valid = children;
    if (treemapThresholdActive) {
      valid = children.filter(c => {
        const isDir = Boolean(c.is_dir !== undefined ? c.is_dir : c.isDir);
        return isDir || (c.size || 0) >= treemapThresholdBytes;
      });
    }
    if (filterSmallFiles) {
      valid = valid.filter(c => {
        const isDir = Boolean(c.is_dir !== undefined ? c.is_dir : c.isDir);
        return isDir || (c.size || 0) >= 1 * MB;
      });
    }
    if (valid.length === 0) return;

    const sorted = [...valid].sort((a, b) => (b.size || 0) - (a.size || 0));
    const totalSize = sorted.reduce((sum, c) => sum + (c.size || 0), 0);
    if (totalSize <= 0) return;

    const totalArea = width * height;
    const scale = totalArea / totalSize;

    const items = sorted.map(c => ({
      dto: c,
      size: c.size || 0,
      area: Math.max(0.001, (c.size || 0) * scale)
    }));

    let remainingRect = { x, y, w: width, h: height };
    let currentRow = [];

    function worstAspectRatio(row, sideLength) {
      if (row.length === 0 || sideLength <= 0) return Infinity;
      const rowArea = row.reduce((sum, it) => sum + it.area, 0);
      if (rowArea <= 0) return Infinity;
      const sideSq = sideLength * sideLength;
      const rowAreaSq = rowArea * rowArea;
      let worst = 0;
      for (const it of row) {
        const r1 = (sideSq * it.area) / rowAreaSq;
        const r2 = rowAreaSq / (sideSq * it.area);
        const r = Math.max(r1, r2);
        if (r > worst) worst = r;
      }
      return worst;
    }

    function layoutRow(row, rect) {
      const rowArea = row.reduce((sum, it) => sum + it.area, 0);
      const isHorizontal = rect.w >= rect.h;
      const sideLength = isHorizontal ? rect.h : rect.w;
      const rowThickness = rowArea / sideLength;

      let offset = 0;
      for (const it of row) {
        const itemLen = it.area / rowThickness;
        let cellX, cellY, cellW, cellH;
        if (isHorizontal) {
          cellX = rect.x;
          cellY = rect.y + offset;
          cellW = rowThickness;
          cellH = itemLen;
        } else {
          cellX = rect.x + offset;
          cellY = rect.y;
          cellW = itemLen;
          cellH = rowThickness;
        }
        offset += itemLen;

        const isDir = Boolean(it.dto.is_dir !== undefined ? it.dto.is_dir : it.dto.isDir);
        const color = getNodeColor(it.dto.size || 0, isDir, nodeDto.size || totalSize);

        const cell = {
          node: it.dto,
          path: it.dto.path,
          name: it.dto.name || it.dto.path,
          size: it.dto.size || 0,
          fileCount: it.dto.file_count !== undefined ? it.dto.file_count : (it.dto.fileCount || 0),
          dirCount: it.dto.dir_count !== undefined ? it.dto.dir_count : (it.dto.dirCount || 0),
          isDir,
          depth,
          x: cellX,
          y: cellY,
          w: cellW,
          h: cellH,
          color: color.tmFill,
          strokeColor: color.stroke,
          parentSize: nodeDto.size || totalSize
        };
        treemapCells.push(cell);

        if (isDir && Array.isArray(it.dto.children) && it.dto.children.length > 0 && depth < treemapDepth) {
          const headerH = (cellW > 60 && cellH > 40) ? 20 : 2;
          const padX = 2;
          const padBottom = 2;
          const innerX = cellX + padX;
          const innerY = cellY + headerH;
          const innerW = cellW - padX * 2;
          const innerH = cellH - headerH - padBottom;
          if (innerW > 12 && innerH > 12) {
            layoutSquarified(it.dto, innerX, innerY, innerW, innerH, depth + 1);
          }
        }
      }

      if (isHorizontal) {
        rect.x += rowThickness;
        rect.w -= rowThickness;
      } else {
        rect.y += rowThickness;
        rect.h -= rowThickness;
      }
    }

    for (let i = 0; i < items.length; i++) {
      const item = items[i];
      const sideLength = Math.min(remainingRect.w, remainingRect.h);

      if (currentRow.length === 0) {
        currentRow.push(item);
      } else {
        const currentWorst = worstAspectRatio(currentRow, sideLength);
        const newRow = [...currentRow, item];
        const newWorst = worstAspectRatio(newRow, sideLength);

        if (newWorst <= currentWorst) {
          currentRow = newRow;
        } else {
          layoutRow(currentRow, remainingRect);
          currentRow = [item];
        }
      }
    }

    if (currentRow.length > 0) {
      layoutRow(currentRow, remainingRect);
    }
  }

  function drawTreemap() {
    const t = getActiveTheme();
    if (!treemapData) {
      ctx.save();
      ctx.fillStyle = t.labelSizeText;
      ctx.font = '13px "Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText('Loading treemap...', viewWidth / 2, viewHeight / 2);
      ctx.restore();
      return;
    }

    ctx.save();

    const sortedCells = [...treemapCells].sort((a, b) => a.depth - b.depth);
    const gap = t.treemapGap || 1;
    const radius = t.treemapRadius || 0;

    for (const cell of sortedCells) {
      const isHovered = (cell === hoveredTreemapCell);
      const x = cell.x + gap * 0.5;
      const y = cell.y + gap * 0.5;
      const w = Math.max(0, cell.w - gap);
      const h = Math.max(0, cell.h - gap);
      if (w < 1 || h < 1) continue;

      ctx.beginPath();
      if (radius > 0 && ctx.roundRect) {
        ctx.roundRect(x, y, w, h, Math.min(radius, w / 4, h / 4));
      } else {
        ctx.rect(x, y, w, h);
      }
      ctx.fillStyle = cell.color;
      ctx.fill();

      if (isHovered) {
        ctx.strokeStyle = t.treemapHoverStroke;
        ctx.lineWidth = 2.0;
        ctx.stroke();
      } else {
        ctx.strokeStyle = cell.depth === 1 ? cell.strokeColor : t.treemapStroke;
        ctx.lineWidth = cell.depth === 1 ? 1.2 : 0.8;
        ctx.stroke();
      }

      const showHeader = (w >= 42 && h >= 18);
      if (showHeader) {
        ctx.save();
        ctx.beginPath();
        ctx.rect(x + 2, y + 2, w - 4, h - 4);
        ctx.clip();

        const typeTag = (w >= 84 && currentVariant === '3') ? (cell.isDir ? 'DIR ' : 'FILE ') : '';
        const pct = (cell.parentSize > 0)
          ? ` ${Math.min(100, (cell.size / cell.parentSize) * 100).toFixed(0)}%`
          : '';
        const text = `${typeTag}${cell.name}${pct}`;

        ctx.fillStyle = t.treemapText;
        ctx.font = '600 11px "Inter", system-ui, -apple-system, sans-serif';
        ctx.textAlign = 'left';
        ctx.textBaseline = 'top';
        ctx.fillText(text, x + 6, y + 5);

        if (h >= 34 && w >= 62) {
          ctx.fillStyle = t.treemapSubText;
          ctx.font = '500 10px "JetBrains Mono", ui-monospace, monospace';
          ctx.fillText(formatBytes(cell.size), x + 6, y + 19);
        }
        ctx.restore();
      }
    }

    ctx.restore();
  }

  function hitTestTreemap(sx, sy) {
    let best = null;
    for (let i = treemapCells.length - 1; i >= 0; i--) {
      const c = treemapCells[i];
      if (sx >= c.x && sx <= c.x + c.w && sy >= c.y && sy <= c.y + c.h) {
        if (!best || c.depth > best.depth) {
          best = c;
        }
      }
    }
    return best;
  }

  function updateTreemapTooltip(cell, screenX, screenY) {
    if (!cell) {
      tooltip.classList.add('hidden');
      return;
    }
    if (ttTypePill) {
      ttTypePill.textContent = cell.isDir ? 'DIR' : 'FILE';
      ttTypePill.className = cell.isDir ? 'tt-type-pill mono' : 'tt-type-pill mono type-file';
    }
    ttName.textContent = cell.name;
    ttPath.textContent = cell.path;
    ttSize.textContent = formatBytes(cell.size);

    if (cell.parentSize && cell.parentSize > 0) {
      const pct = Math.min(100, (cell.size / cell.parentSize) * 100).toFixed(1);
      ttPercent.textContent = `${pct}%`;
    } else {
      ttPercent.textContent = '100%';
    }

      if (cell.isDir) {
      ttCellFiles.style.display = 'flex';
      ttCellDirs.style.display = 'flex';
      ttFiles.textContent = formatNumber(cell.fileCount);
      ttDirs.textContent = formatNumber(cell.dirCount);
      ttHint.textContent = 'Click: Drill down • Right-click: Inspect';
    } else {
      ttCellFiles.style.display = 'none';
      ttCellDirs.style.display = 'none';
      ttHint.textContent = 'File • Right-click to inspect';
    }

    tooltip.classList.remove('hidden');

    const pad = 16;
    const ttRect = tooltip.getBoundingClientRect();
    let left = screenX + 16;
    let top = screenY + 16;
    if (left + ttRect.width > viewWidth - pad) left = screenX - ttRect.width - 16;
    if (top + ttRect.height > viewHeight - pad) top = viewHeight - ttRect.height - pad;
    tooltip.style.left = `${Math.max(pad, left)}px`;
    tooltip.style.top = `${Math.max(pad, top)}px`;
  }

  async function loadTreemapData(targetPath) {
    if (!targetPath) {
      targetPath = activeNavPath || rootNodeId || (currentScanData && currentScanData.path) || '.';
    }

    let data = sunburstCache.get(targetPath);
    if (data && Array.isArray(data.children) && data.children.length > 0) {
      treemapData = data;
      treemapRootPath = data.path;
      treemapParentPath = getParentPath(data.path);
      buildTreemapLayout();
      updateBreadcrumbs(data.path);
      activeNavPath = data.path;
      syncHeaderNavigation(data.path, data.size, data.file_count !== undefined ? data.file_count : data.fileCount, data.dir_count !== undefined ? data.dir_count : data.dirCount);
      if (btnSunburstUp) {
        btnSunburstUp.style.display = 'inline-flex';
        btnSunburstUp.disabled = !treemapParentPath;
        btnSunburstUp.title = treemapParentPath ? `Up to ${treemapParentPath}` : 'Root directory';
      }
    }

    if (!data || !Array.isArray(data.children) || data.children.length === 0 || !data._depth3Loaded) {
      showCanvasLoading(`Loading treemap for ${targetPath}...`);
      try {
        const params = new URLSearchParams({ path: targetPath, depth: String(treemapDepth) });
        const res = await fetch(`/api/node?${params.toString()}`);
        if (res.ok) {
          const fetchedDto = await res.json();
          fetchedDto._depth3Loaded = true;
          sunburstCache.set(targetPath, fetchedDto);
          treemapData = fetchedDto;
          treemapRootPath = fetchedDto.path;
          treemapParentPath = getParentPath(fetchedDto.path);
          buildTreemapLayout();
          updateBreadcrumbs(fetchedDto.path);
          activeNavPath = fetchedDto.path;
          syncHeaderNavigation(fetchedDto.path, fetchedDto.size, fetchedDto.file_count !== undefined ? fetchedDto.file_count : fetchedDto.fileCount, fetchedDto.dir_count !== undefined ? fetchedDto.dir_count : fetchedDto.dirCount);
          if (btnSunburstUp) {
            btnSunburstUp.style.display = 'inline-flex';
            btnSunburstUp.disabled = !treemapParentPath;
            btnSunburstUp.title = treemapParentPath ? `Up to ${treemapParentPath}` : 'Root directory';
          }
        }
      } catch (err) {
        console.error('Failed to load treemap data:', err);
      } finally {
        hideCanvasLoading();
      }
    }
  }

  async function drillUpTreemap() {
    if (treemapParentPath) {
      const rootNorm = normalizePath(rootNodeId);
      const parentNorm = normalizePath(treemapParentPath);
      if (rootNorm && parentNorm && rootNorm !== parentNorm && rootNorm.startsWith(parentNorm + '/')) {
        performScan(treemapParentPath, false);
      } else {
        await loadTreemapData(treemapParentPath);
      }
    }
  }

  // ==========================================================================
  // Sunburst Engine (Radial Concentric Rings — DESIGN.md §5 Vista 3)
  // ==========================================================================
  function buildSunburstSectors() {
    sunburstSectors = [];
    if (!sunburstData) return;

    const is180 = (sunburstAngleMode === '180');
    const cx = viewWidth / 2 + sunburstPanX;
    const cy = is180 ? Math.floor(viewHeight * 0.78 + sunburstPanY) : Math.floor(viewHeight / 2 + sunburstPanY);

    const minDim = Math.min(viewWidth, viewHeight);
    const maxR = is180
      ? Math.max(140, (viewHeight * 0.68) * sunburstZoom)
      : Math.max(130, (minDim / 2 - 35) * sunburstZoom);
    const R0 = Math.min(85, Math.max(55, maxR * 0.28));

    const availableRingSpace = maxR - (R0 + 12);
    const MAX_DEPTH = sunburstMaxDepth;
    const ringWidth = Math.max(26, Math.min(54, availableRingSpace / MAX_DEPTH));

    const startAngle = is180 ? Math.PI : 0;
    const endAngle = is180 ? (Math.PI * 2) : (Math.PI * 2);

    function layoutSectorTree(parentDto, depth, sAngle, eAngle) {
      if (depth > MAX_DEPTH) return;
      const children = parentDto.children;
      if (!Array.isArray(children) || children.length === 0) return;

      let validChildren = children;
      if (filterSmallFiles) {
        validChildren = children.filter(c => c.is_dir || c.isDir || (c.size || 0) >= 1 * MB);
      }
      if (validChildren.length === 0) return;

      const sorted = [...validChildren].sort((a, b) => (b.size || 0) - (a.size || 0));
      const totalChildrenSize = sorted.reduce((acc, c) => acc + (c.size || 0), 0);
      const parentSize = parentDto.size || totalChildrenSize || 1;
      const totalSpan = eAngle - sAngle;
      const denom = Math.max(parentSize, totalChildrenSize, 1);

      const innerRadius = (R0 + 12) + (depth - 1) * (ringWidth + 5);
      const outerRadius = innerRadius + ringWidth;

      const minAngle = 1.2 * (Math.PI / 180);
      const mainList = [];
      const smallList = [];

      for (const child of sorted) {
        const childAngle = totalSpan * ((child.size || 0) / denom);
        if (childAngle >= minAngle) {
          mainList.push({ dto: child, angle: childAngle });
        } else {
          smallList.push(child);
        }
      }

      let curAngle = sAngle;

      for (const item of mainList) {
        const child = item.dto;
        const itemSpan = item.angle;
        const secStart = curAngle;
        const secEnd = curAngle + itemSpan;
        curAngle = secEnd;

        const isDir = Boolean(child.is_dir !== undefined ? child.is_dir : child.isDir);
        const color = getNodeColor(child.size || 0, isDir, parentSize);

        const sector = {
          node: child,
          path: child.path,
          name: child.name || child.path,
          size: child.size || 0,
          fileCount: child.file_count !== undefined ? child.file_count : (child.fileCount || 0),
          dirCount: child.dir_count !== undefined ? child.dir_count : (child.dirCount || 0),
          isDir: isDir,
          isOthers: false,
          parent: parentDto,
          depth: depth,
          innerRadius: innerRadius,
          outerRadius: outerRadius,
          startAngle: secStart,
          endAngle: secEnd,
          color: color.sunFill,
          strokeColor: color.stroke,
          highlightColor: color.stroke
        };
        sunburstSectors.push(sector);

        if (isDir && Array.isArray(child.children) && child.children.length > 0) {
          layoutSectorTree(child, depth + 1, secStart, secEnd);
        }
      }

      if (smallList.length > 0) {
        const sumSmallSize = smallList.reduce((acc, c) => acc + (c.size || 0), 0);
        const sumSmallFiles = smallList.reduce((acc, c) => acc + (c.file_count || c.fileCount || 0), 0);
        const sumSmallDirs = smallList.reduce((acc, c) => acc + (c.dir_count || c.dirCount || 0), 0);
        const smallAngle = totalSpan * (sumSmallSize / denom);

        if (smallAngle >= 0.006) {
          const secStart = curAngle;
          const secEnd = Math.min(eAngle, curAngle + smallAngle);

          const sector = {
            node: {
              name: `Others (${smallList.length} items)`,
              size: sumSmallSize,
              fileCount: sumSmallFiles,
              dirCount: sumSmallDirs,
              isDir: true,
              children: smallList
            },
            name: `Others (${smallList.length})`,
            size: sumSmallSize,
            fileCount: sumSmallFiles,
            dirCount: sumSmallDirs,
            isDir: true,
            isOthers: true,
            parent: parentDto,
            depth: depth,
            innerRadius: innerRadius,
            outerRadius: outerRadius,
            startAngle: secStart,
            endAngle: secEnd,
            color: getClusterColor().sunFill,
            strokeColor: getClusterColor().stroke,
            highlightColor: getClusterColor().stroke
          };
          sunburstSectors.push(sector);
        }
      }
    }

    layoutSectorTree(sunburstData, 1, startAngle, endAngle);
    updateNodeCountBadge();
  }

  function drawSunburst() {
    const t = getActiveTheme();
    if (!sunburstData) {
      ctx.save();
      ctx.fillStyle = t.labelSizeText;
      ctx.font = '13px "Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText('Loading radial view...', viewWidth / 2, viewHeight / 2);
      ctx.restore();
      return;
    }

    const is180 = (sunburstAngleMode === '180');
    const cx = viewWidth / 2 + sunburstPanX;
    const cy = is180 ? Math.floor(viewHeight * 0.78 + sunburstPanY) : Math.floor(viewHeight / 2 + sunburstPanY);

    const minDim = Math.min(viewWidth, viewHeight);
    const maxR = is180
      ? Math.max(140, (viewHeight * 0.68) * sunburstZoom)
      : Math.max(130, (minDim / 2 - 42) * sunburstZoom);
    const R0 = Math.min(85, Math.max(55, maxR * 0.28));

    ctx.save();

    // 1. Subtle radial background guide rings
    for (let r = R0 + 12; r <= maxR + 5; r += 50) {
      ctx.beginPath();
      if (is180) {
        ctx.arc(cx, cy, r, Math.PI, Math.PI * 2);
      } else {
        ctx.arc(cx, cy, r, 0, Math.PI * 2);
      }
      ctx.strokeStyle = t.sunburstGuide;
      ctx.lineWidth = 1;
      ctx.stroke();
    }

    // 2. Render sectors
    for (const sector of sunburstSectors) {
      const isHovered = (sector === hoveredSector);

      ctx.beginPath();
      ctx.arc(cx, cy, sector.outerRadius, sector.startAngle, sector.endAngle);
      ctx.arc(cx, cy, sector.innerRadius, sector.endAngle, sector.startAngle, true);
      ctx.closePath();

      ctx.fillStyle = isHovered ? sector.highlightColor : sector.color;
      ctx.fill();

      ctx.strokeStyle = isHovered ? t.sunburstHoverStroke : t.sunburstBorder;
      ctx.lineWidth = isHovered ? 2.0 : 1.2;
      ctx.stroke();

      // Sector text labels
      if (sunburstShowLabels) {
        const span = sector.endAngle - sector.startAngle;
        if (span >= 0.22 && sector.depth <= 2) {
          const midAngle = (sector.startAngle + sector.endAngle) / 2;
          const midR = (sector.innerRadius + sector.outerRadius) / 2;
          const lx = cx + Math.cos(midAngle) * midR;
          const ly = cy + Math.sin(midAngle) * midR;

          let label = sector.name;
          if (label.length > 13) {
            label = label.slice(0, 11) + '…';
          }

          ctx.save();
          ctx.font = '500 10px "Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif';
          const textMetrics = ctx.measureText(label);
          const textW = textMetrics.width;

          ctx.fillStyle = t.sunburstLabelBg;
          if (ctx.roundRect) {
            ctx.beginPath();
            ctx.roundRect(lx - textW / 2 - 4, ly - 7.5, textW + 8, 15, 3);
            ctx.fill();
            ctx.strokeStyle = t.sunburstLabelBorder;
            ctx.lineWidth = 1;
            ctx.stroke();
          } else {
            ctx.fillRect(lx - textW / 2 - 4, ly - 7.5, textW + 8, 15);
          }

          ctx.fillStyle = t.sunburstLabelText;
          ctx.textAlign = 'center';
          ctx.textBaseline = 'middle';
          ctx.fillText(label, lx, ly);
          ctx.restore();
        }
      }
    }

    // 3. Central Core
    const isCenterHovered = (hoveredSector && hoveredSector.isCenter);
    ctx.beginPath();
    if (is180) {
      ctx.arc(cx, cy, R0, Math.PI, Math.PI * 2);
      ctx.closePath();
    } else {
      ctx.arc(cx, cy, R0, 0, Math.PI * 2);
    }
    ctx.fillStyle = t.sunburstCoreBg;
    ctx.fill();

    ctx.strokeStyle = isCenterHovered ? t.sunburstCoreAccent : t.sunburstCoreStroke;
    ctx.lineWidth = isCenterHovered ? 2.2 : 1.4;
    ctx.stroke();

    // Central Core Typography
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';

    const textBaseY = is180 ? (cy - R0 * 0.45) : cy;

    let centerName = sunburstData.name || sunburstData.path || 'Root';
    if (centerName.length > 15) {
      centerName = centerName.slice(0, 13) + '…';
    }
    ctx.fillStyle = t.sunburstCoreText;
    ctx.font = '600 12px "Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif';
    ctx.fillText(centerName, cx, textBaseY - 11);

    ctx.fillStyle = t.sunburstCoreAccent;
    ctx.font = '600 12px "JetBrains Mono", ui-monospace, SFMono-Regular, monospace';
    ctx.fillText(formatBytes(sunburstData.size || 0), cx, textBaseY + 5);

    ctx.fillStyle = t.sunburstCoreSub;
    ctx.font = '600 9px "Inter", system-ui, sans-serif';
    ctx.fillText('100% TOTAL', cx, textBaseY + 20);

    ctx.restore();
  }

  function hitTestSunburst(sx, sy) {
    if (!sunburstData) return null;
    const is180 = (sunburstAngleMode === '180');
    const cx = viewWidth / 2 + sunburstPanX;
    const cy = is180 ? Math.floor(viewHeight * 0.78 + sunburstPanY) : Math.floor(viewHeight / 2 + sunburstPanY);

    const minDim = Math.min(viewWidth, viewHeight);
    const maxR = is180
      ? Math.max(140, (viewHeight * 0.68) * sunburstZoom)
      : Math.max(130, (minDim / 2 - 35) * sunburstZoom);
    const R0 = Math.min(85, Math.max(55, maxR * 0.28));

    const dx = sx - cx;
    const dy = sy - cy;
    const r = Math.sqrt(dx * dx + dy * dy);

    if (is180 && dy > 4) {
      return null;
    }

    if (r <= R0) {
      return { isCenter: true, node: sunburstData, isDir: true };
    }

    let theta = Math.atan2(dy, dx);
    if (theta < 0) {
      theta += Math.PI * 2;
    }

    for (const sector of sunburstSectors) {
      if (r >= sector.innerRadius && r <= sector.outerRadius) {
        if (theta >= sector.startAngle && theta <= sector.endAngle) {
          return sector;
        }
      }
    }
    return null;
  }

  function updateSunburstTooltip(sector, screenX, screenY) {
    if (!sector) {
      tooltip.classList.add('hidden');
      return;
    }

    if (sector.isCenter) {
      const d = sunburstData;
      if (ttTypePill) {
        ttTypePill.textContent = 'ROOT';
        ttTypePill.className = 'tt-type-pill mono';
      }
      ttName.textContent = d.name || d.path || 'Root';
      ttPath.textContent = d.path || '';
      ttSize.textContent = formatBytes(d.size || 0);
      ttPercent.textContent = '100%';
      ttCellFiles.style.display = 'flex';
      ttCellDirs.style.display = 'flex';
      ttFiles.textContent = formatNumber(d.file_count || 0);
      ttDirs.textContent = formatNumber(d.dir_count || 0);
      ttHint.textContent = sunburstParentPath
        ? 'Click to go up one directory (..)'
        : 'Current sunburst root directory';
    } else if (sector.isOthers) {
      if (ttTypePill) {
        ttTypePill.textContent = 'GROUP';
        ttTypePill.className = 'tt-type-pill mono type-cluster';
      }
      ttName.textContent = sector.name;
      ttPath.textContent = `Smaller items in ${sector.parent.name || sector.parent.path}`;
      ttSize.textContent = formatBytes(sector.size);
      const rootSize = (sunburstData && sunburstData.size) ? sunburstData.size : 1;
      const pct = Math.min(100, (sector.size / rootSize) * 100).toFixed(1);
      ttPercent.textContent = `${pct}%`;
      ttCellFiles.style.display = 'flex';
      ttCellDirs.style.display = 'flex';
      ttFiles.textContent = formatNumber(sector.fileCount);
      ttDirs.textContent = formatNumber(sector.dirCount);
      ttHint.textContent = `${formatNumber(sector.fileCount + sector.dirCount)} smaller files and folders`;
    } else {
      const isDir = sector.isDir;
      if (ttTypePill) {
        ttTypePill.textContent = isDir ? 'DIR' : 'FILE';
        ttTypePill.className = isDir ? 'tt-type-pill mono' : 'tt-type-pill mono type-file';
      }
      ttName.textContent = sector.name;
      ttPath.textContent = sector.path;
      ttSize.textContent = formatBytes(sector.size);

      const parentSize = sector.parent ? (sector.parent.size || 1) : 1;
      const rootSize = (sunburstData && sunburstData.size) ? sunburstData.size : 1;
      const pctParent = Math.min(100, (sector.size / parentSize) * 100).toFixed(1);
      const pctRoot = Math.min(100, (sector.size / rootSize) * 100).toFixed(1);
      ttPercent.textContent = `${pctParent}% (${pctRoot}% root)`;

      if (isDir) {
        ttCellFiles.style.display = 'flex';
        ttCellDirs.style.display = 'flex';
        ttFiles.textContent = formatNumber(sector.fileCount);
        ttDirs.textContent = formatNumber(sector.dirCount);
        ttHint.textContent = 'Click: Drill down • Right-click: Inspect';
      } else {
        ttCellFiles.style.display = 'none';
        ttCellDirs.style.display = 'none';
        ttHint.textContent = 'File • Right-click to inspect';
      }
    }

    tooltip.classList.remove('hidden');

    const pad = 16;
    const ttRect = tooltip.getBoundingClientRect();
    let left = screenX + 16;
    let top = screenY + 16;
    if (left + ttRect.width > viewWidth - pad) left = screenX - ttRect.width - 16;
    if (top + ttRect.height > viewHeight - pad) top = viewHeight - ttRect.height - pad;
    tooltip.style.left = `${Math.max(pad, left)}px`;
    tooltip.style.top = `${Math.max(pad, top)}px`;
  }

  function getParentPath(path) {
    if (!path) return null;
    const isWindows = /^[a-zA-Z]:/.test(path);
    const sep = isWindows ? '\\' : '/';
    const clean = path.replace(/[/\\]+$/, '');
    if (/^[a-zA-Z]:[/\\]?$/.test(clean)) return null;
    const lastSlash = Math.max(clean.lastIndexOf('/'), clean.lastIndexOf('\\'));
    if (lastSlash === -1) return null;
    if (lastSlash === 0 && clean.startsWith('/')) return '/';
    const parent = clean.slice(0, lastSlash);
    if (/^[a-zA-Z]:$/.test(parent)) return parent + '\\';
    return parent;
  }
  function syncHeaderNavigation(targetPath, totalSize, fileCount, dirCount) {
    if (!targetPath) return;
    if (scanInput) {
      scanInput.value = targetPath;
    }
    if (hdrPath) {
      hdrPath.textContent = targetPath;
      hdrPath.title = targetPath;
    }
    if (totalSize !== undefined && totalSize !== null && hdrSize) {
      hdrSize.textContent = formatBytes(totalSize);
    }
    if (fileCount !== undefined && dirCount !== undefined && hdrItems) {
      hdrItems.textContent = `${formatNumber(fileCount)} f / ${formatNumber(dirCount)} d`;
    }
  }

  async function loadSunburstData(targetPath) {
    if (!targetPath) {
      targetPath = rootNodeId || (currentScanData && currentScanData.path) || '.';
    }

    let data = sunburstCache.get(targetPath);
    if (data && Array.isArray(data.children) && data.children.length > 0) {
      sunburstData = data;
      sunburstRootPath = data.path;
      sunburstParentPath = getParentPath(data.path);
      buildSunburstSectors();
      updateBreadcrumbs(data.path);
      activeNavPath = data.path;
      syncHeaderNavigation(data.path, data.size, data.file_count !== undefined ? data.file_count : data.fileCount, data.dir_count !== undefined ? data.dir_count : data.dirCount);
      if (btnSunburstUp) {
        btnSunburstUp.disabled = !sunburstParentPath;
        btnSunburstUp.title = sunburstParentPath ? `Up to ${sunburstParentPath}` : 'Root directory';
      }
    }

    if (!data || !Array.isArray(data.children) || data.children.length === 0 || !data._depth3Loaded) {
      showCanvasLoading(`Loading sunburst for ${targetPath}...`);
      try {
        const params = new URLSearchParams({ path: targetPath, depth: String(sunburstMaxDepth) });
        const res = await fetch(`/api/node?${params.toString()}`);
        if (res.ok) {
          const fetchedDto = await res.json();
          fetchedDto._depth3Loaded = true;
          sunburstCache.set(targetPath, fetchedDto);
          sunburstData = fetchedDto;
          sunburstRootPath = fetchedDto.path;
          sunburstParentPath = getParentPath(fetchedDto.path);
          buildSunburstSectors();
          updateBreadcrumbs(fetchedDto.path);
          activeNavPath = fetchedDto.path;
          syncHeaderNavigation(fetchedDto.path, fetchedDto.size, fetchedDto.file_count !== undefined ? fetchedDto.file_count : fetchedDto.fileCount, fetchedDto.dir_count !== undefined ? fetchedDto.dir_count : fetchedDto.dirCount);
          if (btnSunburstUp) {
            btnSunburstUp.disabled = !sunburstParentPath;
            btnSunburstUp.title = sunburstParentPath ? `Up to ${sunburstParentPath}` : 'Root directory';
          }
        }
      } catch (err) {
        console.error('Failed to load sunburst data:', err);
      } finally {
        hideCanvasLoading();
      }
    }
  }

  async function drillUpSunburst() {
    if (sunburstParentPath) {
      const rootNorm = normalizePath(rootNodeId);
      const parentNorm = normalizePath(sunburstParentPath);
      if (rootNorm && parentNorm && rootNorm !== parentNorm && rootNorm.startsWith(parentNorm + '/')) {
        performScan(sunburstParentPath, false);
      } else {
        await loadSunburstData(sunburstParentPath);
      }
    }
  }

  // ==========================================================================
  // Floating Contextual Inspector (Glassmorphism Modal Popover — DESIGN.md §6)
  // ==========================================================================

  // Keep inspector bounded strictly within canvasPanel
  function clampInspectorPos(x, y, elWidth, elHeight) {
    const pad = 14;
    const containerW = (canvasPanel && canvasPanel.clientWidth) || viewWidth || 800;
    const containerH = (canvasPanel && canvasPanel.clientHeight) || viewHeight || 600;

    const w = elWidth || (contextInspector ? contextInspector.offsetWidth : 360) || 360;
    const h = elHeight || (contextInspector ? contextInspector.offsetHeight : 340) || 340;

    const minX = pad;
    const maxX = Math.max(pad, containerW - w - pad);
    const minY = pad;
    const maxY = Math.max(pad, containerH - h - pad);

    return {
      x: Math.round(Math.min(maxX, Math.max(minX, x))),
      y: Math.round(Math.min(maxY, Math.max(minY, y)))
    };
  }

  // Default non-intrusive bottom-left placement, respecting HUD legend and dock
  function getDefaultInspectorPos(elWidth, elHeight) {
    const pad = 16;
    const containerW = (canvasPanel && canvasPanel.clientWidth) || viewWidth || 800;
    const containerH = (canvasPanel && canvasPanel.clientHeight) || viewHeight || 600;

    const w = elWidth || (contextInspector ? contextInspector.offsetWidth : 340) || 340;
    const h = elHeight || (contextInspector ? contextInspector.offsetHeight : 340) || 340;

    let x = pad;
    let y;

    if (currentVariant === '2') {
      // Variant 2 has floating top bar (58px) + breadcrumbs (68px) + bottom-center dock
      y = 112;
    } else {
      const hudLegend = canvasPanel ? canvasPanel.querySelector('.canvas-hud-legend') : null;
      let bottomMargin = pad;
      if (hudLegend && !hudLegend.classList.contains('hidden') && hudLegend.offsetHeight > 0) {
        bottomMargin = hudLegend.offsetHeight + 22;
      }
      y = containerH - h - bottomMargin;
      if (y < 60) {
        y = Math.max(pad, containerH - h - pad);
      }
    }

    return clampInspectorPos(x, y, w, h);
  }

  function initInspectorDrag() {
    if (!contextInspector) return;

    let dragStartX = 0;
    let dragStartY = 0;
    let initialLeft = 0;
    let initialTop = 0;

    function onPointerDown(e) {
      if (e.button !== 0) return; // Left click only
      if (e.target.closest('button, a, input, textarea, select')) return;
      if (!e.target.closest('#ci-header, #ci-drag-handle')) return;

      const parentRect = canvasPanel.getBoundingClientRect();
      const rect = contextInspector.getBoundingClientRect();

      isDraggingInspector = true;
      dragStartX = e.clientX;
      dragStartY = e.clientY;
      initialLeft = rect.left - parentRect.left;
      initialTop = rect.top - parentRect.top;

      contextInspector.classList.add('is-dragging');
      document.body.classList.add('inspector-dragging');

      window.addEventListener('pointermove', onPointerMove, { passive: false });
      window.addEventListener('pointerup', onPointerUp);
      window.addEventListener('pointercancel', onPointerUp);

      e.preventDefault();
      e.stopPropagation();
    }

    function onPointerMove(e) {
      if (!isDraggingInspector) return;
      e.preventDefault();

      const dx = e.clientX - dragStartX;
      const dy = e.clientY - dragStartY;

      const rect = contextInspector.getBoundingClientRect();
      const newX = initialLeft + dx;
      const newY = initialTop + dy;

      const clamped = clampInspectorPos(newX, newY, rect.width, rect.height);
      contextInspector.style.left = `${clamped.x}px`;
      contextInspector.style.top = `${clamped.y}px`;
      inspectorUserPos = clamped;
    }

    function onPointerUp(e) {
      if (!isDraggingInspector) return;
      isDraggingInspector = false;

      contextInspector.classList.remove('is-dragging');
      document.body.classList.remove('inspector-dragging');

      window.removeEventListener('pointermove', onPointerMove);
      window.removeEventListener('pointerup', onPointerUp);
      window.removeEventListener('pointercancel', onPointerUp);
    }

    contextInspector.addEventListener('pointerdown', onPointerDown);
  }

  function openInspector(dtoOrNode, screenX, screenY) {
    if (!dtoOrNode || !contextInspector) return;
    inspectedDto = dtoOrNode;

    const isDir = Boolean(dtoOrNode.is_dir !== undefined ? dtoOrNode.is_dir : dtoOrNode.isDir);
    const isCluster = Boolean(dtoOrNode.isOthersCluster);
    ciName.textContent = dtoOrNode.name || dtoOrNode.path;
    ciPath.textContent = dtoOrNode.path;
    if (isCluster) {
      ciBadge.textContent = 'GROUP';
      ciBadge.className = 'ci-badge badge-cluster';
    } else {
      ciBadge.textContent = isDir ? 'DIRECTORY' : 'FILE';
      ciBadge.className = isDir ? 'ci-badge' : 'ci-badge badge-file';
    }
    const totalVolume = (currentScanData && currentScanData.root && currentScanData.root.size) || (dtoOrNode.size || 1);
    const pctTotal = Math.min(100, ((dtoOrNode.size || 0) / totalVolume) * 100).toFixed(1);
    ciSize.textContent = formatBytes(dtoOrNode.size || 0);
    ciSizeSub.textContent = `${pctTotal}% of total volume`;

    const files = dtoOrNode.file_count !== undefined ? dtoOrNode.file_count : (dtoOrNode.fileCount || 0);
    const dirs = dtoOrNode.dir_count !== undefined ? dtoOrNode.dir_count : (dtoOrNode.dirCount || 0);
    ciItems.textContent = `${formatNumber(files)} f / ${formatNumber(dirs)} d`;
    ciItemsSub.textContent = isDir ? 'Nested items' : '1 item';

    ciTopList.innerHTML = '';
    const children = dtoOrNode.children || dtoOrNode.rawChildren || [];
    if (Array.isArray(children) && children.length > 0) {
      const sorted = [...children].sort((a, b) => (b.size || 0) - (a.size || 0)).slice(0, 5);
      const parentBytes = dtoOrNode.size || 1;

      for (const child of sorted) {
        const childBytes = child.size || 0;
        const childPct = Math.min(100, (childBytes / parentBytes) * 100).toFixed(1);
        const isChildDir = Boolean(child.is_dir !== undefined ? child.is_dir : child.isDir);
        const badgeLabel = isChildDir ? 'DIR' : 'FILE';
        const col = getNodeColor(childBytes, isChildDir);

        const itemEl = document.createElement('div');
        itemEl.className = 'ci-top-item';
        itemEl.innerHTML = `
          <div class="ci-top-row">
            <span class="ci-top-name"><span class="ci-sub-badge mono">${badgeLabel}</span> ${child.name || child.path}</span>
            <span class="ci-top-size mono">${formatBytes(childBytes)} (${childPct}%)</span>
          </div>
          <div class="ci-bar-track">
            <div class="ci-bar-fill" style="width: ${childPct}%; background: ${col.stroke};"></div>
          </div>
        `;
        ciTopList.appendChild(itemEl);
      }
    } else {
      const emptyEl = document.createElement('div');
      emptyEl.className = 'ci-top-item';
      emptyEl.style.color = 'var(--text-tertiary)';
      emptyEl.style.fontStyle = 'italic';
      emptyEl.textContent = 'No nested items.';
      ciTopList.appendChild(emptyEl);
    }

    // Actions
    btnCiRoot.onclick = () => {
      const target = dtoOrNode.path;
      closeInspector();
      if (currentViewMode === 'treemap') {
        loadTreemapData(target);
      } else if (currentViewMode === 'sunburst') {
        loadSunburstData(target);
      } else {
        syncPathToGraph(target);
      }
    };

    btnCiCopyPath.onclick = async () => {
      try {
        await navigator.clipboard.writeText(dtoOrNode.path);
        ciCopyText.textContent = 'Copied';
        setTimeout(() => { if (ciCopyText) ciCopyText.textContent = 'Copy Path'; }, 1600);
      } catch (err) {
        console.error('Failed to copy path:', err);
      }
    };

    contextInspector.classList.remove('hidden');
    const rect = contextInspector.getBoundingClientRect();

    let targetPos;
    if (inspectorUserPos) {
      targetPos = clampInspectorPos(inspectorUserPos.x, inspectorUserPos.y, rect.width, rect.height);
      inspectorUserPos = targetPos;
    } else {
      targetPos = getDefaultInspectorPos(rect.width, rect.height);
    }

    contextInspector.style.left = `${targetPos.x}px`;
    contextInspector.style.top = `${targetPos.y}px`;
  }

  function closeInspector() {
    if (contextInspector) {
      contextInspector.classList.add('hidden');
    }
  }

  // ==========================================================================
  // Data Export Engine (JSON / CSV — DESIGN.md §4.1)
  // ==========================================================================
  function exportScanData(format) {
    const root = (currentScanData && currentScanData.root) || sunburstData || treemapData;
    if (!root) {
      alert('No indexed scan data available to export.');
      return;
    }
    const timestamp = new Date().toISOString().replace(/[:.]/g, '-').slice(0, 19);

    if (format === 'json') {
      const jsonStr = JSON.stringify(root, null, 2);
      const blob = new Blob([jsonStr], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `discoscope-scan-${timestamp}.json`;
      a.click();
      URL.revokeObjectURL(url);
    } else if (format === 'csv') {
      const rows = [['Path', 'Name', 'Type', 'Size_Bytes', 'Size_Formatted', 'Files', 'Directories']];
      function traverse(n) {
        if (!n) return;
        const isDir = Boolean(n.is_dir !== undefined ? n.is_dir : n.isDir);
        rows.push([
          `"${(n.path || '').replace(/"/g, '""')}"`,
          `"${(n.name || '').replace(/"/g, '""')}"`,
          isDir ? 'Directory' : 'File',
          n.size || 0,
          `"${formatBytes(n.size || 0)}"`,
          n.file_count !== undefined ? n.file_count : (n.fileCount || 0),
          n.dir_count !== undefined ? n.dir_count : (n.dirCount || 0)
        ]);
        const kids = n.children || n.rawChildren || [];
        if (Array.isArray(kids)) {
          for (const k of kids) traverse(k);
        }
      }
      traverse(root);
      const csvStr = rows.map(r => r.join(',')).join('\n');
      const blob = new Blob([csvStr], { type: 'text/csv;charset=utf-8;' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `discoscope-scan-${timestamp}.csv`;
      a.click();
      URL.revokeObjectURL(url);
    }
  }

  // ==========================================================================
  // Tri-Mode View Switcher (DESIGN.md §4 & §5)
  // ==========================================================================
  async function setViewMode(mode) {
    if (mode === currentViewMode) return;
    currentViewMode = mode;

    const isGraph = (mode === 'graph');
    const isTreemap = (mode === 'treemap');
    const isSunburst = (mode === 'sunburst');

    if (btnViewGraph) {
      btnViewGraph.classList.toggle('active', isGraph);
      btnViewGraph.setAttribute('aria-selected', isGraph ? 'true' : 'false');
    }
    if (btnViewTreemap) {
      btnViewTreemap.classList.toggle('active', isTreemap);
      btnViewTreemap.setAttribute('aria-selected', isTreemap ? 'true' : 'false');
    }
    if (btnViewSunburst) {
      btnViewSunburst.classList.toggle('active', isSunburst);
      btnViewSunburst.setAttribute('aria-selected', isSunburst ? 'true' : 'false');
    }

    if (hudGraphControls) hudGraphControls.style.display = isGraph ? 'inline-flex' : 'none';
    if (hudTreemapControls) hudTreemapControls.style.display = isTreemap ? 'inline-flex' : 'none';
    if (hudSunburstControls) hudSunburstControls.style.display = isSunburst ? 'inline-flex' : 'none';

    if (btnSunburstUp) {
      btnSunburstUp.style.display = isGraph ? 'none' : 'inline-flex';
    }

    tooltip.classList.add('hidden');
    hoveredNode = null;
    hoveredSector = null;
    hoveredTreemapCell = null;

    if (isTreemap) {
      let target = activeNavPath || rootNodeId || (currentScanData && currentScanData.path);
      const graphNode = target ? findGraphNode(target) : null;
      if (graphNode && !graphNode.isDir) {
        target = graphNode.parentPath || getParentPath(target) || rootNodeId;
      }
      activeNavPath = target;
      await loadTreemapData(target);
      updateNodeCountBadge();
    } else if (isSunburst) {
      sunburstPanX = 0;
      sunburstPanY = 0;
      sunburstZoom = 1.0;
      let target = activeNavPath || rootNodeId || (currentScanData && currentScanData.path);
      const graphNode = target ? findGraphNode(target) : null;
      if (graphNode && !graphNode.isDir) {
        target = graphNode.parentPath || getParentPath(target) || rootNodeId;
      }
      activeNavPath = target;
      await loadSunburstData(target);
      updateNodeCountBadge();
    } else {
      const target = treemapRootPath || sunburstRootPath || activeNavPath || rootNodeId;
      if (target) {
        showCanvasLoading(`Syncing graph to ${target}...`);
        try {
          await syncPathToGraph(target);
        } catch (e) {
          console.error('Failed to sync path to graph:', e);
        } finally {
          hideCanvasLoading();
        }
      }
      updateBreadcrumbs(activeNavPath || rootNodeId);
      updateNodeCountBadge();
      fitViewToGraph(false);
      wakePhysics(0.6);
    }
  }

  // Camera Navigation Helpers
  function fitViewToGraph(immediate = false) {
    let minX = Infinity, maxX = -Infinity;
    let minY = Infinity, maxY = -Infinity;
    let count = 0;

    nodes.forEach(n => {
      if (isNodeFiltered(n)) return;
      count++;
      minX = Math.min(minX, n.x - n.radius);
      maxX = Math.max(maxX, n.x + n.radius);
      minY = Math.min(minY, n.y - n.radius);
      maxY = Math.max(maxY, n.y + n.radius);
    });

    if (count === 0) {
      panX = viewWidth / 2;
      panY = viewHeight / 2;
      zoom = 1.0;
      return;
    }

    const padding = 80;
    const graphW = Math.max(100, maxX - minX + padding * 2);
    const graphH = Math.max(100, maxY - minY + padding * 2);
    const centerX = (minX + maxX) / 2;
    const centerY = (minY + maxY) / 2;

    const targetZoom = Math.min(1.8, Math.max(MIN_ZOOM, Math.min(viewWidth / graphW, viewHeight / graphH)));
    const targetPanX = viewWidth / 2 - centerX * targetZoom;
    const targetPanY = viewHeight / 2 - centerY * targetZoom;

    if (immediate) {
      zoom = targetZoom;
      panX = targetPanX;
      panY = targetPanY;
    } else {
      smoothTransitionView(targetPanX, targetPanY, targetZoom);
    }
  }

  function focusOnNode(node) {
    if (!node) return;
    const targetZoom = Math.max(zoom, 1.2);
    const targetPanX = viewWidth / 2 - node.x * targetZoom;
    const targetPanY = viewHeight / 2 - node.y * targetZoom;
    smoothTransitionView(targetPanX, targetPanY, targetZoom);
  }

  function smoothTransitionView(targetPanX, targetPanY, targetZoom) {
    const startPanX = panX;
    const startPanY = panY;
    const startZoom = zoom;
    const startTime = performance.now();
    const duration = 350;

    function step(now) {
      const progress = Math.min(1, (now - startTime) / duration);
      // Ease out cubic
      const ease = 1 - Math.pow(1 - progress, 3);

      panX = startPanX + (targetPanX - startPanX) * ease;
      panY = startPanY + (targetPanY - startPanY) * ease;
      zoom = startZoom + (targetZoom - startZoom) * ease;

      if (progress < 1) {
        requestAnimationFrame(step);
      }
    }
    requestAnimationFrame(step);
  }

  // ==========================================================================
  // Mouse & Touch Event Handlers
  // ==========================================================================
  function onMouseDown(e) {
    if (e.button !== 0) return; // Left click only

    const rect = canvas.getBoundingClientRect();
    const sx = e.clientX - rect.left;
    const sy = e.clientY - rect.top;

    startMouseX = sx;
    startMouseY = sy;
    lastMouseX = sx;
    lastMouseY = sy;
    dragMoved = false;

    if (currentViewMode === 'treemap') {
      return;
    }

    if (currentViewMode === 'sunburst') {
      const hit = hitTestSunburst(sx, sy);
      if (!hit) {
        isPanning = true;
        canvas.style.cursor = 'grabbing';
      }
      return;
    }

    const worldPos = screenToWorld(sx, sy);
    const hit = hitTestNode(worldPos);
    if (hit) {
      draggedNode = hit;
      draggedNode.vx = 0;
      draggedNode.vy = 0;
      wakePhysics(0.5);
    } else {
      isPanning = true;
      canvas.style.cursor = 'grabbing';
    }
  }

  function onMouseMove(e) {
    if (isDraggingInspector) return;
    const rect = canvas.getBoundingClientRect();
    const sx = e.clientX - rect.left;
    const sy = e.clientY - rect.top;
    const dx = sx - lastMouseX;
    const dy = sy - lastMouseY;

    if (Math.abs(sx - startMouseX) > 3 || Math.abs(sy - startMouseY) > 3) {
      dragMoved = true;
    }

    if (currentViewMode === 'treemap') {
      const hit = hitTestTreemap(sx, sy);
      if (hit !== hoveredTreemapCell) {
        hoveredTreemapCell = hit;
        canvas.style.cursor = hoveredTreemapCell ? 'pointer' : 'default';
      }
      if (hoveredTreemapCell) {
        updateTreemapTooltip(hoveredTreemapCell, sx, sy);
      } else {
        tooltip.classList.add('hidden');
      }
      lastMouseX = sx;
      lastMouseY = sy;
      return;
    }

    if (currentViewMode === 'sunburst') {
      if (isPanning) {
        sunburstPanX += dx;
        sunburstPanY += dy;
        buildSunburstSectors();
      } else {
        const hit = hitTestSunburst(sx, sy);
        if (hit !== hoveredSector) {
          hoveredSector = hit;
          canvas.style.cursor = hoveredSector ? 'pointer' : 'grab';
        }

        if (hoveredSector) {
          updateSunburstTooltip(hoveredSector, sx, sy);
        } else {
          tooltip.classList.add('hidden');
        }
      }
      lastMouseX = sx;
      lastMouseY = sy;
      return;
    }

    if (isPanning) {
      panX += dx;
      panY += dy;
    } else if (draggedNode) {
      const worldPos = screenToWorld(sx, sy);
      draggedNode.x = worldPos.x;
      draggedNode.y = worldPos.y;
      draggedNode.vx = 0;
      draggedNode.vy = 0;
      wakePhysics(0.5);
      updateTooltip(draggedNode, sx, sy);
    } else {
      const worldPos = screenToWorld(sx, sy);
      const hit = hitTestNode(worldPos);

      if (hit !== hoveredNode) {
        hoveredNode = hit;
        canvas.style.cursor = hoveredNode ? 'pointer' : 'grab';
      }

      if (hoveredNode) {
        updateTooltip(hoveredNode, sx, sy);
      } else {
        tooltip.classList.add('hidden');
      }
    }

    lastMouseX = sx;
    lastMouseY = sy;
  }

  function onMouseUp(e) {
    if (currentViewMode === 'treemap') {
      if (!dragMoved && hoveredTreemapCell) {
        if (hoveredTreemapCell.isDir) {
          loadTreemapData(hoveredTreemapCell.path);
          openInspector(hoveredTreemapCell.node, e.clientX, e.clientY);
        } else if (hoveredTreemapCell.node) {
          openInspector(hoveredTreemapCell.node, e.clientX, e.clientY);
        }
      }
      canvas.style.cursor = hoveredTreemapCell ? 'pointer' : 'default';
      return;
    }

    if (currentViewMode === 'sunburst') {
      if (!dragMoved && hoveredSector) {
        if (hoveredSector.isCenter) {
          drillUpSunburst();
        } else if (hoveredSector.isDir && !hoveredSector.isOthers) {
          loadSunburstData(hoveredSector.node.path);
          openInspector(hoveredSector.node, e.clientX, e.clientY);
        } else if (hoveredSector.node) {
          openInspector(hoveredSector.node, e.clientX, e.clientY);
        }
      }
      isPanning = false;
      canvas.style.cursor = hoveredSector ? 'pointer' : 'grab';
      return;
    }

    if (draggedNode) {
      if (!dragMoved) {
        if (draggedNode.isDir) {
          onFolderNodeClicked(draggedNode);
        }
        openInspector(draggedNode, e.clientX, e.clientY);
      }
      draggedNode = null;
    }

    isPanning = false;
    canvas.style.cursor = hoveredNode ? 'pointer' : 'grab';
  }

  function onWheel(e) {
    e.preventDefault();
    if (currentViewMode === 'treemap') return;
    const rect = canvas.getBoundingClientRect();
    const mouseX = e.clientX - rect.left;
    const mouseY = e.clientY - rect.top;

    if (currentViewMode === 'sunburst') {
      const zoomFactor = e.deltaY < 0 ? 1.12 : 0.89;
      sunburstZoom = Math.min(3.5, Math.max(0.5, sunburstZoom * zoomFactor));
      buildSunburstSectors();
      return;
    }

    const worldBefore = screenToWorld(mouseX, mouseY);
    const zoomFactor = e.deltaY < 0 ? 1.15 : 0.87;
    const newZoom = Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, zoom * zoomFactor));

    panX = mouseX - worldBefore.x * newZoom;
    panY = mouseY - worldBefore.y * newZoom;
    zoom = newZoom;
  }

  // Interactive Step-by-Step Expansion and Collapse on Folder Click
  async function onFolderNodeClicked(node) {
    activeNavPath = node.path;
    updateBreadcrumbs(node.path);
    syncHeaderNavigation(node.path, node.size, node.fileCount, node.dirCount);
    if (node.expanded) {
      // COLLAPSE: Remove all children and descendants
      collapseNode(node);
    } else {
      // EXPAND: Retrieve / spawn children in orbit
      await expandNode(node);
    }

    focusOnNode(node);
  }

  // Safe Expand All: Expands visible directories up to safe limits (max 180 nodes, max 3 levels)
  async function expandAllSafe() {
    showCanvasLoading('Expanding directories...');
    try {
      const MAX_TOTAL_NODES = 180;
      const MAX_DEPTH_LEVELS = 3;

      let queue = [];
      const rootNode = rootNodeId ? nodes.get(rootNodeId) : null;
      if (!rootNode) return;

      queue.push({ node: rootNode, level: 0 });

      while (queue.length > 0 && nodes.size < MAX_TOTAL_NODES) {
        const { node, level } = queue.shift();
        if (level >= MAX_DEPTH_LEVELS) continue;

        if (!node.expanded) {
          await expandNode(node);
        }

        // Add newly expanded folder children to queue
        nodes.forEach(child => {
          if (child.parentPath === node.path && child.isDir) {
            queue.push({ node: child, level: level + 1 });
          }
        });

        if (nodes.size >= MAX_TOTAL_NODES) break;
      }

      // Arrange nodes cleanly in concentric hierarchical sectors if many were added
      arrangeConcentricHierarchical();

      wakePhysics(0.7);
      fitViewToGraph(false);
    } catch (err) {
      console.error('Error expanding all:', err);
    } finally {
      hideCanvasLoading();
    }
  }

  // Collapse All: Cleanly resets graph to only the root folder node
  function collapseAll() {
    if (!rootNodeId) return;
    const rootNode = nodes.get(rootNodeId);
    if (!rootNode) return;

    collapseNode(rootNode);
    rootNode.x = 0;
    rootNode.y = 0;
    rootNode.vx = 0;
    rootNode.vy = 0;
    fitViewToGraph(false);
    wakePhysics(0.4);
  }

  // Disposes nodes in concentric rings with radial sectors to prevent initial overlap
  function arrangeConcentricHierarchical() {
    const rootNode = rootNodeId ? nodes.get(rootNodeId) : null;
    if (!rootNode) return;

    rootNode.x = 0;
    rootNode.y = 0;

    // BFS by levels
    const levels = new Map(); // depth -> array of nodes
    const depths = new Map(); // node.id -> depth
    depths.set(rootNode.id, 0);

    const q = [rootNode];
    while (q.length > 0) {
      const curr = q.shift();
      const d = depths.get(curr.id) || 0;
      if (!levels.has(d)) levels.set(d, []);
      levels.get(d).push(curr);

      nodes.forEach(child => {
        if (child.parentPath === curr.path && !depths.has(child.id)) {
          depths.set(child.id, d + 1);
          q.push(child);
        }
      });
    }

    // Position each level in radial rings
    levels.forEach((nodeList, depth) => {
      if (depth === 0) return;
      const count = nodeList.length;
      const requiredCircumference = count * 65 * spacingMultiplier;
      const ringRadius = Math.min(380, Math.max((150 + depth * 110) * spacingMultiplier, requiredCircumference / (2 * Math.PI)));
      for (let i = 0; i < count; i++) {
        const n = nodeList[i];
        const angle = (2 * Math.PI * i) / count;
        n.x = Math.cos(angle) * ringRadius;
        n.y = Math.sin(angle) * ringRadius;
        n.vx = 0;
        n.vy = 0;
      }
    });
  }
  // Breadcrumbs Navigation
  // ==========================================================================
  function updateBreadcrumbs(path) {
    if (!path) {
      hudBreadcrumbs.innerHTML = `<span class="crumb active" data-path="">Root</span>`;
      return;
    }

    const segments = path.split(/[/\\]+/).filter(Boolean);
    let html = `<span class="crumb" data-path="${escapeHtml(rootNodeId || '')}">Root</span>`;

    let accumulatedPath = '';
    // Preserve drive letter on Windows (e.g. C:)
    const isWindows = /^[a-zA-Z]:/.test(path);
    if (isWindows && segments.length > 0) {
      accumulatedPath = segments[0] + '\\';
    } else if (path.startsWith('/')) {
      accumulatedPath = '/';
    }

    for (let i = 0; i < segments.length; i++) {
      const seg = segments[i];
      if (i === 0 && isWindows) {
        accumulatedPath = segments[0] + '\\';
      } else {
        const sep = isWindows ? '\\' : '/';
        accumulatedPath = accumulatedPath
          ? (accumulatedPath.endsWith('\\') || accumulatedPath.endsWith('/')
              ? accumulatedPath + seg
              : accumulatedPath + sep + seg)
          : seg;
      }

      const isLast = (i === segments.length - 1);
      const activeClass = isLast ? 'active' : '';

      html += `<span class="crumb-sep">›</span>`;
      html += `<span class="crumb ${activeClass}" data-path="${escapeHtml(accumulatedPath)}" title="${escapeHtml(accumulatedPath)}">${escapeHtml(seg)}</span>`;
    }

    hudBreadcrumbs.innerHTML = html;
  }

  function initBreadcrumbsDelegation() {
    if (!hudBreadcrumbs) return;
    hudBreadcrumbs.addEventListener('click', (e) => {
      const crumbEl = e.target.closest('.crumb');
      if (!crumbEl) return;
      const targetPath = crumbEl.getAttribute('data-path');
      if (!targetPath) return;

      const rootNorm = normalizePath(rootNodeId);
      const targetNorm = normalizePath(targetPath);
      const isAboveRoot = rootNorm && targetNorm && rootNorm !== targetNorm && rootNorm.startsWith(targetNorm + '/');

      if (isAboveRoot) {
        performScan(targetPath, false);
      } else if (currentViewMode === 'treemap') {
        loadTreemapData(targetPath);
      } else if (currentViewMode === 'sunburst') {
        loadSunburstData(targetPath);
      } else {
        navigateToPath(targetPath);
      }
    });
  }

  async function navigateToPath(targetPath) {
    if (!targetPath) return;

    if (currentViewMode === 'treemap') {
      await loadTreemapData(targetPath);
      return;
    }

    if (currentViewMode === 'sunburst') {
      await loadSunburstData(targetPath);
      return;
    }

    let targetNode = findGraphNode(targetPath);
    if (targetNode) {
      activeNavPath = targetNode.path;
      updateBreadcrumbs(targetNode.path);
      syncHeaderNavigation(targetNode.path, targetNode.size, targetNode.fileCount, targetNode.dirCount);
      focusOnNode(targetNode);
      wakePhysics(0.4);
      return;
    }

    showCanvasLoading('Loading path into graph...');
    try {
      await syncPathToGraph(targetPath);
    } catch (err) {
      console.error('Navigate error:', err);
    } finally {
      hideCanvasLoading();
    }
  }

  // ==========================================================================
  // Scan Engine API Callers
  // ==========================================================================
  async function performScan(targetPath, force) {
    showCanvasLoading('Indexing filesystem...');
    btnScan.disabled = true;
    btnRescan.disabled = true;

    // Clear any active scan polling timer
    if (scanPollerTimer) {
      clearInterval(scanPollerTimer);
      scanPollerTimer = null;
    }

    try {
      const params = new URLSearchParams();
      if (targetPath) params.set('path', targetPath);
      if (force) params.set('force', 'true');
      params.set('depth', '2');

      const res = await fetch(`/api/scan?${params.toString()}`);
      if (!res.ok) {
        const errJson = await res.json().catch(() => ({}));
        throw new Error(errJson.error || `HTTP ${res.status}`);
      }

      const data = await res.json();
      currentScanData = data;

      // Update Header Badges
      const displayPath = data.path || targetPath || '.';
      scanInput.value = displayPath;
      hdrPath.textContent = displayPath;
      hdrPath.title = displayPath;
      hdrSize.textContent = formatBytes(data.total_size);
      hdrItems.textContent = `${formatNumber(data.file_count)} f / ${formatNumber(data.dir_count)} d`;
      hdrDuration.textContent = `${data.duration_ms} ms`;

      // Build & Render Graph or Sunburst
      if (data.root) {
        sunburstCache.set(data.root.path, data.root);
        renderDirRankList(data.root);
        if (currentViewMode === 'sunburst') {
          loadSunburstData(data.root.path);
        } else {
          resetGraph(data.root);
        }
      }
      // If background scan is still running, poll every 1.5s for live progress
      if (data.status === 'scanning') {
        startScanProgressPoller(displayPath);
      } else if (data.status === 'completed' && data.root) {
        refreshAllLoadedNodeSizes(data.root);
      }
    } catch (err) {
      console.error('Scan failed:', err);
      alert(`Scan failed: ${err.message}`);
    } finally {
      hideCanvasLoading();
      btnScan.disabled = false;
      btnRescan.disabled = false;
      fetchStats();
    }
  }

  // Progressive live updates of header badges during background disk scan
  function startScanProgressPoller(scannedPath) {
    if (scanPollerTimer) clearInterval(scanPollerTimer);

    scanPollerTimer = setInterval(async () => {
      try {
        const res = await fetch('/api/stats');
        if (!res.ok) return;
        const stats = await res.json();

        // Update live stats in header only if user has not navigated away from root
        const isAtRoot = !activeNavPath || !scannedPath || normalizePath(activeNavPath) === normalizePath(scannedPath);
        if (isAtRoot) {
          if (stats.total_size !== undefined) {
            hdrSize.textContent = formatBytes(stats.total_size);
          }
          if (stats.file_count !== undefined && stats.dir_count !== undefined) {
            hdrItems.textContent = `${formatNumber(stats.file_count)} f / ${formatNumber(stats.dir_count)} d`;
          }
        }
        if (stats.scan_duration_ms !== undefined) {
          hdrDuration.textContent = `${stats.scan_duration_ms} ms`;
        }
        if (stats.memory && stats.memory.alloc_bytes) {
          hdrMemory.textContent = formatBytes(stats.memory.alloc_bytes);
        }

        // When scan completes, stop polling and refresh all node sizes
        if (stats.status === 'completed' || stats.status === 'error') {
          clearInterval(scanPollerTimer);
          scanPollerTimer = null;
          await handleScanCompleted({
            path: scannedPath,
            total_size: stats.total_size,
            file_count: stats.file_count,
            dir_count: stats.dir_count
          });
        }
      } catch (_) {}
    }, 1500);
  }

  async function handleScanCompleted(data) {
    if (scanPollerTimer) {
      clearInterval(scanPollerTimer);
      scanPollerTimer = null;
    }

    if (data.total_size !== undefined) {
      hdrSize.textContent = formatBytes(data.total_size);
    }
    if (data.file_count !== undefined && data.dir_count !== undefined) {
      hdrItems.textContent = `${formatNumber(data.file_count)} f / ${formatNumber(data.dir_count)} d`;
    }

    try {
      const scannedPath = data.path || (currentScanData && currentScanData.path) || rootNodeId;
      const res = await fetch(`/api/scan?path=${encodeURIComponent(scannedPath)}&depth=3`);
      if (res.ok) {
        const finalScan = await res.json();
        if (finalScan.root) {
          await refreshAllLoadedNodeSizes(finalScan.root);
          if (!activeNavPath || normalizePath(activeNavPath) === normalizePath(finalScan.path)) {
            hdrSize.textContent = formatBytes(finalScan.total_size);
            hdrItems.textContent = `${formatNumber(finalScan.file_count)} f / ${formatNumber(finalScan.dir_count)} d`;
          }
          hdrDuration.textContent = `${finalScan.duration_ms} ms`;
        }
      }
    } catch (err) {
      console.error('Failed to handle scan completion:', err);
    }
  }

  function showCanvasLoading(text) {
    overlayMsg.textContent = text || 'Processing...';
    canvasOverlay.classList.remove('hidden');
  }

  function hideCanvasLoading() {
    canvasOverlay.classList.add('hidden');
  }

  // ==========================================================================
  // Process I/O WebSocket Telemetry Client
  // ==========================================================================
  function connectWebSocket() {
    if (ws) {
      try { ws.close(); } catch (_) {}
    }

    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${proto}//${location.host}/ws/io-stream`;

    setWebSocketBadge('connecting');

    ws = new WebSocket(wsUrl);

    ws.onopen = () => {
      setWebSocketBadge('live');
      wsBackoffMs = 1000;
      if (wsReconnectTimer) {
        clearTimeout(wsReconnectTimer);
        wsReconnectTimer = null;
      }
    };

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        if (Array.isArray(data)) {
          processesData = data;
          renderProcessTable();
        } else if (data && data.type === 'scan_completed') {
          handleScanCompleted(data);
        }
      } catch (err) {
        console.error('Invalid WS payload:', err);
      }
    };

    ws.onclose = () => {
      setWebSocketBadge('disconnected');
      if (!wsReconnectTimer) {
        wsReconnectTimer = setTimeout(() => {
          wsReconnectTimer = null;
          wsBackoffMs = Math.min(8000, wsBackoffMs * 1.5);
          connectWebSocket();
        }, wsBackoffMs);
      }
    };

    ws.onerror = () => {
      setWebSocketBadge('disconnected');
    };
  }

  function setWebSocketBadge(status) {
    if (status === 'live') {
      wsPill.className = 'ws-pill ws-live';
      wsStatusText.textContent = 'I/O Live';
    } else if (status === 'connecting') {
      wsPill.className = 'ws-pill ws-disconnected';
      wsStatusText.textContent = 'Connecting...';
    } else {
      wsPill.className = 'ws-pill ws-disconnected';
      wsStatusText.textContent = 'Disconnected';
    }
  }

  // Convert grouped items to individual items if user toggles "Por PID individual"
  function getEffectiveProcesses() {
    if (telemetryGroupedMode) {
      return processesData;
    }
    // When individual PID mode is active, expand grouped entries if they contain multiple PIDs,
    // or if the data already contains individual PIDs, pass through.
    const unbundled = [];
    for (const p of processesData) {
      const pids = (p.pids && p.pids.length > 0) ? p.pids : [p.pid];
      if (pids.length <= 1) {
        unbundled.push(p);
      } else {
        // Allocate proportional or display metrics per PID instance
        const count = pids.length;
        const readPerProc = Math.floor((p.read_bytes_sec || 0) / count);
        const writePerProc = Math.floor((p.write_bytes_sec || 0) / count);
        const totalReadPerProc = Math.floor((p.total_read_bytes || 0) / count);
        const totalWritePerProc = Math.floor((p.total_write_bytes || 0) / count);
        const pctPerProc = (p.percent_io || 0) / count;

        for (const pid of pids) {
          unbundled.push({
            pid: pid,
            name: p.name,
            read_bytes_sec: readPerProc,
            write_bytes_sec: writePerProc,
            total_read_bytes: totalReadPerProc,
            total_write_bytes: totalWritePerProc,
            percent_io: pctPerProc,
            process_count: 1,
            pids: [pid],
          });
        }
      }
    }
    return unbundled;
  }

  function buildSparklineSvg(samples) {
    const w = 34;
    const h = 11;
    const pts = (samples && samples.length > 0) ? samples : [0, 0];
    const maxVal = Math.max(5, ...pts);
    const stepX = pts.length > 1 ? w / (pts.length - 1) : w;
    const coords = pts.map((v, idx) => {
      const x = (idx * stepX).toFixed(1);
      const y = (h - 1.5 - (Math.min(maxVal, Math.max(0, v)) / maxVal) * (h - 3)).toFixed(1);
      return `${x},${y}`;
    }).join(' ');
    return `<svg class="io-sparkline" viewBox="0 0 ${w} ${h}" preserveAspectRatio="none" aria-hidden="true"><polyline fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round" points="${coords}"/></svg>`;
  }

  function renderProcessTable() {
    const currentList = getEffectiveProcesses();

    // Update rolling sparkline samples for each visible key
    for (const p of currentList) {
      const key = telemetryGroupedMode ? (p.name || String(p.pid)) : `${p.name}:${p.pid}`;
      let hist = processSparkHistory.get(key);
      if (!hist) {
        hist = [];
        processSparkHistory.set(key, hist);
      }
      hist.push(Math.min(100, Math.max(0, p.percent_io || 0)));
      if (hist.length > 14) hist.shift();
    }

    let filtered = [...currentList];

    // 1. Text Filter (Executable Name or any contained PID)
    if (searchFilter) {
      const q = searchFilter.toLowerCase();
      filtered = filtered.filter(p => {
        const nameMatch = p.name && p.name.toLowerCase().includes(q);
        if (nameMatch) return true;
        if (String(p.pid).includes(q)) return true;
        if (Array.isArray(p.pids)) {
          return p.pids.some(pid => String(pid).includes(q));
        }
        return false;
      });
    }

    // 2. Sorting
    filtered.sort((a, b) => {
      let valA, valB;
      switch (sortCol) {
        case 'name':
          valA = (a.name || '').toLowerCase();
          valB = (b.name || '').toLowerCase();
          return sortAsc ? valA.localeCompare(valB) : valB.localeCompare(valA);
        case 'pid':
          valA = a.pid || 0;
          valB = b.pid || 0;
          break;
        case 'read':
          valA = a.read_bytes_sec || 0;
          valB = b.read_bytes_sec || 0;
          break;
        case 'write':
          valA = a.write_bytes_sec || 0;
          valB = b.write_bytes_sec || 0;
          break;
        case 'percent':
        default:
          valA = a.percent_io || 0;
          valB = b.percent_io || 0;
          break;
      }
      return sortAsc ? (valA - valB) : (valB - valA);
    });

    // 3. System Totals (always calculated over original processesData)
    let totalRead = 0;
    let totalWrite = 0;
    for (const p of processesData) {
      totalRead += (p.read_bytes_sec || 0);
      totalWrite += (p.write_bytes_sec || 0);
    }
    ioTotalRead.textContent = formatRate(totalRead);
    ioTotalWrite.textContent = formatRate(totalWrite);

    // Historical Peaks & Upper KPI Cards (DESIGN.md §4.2)
    peakRead = Math.max(peakRead, totalRead);
    peakWrite = Math.max(peakWrite, totalWrite);

    if (ioKpiReadVal) ioKpiReadVal.textContent = formatRate(totalRead);
    if (ioKpiReadPeak) ioKpiReadPeak.textContent = `Peak: ${formatRate(peakRead)}`;
    if (ioKpiWriteVal) ioKpiWriteVal.textContent = formatRate(totalWrite);
    if (ioKpiWritePeak) ioKpiWritePeak.textContent = `Peak: ${formatRate(peakWrite)}`;

    // Storage Diagnostic Card
    if (diagVolumeUsage && currentScanData && currentScanData.root) {
      diagVolumeUsage.textContent = `Indexed: ${formatBytes(currentScanData.root.size || 0)}`;
    }
    // 4. Render Rows
    if (filtered.length === 0) {
      ioTbody.innerHTML = `<tr><td colspan="5" class="table-empty-state">No matching processes detected.</td></tr>`;
      return;
    }

    let rowsHtml = '';
    const displayList = filtered.slice(0, 50);

    for (const p of displayList) {
      const percent = Math.min(100, Math.max(0, p.percent_io || 0));
      const pctFormatted = percent.toFixed(1) + '%';
      const count = p.process_count || (p.pids ? p.pids.length : 1);
      const hasMulti = count > 1;
      const sparkKey = telemetryGroupedMode ? (p.name || String(p.pid)) : `${p.name}:${p.pid}`;
      const sparkSvg = buildSparklineSvg(processSparkHistory.get(sparkKey));

      // Badge for multiple process instances
      const badgeHtml = hasMulti
        ? `<span class="badge-count" title="${count} active instances">${count}x</span>`
        : '';

      // PID column display
      let pidHtml = `${p.pid}`;
      let pidTitle = `PID: ${p.pid}`;
      if (hasMulti && Array.isArray(p.pids) && p.pids.length > 1) {
        const otherCount = p.pids.length - 1;
        pidHtml = `${p.pid}<span class="pid-more-indicator">(+${otherCount})</span>`;
        pidTitle = `PIDs: ${p.pids.join(', ')}`;
      }

      rowsHtml += `
        <tr class="io-row">
          <td class="col-name" title="${escapeHtml(p.name)}">
            <div class="proc-name-wrap">
              <span class="proc-name-text">${escapeHtml(p.name)}</span>
              ${badgeHtml}
            </div>
          </td>
          <td class="col-pid mono" title="${escapeHtml(pidTitle)}">${pidHtml}</td>
          <td class="col-read mono">${formatRate(p.read_bytes_sec || 0)}</td>
          <td class="col-write mono">${formatRate(p.write_bytes_sec || 0)}</td>
          <td class="col-io">
            <div class="io-pct-cell">
              <div class="io-pct-top text-cyan">
                ${sparkSvg}
                <span class="io-pct-text mono">${pctFormatted}</span>
              </div>
              <div class="io-bar-track">
                <div class="io-bar-fill" style="width: ${percent}%;"></div>
              </div>
            </div>
          </td>
        </tr>
      `;
    }

    ioTbody.innerHTML = rowsHtml;
  }

  // Column Sort Event Handlers
  function setupTableSorting() {
    const headers = ioTable.querySelectorAll('th.th-sortable');
    headers.forEach(th => {
      th.addEventListener('click', () => {
        const col = th.getAttribute('data-col');
        if (sortCol === col) {
          sortAsc = !sortAsc;
        } else {
          sortCol = col;
          sortAsc = (col === 'name' || col === 'pid'); // Ascending default for text/pid, descending for rates
        }

        // Update Sort Indicator Icons
        headers.forEach(h => {
          const icon = h.querySelector('.sort-icon');
          if (icon) icon.textContent = '';
        });
        const activeIcon = th.querySelector('.sort-icon');
        if (activeIcon) {
          activeIcon.textContent = sortAsc ? '▲' : '▼';
        }

        renderProcessTable();
      });
    });
  }

  // ==========================================================================
  // System Stats Poller
  // ==========================================================================
  async function fetchStats() {
    try {
      const res = await fetch('/api/stats');
      if (res.ok) {
        const data = await res.json();
        if (data.memory && data.memory.alloc_bytes) {
          hdrMemory.textContent = formatBytes(data.memory.alloc_bytes);
        }
      }
    } catch (_) {}
  }

  // ==========================================================================
  // Resize & Lifecycle Initialization
  // ==========================================================================
  function handleResize() {
    const rect = canvasPanel.getBoundingClientRect();
    viewWidth = Math.floor(rect.width);
    viewHeight = Math.floor(rect.height);

    dpr = window.devicePixelRatio || 1;
    canvas.width = Math.floor(viewWidth * dpr);
    canvas.height = Math.floor(viewHeight * dpr);
    canvas.style.width = `${viewWidth}px`;
    canvas.style.height = `${viewHeight}px`;

    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

    if (currentViewMode === 'treemap') {
      buildTreemapLayout();
    } else if (currentViewMode === 'sunburst') {
      buildSunburstSectors();
    }

    if (contextInspector && !contextInspector.classList.contains('hidden')) {
      const ciRect = contextInspector.getBoundingClientRect();
      const curLeft = parseFloat(contextInspector.style.left) || 0;
      const curTop = parseFloat(contextInspector.style.top) || 0;
      const clamped = clampInspectorPos(curLeft, curTop, ciRect.width, ciRect.height);
      contextInspector.style.left = `${clamped.x}px`;
      contextInspector.style.top = `${clamped.y}px`;
      if (inspectorUserPos) {
        inspectorUserPos = clamped;
      }
    }
  }

  function setupEventListeners() {
    initBreadcrumbsDelegation();
    // Canvas Listeners
    canvas.addEventListener('mousedown', onMouseDown);
    window.addEventListener('mousemove', onMouseMove);
    window.addEventListener('mouseup', onMouseUp);
    canvas.addEventListener('wheel', onWheel, { passive: false });

    // Canvas Context Menu (Right Click Inspector)
    canvas.addEventListener('contextmenu', (e) => {
      e.preventDefault();
      const rect = canvas.getBoundingClientRect();
      const sx = e.clientX - rect.left;
      const sy = e.clientY - rect.top;

      if (currentViewMode === 'treemap') {
        const hit = hitTestTreemap(sx, sy);
        if (hit && hit.node) {
          openInspector(hit.node, e.clientX, e.clientY);
        }
      } else if (currentViewMode === 'sunburst') {
        const hit = hitTestSunburst(sx, sy);
        if (hit && hit.node) {
          openInspector(hit.node, e.clientX, e.clientY);
        }
      } else {
        const worldPos = screenToWorld(sx, sy);
        const hit = hitTestNode(worldPos);
        if (hit) {
          openInspector(hit, e.clientX, e.clientY);
        }
      }
    });

    // Window Resize Observer
    const ro = new ResizeObserver(() => handleResize());
    ro.observe(canvasPanel);

    // Scan Actions
    btnScan.addEventListener('click', () => {
      const p = scanInput.value.trim();
      performScan(p, false);
    });

    btnRescan.addEventListener('click', () => {
      const p = scanInput.value.trim();
      performScan(p, true);
    });

    scanInput.addEventListener('keydown', (e) => {
      if (e.key === 'Enter') {
        e.preventDefault();
        const p = scanInput.value.trim();
        performScan(p, false);
      }
    });

    // HUD Toolbar Actions
    btnZoomIn.addEventListener('click', () => {
      if (currentViewMode === 'sunburst') {
        sunburstZoom = Math.min(3.5, sunburstZoom * 1.25);
        buildSunburstSectors();
        return;
      }
      if (currentViewMode === 'treemap') return;
      const centerW = screenToWorld(viewWidth / 2, viewHeight / 2);
      const newZoom = Math.min(MAX_ZOOM, zoom * 1.3);
      panX = viewWidth / 2 - centerW.x * newZoom;
      panY = viewHeight / 2 - centerW.y * newZoom;
      zoom = newZoom;
    });

    btnZoomOut.addEventListener('click', () => {
      if (currentViewMode === 'sunburst') {
        sunburstZoom = Math.max(0.5, sunburstZoom * 0.8);
        buildSunburstSectors();
        return;
      }
      if (currentViewMode === 'treemap') return;
      const centerW = screenToWorld(viewWidth / 2, viewHeight / 2);
      const newZoom = Math.max(MIN_ZOOM, zoom * 0.77);
      panX = viewWidth / 2 - centerW.x * newZoom;
      panY = viewHeight / 2 - centerW.y * newZoom;
      zoom = newZoom;
    });

    btnFitView.addEventListener('click', () => {
      if (currentViewMode === 'treemap') {
        buildTreemapLayout();
        return;
      }
      if (currentViewMode === 'sunburst') {
        sunburstPanX = 0;
        sunburstPanY = 0;
        sunburstZoom = 1.0;
        buildSunburstSectors();
        return;
      }
      fitViewToGraph(false);
    });

    // View Mode Tabs
    if (btnViewGraph) {
      btnViewGraph.addEventListener('click', () => {
        setViewMode('graph');
      });
    }

    if (btnViewTreemap) {
      btnViewTreemap.addEventListener('click', () => {
        setViewMode('treemap');
      });
    }

    if (btnViewSunburst) {
      btnViewSunburst.addEventListener('click', () => {
        setViewMode('sunburst');
      });
    }

    if (btnSunburstUp) {
      btnSunburstUp.addEventListener('click', () => {
        if (currentViewMode === 'treemap') {
          drillUpTreemap();
        } else {
          drillUpSunburst();
        }
      });
    }

    // Graph Contextual Controls
    btnTogglePhysics.addEventListener('click', () => {
      physicsEnabled = !physicsEnabled;
      btnTogglePhysics.classList.toggle('active', physicsEnabled);
      physicsIcon.textContent = physicsEnabled ? '⏸' : '▶';
      if (physicsEnabled) {
        wakePhysics(0.6);
      }
    });

    btnToggleFilterFiles.addEventListener('click', () => {
      filterSmallFiles = !filterSmallFiles;
      btnToggleFilterFiles.classList.toggle('active', filterSmallFiles);
      if (filterLabel) {
        filterLabel.textContent = filterSmallFiles ? 'Files: OFF' : 'Files: ON';
      }
      if (filterIcon) {
        filterIcon.innerHTML = filterSmallFiles
          ? '<path d="M2 2l12 12M6.7 6.7A3 3 0 0 0 11.3 11.3M9.9 4.3A6.5 6.5 0 0 0 1.5 8s2.5 5 6.5 5c1.8 0 3.3-.6 4.6-1.6M14.5 8s-1.2-2.4-3.5-3.8"/>'
          : '<path d="M1.5 8s2.5-5 6.5-5 6.5 5 6.5 5-2.5 5-6.5 5-6.5-5-6.5-5z"/><circle cx="8" cy="8" r="2.5"/>';
      }
      if (currentViewMode === 'treemap') {
        buildTreemapLayout();
      } else if (currentViewMode === 'sunburst') {
        buildSunburstSectors();
      } else {
        updateNodeCountBadge();
        wakePhysics(0.4);
      }
    });

    if (spacingSlider) {
      spacingSlider.addEventListener('input', (e) => {
        setSpacingMultiplier(e.target.value);
      });
    }

    if (btnExpandAll) {
      btnExpandAll.addEventListener('click', () => {
        expandAllSafe();
      });
    }

    if (btnCollapseAll) {
      btnCollapseAll.addEventListener('click', () => {
        collapseAll();
      });
    }

    // Treemap Contextual Controls
    function setTreemapDepth(d) {
      treemapDepth = d;
      if (btnTmDepth2) btnTmDepth2.classList.toggle('active', d === 2);
      if (btnTmDepth3) btnTmDepth3.classList.toggle('active', d === 3);
      if (btnTmDepth4) btnTmDepth4.classList.toggle('active', d === 4);
      if (currentViewMode === 'treemap') {
        loadTreemapData(activeNavPath || rootNodeId);
      }
    }
    if (btnTmDepth2) btnTmDepth2.addEventListener('click', () => setTreemapDepth(2));
    if (btnTmDepth3) btnTmDepth3.addEventListener('click', () => setTreemapDepth(3));
    if (btnTmDepth4) btnTmDepth4.addEventListener('click', () => setTreemapDepth(4));

    if (btnTmThreshold) {
      btnTmThreshold.addEventListener('click', () => {
        treemapThresholdActive = !treemapThresholdActive;
        btnTmThreshold.classList.toggle('active', treemapThresholdActive);
        if (currentViewMode === 'treemap') {
          buildTreemapLayout();
        }
      });
    }

    // Sunburst Contextual Controls
    if (btnSbGeom) {
      btnSbGeom.addEventListener('click', () => {
        sunburstAngleMode = (sunburstAngleMode === '360') ? '180' : '360';
        if (sbGeomLabel) {
          sbGeomLabel.textContent = (sunburstAngleMode === '180') ? '180° Fan' : '360° Full';
        }
        btnSbGeom.classList.toggle('active', sunburstAngleMode === '180');
        if (currentViewMode === 'sunburst') {
          buildSunburstSectors();
        }
      });
    }

    function setSunburstDepth(d) {
      sunburstMaxDepth = d;
      if (btnSbDepth2) btnSbDepth2.classList.toggle('active', d === 2);
      if (btnSbDepth3) btnSbDepth3.classList.toggle('active', d === 3);
      if (btnSbDepth4) btnSbDepth4.classList.toggle('active', d === 4);
      if (currentViewMode === 'sunburst') {
        loadSunburstData(activeNavPath || rootNodeId);
      }
    }
    if (btnSbDepth2) btnSbDepth2.addEventListener('click', () => setSunburstDepth(2));
    if (btnSbDepth3) btnSbDepth3.addEventListener('click', () => setSunburstDepth(3));
    if (btnSbDepth4) btnSbDepth4.addEventListener('click', () => setSunburstDepth(4));

    if (btnSbLabels) {
      btnSbLabels.addEventListener('click', () => {
        sunburstShowLabels = !sunburstShowLabels;
        btnSbLabels.classList.toggle('active', sunburstShowLabels);
      });
    }

    // Export Dropdown Actions
    if (btnExportToggle) {
      btnExportToggle.addEventListener('click', (e) => {
        e.stopPropagation();
        if (exportDropdownMenu) exportDropdownMenu.classList.toggle('hidden');
      });
    }
    if (btnExportJson) {
      btnExportJson.addEventListener('click', (e) => {
        e.stopPropagation();
        if (exportDropdownMenu) exportDropdownMenu.classList.add('hidden');
        exportScanData('json');
      });
    }
    if (btnExportCsv) {
      btnExportCsv.addEventListener('click', (e) => {
        e.stopPropagation();
        if (exportDropdownMenu) exportDropdownMenu.classList.add('hidden');
        exportScanData('csv');
      });
    }
    window.addEventListener('click', () => {
      if (exportDropdownMenu && !exportDropdownMenu.classList.contains('hidden')) {
        exportDropdownMenu.classList.add('hidden');
      }
    });

    // Context Inspector Actions & Global Keyboard Shortcuts
    if (btnCiClose) {
      btnCiClose.addEventListener('click', () => {
        closeInspector();
      });
    }
    initInspectorDrag();

    window.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') {
        closeInspector();
        if (exportDropdownMenu) exportDropdownMenu.classList.add('hidden');
      } else if ((e.ctrlKey || e.metaKey) && (e.key === 'k' || e.key === 'K')) {
        e.preventDefault();
        if (scanInput) {
          scanInput.focus();
          scanInput.select();
        }
      }
    });

    // Color Mode Toggle (Tiers vs Relative Heat)
    const btnColorMode = document.getElementById('btn-color-mode');
    if (btnColorMode) {
      btnColorMode.addEventListener('click', () => {
        setColorMode(colorMode === 'tiers' ? 'relative' : 'tiers');
      });
    }

    // Ranked Directory Explorer Click (Variant 3)
    const dirRankList = document.getElementById('dir-rank-list');
    if (dirRankList) {
      dirRankList.addEventListener('click', (e) => {
        const item = e.target.closest('.dir-rank-item');
        if (!item) return;
        const p = item.getAttribute('data-rank-path');
        const isDir = item.getAttribute('data-is-dir') === '1';
        if (!p) return;
        if (isDir) {
          navigateToPath(p);
        } else {
          const n = findGraphNode(p);
          if (n) {
            focusOnNode(n);
            openInspector(n);
          }
        }
      });
    }

    // Sidebar Toggle
    btnToggleSidebar.addEventListener('click', () => {
      ioSidebar.classList.toggle('collapsed');
      const isCollapsed = ioSidebar.classList.contains('collapsed');
      if (currentVariant !== '2') {
        userSidebarPreference = isCollapsed;
      }
      sidebarToggleIcon.textContent = isCollapsed ? '⇤' : '⇥';
      setTimeout(handleResize, 310);
    });

    // Telemetry Search Filter
    ioSearchInput.addEventListener('input', (e) => {
      searchFilter = e.target.value.trim();
      btnClearSearch.style.display = searchFilter ? 'inline-block' : 'none';
      renderProcessTable();
    });

    btnClearSearch.addEventListener('click', () => {
      ioSearchInput.value = '';
      searchFilter = '';
      btnClearSearch.style.display = 'none';
      renderProcessTable();
      ioSearchInput.focus();
    });

    // Mode Toggle (Grouped vs Individual)
    if (btnModeGrouped && btnModeIndividual) {
      btnModeGrouped.addEventListener('click', () => {
        if (!telemetryGroupedMode) {
          telemetryGroupedMode = true;
          btnModeGrouped.classList.add('active');
          btnModeIndividual.classList.remove('active');
          if (thNameLabel) thNameLabel.textContent = 'Executable';
          if (thPidLabel) thPidLabel.textContent = 'PID / Inst';
          renderProcessTable();
        }
      });

      btnModeIndividual.addEventListener('click', () => {
        if (telemetryGroupedMode) {
          telemetryGroupedMode = false;
          btnModeIndividual.classList.add('active');
          btnModeGrouped.classList.remove('active');
          if (thNameLabel) thNameLabel.textContent = 'Process';
          if (thPidLabel) thPidLabel.textContent = 'PID';
          renderProcessTable();
        }
      });
    }

    // Table Sorting
    setupTableSorting();
  }

  function init() {
    initVariantSwitcher();
    handleResize();
    setupEventListeners();

    // Start WebSocket
    connectWebSocket();

    // Start 60 FPS Render Loop
    render();

    // Trigger Initial Scan
    performScan('', false);

    // Poll backend memory every 4s
    statsPollTimer = setInterval(fetchStats, 4000);
  }

  // Kickoff on DOM ready
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
