// ------------------------------------------------------------------ analysis

// Levelization: per parent, collapse dependencies onto siblings, find cycles (SCCs) and
// assign each sibling a level (0 = depends on no sibling). Sorted top = highest level.
function analyze() {
  for (const n of M.nodes) {
    n.hid = (!st.tests && n.test) || (!st.ext && n.ext);
    n.level = 0; n.scc = null; n.cyc = false; n.sep = false; n.sorted = [];
  }
  const shown = e => e.f.gen === gen && e.t.gen === gen;
  // Hide external types nothing visible depends on (e.g. test libraries when tests are hidden).
  const used = new Set();
  for (const e of D.edges) if (shown(e) && !e.f.hid && e.t.ext) used.add(e.t);
  for (let i = M.nodes.length - 1; i >= 0; i--) {
    const n = M.nodes[i];
    if (!n.ext) continue;
    if (n.k === 'ext-type' ? !used.has(n) : n.children.every(c => c.hid)) n.hid = true;
  }
  active = D.edges.filter(e => shown(e) && !e.f.hid && !e.t.hid);
  const sib = new Map();
  for (const e of active) {
    const A = e.f.anc, B = e.t.anc;
    let i = 0;
    while (i < A.length && i < B.length && A[i] === B[i]) i++;
    if (i === A.length || i === B.length) { e.nest = true; e.a = e.b = null; continue; }
    e.nest = false; e.a = A[i]; e.b = B[i];
    const key = i ? A[i - 1] : null;
    let g = sib.get(key); if (!g) sib.set(key, g = new Map());
    let s = g.get(e.a); if (!s) g.set(e.a, s = new Set());
    s.add(e.b);
  }
  const cycles = {};
  const cycName = n => n.k === 'group' ? 'group' : ['module', 'package', 'file', 'type', 'member'][LEVEL[n.k]];
  const byName = (a, b) => (KRANK[a.k] - KRANK[b.k]) || a.n.localeCompare(b.n);
  let sccN = 0;
  const proc = (parent, kids) => {
    kids = kids.filter(c => !c.hid);
    const g = sib.get(parent) || new Map();
    let index = 0;
    const stack = [], idx = new Map(), low = new Map(), on = new Set(), comps = [];
    const strong = v => { // Tarjan; emits SCCs sinks-first
      idx.set(v, index); low.set(v, index); index++; stack.push(v); on.add(v);
      for (const w of g.get(v) || []) {
        if (!idx.has(w)) { strong(w); low.set(v, Math.min(low.get(v), low.get(w))); }
        else if (on.has(w)) low.set(v, Math.min(low.get(v), idx.get(w)));
      }
      if (low.get(v) === idx.get(v)) {
        const comp = []; let w;
        do { w = stack.pop(); on.delete(w); comp.push(w); } while (w !== v);
        comps.push(comp);
      }
    };
    for (const v of kids) if (!idx.has(v)) strong(v);
    for (const comp of comps) {
      const id = ++sccN;
      for (const v of comp) v.scc = id;
      let lv = 0;
      for (const v of comp) for (const w of g.get(v) || []) if (w.scc !== id && w.scc != null) lv = Math.max(lv, w.level + 1);
      const sk = comp.map(v => (KRANK[v.k] + 1) + '|' + v.n).sort()[0];
      for (const v of comp) { v.level = lv; v.cyc = comp.length > 1; v.sccKey = sk; }
      if (comp.length > 1) { const c = cycName(comp[0]); cycles[c] = (cycles[c] || 0) + 1; }
    }
    if (st.sort === 'levelize') kids.sort((a, b) => (b.level - a.level) || (a.sccKey < b.sccKey ? -1 : a.sccKey > b.sccKey ? 1 : 0) || byName(a, b));
    else if (st.sort === 'loc') kids.sort((a, b) => (b.loc - a.loc) || byName(a, b));
    else if (st.sort === 'elems') kids.sort((a, b) => (b.elems - a.elems) || byName(a, b));
    else kids.sort(byName);
    // Groups (and subgroups) stay above other siblings, levelized among themselves; External at the bottom.
    kids =kids.filter(c => c.k === 'group').concat(kids.filter(c => c.k !== 'group' && c.k !== 'ext-root'), kids.filter(c => c.k === 'ext-root'));
    if (st.sort === 'levelize') for (let i = 1; i < kids.length; i++) kids[i].sep = kids[i].level !== kids[i - 1].level || (kids[i].k === 'group') !== (kids[i - 1].k === 'group');
    for (const c of kids) c.sorted = proc(c, c.children);
    return kids;
  };
  M.sorted = proc(null, M.roots);
  for (const e of active) e.cyc = !e.nest && e.a.scc === e.b.scc;
  // Rule violations the scanner found for this view, per edge (spec/wiki/functional-requirements/FR-042-mark-arcs-that-violate-a-rule.md).
  const cv = curView(), vmap = new Map();
  if (cv && Array.isArray(cv.violations))
    for (const x of cv.violations) for (const [f, t] of x.edges || []) {
      const k = f + '>' + t;
      let l = vmap.get(k); if (!l) vmap.set(k, l = []);
      if (!l.some(y => y.rule === x.rule)) l.push(x);
    }
  for (const e of active) e.viol = vmap.size ? vmap.get(e.f.i + '>' + e.t.i) || null : null;
  countReferences();

  const vis = M.nodes.filter(n => !n.hid && !n.ext);
  const count = f => vis.filter(f).length;
  const deps = active.filter(e => !e.f.ext).reduce((s, e) => s + e.c, 0);
  const cyc = ['group', 'module', 'package', 'file', 'type', 'member'].filter(k => cycles[k]).map(k => `${cycles[k]} ${k}`).join(', ');
  $('#stats').innerHTML = `${count(n => n.k === 'file')} files · ${count(n => LEVEL[n.k] === 3)} types · ${count(n => LEVEL[n.k] === 4)} members · ${deps} deps · ` +
    (cyc ? `<span style="color:var(--cyc)">cycles: ${cyc}</span>` : 'no cycles') + (D.generated ? ` · ${esc(D.generated)}` : '');
}

