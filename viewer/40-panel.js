// <option>s for all groups of a view as full paths ("Core › Domain"), optionally leaving out a subtree.
function groupOptions(v, selected, exclude) {
  return `<option value="">(none)</option>` + v.groups
    .filter(g => !exclude || !inGroup(v, g.id, exclude))
    .map(g => [groupPath(v, g), g]).sort((a, b) => a[0].localeCompare(b[0]))
    .map(([p, g]) => `<option value="${esc(g.id)}"${g.id === selected ? ' selected' : ''}>${esc(p)}</option>`).join('');
}

// The guide for first-time users shows while there is no view and until it is closed, in this browser for every
// project (spec/wiki/functional-requirements/FR-094-guide-first-time-users-in-the-viewer.md).
const GUIDE_KEY = 'depviewer:guide';
let guideClosed = false;
try { guideClosed = localStorage.getItem(GUIDE_KEY) === 'closed'; } catch (e) { /* storage unavailable */ }
let helpOpen = false;   // the help is folded until the user opens it
const guideShown = () => !guideClosed && !V.views.length;
const guideHtml = () => `<section class="guide" aria-label="First steps">
      <div class="head"><h2>First steps</h2><button data-guide="close" aria-label="Close the guide" title="Close the guide">✕</button></div>
      <ol><li><b>Read the arcs.</b> An arc connects a row with one it depends on. Grey arcs on the left point down, blue ones on the right point up. Red ones close a cycle.</li>
      <li><b>Look closer.</b> Click <b>+</b> to open a row. Click a row or an arc to see its dependencies here.</li>
      <li><b>Draw your first group.</b> Click <button data-guide="group">New group</button>, type a name and press Enter. Then drag packages, files or modules onto it. The code itself does not change.</li></ol></section>`;
function closeGuide() {
  guideClosed = true;
  try { localStorage.setItem(GUIDE_KEY, 'closed'); } catch (e) { /* storage unavailable */ }
  showPanel();
  focusHeading();   // the button is gone: keep the focus of keyboard users in the panel
}

