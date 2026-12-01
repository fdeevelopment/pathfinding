/**
 * Pathfinding Suite - Modern Interactive Visualizer & Benchmark Dashboard
 * Version 2.0.3
 */

// Application State
const state = {
  mode: 'road', // 'road' | 'grid'
  status: null,
  
  // Road mode coordinates (snapped to OSM)
  road: {
    start: { lat: 53.2309, lon: 7.4595, name: 'Leer Bahnhof' },
    target: { lat: 53.2560, lon: 7.4920, name: 'Autobahnkreuz A28' },
    metric: 'time',
    weight: 2.5,
    timelapse: true
  },

  // Grid mode state
  grid: {
    cols: 44,
    rows: 24,
    start: { x: 4, y: 12 },
    target: { x: 39, y: 12 },
    blocked: new Set(),
    tool: 'wall', // 'start' | 'target' | 'wall' | 'eraser'
    weight: 2.0,
    timelapse: true,
    dragTarget: null // 'start' | 'target' | null
  },

  // Results & Timelapse
  resultsMap: null,
  metrics: null,
  activeAlgo: 'Standard A*',
  
  // Player state
  player: {
    isPlaying: false,
    currentStep: 0,
    totalSteps: 0,
    speed: 2,
    events: [],
    pathCoords: [],
    animFrameId: null
  }
};

// =============================================================================
// Color System for Unidirectional and Bidirectional Searches
// =============================================================================
function getEventColor(type) {
  switch (type) {
    // Forward Search (from Start) -> Cobalt & Sky Blue
    case 'settled_forward':
      return { fill: '#2563eb', stroke: '#1d4ed8', isSettled: true, direction: 'forward' };
    case 'frontier_forward':
      return { fill: '#60a5fa', stroke: '#2563eb', isSettled: false, direction: 'forward' };

    // Backward Search (from Target) -> Purple & Rose
    case 'settled_backward':
      return { fill: '#9333ea', stroke: '#7e22ce', isSettled: true, direction: 'backward' };
    case 'frontier_backward':
      return { fill: '#ec4899', stroke: '#db2777', isSettled: false, direction: 'backward' };

    // Unidirectional Search
    case 'settled':
      return { fill: '#2563eb', stroke: '#1d4ed8', isSettled: true, direction: 'unidirectional' };
    case 'frontier':
    default:
      return { fill: '#f59e0b', stroke: '#b45309', isSettled: false, direction: 'unidirectional' };
  }
}

function isBidirectionalAlgo(algo) {
  if (!algo) return false;
  return algo.includes('Bidi') || algo.includes('Bidirektional') || algo.includes('CH') || algo.includes('Contraction');
}

// =============================================================================
// DOM Elements
// =============================================================================
const el = {
  systemBadge: document.getElementById('system-status-badge'),
  systemText: document.getElementById('system-status-text'),
  
  modeRoadBtn: document.getElementById('mode-road-btn'),
  modeGridBtn: document.getElementById('mode-grid-btn'),
  roadPresetsCard: document.getElementById('road-presets-card'),
  gridToolsCard: document.getElementById('grid-tools-card'),
  roadCoordsBox: document.getElementById('road-coords-box'),
  routingMetricGroup: document.getElementById('routing-metric-group'),
  
  startCoordText: document.getElementById('start-coord-text'),
  startSnappedText: document.getElementById('start-snapped-text'),
  targetCoordText: document.getElementById('target-coord-text'),
  targetSnappedText: document.getElementById('target-snapped-text'),
  
  metricTimeBtn: document.getElementById('metric-time-btn'),
  metricDistanceBtn: document.getElementById('metric-distance-btn'),
  weightSlider: document.getElementById('weight-slider'),
  weightValDisplay: document.getElementById('weight-val-display'),
  timelapseCheckbox: document.getElementById('timelapse-checkbox'),
  calculateBtn: document.getElementById('btn-calculate-route'),
  calculateBtnLabel: document.getElementById('calculate-btn-label'),
  
  summaryCard: document.getElementById('summary-card'),
  summaryAlgoBadge: document.getElementById('summary-algo-badge'),
  metricTimeVal: document.getElementById('metric-time-val'),
  metricSpeedupVal: document.getElementById('metric-speedup-val'),
  metricDistanceVal: document.getElementById('metric-distance-val'),
  metricNodesVal: document.getElementById('metric-nodes-val'),
  
  mapContainer: document.getElementById('map-container'),
  gridContainer: document.getElementById('grid-container'),
  gridCanvas: document.getElementById('grid-canvas'),
  gridObstaclesBadge: document.getElementById('grid-obstacles-badge'),
  gridDimsBadge: document.getElementById('grid-dims-badge'),
  
  timelapseBar: document.getElementById('timelapse-bar'),
  bidiLegendBar: document.getElementById('bidi-legend-bar'),
  playPauseBtn: document.getElementById('btn-play-pause'),
  playIcon: document.getElementById('play-icon'),
  replayBtn: document.getElementById('btn-replay'),
  scrubber: document.getElementById('timelapse-scrubber'),
  stepLabel: document.getElementById('timelapse-step-label'),
  percentLabel: document.getElementById('timelapse-percent-label'),
  algoContainer: document.getElementById('player-algo-container'),
  
  benchmarkModal: document.getElementById('benchmark-modal'),
  mathModal: document.getElementById('math-modal'),
  benchmarkTableBody: document.getElementById('benchmark-table-body'),
  btnOpenBenchmark: document.getElementById('btn-open-benchmark'),
  btnOpenMath: document.getElementById('btn-open-math'),
  btnExportCsv: document.getElementById('btn-export-csv'),
  btnExportJson: document.getElementById('btn-export-json'),
  toastContainer: document.getElementById('toast-container')
};

// =============================================================================
// Leaflet Map Setup (Road Mode)
// =============================================================================
let map, tileLayers = {}, activeTileLayer;
let startMarker, targetMarker;
let mapBoundsRect;
let pathPolyline = null;
let pointLayer = null;

