/**
 * Pathfinding Suite - Individual Algorithm Video Exporter
 * Renders each algorithm's search timelapse to a 1280x720 offscreen canvas
 * and exports individual video files via MediaRecorder + captureStream.
 */

(function () {
  const VIDEO_WIDTH = 1280;
  const VIDEO_HEIGHT = 720;
  const FPS = 30;
  const ANIM_SECONDS = 4.5;
  const HOLD_SECONDS = 1.5;
  const EMPTY_EVENTS_HOLD_SECONDS = 2.0;

  let isExporting = false;
  let exportAborted = false;
  let activeRecorder = null;
  let activeInterval = null;
  let generatedUrls = [];

  const dom = {
    btnTimelapse: () => document.getElementById('btn-export-videos'),
    btnModal: () => document.getElementById('btn-export-videos-modal'),
    modal: () => document.getElementById('video-export-modal'),
    statusText: () => document.getElementById('video-export-status-text'),
    percentText: () => document.getElementById('video-export-percent'),
    progressBar: () => document.getElementById('video-export-progress'),
    list: () => document.getElementById('video-export-list'),
    btnCancel: () => document.getElementById('btn-cancel-video-export'),
    btnClose: () => document.getElementById('btn-close-video-export'),
    btnCloseX: () => document.getElementById('btn-close-video-export-x')
  };

  function getSupportedVideoFormat() {
    if (typeof MediaRecorder === 'undefined' || typeof HTMLCanvasElement.prototype.captureStream !== 'function') {
      return null;
    }
    const candidates = [
      { mimeType: 'video/mp4;codecs=avc1.42E01E', ext: 'mp4' },
      { mimeType: 'video/mp4', ext: 'mp4' },
      { mimeType: 'video/webm;codecs=vp9', ext: 'webm' },
      { mimeType: 'video/webm;codecs=vp8', ext: 'webm' },
      { mimeType: 'video/webm', ext: 'webm' }
    ];
    for (const c of candidates) {
      if (MediaRecorder.isTypeSupported(c.mimeType)) {
        return c;
      }
    }
    return { mimeType: '', ext: 'webm' };
  }

  function slugifyAlgoName(name) {
    return name
      .toLowerCase()
      .replace(/ä/g, 'ae')
      .replace(/ö/g, 'oe')
      .replace(/ü/g, 'ue')
      .replace(/ß/g, 'ss')
      .replace(/\*/g, '_star')
      .replace(/[^a-z0-9]+/g, '_')
      .replace(/^_+|_+$/g, '');
  }

  function formatDuration(res) {
    if (!res) return '-';
    return res.execution_time_ms < 1
      ? `${(res.execution_time_ms * 1000).toFixed(0)} µs`
      : `${res.execution_time_ms.toFixed(2)} ms`;
  }

  function formatSpeedup(res, resultsMap) {
    const dRes = resultsMap?.['Dijkstra'];
    if (dRes && dRes.execution_time_ns > 0 && res && res.execution_time_ns > 0) {
      return `${(dRes.execution_time_ns / res.execution_time_ns).toFixed(1)}×`;
    }
    return '1.0×';
  }

  function formatDistance(res, mode) {
    if (!res) return '-';
    if (mode === 'road') {
      return `${(res.total_distance / 1000).toFixed(2)} km (${res.travel_time_s.toFixed(0)}s)`;
    }
    return `${res.total_distance.toFixed(1)} Zellen`;
  }

  // ===========================================================================
  // Web Mercator & Road Map Tile Preloading (CORS-safe)
  // ===========================================================================
  function lonToMercX(lon) {
    return (lon + 180) / 360;
  }

  function latToMercY(lat) {
    const rad = (Math.max(-85, Math.min(85, lat)) * Math.PI) / 180;
    return (1 - Math.log(Math.tan(rad) + 1 / Math.cos(rad)) / Math.PI) / 2;
  }

  function computeRoadViewport(state, areaW, areaH) {
    let minLat = Math.min(state.road.start.lat, state.road.target.lat);
    let maxLat = Math.max(state.road.start.lat, state.road.target.lat);
    let minLon = Math.min(state.road.start.lon, state.road.target.lon);
    let maxLon = Math.max(state.road.start.lon, state.road.target.lon);

    Object.values(state.resultsMap || {}).forEach((res) => {
      (res.coordinates || []).forEach(([lat, lon]) => {
        if (lat < minLat) minLat = lat;
        if (lat > maxLat) maxLat = lat;
        if (lon < minLon) minLon = lon;
        if (lon > maxLon) maxLon = lon;
      });
      (res.timelapse_events || []).forEach((ev) => {
        if (ev.lat !== undefined && ev.lon !== undefined) {
          if (ev.lat < minLat) minLat = ev.lat;
          if (ev.lat > maxLat) maxLat = ev.lat;
          if (ev.lon < minLon) minLon = ev.lon;
          if (ev.lon > maxLon) maxLon = ev.lon;
        }
      });
    });

    const x0 = lonToMercX(minLon);
    const x1 = lonToMercX(maxLon);
    const y0 = latToMercY(maxLat); // smaller y is further north
    const y1 = latToMercY(minLat);

    const rawSpanX = Math.max(1e-6, x1 - x0);
    const rawSpanY = Math.max(1e-6, y1 - y0);
    const padFactor = 1.22;
    const spanX = rawSpanX * padFactor;
    const spanY = rawSpanY * padFactor;

    const centerX = (x0 + x1) / 2;
    const centerY = (y0 + y1) / 2;

    const scale = Math.min(areaW / spanX, areaH / spanY);
    const viewSpanX = areaW / scale;
    const viewSpanY = areaH / scale;

    return {
      minMercX: centerX - viewSpanX / 2,
      maxMercX: centerX + viewSpanX / 2,
      minMercY: centerY - viewSpanY / 2,
      maxMercY: centerY + viewSpanY / 2,
      scale,
      areaW,
      areaH
    };
  }

  function loadImageCorsSafe(url, timeoutMs = 1800) {
    return new Promise((resolve) => {
      const img = new Image();
      img.crossOrigin = 'anonymous';
      let settled = false;
      const timer = setTimeout(() => {
        if (!settled) {
          settled = true;
          resolve(null);
        }
      }, timeoutMs);
      img.onload = () => {
        if (!settled) {
          settled = true;
          clearTimeout(timer);
          resolve(img);
        }
      };
      img.onerror = () => {
        if (!settled) {
          settled = true;
          clearTimeout(timer);
          resolve(null);
        }
      };
      img.src = url;
    });
  }

  async function preloadRoadTiles(viewport) {
    const worldPixels = viewport.scale;
    const zoom = Math.max(10, Math.min(16, Math.round(Math.log2(worldPixels / 256))));
    const n = Math.pow(2, zoom);

    const txMin = Math.max(0, Math.floor(viewport.minMercX * n));
    const txMax = Math.min(n - 1, Math.floor(viewport.maxMercX * n));
    const tyMin = Math.max(0, Math.floor(viewport.minMercY * n));
    const tyMax = Math.min(n - 1, Math.floor(viewport.maxMercY * n));

    const tiles = [];
    const promises = [];

    for (let tx = txMin; tx <= txMax; tx++) {
      for (let ty = tyMin; ty <= tyMax; ty++) {
        if (promises.length >= 24) break;
        const url = `https://services.arcgisonline.com/arcgis/rest/services/Canvas/World_Light_Gray_Base/MapServer/tile/${zoom}/${ty}/${tx}`;
        promises.push(
          loadImageCorsSafe(url).then((img) => {
            if (img) {
              tiles.push({ img, tx, ty, n });
            }
          })
        );
      }
    }

    await Promise.all(promises);
    return tiles;
  }

  // ===========================================================================
  // Canvas Frame Rendering
  // ===========================================================================
  const HEADER_H = 68;
  const FOOTER_H = 42;
  const CONTENT_H = VIDEO_HEIGHT - HEADER_H - FOOTER_H;

  function drawHudAndFooter(ctx, algoName, res, currentStep, totalSteps, state) {
    // Top Header Bar
    ctx.fillStyle = '#ffffff';
    ctx.fillRect(0, 0, VIDEO_WIDTH, HEADER_H);
    ctx.strokeStyle = '#141414';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(0, HEADER_H - 1);
    ctx.lineTo(VIDEO_WIDTH, HEADER_H - 1);
    ctx.stroke();

    // Algorithm Title & Mode Badge
    ctx.fillStyle = '#141414';
    ctx.font = '800 22px "Plus Jakarta Sans", Inter, -apple-system, sans-serif';
    ctx.textAlign = 'left';
    ctx.textBaseline = 'middle';
    ctx.fillText(algoName, 24, 24);

    const modeLabel = state.mode === 'road' ? 'Straßennetz Leer (OSM)' : `2D-Gitter (${state.grid.cols}×${state.grid.rows})`;
    ctx.fillStyle = '#4f4f48';
    ctx.font = '600 13px Inter, -apple-system, sans-serif';
    ctx.fillText(modeLabel, 24, 48);

    // Right-side Metrics
    const metrics = [
      { label: 'SCHRITT', val: `${currentStep.toLocaleString()} / ${totalSteps.toLocaleString()}` },
      { label: 'LAUFZEIT', val: formatDuration(res) },
      { label: 'SPEEDUP', val: formatSpeedup(res, state.resultsMap) },
      { label: 'KNOTEN', val: res ? res.settled_nodes.toLocaleString() : '-' },
      { label: 'DISTANZ', val: formatDistance(res, state.mode) }
    ];

    let rx = VIDEO_WIDTH - 24;
    for (let i = metrics.length - 1; i >= 0; i--) {
      const m = metrics[i];
      ctx.textAlign = 'right';
      ctx.fillStyle = '#6b6b62';
      ctx.font = '700 10px Inter, -apple-system, sans-serif';
      ctx.fillText(m.label, rx, 20);

      ctx.fillStyle = i === 2 ? '#b45309' : '#141414';
      ctx.font = '700 15px "JetBrains Mono", monospace';
      ctx.fillText(m.val, rx, 42);

      const width = Math.max(ctx.measureText(m.val).width, ctx.measureText(m.label).width);
      rx -= Math.max(96, width + 26);
    }

    // Bottom Footer Legend
    const fy = VIDEO_HEIGHT - FOOTER_H;
    ctx.fillStyle = '#ffffff';
    ctx.fillRect(0, fy, VIDEO_WIDTH, FOOTER_H);
    ctx.strokeStyle = '#141414';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(0, fy + 1);
    ctx.lineTo(VIDEO_WIDTH, fy + 1);
    ctx.stroke();

    const isBidi = typeof window.isBidirectionalAlgo === 'function' && window.isBidirectionalAlgo(algoName);
    const legendItems = isBidi
      ? [
          { color: '#2563eb', label: 'Vorwärtssuche (Start → Ziel)' },
          { color: '#9333ea', label: 'Rückwärtssuche (Ziel → Start)' },
          { color: '#15803d', label: 'Optimaler Pfad' }
        ]
      : [
          { color: '#2563eb', label: 'Besuchte Knoten (Settled)' },
          { color: '#f59e0b', label: 'Frontier (Open Set)' },
          { color: '#15803d', label: 'Optimaler Pfad' }
        ];

    let lx = 24;
    const ly = fy + FOOTER_H / 2;
    ctx.textAlign = 'left';
    ctx.textBaseline = 'middle';
    ctx.font = '600 13px Inter, -apple-system, sans-serif';

    legendItems.forEach((item) => {
      ctx.fillStyle = item.color;
      ctx.beginPath();
      ctx.arc(lx + 5, ly, 5, 0, Math.PI * 2);
      ctx.fill();
      ctx.strokeStyle = '#141414';
      ctx.lineWidth = 1;
      ctx.stroke();

      ctx.fillStyle = '#141414';
      ctx.fillText(item.label, lx + 16, ly);
      lx += 16 + ctx.measureText(item.label).width + 26;
    });

    ctx.textAlign = 'right';
    ctx.fillStyle = '#4f4f48';
    ctx.font = '600 12px Inter, -apple-system, sans-serif';
    ctx.fillText('Pathfinding Suite', VIDEO_WIDTH - 24, ly);
  }

  function renderGridExportFrame(ctx, state, algoName, res, currentStep, totalSteps) {
    ctx.fillStyle = '#fdfce7';
    ctx.fillRect(0, 0, VIDEO_WIDTH, VIDEO_HEIGHT);

    const pad = 20;
    const availW = VIDEO_WIDTH - pad * 2;
    const availH = CONTENT_H - pad * 2;
    const cellSize = Math.min(availW / state.grid.cols, availH / state.grid.rows);
    const gridW = cellSize * state.grid.cols;
    const gridH = cellSize * state.grid.rows;
    const offsetX = (VIDEO_WIDTH - gridW) / 2;
    const offsetY = HEADER_H + (CONTENT_H - gridH) / 2;

    // Grid lines
    ctx.strokeStyle = 'rgba(20, 20, 20, 0.14)';
    ctx.lineWidth = 1;
    for (let c = 0; c <= state.grid.cols; c++) {
      ctx.beginPath();
      ctx.moveTo(offsetX + c * cellSize, offsetY);
      ctx.lineTo(offsetX + c * cellSize, offsetY + gridH);
      ctx.stroke();
    }
    for (let r = 0; r <= state.grid.rows; r++) {
      ctx.beginPath();
      ctx.moveTo(offsetX, offsetY + r * cellSize);
      ctx.lineTo(offsetX + gridW, offsetY + r * cellSize);
      ctx.stroke();
    }

    // Walls
    state.grid.blocked.forEach((key) => {
      const [c, r] = key.split(',').map(Number);
      const x = offsetX + c * cellSize;
      const y = offsetY + r * cellSize;
      ctx.fillStyle = '#222220';
      ctx.fillRect(x + 1, y + 1, cellSize - 2, cellSize - 2);
      ctx.strokeStyle = '#141414';
      ctx.strokeRect(x + 1, y + 1, cellSize - 2, cellSize - 2);
    });

    // Timelapse events
    const events = res.timelapse_events || [];
    const stepCount = Math.min(currentStep, events.length);
    for (let i = 0; i < stepCount; i++) {
      const ev = events[i];
      const cx = ev.grid_x !== undefined ? ev.grid_x : ev.node_id % state.grid.cols;
      const cy = ev.grid_y !== undefined ? ev.grid_y : Math.floor(ev.node_id / state.grid.cols);
      const colorInfo = window.getEventColor(ev.type);
      ctx.fillStyle = colorInfo.fill;
      ctx.fillRect(offsetX + cx * cellSize + 1, offsetY + cy * cellSize + 1, cellSize - 2, cellSize - 2);
    }

    // Final optimal path
    const pathCoords = res.grid_path || [];
    if (pathCoords.length > 0 && currentStep >= totalSteps) {
      ctx.strokeStyle = '#15803d';
      ctx.lineWidth = Math.max(3.5, cellSize * 0.42);
      ctx.lineCap = 'round';
      ctx.lineJoin = 'round';
      ctx.beginPath();
      pathCoords.forEach((pt, idx) => {
        const px = offsetX + (pt.x !== undefined ? pt.x : pt % state.grid.cols) * cellSize + cellSize / 2;
        const py = offsetY + (pt.y !== undefined ? pt.y : Math.floor(pt / state.grid.cols)) * cellSize + cellSize / 2;
        if (idx === 0) ctx.moveTo(px, py);
        else ctx.lineTo(px, py);
      });
      ctx.stroke();
    }

    // Start (A) & Target (B)
    const drawPin = (cell, color, label) => {
      const cx = offsetX + cell.x * cellSize + cellSize / 2;
      const cy = offsetY + cell.y * cellSize + cellSize / 2;
      const radius = cellSize * 0.42;
      ctx.fillStyle = color;
      ctx.beginPath();
      ctx.arc(cx, cy, radius, 0, Math.PI * 2);
      ctx.fill();
      ctx.strokeStyle = '#141414';
      ctx.lineWidth = 2;
      ctx.stroke();
      ctx.fillStyle = '#141414';
      ctx.font = `bold ${Math.max(10, Math.round(cellSize * 0.45))}px "JetBrains Mono", monospace`;
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText(label, cx, cy);
    };

    drawPin(state.grid.start, '#cef08a', 'A');
    drawPin(state.grid.target, '#f2a79e', 'B');

    drawHudAndFooter(ctx, algoName, res, currentStep, totalSteps, state);
  }

  function renderRoadExportFrame(ctx, state, algoName, res, currentStep, totalSteps, viewport, tiles) {
    ctx.fillStyle = '#fdfce7';
    ctx.fillRect(0, 0, VIDEO_WIDTH, VIDEO_HEIGHT);

    ctx.save();
    ctx.beginPath();
    ctx.rect(0, HEADER_H, VIDEO_WIDTH, CONTENT_H);
    ctx.clip();

    const toX = (lon) => (lonToMercX(lon) - viewport.minMercX) * viewport.scale;
    const toY = (lat) => HEADER_H + (latToMercY(lat) - viewport.minMercY) * viewport.scale;

    // Draw CORS-safe light map tiles if available, else subtle coordinate grid
    if (tiles && tiles.length > 0) {
      ctx.globalAlpha = 0.88;
      tiles.forEach(({ img, tx, ty, n }) => {
        const x = (tx / n - viewport.minMercX) * viewport.scale;
        const y = HEADER_H + (ty / n - viewport.minMercY) * viewport.scale;
        const size = viewport.scale / n;
        ctx.drawImage(img, x, y, size + 0.5, size + 0.5);
      });
      ctx.globalAlpha = 1.0;
    } else {
      ctx.strokeStyle = 'rgba(20, 20, 20, 0.1)';
      ctx.lineWidth = 1;
      for (let gx = 0; gx < VIDEO_WIDTH; gx += 64) {
        ctx.beginPath();
        ctx.moveTo(gx, HEADER_H);
        ctx.lineTo(gx, HEADER_H + CONTENT_H);
        ctx.stroke();
      }
      for (let gy = HEADER_H; gy < HEADER_H + CONTENT_H; gy += 64) {
        ctx.beginPath();
        ctx.moveTo(0, gy);
        ctx.lineTo(VIDEO_WIDTH, gy);
        ctx.stroke();
      }
    }

    // Timelapse events
    const events = res.timelapse_events || [];
    const stepCount = Math.min(currentStep, events.length);
    for (let i = 0; i < stepCount; i++) {
      const ev = events[i];
      if (ev.lat === undefined || ev.lon === undefined) continue;
      const px = toX(ev.lon);
      const py = toY(ev.lat);
      const colorInfo = window.getEventColor(ev.type);
      ctx.fillStyle = colorInfo.fill;
      ctx.beginPath();
      ctx.arc(px, py, colorInfo.isSettled ? 2.8 : 2.2, 0, Math.PI * 2);
      ctx.fill();
    }

    // Final optimal path
    const coords = res.coordinates || [];
    if (coords.length > 0 && currentStep >= totalSteps) {
      ctx.strokeStyle = '#15803d';
      ctx.lineWidth = 4.5;
      ctx.lineCap = 'round';
      ctx.lineJoin = 'round';
      ctx.beginPath();
      coords.forEach(([lat, lon], idx) => {
        const px = toX(lon);
        const py = toY(lat);
        if (idx === 0) ctx.moveTo(px, py);
        else ctx.lineTo(px, py);
      });
      ctx.stroke();
    }

    // Start (A) & Target (B) pins
    const drawPin = (pt, color, label) => {
      const px = toX(pt.lon);
      const py = toY(pt.lat);
      ctx.fillStyle = color;
      ctx.beginPath();
      ctx.arc(px, py, 12, 0, Math.PI * 2);
      ctx.fill();
      ctx.strokeStyle = '#141414';
      ctx.lineWidth = 2;
      ctx.stroke();
      ctx.fillStyle = '#141414';
      ctx.font = 'bold 12px "JetBrains Mono", monospace';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText(label, px, py);
    };

    drawPin(state.road.start, '#cef08a', 'A');
    drawPin(state.road.target, '#f2a79e', 'B');

    ctx.restore();

    drawHudAndFooter(ctx, algoName, res, currentStep, totalSteps, state);
  }

  // ===========================================================================
  // Single Algorithm Recording
  // ===========================================================================
  function recordAlgorithmVideo(canvas, ctx, state, algoName, res, format, viewport, tiles, onFrameProgress) {
    return new Promise((resolve, reject) => {
      const events = res.timelapse_events || [];
      const totalSteps = events.length;
      const animFrames = totalSteps > 0 ? Math.round(FPS * ANIM_SECONDS) : 0;
      const holdFrames = Math.round(FPS * (totalSteps > 0 ? HOLD_SECONDS : EMPTY_EVENTS_HOLD_SECONDS));
      const totalFrames = animFrames + holdFrames;

      const drawFrame = (frameIdx) => {
        const currentStep =
          totalSteps === 0
            ? 0
            : frameIdx >= animFrames
            ? totalSteps
            : Math.min(totalSteps, Math.round((frameIdx / animFrames) * totalSteps));

        if (state.mode === 'road') {
          renderRoadExportFrame(ctx, state, algoName, res, currentStep, totalSteps, viewport, tiles);
        } else {
          renderGridExportFrame(ctx, state, algoName, res, currentStep, totalSteps);
        }
      };

      // Draw initial frame before starting captureStream
      drawFrame(0);

      const stream = canvas.captureStream(FPS);
      const chunks = [];
      const recorderOptions = format.mimeType
        ? { mimeType: format.mimeType, videoBitsPerSecond: 4000000 }
        : { videoBitsPerSecond: 4000000 };

      let recorder;
      try {
        recorder = new MediaRecorder(stream, recorderOptions);
      } catch (err) {
        reject(err);
        return;
      }

      activeRecorder = recorder;

      recorder.ondataavailable = (e) => {
        if (e.data && e.data.size > 0) {
          chunks.push(e.data);
        }
      };

      recorder.onstop = () => {
        stream.getTracks().forEach((t) => t.stop());
        activeRecorder = null;
        if (exportAborted) {
          resolve(null);
          return;
        }
        const blobType = format.mimeType || 'video/webm';
        const blob = new Blob(chunks, { type: blobType });
        resolve(blob);
      };

      recorder.onerror = (e) => {
        stream.getTracks().forEach((t) => t.stop());
        activeRecorder = null;
        reject(e.error || new Error('MediaRecorder Fehler'));
      };

      recorder.start(200);

      let frameIdx = 0;
      activeInterval = setInterval(() => {
        if (exportAborted) {
          clearInterval(activeInterval);
          activeInterval = null;
          if (recorder.state !== 'inactive') {
            recorder.stop();
          }
          return;
        }

        frameIdx++;
        drawFrame(frameIdx);
        onFrameProgress(Math.min(1, frameIdx / totalFrames));

        if (frameIdx >= totalFrames) {
          clearInterval(activeInterval);
          activeInterval = null;
          if (recorder.state !== 'inactive') {
            recorder.stop();
          }
        }
      }, 1000 / FPS);
    });
  }

  // ===========================================================================
  // Batch Export Orchestration & Modal UI
  // ===========================================================================
  function triggerDownload(url, filename) {
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
  }

  function revokeOldUrls() {
    generatedUrls.forEach((u) => URL.revokeObjectURL(u));
    generatedUrls = [];
  }

  function closeExportModal() {
    if (isExporting) {
      exportAborted = true;
      if (activeInterval) {
        clearInterval(activeInterval);
        activeInterval = null;
      }
      if (activeRecorder && activeRecorder.state !== 'inactive') {
        activeRecorder.stop();
      }
    }
    const modal = dom.modal();
    if (modal) modal.style.display = 'none';
  }

  async function startBatchVideoExport() {
    if (isExporting) return;

    const state = window.__appState;
    if (!state || !state.resultsMap || Object.keys(state.resultsMap).length === 0) {
      if (typeof window.showToast === 'function') {
        window.showToast('Bitte zuerst eine Route berechnen, bevor Videos exportiert werden.', true);
      }
      return;
    }

    const format = getSupportedVideoFormat();
    if (!format) {
      if (typeof window.showToast === 'function') {
        window.showToast('Video-Export wird von diesem Browser nicht unterstützt.', true);
      }
      return;
    }

    // Close benchmark modal if open
    const benchmarkModal = document.getElementById('benchmark-modal');
    if (benchmarkModal && benchmarkModal.style.display !== 'none') {
      benchmarkModal.style.display = 'none';
    }

    revokeOldUrls();
    isExporting = true;
    exportAborted = false;

    const algos = Object.keys(state.resultsMap);
    const modal = dom.modal();
    const listEl = dom.list();
    const progressEl = dom.progressBar();
    const percentEl = dom.percentText();
    const statusEl = dom.statusText();
    const cancelBtn = dom.btnCancel();
    const closeBtn = dom.btnClose();

    modal.style.display = 'flex';
    cancelBtn.style.display = 'inline-flex';
    closeBtn.style.display = 'none';
    progressEl.value = 0;
    percentEl.textContent = '0%';
    statusEl.textContent = state.mode === 'road' ? 'Lade Kartenausschnitt...' : 'Bereite Video-Export vor...';

    listEl.innerHTML = '';
    const itemEls = algos.map((algo) => {
      const li = document.createElement('li');
      li.className = 'video-export-item';
      li.innerHTML = `
        <div>
          <div class="video-export-item-name">${algo}</div>
          <div class="video-export-item-meta">${(state.resultsMap[algo].timelapse_events || []).length.toLocaleString()} Schritte</div>
        </div>
        <div class="video-export-item-actions">
          <span class="video-export-badge">Wartend</span>
        </div>
      `;
      listEl.appendChild(li);
      return li;
    });

    const canvas = document.createElement('canvas');
    canvas.width = VIDEO_WIDTH;
    canvas.height = VIDEO_HEIGHT;
    const ctx = canvas.getContext('2d');

    let viewport = null;
    let tiles = [];
    if (state.mode === 'road') {
      viewport = computeRoadViewport(state, VIDEO_WIDTH, CONTENT_H);
      tiles = await preloadRoadTiles(viewport);
    }

    let completedCount = 0;

    for (let i = 0; i < algos.length; i++) {
      if (exportAborted) break;

      const algo = algos[i];
      const res = state.resultsMap[algo];
      const li = itemEls[i];
      const actionsEl = li.querySelector('.video-export-item-actions');
      const badgeEl = li.querySelector('.video-export-badge');

      li.classList.add('is-recording');
      badgeEl.className = 'video-export-badge recording';
      badgeEl.textContent = 'Nimmt auf...';
      statusEl.textContent = `Exportiere ${i + 1} / ${algos.length}: ${algo}`;

      try {
        const blob = await recordAlgorithmVideo(
          canvas,
          ctx,
          state,
          algo,
          res,
          format,
          viewport,
          tiles,
          (frac) => {
            const overallPct = Math.round(((i + frac) / algos.length) * 100);
            progressEl.value = overallPct;
            percentEl.textContent = `${overallPct}%`;
          }
        );

        if (exportAborted || !blob) break;

        const filename = `pathfinding_${state.mode}_${String(i + 1).padStart(2, '0')}_${slugifyAlgoName(algo)}.${format.ext}`;
        const url = URL.createObjectURL(blob);
        generatedUrls.push(url);
        triggerDownload(url, filename);

        completedCount++;
        li.classList.remove('is-recording');
        li.classList.add('is-done');
        badgeEl.className = 'video-export-badge done';
        badgeEl.textContent = 'Fertig ✓';

        const dlLink = document.createElement('a');
        dlLink.href = url;
        dlLink.download = filename;
        dlLink.className = 'video-download-link';
        dlLink.textContent = 'Herunterladen';
        actionsEl.prepend(dlLink);
      } catch (err) {
        console.error(`Video export failed for ${algo}:`, err);
        li.classList.remove('is-recording');
        li.classList.add('is-error');
        badgeEl.className = 'video-export-badge error';
        badgeEl.textContent = 'Fehler';
      }
    }

    isExporting = false;
    cancelBtn.style.display = 'none';
    closeBtn.style.display = 'inline-flex';

    if (exportAborted) {
      statusEl.textContent = `Export abgebrochen (${completedCount} / ${algos.length} Videos erstellt).`;
    } else {
      progressEl.value = 100;
      percentEl.textContent = '100%';
      statusEl.textContent = `Alle ${completedCount} Videos erfolgreich exportiert!`;
    }
  }

  function initVideoExportBindings() {
    dom.btnTimelapse()?.addEventListener('click', startBatchVideoExport);
    dom.btnModal()?.addEventListener('click', startBatchVideoExport);
    dom.btnCancel()?.addEventListener('click', closeExportModal);
    dom.btnClose()?.addEventListener('click', closeExportModal);
    dom.btnCloseX()?.addEventListener('click', closeExportModal);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initVideoExportBindings);
  } else {
    initVideoExportBindings();
  }
})();