function renderPanel() {
  if (!M) { pbody.innerHTML = ''; return; }
  if (st.selArc) {
    const a = st.selArc;
    pbody.innerHTML = `<h2>${icon(a.from)}${esc(a.from.n)}</h2><div class="sub" style="margin:2px 0 2px 22px">depends on</div><h2>${icon(a.to)}${esc(a.to.n)}</h2>` +
      `<div class="kv"><span>References</span><span>${a.count}</span>${a.cyc ? '<span>Cycle</span><span style="color:var(--cyc)">yes — the two sides depend on each other</span>' : ''}</div>` +
      (a.viol ? `<h3>Rule violations</h3><ul style="padding-left:0">${a.viol.map(x => `<li class="viol"><b>${esc(x.rule)}</b> · ${esc(x.severity || 'error')} · ${x.exact === false ? 'by name' : 'exact'}</li>`).join('')}</ul>` : '') +
      `<h3>Dependencies</h3><ul style="padding-left:0">${a.edges.slice(0, 500).map(edgeLi).join('')}</ul>`;
    return;
  }
  const n = st.sel;
  if (!n) {
    const v = curView(), guide = guideShown();
    pbody.innerHTML = `${guide ? guideHtml() : ''}<h2>Overview</h2><p class="help">Select a row or an arc to see its dependencies.</p>
      ${D.errors ? `<p class="help">The scan reported ${D.errors} compile errors; references that could not be resolved are listed under External › (unresolved).</p>` : ''}
      <details class="fold"${helpOpen ? ' open' : ''}><summary>Help</summary><div class="help"><h3>Groups &amp; views</h3>
      ${v ? `<p>You are in the view <b>${esc(v.name)}</b>. Drag packages, files or modules onto a group row (or pick a group in the details of a selected element). Assigning a package moves everything inside it; a more specific assignment wins. Drag something back onto an ungrouped row to remove it from its group.</p>
      <p>Groups can be nested: use <b>+ Sub</b> on a group row, drag one group onto another, or pick a parent in the group's details. Drag a group onto an ungrouped row to move it back to the top level.</p>
      <p>Collapse the groups to see the dependencies between them. Levelize orders them so that every group only depends on groups below it, and red arcs show where that is broken.</p>`
        : guide ? '' : `<p>Click <b>+ Group</b> to create a view with an empty group, then drag packages or files onto it. Use several views to look at the code from different angles: layers, bounded contexts, patterns…</p>`}
      <p>Views are saved in this browser. Use ⋯ › Export views to keep or share them.</p>
      <h3>How to use</h3>
      <p>Arcs connect the rows that are currently visible: collapsing a node rolls up all dependencies of its contents onto it.</p>
      <p><b>Levelize</b> orders siblings so that each one only depends on rows below it. Lines separate levels; a red bar marks elements that are part of a cycle.</p>
      <p>Hover a row or arc to highlight it, click to see the individual references with line numbers. Double-click a row (or click +/−) to expand it.</p></div></details>`;
    return;
  }
  const out = active.filter(e => within(e.f, n) && !within(e.t, n) && (!e.nest || st.nest));
  const inc = active.filter(e => within(e.t, n) && !within(e.f, n) && (!e.nest || st.nest));
  const sum = l => l.reduce((s, e) => s + e.c, 0);
  const cycWith = n.cyc ? (n.parent && n.parent !== M.free ? n.parent.sorted : M.top).filter(x => x !== n && x.scc === n.scc) : [];
  const kv = [['Kind', (KIND_LABEL[n.k] || n.k) + (n.v && VIS[n.v] && !n.ext ? ` · ${VIS[n.v]}` : '') + (n.st ? ' · static' : '')]];
  if (n.file && LEVEL[n.k] >= 2 && !n.ext) kv.push(['Location', `${n.file.path || n.file.n}${n.line > 1 ? ':' + n.line : ''}`]);
  if (n.loc) kv.push(['Lines', n.loc]);
  if (n.elems) kv.push(['Elements', n.elems]);
  if (st.sort === 'levelize' && n !== M.free) kv.push(['Level', n.level]);
  if (n.k === 'module' && !n.ext) for (const [lang, what] of provenanceOf(n.mod)) kv.push([esc(lang), what]);
  let extra = '';
  if (n.k === 'group') {
    const v = curView();
    const items = Object.entries(v.assign).filter(([, g]) => g === n.gid).map(([k]) => D.byOKey.get(k)).filter(Boolean)
      .sort((a, b) => origLabel(a).localeCompare(origLabel(b)));
    extra = `<h3>Assigned (${items.length})</h3>` + (items.length
      ? `<ul style="padding-left:0">${items.map(o => `<li class="item" data-o="${esc(o.okey)}"><button class="ref">${icon(o)}${esc(origLabel(o))}</button><button class="x" data-unassign="${esc(o.okey)}" title="Remove from group" aria-label="Remove ${esc(origLabel(o))} from the group">✕</button></li>`).join('')}</ul>`
      : `<p class="help">Nothing directly. Drag packages, files or modules onto the group row${n.children.some(c => c.k === 'group') ? ', or into one of its subgroups' : ''}.</p>`);
  }
  let gs = groupSelect(n);
  if (n.k === 'group') {
    const v = curView(), g = v.groups.find(x => x.id === n.gid);
    extra = `<div class="acts"><button data-act="sub" title="Add a subgroup inside this group">+ Sub</button><button data-act="rename">Rename</button><button data-act="delete">Delete</button></div>` + extra;
    gs = `<span>Parent</span><span><select aria-label="Parent" data-parent="${esc(n.gid)}">${groupOptions(v, g.parent || null, n.gid)}</select></span>`;
  }
  // no-ungrouped violations name the element itself (spec/wiki/functional-requirements/FR-040-show-rule-violations-in-the-viewer.md).
  const own = ownViolations(n);
  pbody.innerHTML = `<h2>${icon(n)}${esc(n.n)}${n.cyc ? '<span class="badge">cycle</span>' : ''}</h2>` +
    (n.q !== n.n ? `<div class="sub">${esc(n.q)}</div>` : '') +
    `<div class="kv">${kv.map(([k, v]) => `<span>${k}</span><span>${esc(v)}</span>`).join('')}${gs}</div>` + extra +
    (own.length ? `<h3>Rule violations</h3><ul style="padding-left:0">${own.map(x => `<li class="viol"><b>${esc(x.rule)}</b> · ${esc(x.severity || 'error')} · in no group</li>`).join('')}</ul>` : '') +
    (cycWith.length ? `<h3 style="color:var(--cyc)">In a cycle with</h3><ul style="padding-left:0">${cycWith.map(x => `<li data-k="${esc(x.key)}"><button class="ref">${icon(x)}${esc(x.n)}</button></li>`).join('')}</ul>` : '') +
    `<h3>Depends on (${sum(out)})</h3>${groupList(out, 'out')}` +
    `<h3>Used by (${sum(inc)})</h3>${groupList(inc, 'in')}`;
}