// ------------------------------------------------------------------ rendering

function computeRows() {
  for (const n of M.nodes) n.row = -1;
  rows = [];
  const walk = list => { for (const [i, n] of list.entries()) { n.row = rows.length; n.pos = i + 1; n.of = list.length; rows.push(n); if (st.expanded.has(n.key) && n.sorted.length) walk(n.sorted); } };
  walk(M.sorted);
  // Nearest visible ancestor-or-self of every node: the first collapsed node on its path, else
  // the node itself (null when that one is hidden). M.nodes lists parents before children.
  for (const n of M.nodes) {
    const p = n.anc.length > 1 ? n.anc[n.anc.length - 2] : null;
    const stop = p ? p.stop : null;
    n.stop = stop || (st.expanded.has(n.key) ? null : n);
    const r = stop || n;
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
    if (!a) map.set(id, a = { key: rf.key + '>' + rt.key, from: rf, to: rt, count: 0, edges: [], cyc: false, nest: e.nest, viol: null });
    a.count += e.c; a.edges.push(e); a.cyc = a.cyc || e.cyc;
    if (e.viol) for (const x of e.viol) { if (!a.viol) a.viol = []; if (!a.viol.includes(x)) a.viol.push(x); }
  }
  return [...map.values()];
}

let measureCtx = null;
const widths = new Map();
function textWidth(s) {
  let w = widths.get(s);
  if (w === undefined) {
    if (!measureCtx) { measureCtx = document.createElement('canvas').getContext('2d'); measureCtx.font = getComputedStyle(document.body).font; }
    widths.set(s, w = measureCtx.measureText(s).width);
  }
  return w;
}

// File icon by language: J (default, Java), K, TS, JS, D, GO
const fileLang = name => /\.kt$/.test(name) ? ' kt' : /\.[cm]?tsx?$/.test(name) ? ' ts' : /\.[cm]?jsx?$/.test(name) ? ' js' : /\.dart$/.test(name) ? ' dart' : /\.go$/.test(name) ? ' go' : '';
const icon = n => n.k === 'group'
  ? `<span class="ic k-group" style="--gc:${esc(n.color)}" aria-hidden="true"></span>`
  : `<span class="ic k-${n.k}${n.k === 'file' ? fileLang(n.n) : ''}${n.v === '-' && LEVEL[n.k] === 4 ? ' priv' : ''}" aria-hidden="true"></span>`;