function initLeafletMap() {
  if (map) return;

  const mapEl = document.getElementById('map');
  if (!mapEl) return;

  map = L.map('map', {
    center: [53.235, 7.460],
    zoom: 13,
    zoomControl: true
  });

  // Tile layers
  tileLayers.light = L.tileLayer('https://services.arcgisonline.com/arcgis/rest/services/Canvas/World_Light_Gray_Base/MapServer/tile/{z}/{y}/{x}', {
    attribution: 'Tiles &copy; Esri, HERE, Garmin, &copy; OpenStreetMap',
    maxZoom: 16
  });

  tileLayers.dark = L.tileLayer('https://services.arcgisonline.com/arcgis/rest/services/Canvas/World_Dark_Gray_Base/MapServer/tile/{z}/{y}/{x}', {
    attribution: 'Tiles &copy; Esri, HERE, Garmin, &copy; OpenStreetMap',
    maxZoom: 16
  });

  tileLayers.osm = L.tileLayer('https://tile.openstreetmap.de/{z}/{x}/{y}.png', {
    attribution: '&copy; OpenStreetMap DE contributors',
    maxZoom: 18
  });

  tileLayers.satellite = L.tileLayer('https://services.arcgisonline.com/arcgis/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}', {
    attribution: 'Tiles &copy; Esri, DigitalGlobe, GeoEye, Earthstar Geographics',
    maxZoom: 18
  });

  activeTileLayer = tileLayers.light;
  activeTileLayer.addTo(map);

  // Leer Bounding Box (Lat [53.194, 53.289], Lon [7.368, 7.519])
  const bounds = [[53.1940147, 7.3677953], [53.2892117, 7.5186450]];
  mapBoundsRect = L.rectangle(bounds, {
    color: '#141414',
    weight: 1.5,
    dashArray: '5, 5',
    fillOpacity: 0.02
  }).addTo(map);

  // Custom Crisp Ink-Bordered SVG Markers
  const createPinIcon = (fillColor, label) => L.divIcon({
    className: 'custom-pin-marker',
    html: `
      <div style="position: relative; width: 32px; height: 42px; filter: drop-shadow(1px 2px 0 #141414); cursor: grab;">
        <svg viewBox="0 0 26 34" width="32" height="42" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M13 1.5C6.65 1.5 1.5 6.65 1.5 13C1.5 20.5 13 32.5 13 32.5C13 32.5 24.5 20.5 24.5 13C24.5 6.65 19.35 1.5 13 1.5Z" fill="${fillColor}" stroke="#141414" stroke-width="2"/>
          <circle cx="13" cy="13" r="6" fill="#ffffff" stroke="#141414" stroke-width="1.5"/>
        </svg>
        <span style="position: absolute; top: 9px; left: 0; right: 0; text-align: center; font-size: 9px; font-weight: 800; color: #141414; font-family: 'JetBrains Mono', monospace;">${label}</span>
      </div>`,
    iconSize: [32, 42],
    iconAnchor: [16, 42]
  });

  startMarker = L.marker([state.road.start.lat, state.road.start.lon], {
    draggable: true,
    icon: createPinIcon('#cef08a', 'A')
  }).addTo(map);

  targetMarker = L.marker([state.road.target.lat, state.road.target.lon], {
    draggable: true,
    icon: createPinIcon('#f2a79e', 'B')
  }).addTo(map);

  startMarker.on('dragend', async (e) => {
    const pos = e.target.getLatLng();
    await snapRoadCoordinate('start', pos.lat, pos.lng);
  });

  targetMarker.on('dragend', async (e) => {
    const pos = e.target.getLatLng();
    await snapRoadCoordinate('target', pos.lat, pos.lng);
  });

  map.on('click', async (e) => {
    if (state.mode !== 'road') return;
    if (e.originalEvent.shiftKey) {
      await snapRoadCoordinate('start', e.latlng.lat, e.latlng.lng);
    } else {
      await snapRoadCoordinate('target', e.latlng.lat, e.latlng.lng);
    }
  });

  document.querySelectorAll('.layer-pill').forEach(btn => {
    btn.addEventListener('click', () => {
      document.querySelectorAll('.layer-pill').forEach(b => b.classList.remove('active'));
      btn.classList.add('active');
      const layerName = btn.dataset.layer;
      map.removeLayer(activeTileLayer);
      activeTileLayer = tileLayers[layerName];
      activeTileLayer.addTo(map);
    });
  });

  snapRoadCoordinate('start', state.road.start.lat, state.road.start.lon);
  snapRoadCoordinate('target', state.road.target.lat, state.road.target.lon);
}

async function snapRoadCoordinate(type, lat, lon) {
  try {
    const res = await fetch(`/api/nearest?lat=${lat}&lon=${lon}`);
    if (!res.ok) throw new Error('Snapping failed');
    const data = await res.json();
    
    if (type === 'start') {
      state.road.start.lat = data.lat;
      state.road.start.lon = data.lon;
      startMarker.setLatLng([data.lat, data.lon]);
      if (state.mode === 'road') {
        el.startCoordText.textContent = `${data.lat.toFixed(4)}, ${data.lon.toFixed(4)}`;
        el.startSnappedText.textContent = `Knoten #${data.id} (${data.distance_m.toFixed(0)}m Snapped)`;
      }
    } else {
      state.road.target.lat = data.lat;
      state.road.target.lon = data.lon;
      targetMarker.setLatLng([data.lat, data.lon]);
      if (state.mode === 'road') {
        el.targetCoordText.textContent = `${data.lat.toFixed(4)}, ${data.lon.toFixed(4)}`;
        el.targetSnappedText.textContent = `Knoten #${data.id} (${data.distance_m.toFixed(0)}m Snapped)`;
      }
    }
  } catch (err) {
    console.error('Snap error:', err);
  }
}

// =============================================================================
// 2D Grid Canvas Engine
// =============================================================================
let gridCtx;
let isMouseDown = false;