function ownViolations(n) {
  const v = curView();
  if (!v || !Array.isArray(v.violations)) return [];
  const okeys = (n.origins || [n]).map(o => o.okey).filter(Boolean);
  return v.violations.filter(x => Array.isArray(x.keys) && x.keys.some(k => okeys.includes(k)));
}

// ------------------------------------------------------------------ interaction

const nodeAt = el => { const r = el.closest && el.closest('.row, .pin'); return r ? rows[+r.dataset.r] : null; };

function reveal(n, select = true) {
  if (n.hid) {
    if (n.test) { st.tests = true; $('#optTests').checked = true; }
    if (n.ext) { st.ext = true; $('#optExt').checked = true; }
    analyze();
  }
  for (const a of n.anc.slice(0, -1)) st.expanded.add(a.key);
  if (select) { st.sel = n; st.selArc = null; }
  draw(); showPanel();
  if (n.row < 0) return;   // still hidden, e.g. by Only groups
  setActive(n);
  const y = n.row * H;
  if (y < view.scrollTop + pinsAbove(n) * H || y > view.scrollTop + view.clientHeight - H) { view.scrollTop = y - view.clientHeight / 2; renderWindow(false); }
}

function toggle(n) {
  if (!n.sorted.length) return;
  st.expanded.has(n.key) ? st.expanded.delete(n.key) : st.expanded.add(n.key);
  press('#levels button', () => false);
  draw();
  if (st.sel) showPanel();
}

function select(n) {
  st.sel = st.sel === n ? null : n; st.selArc = null;
  setActive(n);
  markSelected();
  focus(); showPanel();
}

function markSelected() {
  rowsEl.querySelectorAll('.row').forEach(r => {
    const is = rows[+r.dataset.r] === st.sel;
    r.classList.toggle('sel', is);
    r.setAttribute('aria-selected', is);
  });
}

// Edits the name of a group in its row. Enter and Esc lead back to the tree.
function editName(n) {
  for (const a of n.anc.slice(0, -1)) st.expanded.add(a.key);
  draw();
  goTo(n);
  st.editing = n.key;
  draw();
}
function commitEdit(input, save) {
  const n = M.byKey.get(st.editing);
  st.editing = null;
  if (save && n) renameGroup(n.gid, input.value);
  build(); refresh();
}

function groupAction(act, n) {
  if (act === 'rename') editName(n);
  else if (act === 'delete') deleteGroup(n.gid);
  else if (act === 'sub') addGroup(n.gid);
}
rowsEl.addEventListener('click', ev => {
  if (ev.target.classList.contains('gname')) return;
  const n = nodeAt(ev.target); if (!n) return;
  const act = ev.target.dataset && ev.target.dataset.act;
  if (act) return groupAction(act, n);
  if (ev.target.classList.contains('tog')) { setActive(n); return toggle(n); }
  select(n);
});
rowsEl.addEventListener('dblclick', ev => {
  const n = nodeAt(ev.target);
  if (!n || ev.target.classList.contains('tog') || ev.target.closest('.gact') || ev.target.classList.contains('gname')) return;
  if (n.k === 'group' && ev.target.classList.contains('nm')) { editName(n); return; }
  toggle(n);
});
rowsEl.addEventListener('keydown', ev => {
  if (!ev.target.classList.contains('gname')) return;
  if (ev.key === 'Enter' || ev.key === 'Escape') { commitEdit(ev.target, ev.key === 'Enter'); focusTree(); }
  ev.stopPropagation();
});
rowsEl.addEventListener('focusout', ev => { if (ev.target.classList.contains('gname') && st.editing) commitEdit(ev.target, true); });
let mouseAt = '';   // scrolling under a resting mouse also sends mousemove
rowsEl.addEventListener('mousemove', ev => {
  const n = nodeAt(ev.target), at = ev.screenX + ',' + ev.screenY;
  if (at !== mouseAt) { mouseAt = at; if (byKey) { byKey = false; showFullName(); } }
  if (n !== st.hover) { st.hover = n; focus(); showFullName(); }
});
rowsEl.addEventListener('mouseleave', () => { st.hover = null; focus(); showFullName(); });