function rowHTML(n) {
  const cls = ['row', 'd' + Math.min(n.depth, 7)];
  if (n.sep) cls.push('sep');
  if (n.cyc) cls.push('cyc');
  if (st.sel === n) cls.push('sel');
  if (n.group) cls.push('ing');
  if (n.k === 'group') cls.push('grp');
  if (st.query && n.n.toLowerCase().includes(st.query)) cls.push('match');
  const open = st.expanded.has(n.key), has = n.sorted.length > 0;
  const drag = curView() && (assignTarget(n) || n.k === 'group') && st.editing !== n.key ? ' draggable="true"' : '';
  const style = `top:${n.row * H}px;padding-left:${6 + n.depth * IND}px${n.group ? `;--gc:${esc(n.group.color)}` : ''}`;
  let body;
  if (n.k === 'group') {
    body = (st.editing === n.key ? `<input class="gname" value="${esc(n.n)}" spellcheck="false" aria-label="Name of the group">` : `<span class="nm">${esc(n.n)}</span>`) +
      (n.children.length ? '' : `<span class="metric" aria-hidden="true">empty — drag packages or files here</span>`) +
      `<span class="gact" aria-hidden="true"><button tabindex="-1" data-act="sub" title="Add a subgroup inside this group">+ Sub</button><button tabindex="-1" data-act="rename" title="Rename group">Rename</button><button tabindex="-1" data-act="delete" title="Delete group">Delete</button></span>`;
  } else {
    const metric = st.sort === 'loc' ? n.loc : st.sort === 'elems' ? n.elems : '';
    body = `<span class="nm${n.test ? ' test' : ''}${n.st ? ' stat' : ''}">${esc(n.n)}</span>` + (metric !== '' ? `<span class="metric" aria-hidden="true">${metric}</span>` : '');
  }
  const title = `${KIND_LABEL[n.k] || n.k}: ${n.q}${n.cyc ? ' — part of a cycle' : ''}${drag ? ' — drag onto a group to assign' : ''}`;
  return `<div class="${cls.join(' ')}" data-r="${n.row}"${drag} style="${style}" title="${esc(title)}"${rowAria(n)}>` +
    `<span class="tog${has ? '' : ' none'}" aria-hidden="true">${open ? '−' : '+'}</span>${icon(n)}${body}<span class="sr">, ${esc(rowText(n))}</span></div>`;
}

function draw() {
  if (!M) return;
  computeRows();
  keepActive();
  const W = view.clientWidth, HT = rows.length * H;
  let maxLabel = 0;
  const metric = st.sort === 'loc' || st.sort === 'elems' ? 44 : 0;
  for (const n of rows) maxLabel = Math.max(maxLabel, 6 + n.depth * IND + 19 + 22 + textWidth(n.n) + metric);
  const ax = Math.round(Math.min(Math.max(maxLabel + 36, W * 0.5), Math.max(maxLabel + 36, W - 110)));
  const width = Math.max(W, ax + 110);
  // Left (downward) arcs stay between the widest label and the anchor column (spec/wiki/quality-requirements/QR-002-arcs-never-cover-the-labels.md).
  geo = { ax, maxL: Math.max(5, ax - maxLabel - 12), maxR: Math.max(24, width - ax - 14) };
  arcs = computeArcs();
  rowArcs = new Map();
  const add = (n, i) => { let l = rowArcs.get(n); if (!l) rowArcs.set(n, l = []); l.push(i); };
  for (const a of arcs) { a.lo = Math.min(a.from.row, a.to.row); a.hi = Math.max(a.from.row, a.to.row); }
  arcs.sort((a, b) => (b.hi - b.lo) - (a.hi - a.lo)); // long arcs below short ones
  arcs.forEach((a, i) => {
    const up = a.to.row < a.from.row, err = !!a.viol && a.viol.some(x => x.severity !== 'warning');
    a.cls = a.nest ? 'nest' : a.cyc && up ? 'cyc' : up ? 'up' : err ? 'viol' : 'down';
    add(a.from, i); add(a.to, i);
  });
  svg.setAttribute('width', width);
  svg.setAttribute('height', HT);
  rowsEl.style.width = width + 'px';
  rowsEl.style.height = HT + 'px';
  if (st.selArc) st.selArc = arcs.find(x => x.key === st.selArc.key) || null;
  renderWindow(true);
  // Read by scripts/check.sh (headless smoke test).
  document.body.dataset.rows = rows.length;
  document.body.dataset.arcs = arcs.length;
  document.body.dataset.view = (curView() || { name: '' }).name;
  document.body.dataset.labels = Math.ceil(maxLabel);
}

