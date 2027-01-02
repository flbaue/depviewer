// ------------------------------------------------------------------ selection
// spec/wiki/functional-requirements/FR-135-isolate-the-arcs-of-a-selection.md
//
// `st.pick` is what the user selected: a row { row: key, o: original element } or an arc { arc: key, place }
// or a cycle { cycle: key }. It survives a change of depth. Every drawing finds the visible row `st.sel` or arc `st.selArc` that stands for
// it, or none, and leaves out the arcs that do not belong to it. With `fade` they stay and fade.

const rowPick = (n, viaPanel = false) => ({ row: n.key, o: n.origin || (n.okey ? n : null), viaPanel });
// A place is the pair of files of a reference, or of a file and an external package (DT-027).
const placeOf = e => (e.f.unit || e.f).i + '>' + (e.t.unit || e.t).i;
const unitOrd = n => (n.unitRow || n).ord;
const inTreeOrder = (a, b) => unitOrd(a.f) - unitOrd(b.f) || unitOrd(a.t) - unitOrd(b.t);
const firstEdge = l => l.reduce((m, e) => inTreeOrder(e, m) < 0 ? e : m);
const hitsOr = l => { const h = l.filter(e => e.hits), a = h.length ? h : l.filter(e => e.acc); return a.length ? a : l; };
const arcPick = (a, viaPanel = false) => ({ arc: a.key, place: placeOf(firstEdge(hitsOr(a.edges))), refs: new Set(a.edges), viaPanel });

// Does an arc enter or leave a row? Arcs between two rows inside an open row do not belong to it.
const belongs = (a, n) => within(a.from, n) !== within(a.to, n);
function arcsOf(n) {
  if (!st.expanded.has(n.key) && !st.part.has(n.key)) return rowArcs.get(n) || [];
  const list = [];
  arcs.forEach((a, i) => { if (belongs(a, n)) list.push(i); });
  return list;
}

const faded = () => !!st.pick && !!st.pick.fade && !!(st.selArc || st.sel) && formOn();

// After computeRows() and computeArcs(): what stands for the selection, and the arcs that show with it.
function isolate() {
  const p = st.pick;
  st.sel = st.selArc = st.selCyc = null;
  if (p && p.cycle) {
    st.selCyc = M.cycles.find(c => c.key === p.cycle) || null;
    if (!st.selCyc) st.pick = null;
  } else if (p && p.arc) {
    const hit = a => a.edges.some(e => (e.hits || e.acc) && placeOf(e) === p.place);   // rather the arc that breaks a rule
    // Two arcs of one file have the same place if a type of it is in another group: the one with its references counts.
    const same = a => a.edges.some(e => p.refs.has(e) && placeOf(e) === p.place);
    st.selArc = allArcs.find(a => a.key === p.arc) || allArcs.filter(a => a.edges.some(e => placeOf(e) === p.place))
      .sort((a, b) => same(b) - same(a) || hit(b) - hit(a) || b.from.depth + b.to.depth - a.from.depth - a.to.depth || a.from.row - b.from.row || a.to.row - b.to.row)[0] || null;   // the most specific one
  } else if (p) {
    const n = M.byKey.get(p.row) || (p.o && findDisplay(p.o));
    if (n) { p.row = n.key; st.sel = n.rp; } else st.pick = null;   // a deleted group
  }
  arcs = faded() ? allArcs : st.selArc ? [st.selArc] : st.selCyc ? cycleArcs(st.selCyc).list : st.sel ? allArcs.filter(a => belongs(a, st.sel)) : allArcs;
  if (!arcs.includes(st.hoverArc)) st.hoverArc = null;
  rowArcs = new Map();
  const add = (n, i) => { let l = rowArcs.get(n); if (!l) rowArcs.set(n, l = []); l.push(i); };
  arcs.forEach((a, i) => { add(a.from, i); add(a.to, i); });
}
const hiddenText = () => { const n = allArcs.length - arcs.length; return `${n || 'No'} arc${n === 1 ? ' is' : n ? 's are' : ' is'} hidden.`; };

// Selects something (null: nothing) without a change to the rows.
function setPick(pick) {
  const relabel = st.pick && st.pick.removed;
  st.pick = pick;
  if (pick) entry = null;
  if (!M || !geo) return;
  if (relabel) findLabels();
  isolate();
  renderArcs(); markSelected(); drawEnd(); showPanel();
}

function markSelected() {
  rowsEl.querySelectorAll('.row').forEach(r => {
    const is = !!st.sel && rows[+r.dataset.r] === st.sel;
    r.classList.toggle('sel', is);
    r.setAttribute('aria-selected', is);
  });
}

// The two rows a selection connects: those of the arc, or the first and the last of the cycle.
function ends() {
  if (!st.selCyc) return st.selArc;
  const l = st.selCyc.members.map(rep).filter(Boolean).sort((a, b) => a.row - b.row);
  return l.length ? { from: l[0], to: l[l.length - 1] } : null;
}

// Scrolls so that both ends of the selected arc show. If they do not fit, the row where it starts does.
function showEnds() {
  const a = ends();
  if (!a) return;
  const [first, last] = a.from.row < a.to.row ? [a.from, a.to] : [a.to, a.from];
  const top = (first.row - pinsAbove(first)) * H, end = (last.row + 1) * H - view.clientHeight;
  if (end <= top) view.scrollTop = Math.max(end, Math.min(top, view.scrollTop));
  else view.scrollTop = a.from === first ? top : end;
  renderWindow(false);
  setActive(a.from);
}

// The button at the edge names an end of the selected arc that is out of sight, and leads to it.
const endEl = $('#otherEnd');
let endRow = null;
function drawEnd() {
  const a = ends(), top = pinsEl.children.length * H, y = n => n.row * H - view.scrollTop;
  const seen = n => y(n) >= top - 1 && y(n) + H <= view.clientHeight + 1;
  endRow = !a ? null : !seen(a.to) ? a.to : !seen(a.from) ? a.from : null;
  endEl.hidden = !endRow;
  if (!endRow) return;
  const up = y(endRow) < top;
  endEl.textContent = (up ? '↑ ' : '↓ ') + endRow.n;
  endEl.title = st.selCyc ? endRow.n : `${endRow === a.to ? 'Where the dependency leads' : 'Where the dependency starts'}: ${endRow.n}`;
  endEl.style.cssText = up ? `top:${view.offsetTop + top + 6}px` : 'bottom:8px';
}
endEl.addEventListener('click', () => { if (endRow) goTo(endRow); });

// An entry under "References" opens both ends and selects the arc between them. The panel keeps the list the
// entry is in until something else is selected or the groups change.
let frozen = false, panelRow = null, panelPick = null;   // the row whose details the panel shows, also while an arc from its list is selected
function followRef(i) {
  const e = D.edges[i];
  openTo(e.f); openTo(e.t);
  st.pick = { arc: e.f.key + '>' + e.t.key, place: placeOf(e), refs: new Set([e]), ref: i, gen, viaPanel: !!st.pick && st.pick.viaPanel };
  frozen = true;
  draw(); showEnds(); showPanel();
}
const keepsList = () => frozen && !!st.pick && st.pick.ref != null && st.pick.gen === gen && !!st.selArc;
function markRef() {
  pbody.querySelectorAll('li[data-e]').forEach(li => {
    const b = li.querySelector('.ref');
    if (+li.dataset.e === st.pick.ref) b.setAttribute('aria-current', 'true'); else b.removeAttribute('aria-current');
  });
  const h = $('#hiddenArcs');
  if (h) h.textContent = hiddenText();
}