// Drag & drop: elements onto a group assign them; a group onto another group nests it.
// Dropping onto an ungrouped row ungroups the element / moves the group to the top level.
let dragKey = null, dragGroup = null, dropRow = null;
const setDrop = el => { if (dropRow === el) return; if (dropRow) dropRow.classList.remove('drop'); dropRow = el; if (el) el.classList.add('drop'); };
const endDrag = () => { dragKey = dragGroup = null; setDrop(null); document.body.classList.remove('dragging'); };
rowsEl.addEventListener('dragstart', ev => {
  const n = nodeAt(ev.target);
  if (!curView() || !n) { ev.preventDefault(); return; }
  if (n.k === 'group') { dragGroup = n.gid; ev.dataTransfer.setData('text/plain', n.n); }
  else {
    const o = assignTarget(n);
    if (!o) { ev.preventDefault(); return; }
    dragKey = o.okey;
    ev.dataTransfer.setData('text/plain', origLabel(o));
  }
  ev.dataTransfer.effectAllowed = 'move';
  document.body.classList.add('dragging');
});
// The rows that stay visible at the top take a drop as the rows they copy.
for (const el of [rowsEl, pinsEl]) el.addEventListener('dragover', ev => {
  if (!dragKey && !dragGroup) return;
  const n = nodeAt(ev.target);
  const target = n && n.group;
  if (dragGroup && target && inGroup(curView(), target.gid, dragGroup)) { setDrop(null); return; } // into itself: not allowed
  ev.preventDefault();
  setDrop(!target ? null : el === pinsEl ? pinsEl.querySelector('.pin.group') : rowEl(target.row));
  ev.dataTransfer.dropEffect = 'move';
});
for (const el of [rowsEl, pinsEl]) el.addEventListener('drop', ev => {
  if (!dragKey && !dragGroup) return;
  ev.preventDefault(); ev.stopPropagation();
  const n = nodeAt(ev.target), key = dragKey, gid = dragGroup;
  endDrag();
  if (!n) return;
  const target = n.group ? n.group.gid : null;
  if (gid) moveGroup(gid, target);
  else assign(key, target);
});
rowsEl.addEventListener('dragend', endDrag);

svg.addEventListener('mouseover', ev => {
  const t = ev.target;
  if (!t.classList.contains('hit')) return;
  const a = st.hoverArc = arcs[+t.dataset.a];
  if (!t.firstChild) { // tooltip created on first hover: one element less per arc in the DOM
    const title = document.createElementNS('http://www.w3.org/2000/svg', 'title');
    title.textContent = `${a.from.n} → ${a.to.n} (${a.count})`;
    t.appendChild(title);
  }
  focus();
});
svg.addEventListener('mouseout', ev => { if (ev.target.classList.contains('hit')) { st.hoverArc = null; focus(); } });
svg.addEventListener('click', ev => {
  if (!ev.target.classList.contains('hit')) return;
  const a = arcs[+ev.target.dataset.a];
  st.selArc = st.selArc === a ? null : a; st.sel = null;
  markSelected();
  focus(); showPanel();
});

pbody.addEventListener('click', ev => {
  const g = ev.target.closest('[data-guide]');
  if (g) { if (g.dataset.guide === 'group') addGroup(); else closeGuide(); return; }
  const act = ev.target.closest('[data-act]');
  if (act) { groupAction(act.dataset.act, st.sel); return; }
  const x = ev.target.closest('[data-unassign]');
  if (x) { assign(x.dataset.unassign, null); return; }
  const u = ev.target.closest('[data-unmanual]');
  if (u) { unassignManual(u.dataset.unmanual); return; }
  const li = ev.target.closest('li'); if (!li) return;
  let n = null;
  if (li.dataset.k) n = M.byKey.get(li.dataset.k);
  else if (li.dataset.o) { const o = D.byOKey.get(li.dataset.o); n = o && findDisplay(o); }
  if (n) reveal(n);
});
pbody.addEventListener('toggle', ev => { if (ev.target.classList.contains('fold')) helpOpen = ev.target.open; }, true);
pbody.addEventListener('change', ev => {
  if (ev.target.dataset.assign) assign(ev.target.dataset.assign, ev.target.value || null);
  else if (ev.target.dataset.parent) moveGroup(ev.target.dataset.parent, ev.target.value || null);
});