// Only the rows around the visible part of the scroll area, and the arcs that pass through them,
// are in the DOM. Re-rendered when the visible part gets within one screen of the window's edge.
const MARKERS = `<defs>${['down', 'up', 'cyc', 'nest', 'viol'].map(c => `<marker id="m-${c}" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" markerUnits="userSpaceOnUse" orient="auto"><path d="M0,0L10,5L0,10z" style="fill:var(--${c === 'viol' ? 'up' : c})"/></marker>`).join('')}</defs>`;
function renderWindow(force) {
  if (!M || !geo) return;
  const screen = Math.max(1, Math.ceil(view.clientHeight / H));
  const first = Math.floor(view.scrollTop / H), last = first + screen;
  if (!force && (win.lo === 0 || first - win.lo >= screen) && (win.hi >= rows.length || win.hi - last >= screen)) return;
  const lo = Math.max(0, first - 2 * screen), hi = Math.min(rows.length, last + 2 * screen);
  win = { lo, hi };
  renders++;
  rowsEl.innerHTML = rows.slice(lo, hi).map(rowHTML).join('');
  const { ax, maxL, maxR } = geo;
  // Arcs that only pass through the window (both ends outside) are bundled into one path per colour
  // and width: no arrowheads (they are off-screen) and no hover. The selection's arcs stay single.
  const keep = new Set(st.selArc ? [st.selArc] : st.sel ? (rowArcs.get(st.sel) || []).map(i => arcs[i]) : []);
  const inWin = r => r >= lo && r < hi, bundles = new Map();
  let paths = '', hits = '', anchors = '';
  arcs.forEach((a, i) => {
    if (a.hi < lo || a.lo >= hi) return;
    const y1 = a.from.row * H + H / 2, y2 = a.to.row * H + H / 2, up = y2 < y1;
    const ry = Math.abs(y2 - y1) / 2, rx = Math.max(5, Math.min(ry, up ? maxR : maxL));
    const dir = up ? 1 : -1;
    const d = `M${ax + dir * 5} ${y1}A${rx.toFixed(1)} ${ry} 0 0 0 ${ax + dir * 8} ${y2}`;
    const w = (1.1 + Math.min(2.6, Math.log2(a.count) * 0.55)).toFixed(2);
    if (!inWin(a.from.row) && !inWin(a.to.row) && !keep.has(a)) {
      const k = a.cls + ' ' + (Math.round(w * 4) / 4).toFixed(2);
      bundles.set(k, (bundles.get(k) || '') + d);
      return;
    }
    paths += `<path class="arc ${a.cls}" data-a="${i}" d="${d}" stroke-width="${w}" marker-end="url(#m-${a.cls})"/>`;
    hits += `<path class="hit" data-a="${i}" d="${d}"/>`;
  });
  for (let r = lo; r < hi; r++) if (rowArcs.has(rows[r])) anchors += `<circle class="anc" data-r="${r}" cx="${ax}" cy="${r * H + H / 2}" r="4"/>`;
  let bundled = '';
  for (const [k, d] of bundles) { const [cls, w] = k.split(' '); bundled += `<path class="arc ${cls}" d="${d}" stroke-width="${w}"/>`; }
  svg.innerHTML = MARKERS + bundled + paths + anchors + hits;
  focus();
  markActive();
  const input = rowsEl.querySelector('.gname');
  if (input) { input.focus(); input.select(); }
}
const rowEl = r => r >= win.lo && r < win.hi ? rowsEl.children[r - win.lo] : null;