function initGridCanvas() {
  const canvas = el.gridCanvas;
  if (!canvas) return;
  gridCtx = canvas.getContext('2d');

  window.addEventListener('resize', resizeGridCanvas);

  canvas.addEventListener('mousedown', (e) => {
    if (state.mode !== 'grid') return;
    isMouseDown = true;
    handleGridPointerDown(e);
  });

  canvas.addEventListener('mousemove', (e) => {
    if (state.mode !== 'grid') return;
    if (isMouseDown) {
      handleGridPointerMove(e);
    }
  });

  window.addEventListener('mouseup', () => {
    isMouseDown = false;
    state.grid.dragTarget = null;
  });

  // Touch Support for Mobile & Tablets
  canvas.addEventListener('touchstart', (e) => {
    if (state.mode !== 'grid') return;
    e.preventDefault();
    isMouseDown = true;
    handleGridPointerDown(e);
  }, { passive: false });

  canvas.addEventListener('touchmove', (e) => {
    if (state.mode !== 'grid') return;
    if (isMouseDown) {
      e.preventDefault();
      handleGridPointerMove(e);
    }
  }, { passive: false });

  window.addEventListener('touchend', () => {
    isMouseDown = false;
    state.grid.dragTarget = null;
  });

  // Grid tool buttons
  document.getElementById('tool-start-btn')?.addEventListener('click', () => setGridTool('start'));
  document.getElementById('tool-target-btn')?.addEventListener('click', () => setGridTool('target'));
  document.getElementById('tool-wall-btn')?.addEventListener('click', () => setGridTool('wall'));
  document.getElementById('tool-eraser-btn')?.addEventListener('click', () => setGridTool('eraser'));
  document.getElementById('tool-clear-btn')?.addEventListener('click', () => {
    state.grid.blocked.clear();
    updateGridBadges();
    renderGrid();
    showToast('Alle Hindernisse entfernt');
  });
  document.getElementById('tool-maze-btn')?.addEventListener('click', generateRandomMaze);

  // Preset buttons
  document.getElementById('preset-grid-bottleneck')?.addEventListener('click', () => loadGridPreset('bottleneck'));
  document.getElementById('preset-grid-slalom')?.addEventListener('click', () => loadGridPreset('slalom'));
  document.getElementById('preset-grid-spiral')?.addEventListener('click', () => loadGridPreset('spiral'));

  // Default preset
  loadGridPreset('bottleneck');
}

function resizeGridCanvas() {
  const canvas = el.gridCanvas;
  if (!canvas || !canvas.parentElement) return;
  
  const w = canvas.parentElement.clientWidth;
  const h = canvas.parentElement.clientHeight;
  if (w > 0 && h > 0) {
    canvas.width = w;
    canvas.height = h;
    renderGrid();
  }
}

function setGridTool(tool) {
  state.grid.tool = tool;
  document.querySelectorAll('.tool-btn').forEach(b => b.classList.remove('active'));
  
  if (tool === 'start') document.getElementById('tool-start-btn')?.classList.add('active');
  if (tool === 'target') document.getElementById('tool-target-btn')?.classList.add('active');
  if (tool === 'wall') document.getElementById('tool-wall-btn')?.classList.add('active');
  if (tool === 'eraser') document.getElementById('tool-eraser-btn')?.classList.add('active');
}

function getCellFromMouse(e) {
  const rect = el.gridCanvas.getBoundingClientRect();
  const scaleX = rect.width > 0 ? (el.gridCanvas.width / rect.width) : 1;
  const scaleY = rect.height > 0 ? (el.gridCanvas.height / rect.height) : 1;
  const clientX = (e.touches && e.touches.length > 0) ? e.touches[0].clientX : (e.clientX || 0);
  const clientY = (e.touches && e.touches.length > 0) ? e.touches[0].clientY : (e.clientY || 0);
  const canvasX = (clientX - rect.left) * scaleX;
  const canvasY = (clientY - rect.top) * scaleY;
  const cellW = el.gridCanvas.width / state.grid.cols;
  const cellH = el.gridCanvas.height / state.grid.rows;
  return {
    col: Math.max(0, Math.min(state.grid.cols - 1, Math.floor(canvasX / cellW))),
    row: Math.max(0, Math.min(state.grid.rows - 1, Math.floor(canvasY / cellH)))
  };
}

function handleGridPointerDown(e) {
  const { col, row } = getCellFromMouse(e);
  
  // 1. Direct drag of Start or Target
  if (col === state.grid.start.x && row === state.grid.start.y) {
    state.grid.dragTarget = 'start';
    return;
  }
  if (col === state.grid.target.x && row === state.grid.target.y) {
    state.grid.dragTarget = 'target';
    return;
  }

  // 2. Based on selected tool
  applyGridTool(col, row);
}

function handleGridPointerMove(e) {
  const { col, row } = getCellFromMouse(e);
  
  if (state.grid.dragTarget === 'start') {
    if (col !== state.grid.target.x || row !== state.grid.target.y) {
      state.grid.start = { x: col, y: row };
      state.grid.blocked.delete(`${col},${row}`);
      updateGridCoordsDisplay();
      renderGrid();
    }
    return;
  }
  
  if (state.grid.dragTarget === 'target') {
    if (col !== state.grid.start.x || row !== state.grid.start.y) {
      state.grid.target = { x: col, y: row };
      state.grid.blocked.delete(`${col},${row}`);
      updateGridCoordsDisplay();
      renderGrid();
    }
    return;
  }

  if (state.grid.tool === 'wall' || state.grid.tool === 'eraser') {
    applyGridTool(col, row);
  }
}

function applyGridTool(col, row) {
  const key = `${col},${row}`;
  
  if (state.grid.tool === 'start') {
    state.grid.start = { x: col, y: row };
    state.grid.blocked.delete(key);
    updateGridCoordsDisplay();
    renderGrid();
  } else if (state.grid.tool === 'target') {
    state.grid.target = { x: col, y: row };
    state.grid.blocked.delete(key);
    updateGridCoordsDisplay();
    renderGrid();
  } else if (state.grid.tool === 'wall') {
    if ((col !== state.grid.start.x || row !== state.grid.start.y) &&
        (col !== state.grid.target.x || row !== state.grid.target.y)) {
      state.grid.blocked.add(key);
      updateGridBadges();
      renderGrid();
    }
  } else if (state.grid.tool === 'eraser') {
    state.grid.blocked.delete(key);
    updateGridBadges();
    renderGrid();
  }
}

