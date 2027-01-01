// ------------------------------------------------------------------ keyboard and screen reader
// spec/wiki/functional-requirements/FR-139-use-the-viewer-with-the-keyboard-and-a-screen-reader.md
//
// The tree (#rows) is one tab stop and keeps the focus itself: aria-activedescendant names the active
// row. So the focus survives that rows are redrawn and leave the DOM while scrolling (CC-007).

let renders = 0;          // part of the rows' ids: a redrawn active row is announced with its new state
let activeAt = 0;         // where the active row was, for when it is gone
let pointing = false;     // the tree gets the focus from a click, which must not scroll it
let away = false;         // the window lost the focus while the tree had it

// After computeRows(): the active row, else the closed row it is in, else the one now at its place.
function keepActive() {
  const n = st.active && M.byKey.get(st.active.key);
  st.active = n && n.rp || rows[Math.min(activeAt, rows.length - 1)] || null;
  if (st.active) activeAt = st.active.row;
}

// Marks the active row in the DOM. It has no element while it is scrolled far away.
function markActive() {
  rowsEl.querySelectorAll('.row.act').forEach(r => r.classList.remove('act'));
  const tree = { role: 'tree', tabindex: 0, 'aria-label': 'Elements and their dependencies' }; // without rows it is none
  for (const [k, v] of Object.entries(tree)) if (rows.length) rowsEl.setAttribute(k, v); else rowsEl.removeAttribute(k);
  const el = st.active && rowEl(st.active.row);
  if (el) { el.classList.add('act'); rowsEl.setAttribute('aria-activedescendant', el.id); }
  else rowsEl.removeAttribute('aria-activedescendant');
  drawPins(); showFullName();
}

function setActive(n) { st.active = n; activeAt = n.row; markActive(); }

// Makes a visible row the active one and scrolls just as far as it takes to see it, below the rows at the top.
function goTo(n) {
  const top = (n.row - pinsAbove(n)) * H, low = (n.row + 1) * H - view.clientHeight;
  if (view.scrollTop > top) view.scrollTop = top;
  else if (view.scrollTop < low) view.scrollTop = low;
  renderWindow(false);
  setActive(n);
}

const focusTree = () => rowsEl.focus({ preventScroll: true });

function treeKey(key) {
  const n = st.active, open = st.expanded.has(n.key) && n.sorted.length > 0;
  switch (key) {
    case 'ArrowDown': return goTo(rows[Math.min(n.row + 1, rows.length - 1)]);
    case 'ArrowUp': return goTo(rows[Math.max(n.row - 1, 0)]);
    case 'Home': return goTo(rows[0]);
    case 'End': return goTo(rows[rows.length - 1]);
    case 'ArrowRight':
      if (open) return goTo(n.sorted[0]);
      toggle(n); return goTo(n);
    case 'ArrowLeft':
      if (open) toggle(n);
      else if (st.part.has(n.key)) { st.part.delete(n.key); leaveDepth(); draw(); if (st.pick) showPanel(); return goTo(n); }
      return goTo(open || !n.parent ? n : n.parent);
    case 'Enter': case ' ':
      goTo(n);
      if (st.sel !== n) select(n);
  }
}
const TREE_KEYS = new Set(['ArrowDown', 'ArrowUp', 'ArrowLeft', 'ArrowRight', 'Home', 'End', 'Enter', ' ']);
rowsEl.addEventListener('keydown', ev => {
  if (ev.target !== rowsEl || !st.active || !TREE_KEYS.has(ev.key) || ev.ctrlKey || ev.altKey || ev.metaKey) return;
  ev.preventDefault();
  byKey = true;
  treeKey(ev.key);
});
rowsEl.addEventListener('mousedown', () => { pointing = true; setTimeout(() => { pointing = false; }); });
// Back in the window the tree gets its focus again: that must not scroll away from what the user reads.
window.addEventListener('blur', () => { away = document.activeElement === rowsEl; });
rowsEl.addEventListener('focus', () => {
  if (!pointing && !away && st.active) { byKey = true; goTo(st.active); }
  away = false;
  drawPins(); showFullName();
});
rowsEl.addEventListener('blur', () => { drawPins(); showFullName(); });

// What a screen reader hears of a row after its name: kind, references and state. Level, position and
// whether it is open are ARIA attributes of their own.
function rowText(n) {
  return [KIND_LABEL[n.k] || n.k, `depends on ${n.nOut}, used by ${n.nIn}`,
    ...(n.k === 'group' && !n.children.length ? ['empty'] : []), ...(st.sort === 'loc' ? [`${n.loc} lines`] : st.sort === 'elems' ? [`${n.elems} elements`] : []),
    ...(n.found ? [`${n.found} matches inside`.replace(/^(1 match)es/, '$1')] : []), ...(n.cyc ? ['part of a cycle'] : []), ...n.marks.map(m => m.text), ...(isItsGroup(n) ? ['the group of the change'] : []), ...(n.viol || ownViolations(n).length ? ['part of a rule violation'] : [])].join(', ');
}
const rowLabel = n => `${n.n}, ${rowText(n)}`;
function rowAria(n) {
  const open = n.sorted.length ? ` aria-expanded="${st.expanded.has(n.key) || st.part.has(n.key)}"` : '';
  return ` id="row-${renders}-${n.row}" role="treeitem" aria-level="${n.depth + 1}" aria-posinset="${n.pos}" aria-setsize="${n.of}"${open}` +
    ` aria-selected="${st.sel === n}" aria-description="${n.q === n.n ? '' : esc(n.q)}"`;
}