function focus() {
  const fa = st.hoverArc || st.selArc;
  const fn = fa ? null : (st.hover || (st.sel && st.sel.row >= 0 ? st.sel : null));
  const on = new Set(), peers = new Set();
  if (fa) { on.add(arcs.indexOf(fa)); peers.add(fa.from); peers.add(fa.to); }
  else if (fn) for (const i of rowArcs.get(fn) || []) { on.add(i); peers.add(arcs[i].from); peers.add(arcs[i].to); }
  svg.classList.toggle('focus', !!(fa || fn));
  svg.querySelectorAll('path.arc').forEach(p => p.classList.toggle('on', on.has(+p.dataset.a)));
  svg.querySelectorAll('circle.anc').forEach(c => c.classList.toggle('on', peers.has(rows[+c.dataset.r])));
  const rs = rowsEl.children;
  for (let i = 0; i < rs.length; i++) { const n = rows[win.lo + i]; rs[i].classList.toggle('peer', peers.has(n) && n !== fn); }
}

function refresh() { analyze(); draw(); showPanel(); }

// ------------------------------------------------------------------ panel

const within = (x, n) => x.anc[n.depth] === n;
const short = n => n.ext ? n.q : LEVEL[n.k] === 4 && n.parent ? n.parent.n + '.' + n.n : n.n;
const where = e => {
  const f = e.f.file;
  return f ? `${f.n}:${e.lines.slice(0, 6).join(', ')}${e.lines.length > 6 ? '…' : ''}` : '';
};
const edgeLi = e => `<li data-k="${esc(e.f.key)}"><button class="ref"><span class="kind">${esc(e.k)}</span>${esc(short(e.f))} → ${esc(short(e.t))}` +
  `${e.c > 1 ? ` <span class="cnt">×${e.c}</span>` : ''}<span class="where">${esc(where(e))}</span></button></li>`;
const origLabel = o => o.k === 'file' ? (o.path || o.n) : o.q || o.n;

function groupList(edges, side) {
  const groups = new Map();
  for (const e of edges) {
    const other = side === 'out' ? e.t : e.f;
    const r = rep(other) || other;
    let g = groups.get(r); if (!g) groups.set(r, g = { n: r, c: 0, edges: [], cyc: false });
    g.c += e.c; g.edges.push(e); g.cyc = g.cyc || e.cyc;
  }
  const list = [...groups.values()].sort((a, b) => b.c - a.c);
  if (!list.length) return '<p class="help">None.</p>';
  return list.map(g => `<details${list.length === 1 ? ' open' : ''}><summary>${icon(g.n)}<span class="nm" style="${g.cyc ? 'color:var(--cyc)' : ''}">${esc(g.n.n)}</span>${g.cyc ? '<span class="cnt">cycle</span>' : ''}<span class="cnt">${g.c}</span></summary>` +
    `<ul>${g.edges.slice(0, 300).map(edgeLi).join('')}</ul></details>`).join('');
}

function groupSelect(n) {
  const v = curView(), o = assignTarget(n);
  if (!v || !o) return '';
  const d = decide(v, o), pat = byPattern(v, d.at || o);
  const what = o === n || (n.origins && n.origins.includes(o)) ? '' : ` <span class="sub">(${esc(o.n)})</span>`;
  let how = '';
  if (d.from === 'match') how = ' <span class="sub how">by pattern</span>';
  else if (d.from === 'manual' && pat !== undefined && pat !== d.gid) {
    how = ' <span class="sub how">manual (overrides pattern)</span>';
    if (d.at === o) how += ` <button class="x" data-unmanual="${esc(o.okey)}" title="Remove the manual assignment, so the pattern applies again" aria-label="Remove the manual assignment">✕</button>`;
  }
  return `<span>Group</span><span><select aria-label="Group" data-assign="${esc(o.okey)}">${groupOptions(v, d.gid)}</select>${what}${how}</span>`;
}