function updateGridCoordsDisplay() {
  if (state.mode === 'grid') {
    el.startCoordText.textContent = `Zelle (${state.grid.start.x}, ${state.grid.start.y})`;
    el.startSnappedText.textContent = 'Gitter Startpunkt';
    el.targetCoordText.textContent = `Zelle (${state.grid.target.x}, ${state.grid.target.y})`;
    el.targetSnappedText.textContent = 'Gitter Zielpunkt';
  }
}

function updateGridBadges() {
  if (el.gridObstaclesBadge) {
    el.gridObstaclesBadge.textContent = `Hindernisse: ${state.grid.blocked.size}`;
  }
  if (el.gridDimsBadge) {
    el.gridDimsBadge.textContent = `${state.grid.cols} × ${state.grid.rows} Zellen`;
  }
}

function loadGridPreset(name) {
  state.grid.blocked.clear();
  const c = state.grid.cols;
  const r = state.grid.rows;
  
  state.grid.start = { x: 3, y: Math.floor(r / 2) };
  state.grid.target = { x: c - 4, y: Math.floor(r / 2) };

  if (name === 'bottleneck') {
    const midX = Math.floor(c / 2);
    for (let y = 0; y < r; y++) {
      if (y < Math.floor(r / 2) - 1 || y > Math.floor(r / 2) + 1) {
        state.grid.blocked.add(`${midX},${y}`);
      }
    }
    showToast('Preset: Engpass geladen');
  } else if (name === 'slalom') {
    const x1 = Math.floor(c * 0.3);
    const x2 = Math.floor(c * 0.7);
    for (let y = 0; y < Math.floor(r * 0.75); y++) {
      state.grid.blocked.add(`${x1},${y}`);
    }
    for (let y = Math.floor(r * 0.25); y < r; y++) {
      state.grid.blocked.add(`${x2},${y}`);
    }
    showToast('Preset: Slalom geladen');
  } else if (name === 'spiral') {
    for (let x = 6; x < c - 6; x++) state.grid.blocked.add(`${x},4`);
    for (let y = 4; y < r - 4; y++) state.grid.blocked.add(`${c - 7},${y}`);
    for (let x = 6; x < c - 6; x++) state.grid.blocked.add(`${x},${r - 5}`);
    for (let y = 8; y < r - 4; y++) state.grid.blocked.add(`6,${y}`);
    showToast('Preset: Spirale geladen');
  }

  updateGridBadges();
  updateGridCoordsDisplay();
  renderGrid();
}

function generateRandomMaze() {
  state.grid.blocked.clear();
  for (let col = 0; col < state.grid.cols; col++) {
    for (let row = 0; row < state.grid.rows; row++) {
      if ((col === state.grid.start.x && row === state.grid.start.y) ||
          (col === state.grid.target.x && row === state.grid.target.y)) continue;
      if (Math.random() < 0.26) {
        state.grid.blocked.add(`${col},${row}`);
      }
    }
  }
  updateGridBadges();
  renderGrid();
  showToast('Zufälliges Labyrinth erzeugt (26% Dichte)');
}

function renderGrid() {
  if (!gridCtx) return;
  const w = el.gridCanvas.width;
  const h = el.gridCanvas.height;
  if (w === 0 || h === 0) return;

  const cellW = w / state.grid.cols;
  const cellH = h / state.grid.rows;

  gridCtx.fillStyle = '#fdfce7';
  gridCtx.fillRect(0, 0, w, h);

  // Crisp editorial grid lines
  gridCtx.strokeStyle = 'rgba(20, 20, 20, 0.14)';
  gridCtx.lineWidth = 1;
  for (let c = 0; c <= state.grid.cols; c++) {
    gridCtx.beginPath();
    gridCtx.moveTo(c * cellW, 0);
    gridCtx.lineTo(c * cellW, h);
    gridCtx.stroke();
  }
  for (let r = 0; r <= state.grid.rows; r++) {
    gridCtx.beginPath();
    gridCtx.moveTo(0, r * cellH);
    gridCtx.lineTo(w, r * cellH);
    gridCtx.stroke();
  }

  // Draw obstacles (walls) as crisp solid ink blocks
  state.grid.blocked.forEach(key => {
    const [c, r] = key.split(',').map(Number);
    gridCtx.fillStyle = '#222220';
    gridCtx.fillRect(c * cellW + 1, r * cellH + 1, cellW - 2, cellH - 2);
    gridCtx.strokeStyle = '#141414';
    gridCtx.strokeRect(c * cellW + 1, r * cellH + 1, cellW - 2, cellH - 2);
  });

  // Timelapse visualization on grid with Bidirectional color distinction
  if (state.mode === 'grid' && state.player.events.length > 0) {
    const stepCount = Math.min(state.player.currentStep, state.player.events.length);
    for (let i = 0; i < stepCount; i++) {
      const ev = state.player.events[i];
      const cx = ev.grid_x !== undefined ? ev.grid_x : (ev.node_id % state.grid.cols);
      const cy = ev.grid_y !== undefined ? ev.grid_y : Math.floor(ev.node_id / state.grid.cols);

      const colorInfo = getEventColor(ev.type);
      gridCtx.fillStyle = colorInfo.fill;
      gridCtx.fillRect(cx * cellW + 1, cy * cellH + 1, cellW - 2, cellH - 2);
    }

    // Path on grid
    if (state.player.pathCoords && state.player.pathCoords.length > 0 &&
       (state.player.currentStep >= state.player.totalSteps || !state.player.isPlaying)) {
      gridCtx.strokeStyle = '#15803d';
      gridCtx.lineWidth = Math.max(3.5, cellW * 0.42);
      gridCtx.lineCap = 'round';
      gridCtx.lineJoin = 'round';
      gridCtx.beginPath();

      state.player.pathCoords.forEach((pt, idx) => {
        const px = (pt.x !== undefined ? pt.x : (pt % state.grid.cols)) * cellW + cellW / 2;
        const py = (pt.y !== undefined ? pt.y : Math.floor(pt / state.grid.cols)) * cellH + cellH / 2;
        if (idx === 0) gridCtx.moveTo(px, py);
        else gridCtx.lineTo(px, py);
      });
      gridCtx.stroke();
    }
  }

  // Draw Start Cell (Lime circle with crisp ink outline)
  const startCX = state.grid.start.x * cellW + cellW / 2;
  const startCY = state.grid.start.y * cellH + cellH / 2;
  const radius = Math.min(cellW, cellH) * 0.42;

  gridCtx.fillStyle = '#cef08a';
  gridCtx.beginPath();
  gridCtx.arc(startCX, startCY, radius, 0, Math.PI * 2);
  gridCtx.fill();
  gridCtx.strokeStyle = '#141414';
  gridCtx.lineWidth = 2;
  gridCtx.stroke();
  gridCtx.fillStyle = '#141414';
  gridCtx.font = `bold ${Math.max(9, Math.round(cellH * 0.45))}px "JetBrains Mono", monospace`;
  gridCtx.textAlign = 'center';
  gridCtx.textBaseline = 'middle';
  gridCtx.fillText('A', startCX, startCY);

  // Draw Target Cell (Coral circle with crisp ink outline)
  const targetCX = state.grid.target.x * cellW + cellW / 2;
  const targetCY = state.grid.target.y * cellH + cellH / 2;

  gridCtx.fillStyle = '#f2a79e';
  gridCtx.beginPath();
  gridCtx.arc(targetCX, targetCY, radius, 0, Math.PI * 2);
  gridCtx.fill();
  gridCtx.strokeStyle = '#141414';
  gridCtx.lineWidth = 2;
  gridCtx.stroke();
  gridCtx.fillStyle = '#141414';
  gridCtx.font = `bold ${Math.max(9, Math.round(cellH * 0.45))}px "JetBrains Mono", monospace`;
  gridCtx.textAlign = 'center';
  gridCtx.textBaseline = 'middle';
  gridCtx.fillText('B', targetCX, targetCY);
}

