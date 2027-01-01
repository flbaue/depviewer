// <option>s for all groups of a view as full paths ("Core › Domain"), optionally leaving out a subtree.
function groupOptions(v, selected, exclude, none = '(none)') {
  return `<option value="">${none}</option>` + v.groups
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
const guideShown = () => !startShown() && !guideClosed && !V.views.length;
const guideHtml = () => `<section class="guide" aria-label="First steps">
      <div class="head"><h2>First steps</h2><button data-guide="close" aria-label="Close the guide" title="Close the guide">✕</button></div>
      <ol><li><b>Read the arcs.</b> An arc connects a row with one it depends on. Grey arcs on the left point down, blue ones on the right point up. Red ones close a cycle.</li>
      <li><b>Look closer.</b> Click <b>+</b> to open a row. Click a row or an arc to see its dependencies here.</li>
      <li>${drafting() ? '<b>Draw your first group.</b> Click <button data-guide="group">New group</button>, type a name and press Enter. Then drag packages, files, types or modules onto it. The code itself does not change.'
    : '<b>Set the architecture.</b> This file only shows the code. To group it and make rules, run this in your project:<pre>depviewer edit</pre>'}</li></ol></section>`;
// What a viewer file cannot do, and what the groups are for.
const readOnlyHtml = v => drafting() || guideShown() ? '' : `<p class="help" id="readOnly">${EDIT ? 'This is another model, so nothing here can be changed. A reload leads back to your project.'
  : `This file only shows the ${v ? 'architecture' : 'code'}. To ${v ? 'change groups and rules' : 'group it and make rules'}, run <code>depviewer edit</code> in the project.`}</p>`;
const groupsHelp = v => !drafting() ? `<p>A group holds code that belongs together, such as a layer. ${v ? `You are in the view <b>${esc(v.name)}</b>.` : 'A view has groups of its own.'} Collapse the groups to see the dependencies between them. The list of views at the top leads to the others and to the physical structure.</p>`
  : `${v ? `<p>You are in the view <b>${esc(v.name)}</b>. Drag packages, files, types or modules onto a group row (or pick a group in the details of a selected element). Assigning a package moves everything inside it; a more specific assignment wins. Drag something back onto an ungrouped row to remove it from its group.</p>
      <p>Groups can be nested: use <b>+ Sub</b> on a group row, drag one group onto another, or pick a parent in the group's details. Drag a group onto an ungrouped row to move it back to the top level.</p>
      <p>Collapse the groups to see the dependencies between them. Levelize orders them so that every group only depends on groups below it, and red arcs show where that is broken.</p>`
    : guideShown() ? '' : `<p>Click <b>New group</b> to create a view with an empty group, then drag packages, files or types onto it. Use several views to look at the code from different angles: layers, bounded contexts, patterns…</p>`}
      <p>Changes go to a draft that lasts until depviewer edit ends. Only Save writes them to the architecture file.</p>`;
function closeGuide() {
  guideClosed = true;
  try { localStorage.setItem(GUIDE_KEY, 'closed'); } catch (e) { /* storage unavailable */ }
  showPanel();
  focusHeading();   // the button is gone: keep the focus of keyboard users in the panel
}

function rulesHtml(b, title = 'Rule violations', cls = 'viol') {
  const l = b ? [...b.errors, ...b.warnings] : [];
  return l.length ? `<h3>${title}</h3><ul style="padding-left:0">${l.map(x => `<li class="${cls}"><b>${esc(x.rule)}</b> · ${esc(x.severity)} · ${x.exact ? 'exact' : 'by name'}</li>`).join('')}</ul>` : '';
}

function renderPanel() {
  $('#addGroup').classList.toggle('cta', !!M && guideShown());
  if (!M) { pbody.innerHTML = ''; return; }
  const v = curView(), may = drafting();
  const nav = `<div class="nav"><button data-nav="overview" title="Show all arcs again (Esc)">Overview</button><span id="hiddenArcs">${hiddenText()}</span>${stepHtml()}</div>`;
  if (st.selArc) {
    const a = st.selArc;
    pbody.innerHTML = nav + `<h2>${icon(a.from)}${esc(a.from.n)}</h2><div class="sub" style="margin:2px 0 2px 22px">depends on</div><h2>${icon(a.to)}${esc(a.to.n)}</h2>` +
      `<div class="kv"><span>References</span><span>${a.count}</span>${a.cyc ? `<span>Cycle</span><span class="${inRules() ? '' : 'red'}">yes — the two sides depend on each other</span>` : ''}</div>` +
      arcRuleHtml(a) + rulesHtml(a.broken) + rulesHtml(a.accepted, 'Accepted in the baseline', 'accepted') +
      `<h3>Dependencies</h3><ul style="padding-left:0">${a.edges.slice(0, 500).map(edgeLi).join('')}</ul>`;
    return;
  }
  if (st.selCyc) { pbody.innerHTML = nav + cycleHtml(st.selCyc); return; }
  const n = panelRow = st.sel;
  panelPick = st.pick;
  if (!n) {
    if (startShown() || nextShown(v)) { pbody.innerHTML = rescanHtml() + (v ? nextHtml(v) : startHtml() + noBaselineHtml()) + scanHtml(); return; }
    pbody.innerHTML = `${rescanHtml()}${drafting() && !v ? noBaselineHtml() : ''}${guideShown() ? guideHtml() : ''}${v ? rulesPanel(v) : '<h2>Overview</h2>' + cyclesHtml()}<p id="stats" class="help">${M.stats}</p>${readOnlyHtml(v)}<p class="help">Select a row or an arc to see its dependencies.</p>
      <details class="fold"${helpOpen ? ' open' : ''}><summary>Help</summary><div class="help"><h3>Groups &amp; views</h3>
      ${groupsHelp(v)}
      <h3>How to use</h3>
      <p>Arcs connect the rows that are currently visible: collapsing a node rolls up all dependencies of its contents onto it.</p>
      <p><b>Levelize</b> orders siblings so that each one only depends on rows below it. Lines separate levels; in the focus Cycles, a red bar marks elements that are part of a cycle.</p>
      <p>Hover a row or arc to highlight it, click to see the individual references with line numbers. Double-click a row (or click +/−) to expand it.</p></div></details>${scanHtml()}`;
    return;
  }
  const out = active.filter(e => within(e.f, n) && !within(e.t, n) && (!e.nest || st.nest));
  const inc = active.filter(e => within(e.t, n) && !within(e.f, n) && (!e.nest || st.nest));
  const sum = l => l.reduce((s, e) => s + e.c, 0);
  const cycWith = n.cyc ? (n.parent && n.parent !== M.free ? n.parent.sorted : M.top).filter(x => x !== n && x.scc === n.scc) : [];
  const kv = [['Kind', (KIND_LABEL[n.k] || n.k) + (n.v && VIS[n.v] && !n.ext ? ` · ${VIS[n.v]}` : '') + (n.st ? ' · static' : '')]];
  const file = !n.ext && LEVEL[n.k] >= 2 && fileOf(n);
  if (file) kv.push(['Location', `${file.path || file.n}${n.line > 1 ? ':' + n.line : ''}`]);
  if (n.loc) kv.push(['Lines', n.loc]);
  if (n.elems) kv.push(['Elements', n.elems]);
  if (byLevel(n) && n !== M.free) kv.push(['Level', n.level]);
  if (n.k === 'module' && !n.ext) for (const [lang, what] of provenanceOf(n.mod)) kv.push([esc(lang), what]);
  let extra = '';
  if (n.k === 'group') {
    const v = curView();
    const items = Object.entries(v.assign).filter(([, g]) => g === n.gid).map(([k]) => D.byOKey.get(k)).filter(Boolean)
      .sort((a, b) => origLabel(a).localeCompare(origLabel(b)));
    extra = !may && !items.length ? '' : `<h3>Assigned (${items.length})</h3>` + (items.length
      ? `<ul style="padding-left:0">${items.map(o => `<li class="item" data-o="${esc(o.okey)}"><button class="ref">${icon(o)}${esc(origLabel(o))}</button>${may ? `<button class="x" data-unassign="${esc(o.okey)}" title="Remove from group" aria-label="Remove ${esc(origLabel(o))} from the group">✕</button>` : ''}</li>`).join('')}</ul>`
      : !n.children.length ? '<p class="help">This group is empty. Drag code onto its row, or add it here.</p>' : `<p class="help">Nothing directly. Drag packages, files, types or modules onto the group row${n.children.some(c => c.k === 'group') ? ', or into one of its subgroups' : ''}.</p>`);
  }
  let gs = groupSelect(n);
  if (n.k === 'group') {
    const v = curView(), g = v.groups.find(x => x.id === n.gid);
    extra = (!may ? '' : `<div class="acts"><button data-act="sub" title="Add a subgroup inside this group">+ Sub</button><button data-act="rename">Rename</button><button data-act="delete">Delete</button></div>`) + groupRulesHtml(v, g) + extra;
    const up = v.groups.find(x => x.id === g.parent);
    gs = !may ? up ? `<span>Parent</span><span>${esc(groupPath(v, up))}</span>` : '' : `<span>Parent</span><span><select aria-label="Parent" data-parent="${esc(n.gid)}">${groupOptions(v, g.parent || null, n.gid)}</select></span>`;
    extra += (may ? freeCodeHtml(v, n) : '') + patternsHtml(g);
  }
  // no-ungrouped violations name the element itself (spec/wiki/functional-requirements/FR-040-show-rule-violations-in-the-viewer.md).
  const own = ownViolations(n);
  pbody.innerHTML = nav + `<h2>${icon(n)}${esc(n.n)}${n.cyc ? `<span class="badge${inRules() ? ' quiet' : ''}">cycle</span>` : ''}</h2>` +
    (n.q !== n.n ? `<div class="sub">${esc(n.q)}</div>` : '') +
    `<div class="kv">${kv.map(([k, v]) => `<span>${k}</span><span>${esc(v)}</span>`).join('')}${gs}</div>` + effectHtml() + extra +
    (own.length ? `<h3>Rule violations</h3><ul style="padding-left:0">${own.map(x => `<li class="${x.baselined ? 'accepted' : 'viol'}"><b>${esc(x.rule)}</b> · ${esc(x.severity || 'error')} · in no group${x.baselined ? ' · accepted in the baseline' : ''}</li>`).join('')}</ul>` : '') +
    (cycWith.length ? `<h3 class="${inRules() ? '' : 'red'}">In a cycle with</h3><ul style="padding-left:0">${cycWith.map(x => `<li data-k="${esc(x.key)}"><button class="ref">${icon(x)}${esc(x.n)}</button></li>`).join('')}</ul>` : '') +
    `<h3>Depends on (${sum(out)})</h3>${groupList(out, 'out', n.k === 'group')}` +
    `<h3>Used by (${sum(inc)})</h3>${groupList(inc, 'in', n.k === 'group')}`;
}

function ownViolations(n) {
  if (!inRules()) return [];
  const okeys = (n.origins || [n]).map(o => o.okey).filter(Boolean);
  return foundOf(curView()).filter(x => Array.isArray(x.keys) && x.keys.some(k => okeys.includes(k)));
}

// ------------------------------------------------------------------ interaction

const nodeAt = el => { const r = el.closest && el.closest('.row, .pin'); return r ? rows[+r.dataset.r] : null; };

function reveal(n, viaPanel = false) {
  if (n.hid) { showHidden(n); analyze(); }
  openTo(n);
  st.pick = { ...rowPick(n, viaPanel), fade: viaPanel && choosing() };
  draw(); showPanel();
  if (n.row < 0) return;   // still hidden, e.g. by Only groups
  setActive(n);
  const y = n.row * H;
  if (y < view.scrollTop + pinsAbove(n) * H || y > view.scrollTop + view.clientHeight - H) { view.scrollTop = y - view.clientHeight / 2; renderWindow(false); }
}

function toggle(n) {
  if (!n.sorted.length) return;
  st.expanded.has(n.key) ? st.expanded.delete(n.key) : st.expanded.add(n.key);
  st.part.delete(n.key);
  leaveDepth();
  draw();
  if (st.pick) showPanel();
}

function select(n) {
  const off = st.sel === n;
  setActive(n);
  setPick(off ? null : rowPick(n));
}

// Edits the name of a group in its row. Enter and Esc lead back to the tree.
function editName(n) {
  openTo(n);
  draw();
  goTo(n);
  st.editing = n.key;
  draw();
}
function commitEdit(input, save) {
  const n = M.byKey.get(st.editing);
  st.editing = null;
  if (save && n) renameGroup(n.gid, input.value);
  if (n && n.gid === newGid) st.pick = rowPick(n);
  newGid = null;
  if (EDIT) saveDraft();   // a new group that keeps its name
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
  if (drafting() && n.k === 'group' && ev.target.classList.contains('nm')) { editName(n); return; }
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
  if (!drafting() || !curView() || !n) { ev.preventDefault(); return; }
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
  if (n) { const target = n.group ? n.group.gid : null; if (gid) moveGroup(gid, target); else assign(key, target); }
  saveDraft();   // not settle(): an answer that waited for the drag would replace the drop before it is sent
});
rowsEl.addEventListener('dragend', () => { endDrag(); settle(); });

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
  st.hoverArc = null;
  setPick(st.selArc === a ? null : arcPick(a));
  showEnds();
});

