// A small canvas "terminal". The Go side (screen_web.go) hands over a grid of
// cells and this paints them; keys, clicks and resizes go back the other way.
(() => {
  'use strict';
  const canvas = document.getElementById('screen');
  const status = document.getElementById('status');
  const ctx = canvas.getContext('2d', { alpha: false });
  const half = document.createElement('canvas'); // one pixel per half cell
  const hctx = half.getContext('2d', { alpha: false });
  const [minCols, minRows, maxCols, maxRows] = canvas.dataset.grid.split(' ').map(Number);
  const READABLE = 7; // smallest comfortable cell width in CSS pixels
  let cellW = 8, cols = 0, rows = 0, image = null, pixels = null;

  // measure picks the cell size: fill the space without passing the largest
  // grid the game draws, and shrink below readable only if it must to fit.
  function measure() {
    const box = canvas.parentElement.getBoundingClientRect();
    const dpr = window.devicePixelRatio || 1;
    let w = Math.max(box.width / maxCols, box.height / 2 / maxRows, READABLE);
    w = Math.min(w, box.width / minCols, box.height / 2 / minRows);
    cellW = Math.max(3, Math.floor(w * dpr));
    cols = Math.min(maxCols, Math.floor(box.width * dpr / cellW));
    rows = Math.min(maxRows, Math.floor(box.height * dpr / cellW / 2));
    canvas.width = cols * cellW;
    canvas.height = rows * cellW * 2;
    canvas.style.width = canvas.width / dpr + 'px';
    canvas.style.height = canvas.height / dpr + 'px';
    half.width = cols;
    half.height = rows * 2;
    image = hctx.createImageData(cols, rows * 2);
    pixels = new Uint32Array(image.data.buffer);
    return [cols, rows];
  }

  const HALF = 0x2580, DOT = 0x25cf;
  const abgr = (c) => 0xff000000 | (c & 0xff) << 16 | (c & 0xff00) | (c >> 16 & 0xff);
  const css = (c) => '#' + (c & 0xffffff).toString(16).padStart(6, '0');

  function paint(w, h, bytes) {
    if (w !== cols || h !== rows) return; // a frame from before a resize
    const cell = new Uint32Array(bytes.buffer);
    for (let y = 0, i = 0; y < h; y++) {
      for (let x = 0; x < w; x++, i += 3) {
        const bg = abgr(cell[i + 2]);
        pixels[2 * y * w + x] = cell[i] === HALF ? abgr(cell[i + 1]) : bg;
        pixels[(2 * y + 1) * w + x] = bg;
      }
    }
    hctx.putImageData(image, 0, 0);
    ctx.imageSmoothingEnabled = false;
    ctx.drawImage(half, 0, 0, canvas.width, canvas.height);

    const cellH = cellW * 2;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    let font = '';
    for (let y = 0, i = 0; y < h; y++) {
      for (let x = 0; x < w; x++, i += 3) {
        const r = cell[i];
        if (r === HALF || r === 32 || r === 0) continue;
        const cx = (x + 0.5) * cellW, cy = (y + 0.5) * cellH;
        ctx.fillStyle = css(cell[i + 1]);
        if (r === DOT) {
          ctx.beginPath();
          ctx.arc(cx, cy, cellW * 0.42, 0, 7);
          ctx.fill();
          continue;
        }
        const f = `${cell[i + 1] >> 24 & 1 ? 'bold ' : ''}${cellW / 0.602}px ui-monospace, "SF Mono", Menlo, Consolas, "DejaVu Sans Mono", monospace`;
        if (f !== font) ctx.font = font = f;
        // U+FE0E asks for a plain glyph where phones would draw an emoji.
        ctx.fillText(String.fromCodePoint(r) + (r >= 0x2190 ? '\ufe0e' : ''), cx, cy);
      }
    }
  }

  window.term = { size: measure, paint };

  // ---- input
  const live = () => window.game;
  const onKey = (down) => (e) => {
    if (!live() || e.metaKey && down || e.altKey && down) return; // leave browser shortcuts alone
    if (down && e.repeat && canvas.dataset.repeat === undefined) { e.preventDefault(); return; }
    if (e.target.closest && e.target.closest('a, button') && (e.key === 'Enter' || e.key === 'Tab')) return;
    if (game.key(e.key, down, e.ctrlKey)) e.preventDefault();
  };
  addEventListener('keydown', onKey(true));
  addEventListener('keyup', onKey(false));
  addEventListener('blur', () => live() && game.blur());
  document.addEventListener('visibilitychange', () => document.hidden && live() && game.blur());

  const mouse = (down) => (e) => {
    if (!live()) return;
    const r = canvas.getBoundingClientRect();
    game.mouse(Math.floor((e.clientX - r.left) / r.width * cols),
      Math.floor((e.clientY - r.top) / r.height * rows), down);
  };
  canvas.addEventListener('pointerdown', mouse(true));
  canvas.addEventListener('pointerup', mouse(false));
  canvas.addEventListener('pointercancel', mouse(false));

  // On-screen buttons act as held keys.
  for (const b of document.querySelectorAll('[data-key]')) {
    const send = (down) => (e) => { e.preventDefault(); if (live()) game.key(b.dataset.key, down, false); };
    b.addEventListener('pointerdown', send(true));
    for (const t of ['pointerup', 'pointercancel']) b.addEventListener(t, send(false));
    b.addEventListener('contextmenu', (e) => e.preventDefault());
  }

  new ResizeObserver(() => {
    if (live()) game.resize(...measure());
  }).observe(canvas.parentElement);

  // ---- start: ?seed=42 in the address works like -seed 42 in a terminal
  const go = new Go();
  const query = new URLSearchParams(location.search);
  go.argv = ['game'];
  for (const name of canvas.dataset.flags.split(' ')) {
    if (query.has(name)) go.argv.push(query.get(name) ? `-${name}=${query.get(name)}` : `-${name}`);
  }
  const fail = (msg) => { status.textContent = msg; status.hidden = false; };
  WebAssembly.instantiateStreaming(fetch('game.wasm'), go.importObject)
    .then((r) => {
      status.hidden = true;
      return go.run(r.instance);
    })
    .then(() => fail('The game stopped. Check the options in the address, or reload.'))
    .catch((e) => fail('Could not start the game: ' + e.message));
})();