// =============================================================================
// Mode Switching
// =============================================================================
el.modeRoadBtn.addEventListener('click', () => setAppMode('road'));
el.modeGridBtn.addEventListener('click', () => setAppMode('grid'));

function setAppMode(mode) {
  state.mode = mode;
  stopPlayback();
  
  if (mode === 'road') {
    el.modeRoadBtn.classList.add('active');
    el.modeGridBtn.classList.remove('active');
    el.roadPresetsCard.style.display = 'block';
    el.gridToolsCard.style.display = 'none';
    el.roadCoordsBox.style.display = 'flex';
    el.routingMetricGroup.style.display = 'block';
    el.mapContainer.style.display = 'block';
    el.gridContainer.style.display = 'none';
    
    // Snap labels back to road
    el.startCoordText.textContent = `${state.road.start.lat.toFixed(4)}, ${state.road.start.lon.toFixed(4)}`;
    el.targetCoordText.textContent = `${state.road.target.lat.toFixed(4)}, ${state.road.target.lon.toFixed(4)}`;
    el.startSnappedText.textContent = state.road.start.name;
    el.targetSnappedText.textContent = state.road.target.name;

    setTimeout(() => {
      if (map) map.invalidateSize();
    }, 100);
    populateAlgoPills(['Dijkstra', 'Bidirektionaler Dijkstra', 'Standard A*', 'Bidirektionaler A*', 'Weighted A*', 'Contraction Hierarchies (CH)']);
  } else {
    el.modeGridBtn.classList.add('active');
    el.modeRoadBtn.classList.remove('active');
    el.roadPresetsCard.style.display = 'none';
    el.gridToolsCard.style.display = 'block';
    el.roadCoordsBox.style.display = 'flex';
    el.routingMetricGroup.style.display = 'none';
    el.mapContainer.style.display = 'none';
    el.gridContainer.style.display = 'block';
    
    updateGridCoordsDisplay();
    updateGridBadges();
    
    setTimeout(() => {
      resizeGridCanvas();
    }, 50);
    populateAlgoPills(['Dijkstra', 'Bidirektionaler Dijkstra', 'Standard A*', 'Bidirektionaler A*', 'Weighted A*', 'Jump Point Search (JPS)']);
  }

  // Update Bidi legend for active algo
  updateBidiLegendVisibility();
}

function updateBidiLegendVisibility() {
  const isBidi = isBidirectionalAlgo(state.activeAlgo);
  if (el.bidiLegendBar) {
    el.bidiLegendBar.style.display = isBidi ? 'flex' : 'none';
  }
}

function populateAlgoPills(algos) {
  el.algoContainer.innerHTML = '';
  algos.forEach(algo => {
    const btn = document.createElement('button');
    btn.className = `algo-pill ${algo === state.activeAlgo ? 'active' : ''}`;
    if (algo.includes('CH') || algo.includes('JPS')) btn.classList.add('algo-pill-ch');
    btn.textContent = algo.replace('Contraction Hierarchies (CH)', 'CH (800×)').replace('Jump Point Search (JPS)', 'JPS (30×)');
    btn.dataset.algo = algo;
    btn.addEventListener('click', () => switchActiveAlgorithm(algo));
    el.algoContainer.appendChild(btn);
  });
}

// =============================================================================
// Route Calculation & Multi-Route API
// =============================================================================
el.calculateBtn.addEventListener('click', calculateMultiRoute);