pbody.addEventListener('click', ev => {
  const g = ev.target.closest('[data-guide]');
  if (g) { if (g.dataset.guide === 'group') addGroup(); else closeGuide(); return; }
  const how = ev.target.closest('[data-start]');
  if (how) { startWith(how.dataset.start); return; }
  const act = ev.target.closest('[data-act]');
  if (act) { groupAction(act.dataset.act, panelRow); return; }
  const step = ev.target.closest('[data-effect]');
  if (step) { inEffect(step.dataset.effect); return; }
  const to = ev.target.closest('[data-add]');
  if (to) { addFree(to); return; }
  const use = ev.target.closest('[data-use]');
  if (use) { useSuggestion(+use.dataset.use); return; }
  const x = ev.target.closest('[data-unassign]');
  if (x) { assign(x.dataset.unassign, null); return; }
  const u = ev.target.closest('[data-unmanual]');
  if (u) { unassignManual(u.dataset.unmanual); return; }
  if (ev.target.closest('[data-nav]')) { nextOpen = false; setPick(null); return; }
  if (ev.target.closest('[data-next]')) { nextOpen = true; showPanel(); aside.scrollTop = 0; return; }
  const name = ev.target.closest('[data-rename]');
  if (name) { editName(M.byKey.get('G:' + name.dataset.rename)); return; }
  if (ev.target.dataset.all) { showAll(ev.target); return; }
  if (ev.target.dataset.step) { stepPlace(+ev.target.dataset.step); return; }
  const li = ev.target.closest('li'); if (!li) return;
  if (li.dataset.place) { selectPlace(li.dataset.place, ruleIn(li)); return; }
  if (li.dataset.cyc) { selectCycle(li.dataset.cyc); return; }
  if (li.dataset.e) { followRef(+li.dataset.e); return; }
  let n = null;
  if (li.dataset.k) n = M.byKey.get(li.dataset.k);
  else if (li.dataset.o) { const o = D.byOKey.get(li.dataset.o); n = o && shownRow(o, li.dataset.by); }
  if (n && !st.pick) {
    if (li.dataset.o) leaveOverview('[data-o]', x => x.dataset.o === li.dataset.o, ruleIn(li)); else leaveOverview('[data-k]', x => x.dataset.k === li.dataset.k);
  }
  if (n) reveal(n, true);
});
pbody.addEventListener('toggle', ev => { if (ev.target.classList.contains('fold')) helpOpen = ev.target.open; }, true);
pbody.addEventListener('change', ev => {
  if (isNew(ev.target)) { if (passing(ev)) askNew(ev.target); else addGroup(null, ev.target.dataset.assign); }
  else if (ev.target.dataset.assign) assign(ev.target.dataset.assign, ev.target.value || null);
  else if (ev.target.dataset.parent) moveGroup(ev.target.dataset.parent, ev.target.value || null);
});

