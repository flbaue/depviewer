(() => {
'use strict';
const EMBEDDED = /*DEPS_DATA*/null;
const EMBEDDED_VIEWS = /*DEPS_VIEWS*/null;
let fileViews = EMBEDDED_VIEWS;   // edit mode puts the draft here (26-draft.js)

const IND = 16;
const phone = () => window.innerWidth < 700;   // the width in the CSS, too
let H = 24;   // the height of a row, 44 on a phone. draw() sets it and `--h`
const ARCS_L = 30, ARCS_R = 64;   // what the arcs keep left and right of the anchors in a window below 700 pixels
const LEVEL = { group: 0, ungrouped: 0, module: 0, package: 1, file: 2, class: 3, interface: 3, enum: 3, record: 3, annotation: 3,
  object: 3, typealias: 3, namespace: 3, mixin: 3, extension: 3, ctor: 4, method: 4, field: 4, enumconst: 4, 'ext-root': 0, 'ext-package': 2, 'ext-type': 3 };
const KRANK = { group: -1, module: 0, package: 1, 'ext-package': 1, file: 2, 'ext-type': 2, class: 3, interface: 3, enum: 3,
  record: 3, annotation: 3, object: 3, typealias: 3, namespace: 3, mixin: 3, extension: 3, enumconst: 4, ctor: 5, method: 6, field: 7, ungrouped: 8, 'ext-root': 9 };
const KIND_LABEL = { group: 'Group', ungrouped: 'Code without a group', module: 'Module', package: 'Package', file: 'Source file', class: 'Class', interface: 'Interface',
  enum: 'Enum', record: 'Record', annotation: 'Annotation type', ctor: 'Constructor', method: 'Method', field: 'Field',
  enumconst: 'Enum constant', object: 'Object', typealias: 'Type alias', namespace: 'Namespace', mixin: 'Mixin', extension: 'Extension', 'ext-root': 'External', 'ext-package': 'External package', 'ext-type': 'External type' };
const VIS = { '+': 'public', '#': 'protected', '-': 'private', '~': 'package-private' };
const CONTAINER = new Set(['module', 'package', 'ext-root', 'ext-package']);
const UNIT = new Set(['file', 'ext-type']);
const isType = n => LEVEL[n.k] === 3 && n.k !== 'ext-type';
const COLORS = ['#e07a2f', '#2a9d8f', '#8e5cd9', '#e05780', '#3a86ff', '#6a994e', '#c9a227', '#577590', '#d62828', '#4d908e'];

const $ = s => document.querySelector(s);
const view = $('#view'), rowsEl = $('#rows'), svg = $('#arcs'), pbody = $('#pbody');
const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
const hasOwn = (o, k) => k != null && Object.prototype.hasOwnProperty.call(o, k);
const uid = () => Math.random().toString(36).slice(2, 9);

let D = null;   // loaded data (original structure)
let M = null;   // display tree for the current view
let V = { views: [], current: null };
let gen = 0, rows = [], allArcs = [], arcs = [], active = [], rowArcs = new Map();
let win = { lo: 0, hi: 0 }, geo = null;   // rows in the DOM (spec/wiki/crosscutting-concepts/CC-007-virtualised-rendering-of-rows-and-arcs.md), arc geometry
const st = { focus: 'rules', sort: 'levelize', tests: false, ext: true, nest: false, only: false, level: 2, expanded: new Set(),
  part: new Set(), bare: false,   // rows that show only their subgroups or subpackages, and whether the depth Groups is on
  pick: null, sel: null, selArc: null, selCyc: null,   // what the user selected, and the visible row or arc that stands for it (33-selection.js)
  active: null, hover: null, hoverArc: null, query: '', editing: null };

// ------------------------------------------------------------------ data

// The model's format and its keys (FR-160). A higher format is refused before anything of the shown
// model changes. Models without a format are from before it: keys and languages come from the names.
const FORMAT = 1;
function checkFormat({ format }) {
  if (format === undefined) return;
  if (!Number.isInteger(format) || format < 1) throw new Error('"format" must be a whole number from 1');
  if (format > FORMAT) throw new Error(`the model has format ${format}, this depviewer reads up to format ${FORMAT}: use a newer depviewer, or scan again with this one`);
}
// The kind and the numbers of a model go into markup as they are, so a file with anything else there is refused (QR-007).
function checkFields({ nodes, edges }) {
  const whole = (x, what) => { if (x != null && !Number.isInteger(x)) throw new Error(`${what} must be a whole number`); };
  nodes.forEach((d, i) => {
    if (!hasOwn(LEVEL, d.k)) throw new Error(`node ${i} has the unknown kind "${d.k}"`);
    whole(d.l, `"l" of node ${i}`); whole(d.loc, `"loc" of node ${i}`);
  });
  edges.forEach((e, i) => whole(e[3], `the count of edge ${i}`));
}
function readKey(n, key) {
  if (buildKey(n) === null) return null;   // a member
  if (typeof key !== 'string' || !key) throw new Error(`node ${n.i} needs a "key" that is a non-empty string`);
  return key;
}
const buildKey = n => n.k === 'module' ? 'R:' + n.n : n.k === 'package' ? 'P:' + n.mod + ':' + n.q : n.k === 'file' ? 'F:' + n.mod + ':' + n.path
  : n.k === 'ext-root' ? 'X' : n.k === 'ext-package' ? 'XP:' + n.q : n.k === 'ext-type' ? 'XT:' + n.q
  : isType(n) ? 'T:' + n.mod + ':' + n.q : null;
const langOf = name => /\.kt$/.test(name) ? 'kotlin' : /\.[cm]?[jt]sx?$/.test(name) ? 'typescript' : /\.dart$/.test(name) ? 'dart' : /\.go$/.test(name) ? 'go' : 'java';

function load(data) {
  checkFormat(data);
  const keyed = data.format !== undefined;
  const kinds = data.edgeKinds || [];
  checkFields(data);
  const nodes = data.nodes.map((d, i) => ({ i, key: 'n' + i, n: d.n, k: d.k, line: d.l || 0, loc0: d.loc || 0, test0: !!d.t,
    q: d.q || d.n, path: d.path || '', sep: d.sep || '', v: d.v || '', st: !!d.s, op: null, oc: [] }));
  data.nodes.forEach((d, i) => { if (d.p != null) { nodes[i].op = nodes[d.p]; nodes[d.p].oc.push(nodes[i]); } });
  const byOKey = new Map();
  for (const n of nodes) { // parents come before children
    n.mod = n.op ? n.op.mod : n.n;
    n.okey = keyed ? readKey(n, data.nodes[n.i].key) : buildKey(n);
    if (n.k === 'file') n.lang = keyed && data.nodes[n.i].lang || langOf(n.path || n.n);
    n.unit = n.k === 'file' || n.k === 'ext-package' ? n : n.op ? n.op.unit : null;   // one end of a place (DT-027)
    if (isType(n) && byOKey.has(n.okey)) { byOKey.get(n.okey).copies.push(n); continue; }   // in another source set
    if (n.okey) { byOKey.set(n.okey, n); if (UNIT.has(n.k)) n.key = n.okey; }
    if (isType(n)) n.copies = [n];
  }
  const edges = data.edges.map(([f, t, k, c, l], i) => ({ i, f: nodes[f], t: nodes[t], k: kinds[k] || 'uses', c: c || 1, lines: l || [] }));
  const analysis = Array.isArray(data.analysis) ? data.analysis.filter(a => a && typeof a === 'object') : [];
  // As the core reads it: a model without a format, or with a list depviewer did not write, does not say what was skipped (spec FR-148).
  const all = Array.isArray(data.skipped) ? data.skipped : [], skipped = all.filter(s => s && typeof s.module === 'string');
  const skipsKnown = keyed && Array.isArray(data.skipped) && skipped.length === all.length;
  D = { title: data.title || 'Dependencies', generated: data.generated || '', errors: data.errors || 0, nodes, edges, byOKey, analysis, skipped, skipsKnown, own: data === EMBEDDED };
  $('#title').textContent = D.title;
  showLanguages();
  document.title = D.title + ' – Dependencies';
  $('#empty').hidden = true;
  st.pick = st.active = st.hover = null; activeAt = 0;
  loadViews();
  if (drafting()) sentViews = viewsText();
  if (EDIT) showDraft();
  startFocus();
  build();
  // ?level=0..4 opens the tree at Groups / Packages / Files / Types / Members (default: Files, on a phone Groups)
  const lv = new URLSearchParams(location.search).get('level');
  expandTo(/^[0-4]$/.test(lv) ? +lv : phone() ? 0 : 2);
  refresh();
}

// ------------------------------------------------------------------ provenance (spec FR-011)

const LANG_LABEL = { java: 'Java', kotlin: 'Kotlin', typescript: 'TypeScript/JavaScript', dart: 'Dart', go: 'Go' };
const SOURCE_LABEL = { override: 'override', project: 'from the project', path: 'from the PATH', pinned: 'pinned' };
const langLabel = l => LANG_LABEL[l] || String(l);

// The header lists each language of the scan; a name-based one is marked as approximate, and one
// whose toolchain reported errors as incomplete with their number (spec FR-119).
function languages() {
  const langs = new Map();
  for (const a of D.analysis) {
    const l = langs.get(a.language) || { exact: true, errors: 0, causes: [], versions: [] };
    langs.set(a.language, { exact: l.exact && a.exact !== false, errors: l.errors + (Number(a.errors) || 0), causes: [...l.causes, ...(Array.isArray(a.causes) ? a.causes : [])],
      versions: [...l.versions, ...(Array.isArray(a.declared) ? a.declared.filter(d => d && d.message) : [])] });
  }
  return langs;
}
// Code that another version read than its modules declare. All of it was read, so there is no mark (spec FR-164).
const versionLines = langs => [...langs].flatMap(([l, { versions }]) => versions.map(d => `${(d.modules || []).join(', ')} (${langLabel(l)}): ${d.message}${d.fix ? ` ${d.fix}` : ''}`));
// The causes and what to try, as the core writes them (spec FR-148). mod: a module that is named already.
const whyOf = (causes, mod) => [...new Set((Array.isArray(causes) ? causes : []).filter(c => c && c.message).map(c => `${c.module && c.module !== mod ? `${c.module}: ` : ''}${c.message}${c.fix ? ` ${c.fix}` : ''}`))];
// A model of an earlier version names no causes.
const kotlinByName = langs => langs.has('kotlin') && langs.has('java') && langs.get('java').errors && !langs.get('java').causes.length
  ? ['Java errors for references to Kotlin are expected: javac does not see Kotlin, and depviewer matches those references by name.'] : [];
function showLanguages() {
  const el = $('#langs'), langs = languages();
  const count = n => `${n} error${n === 1 ? '' : 's'}`;
  el.hidden = !langs.size;
  el.innerHTML = [...langs].map(([l, { exact, errors }]) => {
    const marks = [...(exact ? [] : ['approximate']), ...(errors ? [`incomplete: ${count(errors)}`] : [])];
    const cls = [...(exact ? [] : ['approx']), ...(errors ? ['incomplete'] : [])];
    return marks.length ? `<span class="${cls.join(' ')}">${esc(langLabel(l))} (${esc(marks.join(', '))})</span>` : esc(langLabel(l));
  }).join(' · ');
  const approx = [...langs].filter(([, l]) => !l.exact).map(([l]) => langLabel(l));
  const failed = [...langs].filter(([, l]) => l.errors).map(([l, { errors, causes }]) => `${langLabel(l)} reported ${count(errors)}, so references can be missing or unresolved.${whyOf(causes).map(w => ` ${w}`).join('')}`);
  failed.push(...kotlinByName(langs));
  el.title = ['Analysed languages' + (approx.length ? `. ${approx.join(', ')} ${approx.length > 1 ? 'are' : 'is'} resolved by name: a few references can be missing.` : failed.length ? '.' : ', all resolved exactly.'), ...failed, ...versionLines(langs)].join(' ');
}

// One details line per language of a module: tool, version, source and extractor.
const provenanceOf = mod => D.analysis.filter(a => Array.isArray(a.modules) && a.modules.includes(mod)).map(a => [langLabel(a.language),
  `${a.tool} ${a.version || '?'} · ${SOURCE_LABEL[a.source] || a.source} · extractor ${a.extractor ? `${a.extractor.name} ${a.extractor.version}` : '?'}${a.exact === false ? ' · by name' : ''}`]);

// ------------------------------------------------------------------ views & groups

const storeKey = () => 'depviewer:views:' + D.title;
// What a user edits here. Every other field, also one the viewer does not know, is the architecture file's.
const VIEW_EDITS = new Set(['id', 'name', 'groups', 'assign']), GROUP_EDITS = new Set(['id', 'name', 'color', 'parent']);
function takeFromFile(stored, file, edits) {
  for (const k of Object.keys(stored)) if (!edits.has(k) && !hasOwn(file, k)) delete stored[k];
  for (const k of Object.keys(file)) if (!edits.has(k)) stored[k] = file[k];
}
function loadViews() {
  let s = null;
  // Edit mode has one copy of the views, the server's. Views that a browser stored for this address stay out.
  if (!EDIT) try { s = JSON.parse(localStorage.getItem(storeKey())); } catch (e) { s = null; }
  const emb = embeddedFile();
  if (!(s && Array.isArray(s.views)) && emb) s = emb;
  V = s && Array.isArray(s.views) ? s : { views: [], current: null };
  // Patterns, rules, what the scanner resolved from them and all fields the viewer does not edit come
  // from the architecture file, not from browser storage (spec/wiki/functional-requirements/FR-041-show-pattern-assignments-as-by-pattern.md).
  // Views and groups new in the file are added; stored groups, manual assignments and edited patterns stay.
  const ended = [];   // edited patterns the file has now
  if (emb && s !== emb) {
    V = Object.assign({}, emb, { views: V.views, current: V.current });
    for (const e of emb.views) {
      const v = V.views.find(x => x && x.id === e.id);
      if (!v) { V.views.push(e); continue; }
      takeFromFile(v, e, VIEW_EDITS);
      v.groups = v.groups || [];
      for (const g of v.groups) if (mergeGroup(g, (e.groups || []).find(x => x.id === g.id))) ended.push({ view: v.id, group: g.id });
      for (const eg of e.groups || []) if (!v.groups.some(g => g.id === eg.id)) v.groups.push(eg);
    }
  }
  if (ended.length) forgetEdits(ended);
  V.views.forEach(complete);
  if (!V.views.some(v => v.id === V.current)) V.current = null;
  if (drafting()) V.current = keptView(V.current);
  renderViewSel();
}
// The Android code of a Flutter app was the module "app" before it became "android (<app>)"
// (spec/wiki/functional-requirements/FR-107-carry-saved-views-over-to-the-renamed-android-module.md):
// with no module "app" and exactly one "android (…)" module, the keys of "app" move to it. An
// assignment the view already has for the new key wins.
function migrateAndroid(v) {
  const mods = D.nodes.filter(n => n.k === 'module').map(n => n.n);
  const to = mods.filter(m => m.startsWith('android ('));
  if (mods.includes('app') || to.length !== 1) return;
  for (const k of Object.keys(v.assign)) {
    const m = /^(R:app$|([PF]):app:)/.exec(k);
    if (!m) continue;
    const nk = m[2] ? m[2] + ':' + to[0] + ':' + k.slice(6) : 'R:' + to[0];
    if (!(nk in v.assign)) v.assign[nk] = v.assign[k];
    delete v.assign[k];
  }
}
// What the scanner resolved is tied to one scan (violations name edges by index), so it is not stored.
const scanFree = x => { const c = Object.assign({}, x); delete c.matched; delete c.excluded; delete c.violations; return c; };
function saveViews() { if (EDIT) saveDraft(); else try { localStorage.setItem(storeKey(), JSON.stringify(Object.assign({}, V, { views: V.views.map(scanFree) }))); } catch (e) { /* storage unavailable */ } }
// The architecture file Export views writes: fields the viewer does not know stay (FR-026), and `current` is
// the embedded file's, not the view selected now.
function exportFile() {
  const out = Object.assign({}, V, { views: V.views.map(scanFree).map(withoutMarks) }), first = fileViews ? fileViews.current : drafting() && firstView;
  if (V.views.some(v => v.id === first)) out.current = first; else delete out.current;
  return out;
}
const curView = () => V.views.find(v => v.id === V.current) || null;

function renderViewSel() {
  $('#viewSel').innerHTML = `<option value="">Physical structure</option>` +
    V.views.map(v => `<option value="${esc(v.id)}"${v.id === V.current ? ' selected' : ''}>${esc(v.name)}</option>`).join('');
  $('#optOnly').disabled = !curView();
}

function switchView(id) {
  V.current = id || null; saveViews(); keepView(); renderViewSel();
  st.pick = null;
  startFocus();
  build(); expandTo(st.level); refresh();
}

function newView(name) {
  const v = { id: uid(), name, groups: [], assign: {}, matched: {} };
  V.views.push(v); switchView(v.id);
  return v;
}

// A new group, inside another one or with an element in it.
function addGroup(parentId, okey) {
  if (!D) return;
  let v = curView();
  if (!v) v = newView('View ' + (V.views.length + 1));
  const g = { id: uid(), name: (parentId ? 'Subgroup ' : 'Group ') + (v.groups.length + 1), color: COLORS[v.groups.length % COLORS.length] };
  if (parentId) { g.parent = parentId; if (!st.bare) st.expanded.add('G:' + parentId); }
  v.groups.push(g);
  const o = okey && byKeyOf(okey);
  if (o) { put(v, o, g.id); if (!st.pick) st.pick = { row: okey, o }; }
  saveViews(); rebuild();
  if (o && !st.bare) openTo(findDisplay(o));
  refresh();
  editName(M.byKey.get('G:' + g.id));
}

function renameGroup(gid, name) {
  const v = curView(), g = v && v.groups.find(x => x.id === gid);
  if (g && name.trim()) { g.name = name.trim(); saveViews(); }
}

// Is group `id` the same as, or nested (at any depth) inside, group `ancestorId`?
function inGroup(v, id, ancestorId) {
  const seen = new Set();
  for (let g = v.groups.find(x => x.id === id); g && !seen.has(g.id); g = v.groups.find(x => x.id === g.parent)) {
    if (g.id === ancestorId) return true;
    seen.add(g.id);
  }
  return false;
}
const groupPath = (v, g) => {
  const names = [], seen = new Set();
  for (let x = g; x && !seen.has(x.id); x = v.groups.find(y => y.id === x.parent)) { names.unshift(x.name); seen.add(x.id); }
  return names.join(' › ');
};

function moveGroup(gid, parentId) {
  const v = curView(), g = v && v.groups.find(x => x.id === gid);
  if (!g || (parentId && inGroup(v, parentId, gid))) return; // not into itself or its own subgroups
  if ((g.parent || null) === (parentId || null)) return;
  if (parentId) { g.parent = parentId; if (!st.bare) st.expanded.add('G:' + parentId); } else delete g.parent;
  saveViews(); rebuild(); refresh();
}

function deleteGroup(gid) {
  const v = curView(); if (!v) return;
  const g = v.groups.find(x => x.id === gid), named = drafting() ? rulesNaming(v, gid) : [];
  if (named.length) return alert(`The group "${g.name}" cannot be deleted, because rules name it: ${named.join(', ')}. Change them in the architecture file first.`);
  const n = Object.values(v.assign).filter(x => x === gid).length;
  const subs = v.groups.filter(x => x.parent === gid);
  const parts = [];
  if (n) parts.push(`its ${n} assignment(s) are removed and the elements go back to where they were`);
  if (subs.length) parts.push(`its ${subs.length} subgroup(s) move up one level`);
  if (parts.length && !confirm(`Delete group "${g.name}"? ${parts.join('; ')}.`)) return;
  for (const s of subs) { if (g.parent) s.parent = g.parent; else delete s.parent; }
  v.groups = v.groups.filter(x => x.id !== gid);
  for (const k of Object.keys(v.assign)) if (v.assign[k] === gid) delete v.assign[k];
  saveViews(); rebuild(); refresh();
}

const isOrigDesc = (d, o) => { for (let a = d; a; a = a.op) if (a === o) return true; return false; };
// The group an element is in (null: ungrouped) and where that comes from: manual assignments win over
// pattern assignments ("matched", resolved by the scanner) on the same element, the nearer element wins.
// An element a group's "!" selector keeps out ("excluded") never inherits that group, as in the scanner.
// Same order as arch.Resolve in the scanner core (internal/arch); `manual` false leaves out all manual assignments.
function decide(v, o, ownManual = true, manual = true) {
  if (manual && ownManual && hasOwn(v.assign, o.okey)) return { gid: v.assign[o.okey] || null, from: 'manual', at: o };
  const key = hasOwn(v.matched, o.okey) ? o.okey : '#' + o.i;   // copies of a type: by index
  if (hasOwn(v.matched, key)) return { gid: v.matched[key] || null, from: 'match', at: o };
  const ex = v.excluded && (v.excluded[o.okey] || v.excluded['#' + o.i]) || null;
  for (let p = o.op; p; p = p.op) {
    const d = decide(v, p, true, manual);
    if (!d.gid || !ex || !ex.includes(d.gid)) return d;
  }
  return { gid: null, from: null, at: null };
}
// The group of `o` without its own manual assignment.
const inherited = (v, o) => decide(v, o, false).gid;
// The group patterns alone give `o`, or undefined when no pattern decides it.
function byPattern(v, o) {
  const d = decide(v, o, true, false);
  return d.from ? d.gid : undefined;
}

// The original element a display node stands for when it is assigned. A member follows its type and has no choice.
function assignTarget(n) {
  if (!n || n.k === 'group' || LEVEL[n.k] === 4) return null;
  if (n.clone) return n.origin;
  return n.okey ? n : null;
}

// The copies of a type in several source sets have one key, so they move together.
const copies = o => isType(o) ? D.byOKey.get(o.okey).copies : [o];
// Puts an element into a group (null: into none). It takes along everything inside it, but no type that also
// has a copy elsewhere.
function put(v, o, gid) {
  const all = copies(o);
  for (const k of Object.keys(v.assign)) {
    const d = D.byOKey.get(k);
    if (d && d.okey !== o.okey && copies(d).every(c => all.some(a => isOrigDesc(c, a)))) delete v.assign[k];
  }
  delete v.assign[o.okey];
  if (all.some(c => (gid || null) !== inherited(v, c))) v.assign[o.okey] = gid || '';
}
// The element of a key: the copy that the user selected, if there are several.
const byKeyOf = okey => st.pick && st.pick.o && st.pick.o.okey === okey ? st.pick.o : D.byOKey.get(okey);
function assign(okey, gid) {
  const v = curView(), o = byKeyOf(okey);
  if (!v || !o) return;
  put(v, o, gid);
  saveViews();
  rebuildAt(o);
}

// Drops the manual assignment of an element, so its pattern assignment (or its parent's group) applies again.
function unassignManual(okey) {
  const v = curView(), o = byKeyOf(okey);
  if (!v || !o) return;
  delete v.assign[okey];
  saveViews();
  rebuildAt(o);
}

// Builds the tree anew. The depth Groups stays on: it shows no code that a changed group brings.
function rebuild() { build(); if (st.bare) expandTo(0); }

function rebuildAt(o) {
  rebuild();
  const d = findDisplay(o);
  if (d && !st.bare) openTo(d);
  refresh();
}

function findDisplay(o) {
  if (o.gen === gen && !CONTAINER.has(o.k)) return o;
  // The only module has no row in a group: the group stands for it.
  const group = o.k === 'module' && M.oneModule && curView() && M.byKey.get('G:' + decide(curView(), o).gid);
  return group || M.nodes.find(n => n.origins && n.origins.includes(o)) || M.nodes.find(n => UNIT.has(n.k) && isOrigDesc(n, o)) || null;
}

// Build the display tree: groups first (each with the module/package path of its elements),
// then everything not assigned, in its physical structure under a row "Not in a group", then External.
// With one module a group leaves out its row (spec/wiki/functional-requirements/FR-133-show-a-plain-tree-with-captioned-arcs.md).
function build() {
  gen++;
  const v = curView();
  const mk = o => Object.assign({ children: [], parent: null, line: 0, loc0: 0, test0: false, path: '', v: '', st: false, clone: true }, o);
  const groups = v ? v.groups.map(g => mk({ key: 'G:' + g.id, n: g.name, k: 'group', q: g.name, gid: g.id, color: g.color, clone: false })) : [];
  const gById = new Map(groups.map(g => [g.gid, g]));
  const topGroups = [];
  for (const g of groups) {
    const pid = v.groups.find(x => x.id === g.gid).parent;
    // A missing parent or a parent loop (e.g. from a hand-edited import) puts the group at the top.
    if (pid && gById.has(pid) && !inGroup(v, pid, g.gid)) gById.get(pid).children.push(g);
    else topGroups.push(g);
  }
  for (const g of groups) for (const c of g.children) c.parent = g;
  const top = [], clones = new Map(), oneModule = D.nodes.filter(n => n.k === 'module').length === 1;
  for (const n of D.nodes) if (!CONTAINER.has(n.k)) { n.parent = n.op; n.children = n.oc.slice(); }
  const eff = n => {
    const d = v ? decide(v, n).gid : null;
    return d ? gById.get(d) || null : null;
  };
  const container = (o, G) => {
    if (G && oneModule && o.k === 'module') return G;
    const key = (G ? G.key : '') + '/' + o.okey;
    let c = clones.get(key);
    if (c) return c;
    c = mk({ key, n: o.n, k: o.k, q: o.q, origin: o, origins: [o], mod: o.mod });
    clones.set(key, c);
    const p = o.op ? container(o.op, G) : G;
    if (p) { c.parent = p; p.children.push(c); } else top.push(c);
    return c;
  };
  for (const u of D.nodes) if (UNIT.has(u.k)) { const p = container(u.op, eff(u)); u.parent = p; p.children.push(u); }
  // A type in another group than what it is in leaves it, and stands below its package there.
  const own = k => k[0] === 'T' || k[0] === '#';
  if (v && [v.assign, v.matched, v.excluded || {}].some(x => Object.keys(x).some(own))) {
    const at = new Map(D.nodes.filter(n => n.k === 'file').map(n => [n, eff(n)]));
    for (const t of D.nodes) if (isType(t)) {
      const G = eff(t); at.set(t, G);
      if (G === at.get(t.op)) continue;
      t.op.children = t.op.children.filter(c => c !== t);
      let u = t.op; while (!CONTAINER.has(u.k)) u = u.op;
      const p = container(u, G); t.parent = p; p.children.push(t);
    }
  }

  const loose = top.filter(n => n.k !== 'ext-root');
  const free = topGroups.length && loose.length ? mk({ key: 'U', n: 'Not in a group', k: 'ungrouped', q: 'Not in a group', clone: false, children: loose }) : null;
  if (free) for (const n of loose) n.parent = free;
  if (free && M && !M.free) st.expanded.add(free.key);   // new, as with the first group: the code stays in sight
  const roots = v && st.only ? topGroups : topGroups.concat(free ? [free, ...top.filter(n => n.k === 'ext-root')] : top);
  const compact = n => {
    while (n.k === 'package' && n.children.length === 1 && n.children[0].k === 'package') {
      const c = n.children[0];
      n.n += (c.origin.sep || '.') + c.n; n.q = c.q;   // folder packages (TS, Dart) join with '/'
      n.origin = c.origin; n.origins.push(c.origin);
      n.children = c.children; n.children.forEach(g => g.parent = n);
    }
    if (n.clone || n.k === 'group' || n === free) n.children.forEach(compact);
  };
  roots.forEach(compact);

  const inTest = o => !!o && LEVEL[o.k] >= 2 && (o.test0 || inTest(o.op));
  const list = [];
  const walk = (n, anc) => {
    n.gen = gen; list.push(n);
    n.anc = anc.concat(n); n.depth = anc.length;
    n.ext = n.k.startsWith('ext');
    n.apart = isType(n) && n.parent !== n.op;   // not in its file, because of its group
    n.test = n.test0 || (n.apart && inTest(n.op)) || !!(n.parent && LEVEL[n.parent.k] >= 2 && n.parent.test);
    n.file = n.k === 'file' ? n : n.parent ? n.parent.file : null;
    n.unitRow = n.k === 'file' || n.k === 'ext-package' || n.apart ? n : n.parent ? n.parent.unitRow : null;   // what stands in a package
    n.type = LEVEL[n.k] === 3 && !n.ext ? n : n.parent ? n.parent.type : null;
    n.group = n.k === 'group' ? n : n.parent ? n.parent.group : null;
    n.loc = n.loc0;
    n.children.forEach(c => walk(c, n.anc));
    n.elems = n.children.reduce((s, c) => s + c.elems + (LEVEL[c.k] >= 3 && !c.ext ? 1 : 0), 0);
    if (CONTAINER.has(n.k) || n.k === 'group' || n === free) {
      n.test = n.children.length > 0 && n.children.every(c => c.test);
      n.loc = n.children.reduce((s, c) => s + c.loc, 0);
    }
  };
  roots.forEach(r => walk(r, []));
  // Around both a type in another group and what it is written in, its lines count once.
  for (const n of list) if (n.apart) {
    const around = new Set();
    for (let o = n.op; o; o = o.op) if (o.gen === gen && (isType(o) || o.k === 'file')) for (const a of o.anc) if (CONTAINER.has(a.k) || a.k === 'group' || a === free) around.add(a);
    for (const a of n.anc) if (around.has(a)) a.loc -= n.loc;
  }
  M = { roots, free, oneModule, groups, nodes: list, byKey: new Map(list.map(n => [n.key, n])) };
  $('#levels button[data-v="0"]').disabled = !groups.length;
}

// Depth 0 shows only the groups (without groups the packages) and no External. At Groups and Packages, a group
// with code and subgroups shows only those (`part`), and so does a package with files and subpackages.
function expandTo(L) {
  st.level = L;
  st.expanded.clear(); st.part.clear(); opened = null;
  st.bare = L === 0 && M.groups.length > 0;
  if (L === 0) L = st.bare ? 0 : 1;
  for (const n of M.nodes) {
    if (!n.children.length) continue;
    const lv = LEVEL[n.k];
    if (n.k === (L ? 'package' : 'group') && L < 2) {
      const own = n.children.filter(c => c.k === n.k).length;
      if (own) (own === n.children.length ? st.expanded : st.part).add(n.key);
    } else if (L && lv < Math.max(L, 1) && (L > 1 || n.k !== 'ext-package')) st.expanded.add(n.key);
  }
  press('#levels button', b => +b.dataset.v === L);
}

// Leaves the depth Groups once a row is opened or closed by itself: from then on External shows too.
function leaveDepth() { st.bare = false; press('#levels button', () => false); }

// Opens what `n` is in.
function openTo(n) {
  for (const [i, a] of n.anc.slice(0, -1).entries()) {
    if (st.expanded.has(a.key) || (st.part.has(a.key) && n.anc[i + 1].k === a.k)) continue;
    if (st.bare) leaveDepth();
    st.part.delete(a.key); st.expanded.add(a.key);
  }
  if (n.ext && st.bare) leaveDepth();
}