async function calculateMultiRoute() {
  el.calculateBtn.disabled = true;
  el.calculateBtnLabel.textContent = 'Berechne Pfade...';
  
  try {
    let url, payload;
    if (state.mode === 'road') {
      url = '/api/multi_route';
      payload = {
        start_lat: state.road.start.lat,
        start_lon: state.road.start.lon,
        target_lat: state.road.target.lat,
        target_lon: state.road.target.lon,
        routing_metric: state.road.metric,
        weight: state.road.weight,
        record_timelapse: state.road.timelapse,
        iterations: 5
      };
    } else {
      url = '/api/grid/multi_route';
      const blockedArr = Array.from(state.grid.blocked).map(k => k.split(',').map(Number));
      payload = {
        width: state.grid.cols,
        height: state.grid.rows,
        start_x: state.grid.start.x,
        start_y: state.grid.start.y,
        target_x: state.grid.target.x,
        target_y: state.grid.target.y,
        blocked_cells: blockedArr,
        weight: state.grid.weight,
        record_timelapse: state.grid.timelapse,
        iterations: 5
      };
    }

    const res = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    });

    if (!res.ok) throw new Error(`HTTP ${res.status}: ${res.statusText}`);
    const data = await res.json();

    state.resultsMap = data.results;
    state.metrics = data.metrics;

    showToast(`✓ Alle Algorithmen in ${data.iterations} Iterationen berechnet`);
    
    // Choose active algo
    const defaultAlgo = 'Bidirektionaler Dijkstra';
    state.activeAlgo = state.resultsMap[defaultAlgo] ? defaultAlgo : Object.keys(state.resultsMap)[0];

    // Sync active button pill
    document.querySelectorAll('.algo-pill').forEach(b => {
      b.classList.toggle('active', b.dataset.algo === state.activeAlgo);
    });

    updateSummaryCard();
    el.timelapseBar.style.display = 'flex';
    updateBidiLegendVisibility();
    setupTimelapsePlayer();
    startPlayback();

  } catch (err) {
    console.error('Calculation error:', err);
    showToast(`Fehler bei der Berechnung: ${err.message}`, true);
  } finally {
    el.calculateBtn.disabled = false;
    el.calculateBtnLabel.textContent = 'Route berechnen (Multi-Algo)';
  }
}

// =============================================================================
// Timelapse Player Engine
// =============================================================================
function setupTimelapsePlayer() {
  const result = state.resultsMap[state.activeAlgo];
  if (!result) return;

  state.player.events = result.timelapse_events || [];
  state.player.totalSteps = state.player.events.length;
  state.player.currentStep = 0;
  
  if (state.mode === 'road') {
    state.player.pathCoords = result.coordinates || [];
  } else {
    state.player.pathCoords = result.grid_path || [];
  }

  el.scrubber.max = state.player.totalSteps;
  el.scrubber.value = 0;
  updateScrubberLabels();

  // Clear road polyline if present
  if (pathPolyline && map) {
    map.removeLayer(pathPolyline);
    pathPolyline = null;
  }
}

function switchActiveAlgorithm(algo) {
  state.activeAlgo = algo;
  document.querySelectorAll('.algo-pill').forEach(b => {
    b.classList.toggle('active', b.dataset.algo === algo);
  });
  updateSummaryCard();
  updateBidiLegendVisibility();
  setupTimelapsePlayer();
  startPlayback();
}

function startPlayback() {
  if (state.player.isPlaying) return;
  state.player.isPlaying = true;
  el.playPauseBtn.innerHTML = '<i data-lucide="pause"></i>';
  if (window.lucide) window.lucide.createIcons();
  runPlayerLoop();
}

function stopPlayback() {
  state.player.isPlaying = false;
  el.playPauseBtn.innerHTML = '<i data-lucide="play"></i>';
  if (window.lucide) window.lucide.createIcons();
  if (state.player.animFrameId) {
    cancelAnimationFrame(state.player.animFrameId);
    state.player.animFrameId = null;
  }
}

function runPlayerLoop() {
  if (!state.player.isPlaying) return;

  const stepIncrement = Math.max(1, Math.round(state.player.speed * (state.player.totalSteps / 160)));
  state.player.currentStep += stepIncrement;

  if (state.player.currentStep >= state.player.totalSteps) {
    state.player.currentStep = state.player.totalSteps;
    stopPlayback();
    drawFinalPath();
  }

  el.scrubber.value = state.player.currentStep;
  updateScrubberLabels();
  renderCurrentPlayerFrame();

  if (state.player.isPlaying) {
    state.player.animFrameId = requestAnimationFrame(runPlayerLoop);
  }
}

function renderCurrentPlayerFrame() {
  if (state.mode === 'road') {
    renderRoadFrame();
  } else {
    renderGrid();
  }
}

function renderRoadFrame() {
  if (!map) return;
  const stepCount = Math.min(state.player.currentStep, state.player.events.length);
  const points = state.player.events.slice(0, stepCount);

  if (pointLayer) map.removeLayer(pointLayer);

  const maxRender = 1600;
  const stride = Math.max(1, Math.floor(points.length / maxRender));
  const circleMarkers = [];

  for (let i = 0; i < points.length; i += stride) {
    const p = points[i];
    const colorInfo = getEventColor(p.type);
    circleMarkers.push(
      L.circleMarker([p.lat, p.lon], {
        radius: colorInfo.isSettled ? 3 : 2.5,
        fillColor: colorInfo.fill,
        color: colorInfo.stroke,
        weight: 1,
        opacity: 0.85,
        fillOpacity: 0.7
      })
    );
  }

  pointLayer = L.layerGroup(circleMarkers).addTo(map);
}

function drawFinalPath() {
  if (state.mode === 'road') {
    if (pathPolyline && map) map.removeLayer(pathPolyline);
    const coords = state.resultsMap[state.activeAlgo]?.coordinates || [];
    if (coords.length > 0 && map) {
      pathPolyline = L.polyline(coords, {
        color: '#15803d',
        weight: 5,
        opacity: 0.95,
        lineJoin: 'round'
      }).addTo(map);
    }
  } else {
    renderGrid();
  }
}

function updateScrubberLabels() {
  el.stepLabel.textContent = `Schritt: ${state.player.currentStep} / ${state.player.totalSteps}`;
  const pct = state.player.totalSteps > 0 ? Math.round((state.player.currentStep / state.player.totalSteps) * 100) : 0;
  el.percentLabel.textContent = `${pct}%`;
}