// References that leave and enter each node, as the details count them, and whether one breaks a rule.
function countReferences() {
  for (const n of M.nodes) { n.nOut = n.nIn = 0; n.viol = false; }
  for (const e of active) {
    if (e.nest && !st.nest) continue;
    const A = e.f.anc, B = e.t.anc;
    let i = 0;
    while (i < A.length && i < B.length && A[i] === B[i]) i++;
    for (let j = i; j < A.length; j++) { A[j].nOut += e.c; if (e.hits) A[j].viol = true; }
    for (let j = i; j < B.length; j++) { B[j].nIn += e.c; if (e.hits) B[j].viol = true; }
  }
}

// A short text for screen readers. The latest one wins, and the same text is read again.
let liveTimer = 0;
function announce(text) {
  $('#live').textContent = '';
  clearTimeout(liveTimer);
  liveTimer = setTimeout(() => { $('#live').textContent = text; }, 150);
}

const panelSubject = () => st.selArc ? 'arc ' + st.selArc.key : st.selCyc ? 'cycle ' + st.selCyc.key : st.sel ? 'row ' + st.sel.key : '';
function announcePanel() {
  const a = st.selArc, n = st.sel;
  announce(a ? `${frozen ? 'Selected: ' : 'Details of '}${a.from.n} depends on ${a.to.n}, ${a.count} reference${a.count === 1 ? '' : 's'}` : n ? 'Details of ' + rowLabel(n) : st.selCyc ? 'Cycle of ' + cycleName(st.selCyc) : 'Selection cleared');
}

// Renders the panel. A control in it that had the focus keeps it. When the panel shows something else,
// its heading gets the focus. Without the focus in the panel, the change is announced.
const markForm = () => { document.body.classList.toggle('forming', formOn()); document.body.classList.toggle('reviewing', reviewing()); document.body.classList.toggle('starting', startShown() && !st.pick); };
let shown = '', shownPick = null, shownOrigin = null;
function showPanel() {
  markForm();
  if (!formOn() || form.screen !== 'accept') hideStrip('accept');   // it belongs to that step
  $('#showResult').hidden = !rescanned || !drafting() || !st.pick && !formOn();
  if (formOn()) return paintForm();
  const had = pbody.contains(document.activeElement) ? document.activeElement : null;
  const id = e => e.tagName + JSON.stringify(e.dataset) + (/^(SELECT|TEXTAREA)$/.test(e.tagName) ? '' : e.textContent), was = had && id(had);
  const subject = panelSubject(), origin = st.sel && st.sel.origin;
  // In another group the row of the same package can have another key.
  const same = subject === shown || !!origin && origin === shownOrigin && st.pick === shownPick;
  shown = subject; shownPick = st.pick; shownOrigin = origin;
  if (keepsList()) { markRef(); if (!same) announcePanel(); return; }
  frozen = false;
  renderPanel();
  const back = backInOverview(!!had);
  if (!had) { if (!same) announcePanel(); return; }
  const to = same && [...pbody.querySelectorAll('button, select, summary, textarea')].find(e => id(e) === was);
  if (!to) { if (!back) focusHeading(); return; }
  const closed = to.closest('details:not([open])');
  if (closed) closed.open = true;
  to.focus();
}
function focusHeading() {
  const h = pbody.querySelector(':scope > h2') || pbody.querySelector('h2, h3');
  if (!h) return;
  h.tabIndex = -1;
  h.focus();
}

document.addEventListener('keydown', ev => {
  if (ev.key !== 'Escape') return;
  // Esc first closes the open menu. Then it clears the selection, wherever the focus is, but not while a group
  // name is edited. From the panel it leads to the tree, or to the overview if an entry there led to the details.
  hideFullName();
  if (closeMenu()) return;
  if (formOn()) { if (st.pick) setPick(null); return; }   // a form closes with its buttons only, as it can hold much
  if (pbody.parentElement.contains(document.activeElement) && rows.length && !(st.pick && st.pick.viaPanel)) focusTree();
  if (ev.target.id === 'find') clearSearch();
  setPick(null);
});

const press = (buttons, on) => document.querySelectorAll(buttons).forEach(b => {
  const is = on(b);
  b.classList.toggle('on', is);
  b.setAttribute('aria-pressed', is);
});
