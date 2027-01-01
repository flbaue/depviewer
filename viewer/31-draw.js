// ------------------------------------------------------------------ rendering

function computeRows() {
  for (const n of M.nodes) { n.row = -1; n.marks = []; }
  rows = [];
  const walk = list => { for (const [i, n] of list.entries()) { n.row = rows.length; n.pos = i + 1; n.of = list.length; rows.push(n);
    if (st.expanded.has(n.key)) walk(n.sorted); else if (st.part.has(n.key)) walk(n.sorted.filter(c => c.k === n.k)); } };
  walk(st.bare ? M.sorted.filter(n => n.k !== 'ext-root') : M.sorted);
  // Nearest visible ancestor-or-self of every node: the first collapsed node on its path, else
  // the node itself (null when that one is hidden). M.nodes lists parents before children.
  for (const n of M.nodes) {
    const p = n.anc.length > 1 ? n.anc[n.anc.length - 2] : null;
    const stop = p ? p.stop : null;
    n.stop = stop && !(stop === p && n.k === p.k && st.part.has(p.key)) ? stop : st.expanded.has(n.key) ? null : n;
    const r = n.stop || n;
    n.rp = r.row >= 0 ? r : null;
  }
}

const rep = n => n.rp;

function computeArcs() {
  const map = new Map();
  for (const e of active) {
    if (e.nest && !st.nest) continue;
    const rf = rep(e.f), rt = rep(e.t);
    if (!rf || !rt || rf === rt) continue;
    const id = rf.row * rows.length + rt.row;
    let a = map.get(id);
    if (!a) map.set(id, a = { key: rf.key + '>' + rt.key, from: rf, to: rt, count: 0, edges: [], cyc: false, sccs: new Set(), nest: e.nest });
    a.count += e.c; a.edges.push(e); a.cyc = a.cyc || e.cyc;
    if (e.cyc) a.sccs.add(e.a.scc);
  }
  return [...map.values()];
}

function draw() {
  if (!M) return;
  markForm();   // before the tree is measured, as a form hides it on a phone
  computeRows();
  findMatches();
  allArcs = computeArcs();
  colourArcs();
  markRows();
  findLabels();
  keepActive();
  st.hoverArc = null;
  const top = view.scrollTop / H, was = H, narrow = phone();
  H = narrow ? 44 : 24;
  const W = view.clientWidth, HT = rows.length * H;
  let maxLabel = 0;
  // Names end at 45 % of the width, in a narrow window where the arcs need the rest. So the tree never scrolls sideways.
  const room = Math.max(ARCS_R, narrow ? Math.min(labelRoom(), W * 0.4) : 0);   // right of the anchors, on a phone also for the labels
  const limit = narrow ? W - ARCS_L - room : Math.floor(W * 0.45), deepest = rows.reduce((d, n) => Math.max(d, n.depth), 0);
  const ind = Math.max(6, Math.min(IND, Math.floor((limit - 100) / Math.max(1, deepest))));
  geo = { limit, ind, metric: st.sort === 'loc' || st.sort === 'elems' ? 44 : 0 };
  for (const n of rows) maxLabel = Math.max(maxLabel, nameX(n) + Math.min(textWidth(n.n, n), nameRoom(n)) + extraWidth(n));
  maxLabel = Math.ceil(maxLabel);
  const ax = Math.round(narrow ? Math.min(Math.max(maxLabel + ARCS_L, W * 0.55), W - room) : Math.max(maxLabel + W * 0.1, W * 0.5));
  // Left (downward) arcs stay between the widest label and the anchor column (spec/wiki/quality-requirements/QR-002-arcs-never-cover-the-labels.md).
  Object.assign(geo, { ax, maxL: Math.max(5, ax - maxLabel - 12), maxR: Math.max(24, W - ax - 14) });
  for (const a of allArcs) { a.lo = Math.min(a.from.row, a.to.row); a.hi = Math.max(a.from.row, a.to.row); }
  allArcs.sort((a, b) => (b.hi - b.lo) - (a.hi - a.lo)); // long arcs below short ones
  isolate();
  svg.setAttribute('width', W);
  svg.setAttribute('height', HT);
  $('#tree').style.setProperty('--ax', ax + 'px');
  $('#tree').style.setProperty('--h', H + 'px');
  rowsEl.style.height = HT + 'px';
  if (H !== was) view.scrollTop = top * H;   // the same row stays at the top
  drawCaptions();
  showCount();
  document.body.dataset.labels = maxLabel;
  renderWindow(true);
  // Read by scripts/check.sh (headless smoke test).
  document.body.dataset.rows = rows.length;
  document.body.dataset.arcs = allArcs.length;
  document.body.dataset.view = (curView() || { name: '' }).name;
}