// Scrubber interaction
el.scrubber.addEventListener('input', (e) => {
  state.player.currentStep = parseInt(e.target.value, 10);
  updateScrubberLabels();
  renderCurrentPlayerFrame();
  if (state.player.currentStep >= state.player.totalSteps) {
    drawFinalPath();
  }
});

el.playPauseBtn.addEventListener('click', () => {
  if (state.player.isPlaying) stopPlayback();
  else {
    if (state.player.currentStep >= state.player.totalSteps) {
      state.player.currentStep = 0;
    }
    startPlayback();
  }
});

el.replayBtn.addEventListener('click', () => {
  state.player.currentStep = 0;
  startPlayback();
});

// Speed pills
document.querySelectorAll('.speed-btn').forEach(btn => {
  btn.addEventListener('click', () => {
    document.querySelectorAll('.speed-btn').forEach(b => b.classList.remove('active'));
    btn.classList.add('active');
    state.player.speed = parseFloat(btn.dataset.speed);
  });
});

window.addEventListener('keydown', (e) => {
  if (e.code === 'Space' && e.target.tagName !== 'INPUT') {
    e.preventDefault();
    el.playPauseBtn.click();
  }
});

// =============================================================================
// Live Metrics Summary Card
// =============================================================================
function updateSummaryCard() {
  const res = state.resultsMap[state.activeAlgo];
  if (!res) return;

  el.summaryCard.style.display = 'block';
  el.summaryAlgoBadge.textContent = state.activeAlgo;

  el.metricTimeVal.textContent = res.execution_time_ms < 1 
    ? `${(res.execution_time_ms * 1000).toFixed(0)} µs` 
    : `${res.execution_time_ms.toFixed(2)} ms`;

  // Speedup vs Dijkstra
  const dRes = state.resultsMap['Dijkstra'];
  if (dRes && dRes.execution_time_ns > 0) {
    const factor = (dRes.execution_time_ns / res.execution_time_ns).toFixed(1);
    el.metricSpeedupVal.textContent = `${factor}×`;
  } else {
    el.metricSpeedupVal.textContent = '1.0×';
  }

  if (state.mode === 'road') {
    el.metricDistanceVal.textContent = `${(res.total_distance / 1000).toFixed(2)} km (${res.travel_time_s.toFixed(0)}s)`;
  } else {
    el.metricDistanceVal.textContent = `${res.total_distance.toFixed(1)} Zellen`;
  }

  el.metricNodesVal.textContent = `${res.settled_nodes.toLocaleString()} (${res.relaxed_edges.toLocaleString()} Kanten)`;
}

// =============================================================================
// Presets & Sliders
// =============================================================================
document.querySelectorAll('.preset-btn').forEach(btn => {
  btn.addEventListener('click', async () => {
    const sLat = parseFloat(btn.dataset.startLat);
    const sLon = parseFloat(btn.dataset.startLon);
    const tLat = parseFloat(btn.dataset.targetLat);
    const tLon = parseFloat(btn.dataset.targetLon);
    await snapRoadCoordinate('start', sLat, sLon);
    await snapRoadCoordinate('target', tLat, tLon);
    if (map) map.fitBounds([[sLat, sLon], [tLat, tLon]], { padding: [50, 50] });
    calculateMultiRoute();
  });
});

el.metricTimeBtn.addEventListener('click', () => {
  state.road.metric = 'time';
  el.metricTimeBtn.classList.add('active');
  el.metricDistanceBtn.classList.remove('active');
});

el.metricDistanceBtn.addEventListener('click', () => {
  state.road.metric = 'distance';
  el.metricDistanceBtn.classList.add('active');
  el.metricTimeBtn.classList.remove('active');
});

el.weightSlider.addEventListener('input', (e) => {
  const val = parseFloat(e.target.value);
  state.road.weight = val;
  state.grid.weight = val;
  el.weightValDisplay.textContent = `${val.toFixed(1)}×`;
});

el.timelapseCheckbox.addEventListener('change', (e) => {
  state.road.timelapse = e.target.checked;
  state.grid.timelapse = e.target.checked;
});

// =============================================================================
// Modals & Charts
// =============================================================================
let chartLatency = null;
let chartNodes = null;

el.btnOpenBenchmark?.addEventListener('click', openBenchmarkModal);
el.btnOpenMath?.addEventListener('click', openMathModal);

document.querySelectorAll('[data-close]').forEach(btn => {
  btn.addEventListener('click', () => {
    document.getElementById(btn.dataset.close).style.display = 'none';
  });
});

window.addEventListener('click', (e) => {
  if (e.target.classList.contains('modal-overlay') && e.target.id !== 'video-export-modal') {
    e.target.style.display = 'none';
  }
});

function openMathModal() {
  el.mathModal.style.display = 'flex';
  if (window.renderMathInElement) {
    renderMathInElement(el.mathModal, {
      delimiters: [
        { left: '$$', right: '$$', display: true },
        { left: '$', right: '$', display: false }
      ]
    });
  }
}

function openBenchmarkModal() {
  if (!state.metrics) {
    showToast('Bitte zuerst eine Route berechnen, um Benchmark-Daten zu erfassen', true);
    return;
  }
  el.benchmarkModal.style.display = 'flex';
  renderBenchmarkCharts();
  renderBenchmarkTable();
}