pbody.addEventListener('focusout', ev => {
  const t = ev.target, g = drafting() && t.isConnected && t.dataset.patterns && curView().groups.find(x => x.id === t.dataset.patterns);
  if (!g) return;
  draftPatterns(g, t.value); renderNote(g);
  if (wrongLines.get(g)) announce($('#patNote').textContent);
});

// In a closed list a key such as ArrowDown chooses at once. "New group…" then waits for Enter, so that nobody
// creates a group in passing.
const isNew = s => !!s.dataset.assign && 'new' in s.selectedOptions[0].dataset;
let choiceKey = null;
const passing = () => choiceKey !== null && choiceKey !== 'Enter' && choiceKey !== ' ';
function askNew(select) {
  select.insertAdjacentHTML('afterend', ' <span class="sub ask">Press Enter to create it</span>');
  announce('New group. Press Enter to create it');
}
pbody.addEventListener('keydown', ev => {
  if (!ev.target.dataset.assign) return;
  choiceKey = ev.key;
  setTimeout(() => { choiceKey = null; });
  const asked = ev.target.parentElement.querySelector('.ask');
  if (asked && ev.key === 'Enter') { ev.preventDefault(); addGroup(null, ev.target.dataset.assign); }
});
// Leaving it chooses the group again that it had. The panel is not rendered: the focus is on its way to a control in it.
pbody.addEventListener('focusout', ev => {
  const s = ev.target, asked = s.isConnected && s.dataset.assign && s.parentElement.querySelector('.ask');
  if (!asked) return;
  asked.remove();
  s.selectedIndex = Math.max(0, [...s.options].findIndex(o => o.defaultSelected));
  // An answer that waited shows now, but not before the click that left the question counts. A tap has had its pointerup.
  const ends = ['mouseup', 'dragend'], show = () => { for (const e of ends) window.removeEventListener(e, show); setTimeout(settle); };
  if (document.querySelector(':active')) for (const e of ends) window.addEventListener(e, show); else show();
});

