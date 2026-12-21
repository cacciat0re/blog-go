// Renders the home page country traffic map from the JSON injected by the
// template and the geometry file in /assets/map/countries.json. Geometry was
// generated once from Natural Earth world-110m with an 800x400 equirectangular
// projection (d3 geoPath, 1 decimal) and keyed by ISO alpha-2.
(() => {
  const dataEl = document.getElementById('country-traffic-data');
  const mapEl = document.querySelector('[data-traffic-map]');
  const readoutEl = document.querySelector('[data-traffic-readout]');
  const totalEl = document.querySelector('[data-traffic-total]');
  if (!dataEl || !mapEl) return;

  let traffic = {};
  try {
    const parsed = JSON.parse(dataEl.textContent);
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      traffic = parsed;
    }
  } catch (_) {
    return;
  }

  const visitsByCode = new Map();
  let total = 0;
  for (const [code, raw] of Object.entries(traffic)) {
    const visits = Number(raw);
    if (Number.isFinite(visits) && visits > 0) {
      visitsByCode.set(code, visits);
      total += visits;
    }
  }
  if (totalEl) totalEl.textContent = `TOTAL ${total.toLocaleString()}`;

  const defaultReadout = readoutEl ? readoutEl.textContent : '';

  const render = (countries) => {
    const ns = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(ns, 'svg');
    svg.setAttribute('viewBox', '0 0 800 400');
    svg.setAttribute('preserveAspectRatio', 'xMidYMid meet');
    svg.setAttribute('role', 'img');
    svg.setAttribute('aria-label', '最近 30 天访问来源国家分布地图');

    const max = Math.max(0, ...visitsByCode.values());
    for (const [code, d] of Object.entries(countries)) {
      if (typeof d !== 'string') continue;
      const path = document.createElementNS(ns, 'path');
      path.setAttribute('d', d);
      path.dataset.code = code;
      const visits = visitsByCode.get(code);
      if (visits !== undefined && max > 0) {
        path.dataset.visited = '';
        path.style.setProperty('--level', (0.25 + 0.75 * (visits / max)).toFixed(2));
      }
      svg.appendChild(path);
    }

    const show = (code) => {
      if (!readoutEl) return;
      if (!code || !visitsByCode.has(code)) {
        readoutEl.textContent = defaultReadout;
        return;
      }
      readoutEl.textContent = `[${code}] — ${visitsByCode.get(code).toLocaleString()} 次访问`;
    };

    svg.addEventListener('pointerover', (event) => {
      if (event.pointerType === 'touch') return;
      show(event.target.dataset ? event.target.dataset.code : null);
    });
    svg.addEventListener('pointerleave', () => show(null));

    mapEl.textContent = '';
    mapEl.appendChild(svg);
  };

  const loadGeometry = () => {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 10000);
    fetch('/assets/map/countries.json', { signal: controller.signal })
      .then((response) => {
        if (!response.ok) throw new Error('map geometry');
        return response.json();
      })
      .then(render)
      .catch(() => {})
      .finally(() => clearTimeout(timer));
  };

  if ('IntersectionObserver' in window) {
    const observer = new IntersectionObserver((entries) => {
      if (entries.some((entry) => entry.isIntersecting)) {
        observer.disconnect();
        loadGeometry();
      }
    }, { rootMargin: '200px 0px' });
    observer.observe(mapEl);
  } else {
    loadGeometry();
  }
})();