$('#sort').addEventListener('click', ev => {
  const b = ev.target.closest('button'); if (!b || !M) return;
  st.sort = b.dataset.v;
  press('#sort button', x => x === b);
  refresh();
});
$('#levels').addEventListener('click', ev => {
  const b = ev.target.closest('button'); if (!b || !M) return;
  expandTo(+b.dataset.v); draw(); showPanel();
});
const opt = (id, key, rebuild) => $(id).addEventListener('change', ev => {
  st[key] = ev.target.checked;
  if (!M) return;
  if (rebuild) build();
  analyze();
  if (st.sel && (st.sel.hid || st.sel.gen !== gen)) st.sel = null;
  st.selArc = null; draw(); showPanel();
});
opt('#optTests', 'tests'); opt('#optExt', 'ext'); opt('#optNest', 'nest'); opt('#optOnly', 'only', true);

$('#viewSel').addEventListener('change', ev => D && switchView(ev.target.value));
$('#addGroup').addEventListener('click', () => addGroup());
$('#viewMenu').addEventListener('click', ev => {
  const b = ev.target.closest('button[data-m]'); if (!b || !D) return;
  $('#viewMenu').open = false;
  const v = curView();
  switch (b.dataset.m) {
    case 'new': { const name = prompt('Name of the new view:', 'View ' + (V.views.length + 1)); if (name) newView(name.trim() || 'View'); break; }
    case 'dup': {
      if (!v) return alert('Select a view first.');
      const c = JSON.parse(JSON.stringify(v)); c.id = uid(); c.name = v.name + ' (copy)';
      V.views.push(c); switchView(c.id); break;
    }
    case 'rename': {
      if (!v) return alert('Select a view first.');
      const name = prompt('Rename view:', v.name);
      if (name && name.trim()) { v.name = name.trim(); saveViews(); renderViewSel(); }
      break;
    }
    case 'delete':
      if (!v) return alert('Select a view first.');
      if (confirm(`Delete view "${v.name}" with ${v.groups.length} group(s)?`)) { V.views = V.views.filter(x => x !== v); if (!EMBEDDED_VIEWS && !V.views.length) V = { views: [], current: null }; switchView(null); }
      break;
    case 'export': {
      // Resolved pattern assignments and violations are the scanner's, not part of the file
      // (spec/wiki/functional-requirements/FR-043-keep-rules-and-patterns-on-export.md).
      const blob = new Blob([JSON.stringify(exportFile(), null, 2)], { type: 'application/json' });
      const a = document.createElement('a');
      a.href = URL.createObjectURL(blob);
      a.download = D.title.replace(/[^\w.-]+/g, '_') + '-views.json';
      document.body.appendChild(a); a.click(); a.remove();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
      break;
    }
    case 'import': $('#viewFile').click(); break;
  }
});
document.addEventListener('click', ev => { const m = $('#viewMenu'); if (m.open && !m.contains(ev.target)) m.open = false; });
$('#viewFile').addEventListener('change', ev => {
  const f = ev.target.files[0]; if (!f) return;
  const r = new FileReader();
  r.onload = () => {
    try {
      const data = JSON.parse(r.result);
      const views = Array.isArray(data) ? data : data.views;
      if (!Array.isArray(views)) throw new Error('no "views" array');
      if (data.version != null && data.version !== 1) throw new Error(`version ${data.version} is not supported`);
      for (const v of views) {
        v.groups = v.groups || []; v.assign = v.assign || {}; v.matched = v.matched || {};
        migrateAndroid(v);
        V.views = V.views.filter(x => x.id !== v.id).concat(v);
      }
      // Without an embedded file the last imported one's other fields count, so that an export keeps them and
      // brings none back that the file no longer has (FR-026).
      if (!EMBEDDED_VIEWS) V = Object.assign({}, Array.isArray(data) ? null : data, { views: V.views, current: V.current });
      if (views.length) switchView(views[0].id); else saveViews();
    } catch (e) { alert('Could not import ' + f.name + ': ' + e.message); }
    ev.target.value = '';
  };
  r.readAsText(f);
});