function readFile(f) {
  const r = new FileReader();
  r.onload = () => { try { load(JSON.parse(r.result)); } catch (e) { alert('Could not read ' + f.name + ': ' + e.message); } };
  r.readAsText(f);
}
const isFileDrag = ev => ev.dataTransfer && [...ev.dataTransfer.types].includes('Files');
$('#file').addEventListener('change', ev => ev.target.files[0] && readFile(ev.target.files[0]));
window.addEventListener('dragover', ev => { if (isFileDrag(ev)) { ev.preventDefault(); document.body.classList.add('drag'); } });
window.addEventListener('dragleave', () => document.body.classList.remove('drag'));
window.addEventListener('drop', ev => {
  if (!isFileDrag(ev)) return;
  ev.preventDefault(); document.body.classList.remove('drag');
  const f = ev.dataTransfer.files[0]; if (f) readFile(f);
});

let raf = 0, lastW = 0;
new ResizeObserver(() => { if (!view.clientWidth) return; if (view.clientWidth === lastW) { renderWindow(false); return drawPins(); } lastW = view.clientWidth; cancelAnimationFrame(raf); raf = requestAnimationFrame(draw); }).observe(view);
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
if (EMBEDDED) {
  try { load(EMBEDDED); if (EDIT && EDIT.scanning) rescan('wait'); } catch (e) { $('#empty').hidden = false; alert('Could not show the model of this page: ' + e.message); }
  if (D && new URLSearchParams(location.search).has('bench')) bench();
}
else if (param) fetch(param).then(r => r.json()).then(load).catch(e => { $('#empty').hidden = false; alert('Could not load ' + param + ': ' + e.message); });
else { $('#empty').hidden = false; renderViewSel(); showMode(); showPanel(); }
})();