function renderBenchmarkCharts() {
  const labels = state.metrics.map(m => m.algorithm.replace('Contraction Hierarchies (CH)', 'CH').replace('Jump Point Search (JPS)', 'JPS'));
  const timesUs = state.metrics.map(m => m.median_time_us);
  const nodes = state.metrics.map(m => m.settled_nodes);
  const edges = state.metrics.map(m => m.relaxed_edges);

  if (chartLatency) chartLatency.destroy();
  if (chartNodes) chartNodes.destroy();

  const ctxLatency = document.getElementById('chart-latency')?.getContext('2d');
  if (ctxLatency) {
    chartLatency = new Chart(ctxLatency, {
      type: 'bar',
      data: {
        labels: labels,
        datasets: [{
          label: 'Ausführungszeit (µs)',
          data: timesUs,
          backgroundColor: '#f5d033',
          borderColor: '#141414',
          borderWidth: 1.5,
          borderRadius: 3
        }]
      },
      options: {
        responsive: true,
        scales: {
          y: {
            type: 'logarithmic',
            grid: { color: 'rgba(20, 20, 20, 0.1)' },
            ticks: { color: '#141414' }
          },
          x: {
            grid: { display: false },
            ticks: { color: '#141414', font: { size: 10, weight: '600' } }
          }
        },
        plugins: { legend: { display: false } }
      }
    });
  }

  const ctxNodes = document.getElementById('chart-nodes')?.getContext('2d');
  if (ctxNodes) {
    chartNodes = new Chart(ctxNodes, {
      type: 'bar',
      data: {
        labels: labels,
        datasets: [
          { label: 'Besuchte Knoten', data: nodes, backgroundColor: '#2563eb', borderColor: '#141414', borderWidth: 1.2, borderRadius: 3 },
          { label: 'Relaxierte Kanten', data: edges, backgroundColor: '#cef08a', borderColor: '#141414', borderWidth: 1.2, borderRadius: 3 }
        ]
      },
      options: {
        responsive: true,
        scales: {
          y: {
            grid: { color: 'rgba(20, 20, 20, 0.1)' },
            ticks: { color: '#141414' }
          },
          x: {
            grid: { display: false },
            ticks: { color: '#141414', font: { size: 10, weight: '600' } }
          }
        },
        plugins: {
          legend: { labels: { color: '#141414', font: { size: 11, weight: '600' } } }
        }
      }
    });
  }
}

function renderBenchmarkTable() {
  el.benchmarkTableBody.innerHTML = '';
  state.metrics.forEach(m => {
    const tr = document.createElement('tr');
    tr.innerHTML = `
      <td style="font-weight: 700;">${m.algorithm}</td>
      <td>${m.median_time_us < 1000 ? m.median_time_us.toFixed(0) + ' µs' : (m.median_time_us / 1000).toFixed(2) + ' ms'}</td>
      <td style="color: #b45309; font-weight: 700;">${m.speedup_factor.toFixed(1)}×</td>
      <td>${m.settled_nodes.toLocaleString()}</td>
      <td>${m.relaxed_edges.toLocaleString()}</td>
      <td>${m.total_distance_m ? (m.total_distance_m / 1000).toFixed(2) + ' km (' + m.travel_time_s.toFixed(0) + 's)' : m.total_distance_cells.toFixed(1) + ' Zellen'}</td>
      <td><span style="color: ${m.is_optimal ? '#15803d' : '#b45309'}; font-weight: 700;">${m.is_optimal ? '✓ Exakt' : 'Bounded'}</span></td>
    `;
    el.benchmarkTableBody.appendChild(tr);
  });
}

el.btnExportJson?.addEventListener('click', () => {
  if (!state.metrics) return;
  const blob = new Blob([JSON.stringify(state.metrics, null, 2)], { type: 'application/json' });
  downloadBlob(blob, 'pathfinding_benchmark_results.json');
});

el.btnExportCsv?.addEventListener('click', () => {
  if (!state.metrics) return;
  const header = ['Algorithm', 'Time_us', 'Speedup', 'Settled_Nodes', 'Relaxed_Edges', 'Is_Optimal'];
  const rows = state.metrics.map(m => [
    `"${m.algorithm}"`,
    m.median_time_us.toFixed(2),
    m.speedup_factor.toFixed(2),
    m.settled_nodes,
    m.relaxed_edges,
    m.is_optimal
  ]);
  const csv = [header.join(','), ...rows.map(r => r.join(','))].join('\n');
  const blob = new Blob([csv], { type: 'text/csv' });
  downloadBlob(blob, 'pathfinding_benchmark_results.csv');
});

function downloadBlob(blob, filename) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
  showToast(`Datei heruntergeladen: ${filename}`);
}

function showToast(msg, isError = false) {
  const toast = document.createElement('div');
  toast.className = 'toast';
  toast.style.borderColor = isError ? 'var(--danger)' : 'var(--border-strong)';
  toast.style.background = isError ? '#fef2f2' : 'var(--bg-surface)';
  toast.innerHTML = `<span style="color: ${isError ? 'var(--danger)' : 'var(--success)'}; font-weight: 800;">${isError ? '✕' : '✓'}</span> <span>${msg}</span>`;
  el.toastContainer.appendChild(toast);
  setTimeout(() => toast.remove(), 4000);
}

// =============================================================================
// Backend Status Checker
// =============================================================================
async function checkBackendStatus() {
  try {
    const res = await fetch('/api/status');
    if (!res.ok) throw new Error('Offline');
    const data = await res.json();
    state.status = data;

    el.systemBadge.className = 'status-pill status-online';
    el.systemText.textContent = `Online | Leer OSM: ${data.nodes.toLocaleString()} Knoten, ${data.edges.toLocaleString()} Kanten | CH Ready`;
  } catch (err) {
    el.systemBadge.className = 'status-pill status-loading';
    el.systemText.textContent = 'Backend nicht erreichbar';
  }
}

// =============================================================================
// Initialization Entrypoint
// =============================================================================
let isAppInitialized = false;

function initApp() {
  if (isAppInitialized) return;
  isAppInitialized = true;

  console.log('[Pathfinding] Initialisiere Anwendung v2.0.3...');
  try {
    if (window.lucide && typeof window.lucide.createIcons === 'function') {
      window.lucide.createIcons();
    }
  } catch (e) {
    console.warn('Lucide icon error:', e);
  }

  initLeafletMap();
  initGridCanvas();
  checkBackendStatus();
  setAppMode('road');
  
  setTimeout(() => {
    if (map) map.invalidateSize();
  }, 300);
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', initApp);
} else {
  initApp();
}


// Expose state and controls globally for diagnostics & testing
window.__appState = state;
window.setAppMode = setAppMode;
window.switchActiveAlgorithm = switchActiveAlgorithm;
window.loadGridPreset = loadGridPreset;
window.getEventColor = getEventColor;
window.isBidirectionalAlgo = isBidirectionalAlgo;
window.showToast = showToast;