// The elements whose name contains the query, in the order of the tree.
function matches() {
  const hits = [];
  const walk = l => l.forEach(n => { if (isMatch(n)) hits.push(n); walk(n.sorted); });
  if (M && st.query) walk(M.sorted);
  return hits;
}
$('#find').addEventListener('input', ev => {
  st.query = ev.target.value.trim().toLowerCase(); st.findPos = -1;
  rowsEl.querySelectorAll('.row').forEach(r => r.classList.toggle('match', isMatch(rows[+r.dataset.r])));
  const n = matches().length;
  if (st.query) announce(`${n || 'No'} match${n === 1 ? '' : 'es'}`); // Esc empties the field and has its own text
});
$('#find').addEventListener('keydown', ev => {
  if (ev.key !== 'Enter' || !st.query || !M) return;
  const hits = matches();
  if (!hits.length) return;
  st.findPos = (st.findPos + (ev.shiftKey ? -1 : 1) + hits.length) % hits.length;
  const n = hits[st.findPos];
  reveal(n);
  announce(`Match ${st.findPos + 1} of ${hits.length}: ${rowLabel(n)}`);
});

function readFile(f) {
  const r = new FileReader();
  r.onload = () => { try { load(JSON.parse(r.result)); } catch (e) { alert('Could not read ' + f.name + ': ' + e.message); } };
  r.readAsText(f);
}
const isFileDrag = ev => ev.dataTransfer && [...ev.dataTransfer.types].includes('Files');
$('#openFile').addEventListener('click', () => $('#file').click());
$('#file').addEventListener('change', ev => ev.target.files[0] && readFile(ev.target.files[0]));
window.addEventListener('dragover', ev => { if (isFileDrag(ev)) { ev.preventDefault(); document.body.classList.add('drag'); } });
window.addEventListener('dragleave', () => document.body.classList.remove('drag'));
window.addEventListener('drop', ev => {
  if (!isFileDrag(ev)) return;
  ev.preventDefault(); document.body.classList.remove('drag');
  const f = ev.dataTransfer.files[0]; if (f) readFile(f);
});

let raf = 0, lastW = 0;
new ResizeObserver(() => { if (view.clientWidth === lastW) return renderWindow(false); lastW = view.clientWidth; cancelAnimationFrame(raf); raf = requestAnimationFrame(draw); }).observe(view);
view.addEventListener('scroll', () => { renderWindow(false); drawPins(); }, { passive: true });

// ?bench: click through the expensive actions once and publish their times in ms, including
// style and layout (read by scripts/check.sh, spec/wiki/crosscutting-concepts/CC-007-virtualised-rendering-of-rows-and-arcs.md).
function bench() {
  const time = f => { const t0 = performance.now(); f(); void view.scrollHeight; rowsEl.getBoundingClientRect(); return Math.round(performance.now() - t0); };
  const click = s => () => $(s).click();
  const r = {};
  r.load = time(() => {}); // the initial render's pending style and layout, so it is not counted as Files
  r.files = time(click('#levels button[data-v="2"]'));
  r.types = time(click('#levels button[data-v="3"]'));
  r.members = time(click('#levels button[data-v="4"]'));
  r.sort = time(click('#sort button[data-v="alpha"]'));
  r.levelize = time(click('#sort button[data-v="levelize"]'));
  r.hover = time(() => { st.hover = rows[Math.floor(rows.length / 2)]; focus(); });
  r.scroll = time(() => { view.scrollTop = view.scrollHeight / 2; view.dispatchEvent(new Event('scroll')); });
  r.domRows = rowsEl.children.length;
  r.domArcs = svg.querySelectorAll('path.arc').length;
  document.body.dataset.bench = JSON.stringify(r);
}

const param = new URLSearchParams(location.search).get('data');
if (EMBEDDED) { load(EMBEDDED); if (new URLSearchParams(location.search).has('bench')) bench(); }
else if (param) fetch(param).then(r => r.json()).then(load).catch(e => { $('#empty').hidden = false; alert('Could not load ' + param + ': ' + e.message); });
else { $('#empty').hidden = false; renderViewSel(); showPanel(); }
})();