// Only the rows around the visible part of the scroll area, and the arcs that pass through them,
// are in the DOM. Re-rendered when the visible part gets within one screen of the window's edge.
// Every colour that fades has a faded arrowhead.
const MARKERS = `<defs>${['down', 'up', 'cyc', 'nest', 'viol', 'down-f', 'up-f', 'nest-f'].map(c => `<marker id="m-${c}" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" markerUnits="userSpaceOnUse" orient="auto"><path d="M0,0L10,5L0,10z" style="fill:var(--${c.replace('viol', 'cyc')})"/></marker>`).join('')}</defs>`;
function renderWindow(force) {
  if (!M || !geo) return;
  const screen = Math.max(1, Math.ceil(view.clientHeight / H));
  const first = Math.floor(view.scrollTop / H), last = first + screen;
  if (!force && (win.lo === 0 || first - win.lo >= screen) && (win.hi >= rows.length || win.hi - last >= screen)) return;
  const lo = Math.max(0, first - 2 * screen), hi = Math.min(rows.length, last + 2 * screen);
  win = { lo, hi };
  renders++;
  rowsEl.innerHTML = rows.slice(lo, hi).map(rowHTML).join('');
  renderArcs();
  markActive();   // also draws the rows at the top
  const input = rowsEl.querySelector('.gname');
  if (input) { input.focus(); input.select(); }
}

function arcShape(a) {
  const { ax, maxL, maxR } = geo;
  const y1 = a.from.row * H + H / 2, y2 = a.to.row * H + H / 2, up = y2 < y1;
  const ry = Math.abs(y2 - y1) / 2, rx = Math.max(5, Math.min(ry, up ? maxR : maxL)), dir = up ? 1 : -1;
  return { d: `M${ax + dir * 5} ${y1}A${rx.toFixed(1)} ${ry} 0 0 0 ${ax + dir * 8} ${y2}`, w: (1.1 + Math.min(2.6, Math.log2(a.count) * 0.55)).toFixed(2) };
}
const arcPath = (a, i, { d, w }) => `<path class="arc ${a.cls}" data-a="${i}" d="${d}" style="--w:${w}px" marker-end="url(#m-${a.cls})"/>`;
let single = new Set();   // the arcs in the DOM that have a path of their own
function renderArcs() {
  const { lo, hi } = win;
  // Arcs that only pass through the window (both ends outside) are bundled into one path per colour
  // and width: no arrowheads (they are off-screen) and no hover. Those of a selection stay single if they are few.
  const keep = (st.selArc || st.sel || st.selCyc) && arcs.length <= 500;
  const inWin = r => r >= lo && r < hi, bundles = new Map();
  let paths = '', hits = '', anchors = '';
  single = new Set();
  arcs.forEach((a, i) => {
    if (a.hi < lo || a.lo >= hi) return;
    const s = arcShape(a);
    if (!inWin(a.from.row) && !inWin(a.to.row) && !keep) {
      const k = a.cls + ' ' + (Math.round(s.w * 4) / 4).toFixed(2);
      bundles.set(k, (bundles.get(k) || '') + s.d);
      return;
    }
    single.add(i);
    paths += arcPath(a, i, s);
    hits += `<path class="hit" data-a="${i}" d="${s.d}"/>`;
  });
  for (let r = lo; r < hi; r++) {
    const linked = rowArcs.has(rows[r]);
    rowEl(r).classList.toggle('linked', linked);
    if (linked) anchors += `<circle class="anc" data-r="${r}" cx="${geo.ax}" cy="${r * H + H / 2}" r="4"/>`;
  }
  let bundled = '';
  for (const [k, d] of bundles) { const [cls, w] = k.split(' '); bundled += `<path class="arc ${cls}" d="${d}" style="--w:${w}px"/>`; }
  svg.innerHTML = MARKERS + bundled + paths + '<g id="onArcs"></g>' + anchors + hits;
  focus();
}
const rowEl = r => r >= win.lo && r < win.hi ? rowsEl.children[r - win.lo] : null;

// Hovering a row or an arc makes its arcs thicker and fades the others. A selected arc is thick.
function focus() {
  const fa = st.hoverArc, fn = fa ? null : st.hover, on = new Set(), ends = new Set();
  if (fa) on.add(arcs.indexOf(fa));
  else if (fn) for (const i of arcsOf(fn)) on.add(i);
  for (const i of on) if (arcs[i]) { ends.add(arcs[i].from); ends.add(arcs[i].to); }
  if (st.selArc) on.add(arcs.indexOf(st.selArc));
  else if (faded()) for (const i of arcsOf(st.sel)) on.add(i);
  svg.classList.toggle('focus', !!(fa || fn) || faded());
  svg.classList.toggle('faded', faded());
  drawLabels(new Set([...on].map(i => arcs[i])));
  svg.querySelectorAll('path.arc').forEach(p => p.classList.toggle('on', on.has(+(p.dataset.a || -1))));
  svg.querySelectorAll('circle.anc').forEach(c => c.classList.toggle('on', ends.has(rows[+c.dataset.r])));
  // Arcs of an open row that only pass through are drawn over their bundle.
  const g = $('#onArcs');
  if (g) g.innerHTML = [...on].filter(i => arcs[i] && !single.has(i) && arcs[i].hi >= win.lo && arcs[i].lo < win.hi).map(i => { const { d, w } = arcShape(arcs[i]); return `<path class="arc on ${arcs[i].cls}" d="${d}" style="--w:${w}px"/>`; }).join('');
  const rs = rowsEl.children;
  for (let i = 0; i < rs.length; i++) rs[i].classList.toggle('hov', rows[win.lo + i] === st.hover);
}

function refresh() { analyze(); draw(); showPanel(); }
