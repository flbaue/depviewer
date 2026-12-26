// ------------------------------------------------------------------ patterns, and what differs from the file
// spec/wiki/functional-requirements/FR-087-edit-patterns-in-the-viewer.md
// The browser stores an edited group with MARK, the patterns the file had then. No export has it.
// The viewer never resolves a pattern (spec/wiki/constraints/CON-005-selectors-are-resolved-only-in-the-scanner-core.md).

const MARK = 'depviewer:editedFrom';   // no field of a file has this name
const listOf = m => Array.isArray(m) ? m : [];
const sameList = (a, b) => JSON.stringify(listOf(a)) === JSON.stringify(listOf(b));

// A copy of the embedded architecture file.
function embeddedFile() {
  const emb = fileViews && Array.isArray(fileViews.views) ? JSON.parse(JSON.stringify(fileViews)) : null;
  // What the scanner found belongs to its own model, not to another one loaded into the page: it names nodes by index.
  if (emb && !D.own) for (const e of emb.views) {
    delete e.violations;
    for (const m of [e.matched, e.excluded]) for (const k of Object.keys(m || {})) if (k[0] === '#') delete m[k];
  }
  return emb;
}
function complete(v) {
  v.groups = v.groups || []; v.assign = v.assign || {}; v.matched = v.matched || {};
  migrateAndroid(v);
  return v;
}
function fileView(id) {
  const emb = embeddedFile(), e = emb && emb.views.find(x => x.id === id);
  return e ? complete(e) : null;
}
function fileGroup(v, gid) {
  const e = fileViews && listOf(fileViews.views).find(x => x.id === v.id), g = e && listOf(e.groups).find(x => x.id === gid);
  return g ? JSON.parse(JSON.stringify(g)) : null;
}

// A stored group takes the file's patterns, unless the user edited them here and the file does not have the same.
// True if the edit ends because the file has it.
function mergeGroup(g, eg) {
  const mine = Array.isArray(g[MARK]) ? { match: listOf(g.match), from: g[MARK] } : null;
  if (eg) takeFromFile(g, eg, GROUP_EDITS); else { delete g.match; delete g[MARK]; }
  if (!mine) return false;
  if (sameList(mine.match, eg && eg.match)) return true;
  setMatch(g, mine.match, mine.from);
  return false;
}
// Ends edits in the browser storage at once. Otherwise they come back when the file changes. Nothing else is stored:
// what is new in the file stays the file's until the user changes something.
function forgetEdits(ended) {
  try {
    const s = JSON.parse(localStorage.getItem(storeKey()));
    for (const { view, group } of ended) delete s.views.find(v => v.id === view).groups.find(g => g.id === group)[MARK];
    localStorage.setItem(storeKey(), JSON.stringify(s));
  } catch (e) { /* storage unavailable */ }
}
function setMatch(g, match, from) {
  if (match.length) g.match = match; else delete g.match;
  g[MARK] = from;
}
// Imported patterns that differ from the embedded file's count as edited here.
function markImported(v) {
  const e = fileView(v.id);
  if (!drafting()) for (const g of v.groups) {
    delete g[MARK];
    const eg = e && e.groups.find(x => x.id === g.id);
    if (e && !sameList(g.match, eg && eg.match)) g[MARK] = listOf(eg && eg.match);
  }
}
const withoutMarks = v => Object.assign({}, v, { groups: v.groups.map(g => { const c = Object.assign({}, g); delete c[MARK]; return c; }) });

// The first pattern of imported views that is no selector. A scan rejects such a file, too.
function importError(views) {
  for (const v of views) for (const g of listOf(v.groups)) {
    if (g.match !== undefined && !Array.isArray(g.match)) return `group "${g.name || g.id}": "match" is no list`;
    for (const [i, m] of listOf(g.match).entries()) {
      const error = typeof m === 'string' ? selectorError(m) : 'is no text';
      if (error) return `group "${g.name || g.id}": pattern ${i + 1} ${error}`;
    }
  }
  return '';
}

// What is wrong with the first line that is no selector, as in Parse of internal/arch/selector.go.
const TYPE_KINDS = ['class', 'interface', 'enum', 'record', 'annotation', 'object', 'typealias', 'namespace', 'mixin', 'extension'];
function selectorError(text) {
  const m = /^!?(module|package|path|type|ext):([^]*)$/.exec(text);
  if (!m) return 'must start with module, package, path, type or ext and a colon, such as package:com.example.**';
  const at = m[1] === 'type' ? m[2].lastIndexOf('@') : -1;
  if (at >= 0 && !TYPE_KINDS.includes(m[2].slice(at + 1))) return `is wrong: "${m[2].slice(at + 1)}" is no kind of type (${TYPE_KINDS.join(', ')})`;
  return (at >= 0 ? m[2].slice(0, at) : m[2]) ? '' : 'has no pattern';
}

// The text of a group's field while a line in it is wrong: { text, error }. Edit mode gets new groups with each answer.
const wrongLines = { at: new Map(), key: g => drafting() ? JSON.stringify([V.current, g.id]) : g,
  get(g) { return this.at.get(this.key(g)); }, set(g, x) { this.at.set(this.key(g), x); }, delete(g) { this.at.delete(this.key(g)); }, clear() { this.at.clear(); } };
// In edit mode the lines that are selectors go to the draft, where the core resolves them.
function draftPatterns(g, text) {
  const lines = text.split('\n').map(l => listOf(g.match).includes(l) ? l : l.trim()), errors = lines.map(l => l && selectorError(l));
  const match = lines.filter((l, i) => l && !errors[i]), wrong = errors.flatMap((e, i) => e ? [`Line ${i + 1} ${e}.`] : []);
  if (wrong.length) wrongLines.set(g, { text, error: `${wrong.join(' ')} Not in the draft.` }); else wrongLines.delete(g);
  if (!sameList(match, g.match)) { if (match.length) g.match = match; else delete g.match; }
  saveViews();
}
function editPatterns(g, text) {
  const lines = text.split('\n'), match = [];
  wrongLines.delete(g);
  for (const [i, l] of lines.entries()) {
    const s = listOf(g.match).includes(l) ? l : l.trim();
    if (!s) continue;
    const error = selectorError(s);
    if (error) { wrongLines.set(g, { text, error: `Line ${i + 1} ${error}. Not saved yet.` }); return; }
    match.push(s);
  }
  const v = curView(), eg = fileGroup(v, g.id), from = g[MARK] || listOf(g.match);
  // Without the group in the file, it has no patterns. Without the view, nothing can replace the ones here.
  const theirs = eg ? eg.match : fileView(v.id) ? undefined : from;
  if (sameList(match, theirs)) takeFilePatterns(g, theirs);
  else setMatch(g, match, from);
  saveViews();
}
function takeFilePatterns(g, match) {
  wrongLines.delete(g);
  if (match) g.match = match; else delete g.match;
  delete g[MARK];
}

function noteHtml(g) {
  const d = wrongLines.get(g), eg = fileGroup(curView(), g.id);
  if (d) return `<b class="red">${esc(d.error)}</b>`;
  if (!g[MARK]) return '';
  const theirs = eg && !sameList(eg.match, g[MARK]);
  return `<b>Edited in this browser</b>, not in the file of this scan.${theirs ? ` The file changed too. It has ${listOf(eg.match).length
    ? `now: <ul>${eg.match.map(m => `<li><code>${esc(m)}</code></li>`).join('')}</ul>` : 'no pattern now.'}` : ''}`;
}
function patternsHtml(g) {
  const d = wrongLines.get(g), text = d ? d.text : listOf(g.match).join('\n');
  return `<h3 id="patName">Patterns</h3><textarea data-patterns="${esc(g.id)}" rows="${Math.min(10, listOf(g.match).length + 3)}" spellcheck="false" autocapitalize="off" aria-labelledby="patName" aria-describedby="patHelp patNote"${d ? ' aria-invalid="true"' : ''}>\n${esc(text)}</textarea>
    <div id="patNote" class="help">${noteHtml(g)}</div>
    <button data-file="patterns"${canTake(g) ? '' : ' hidden'}>Take the file’s patterns</button>
    <p id="patHelp" class="help">One per line, such as <code>package:com.example.**</code>. ${drafting() ? 'They place code once you leave the field.' : 'They place code at the next scan with the exported file (⋯ › Export views).'}</p>`;
}
const canTake = g => !drafting() && !!(g[MARK] || wrongLines.get(g)) && !!fileGroup(curView(), g.id);
// While the user writes, only the note changes, so the field keeps the focus and leaving it moves nothing.
function renderNote(g) {
  const bad = !!wrongLines.get(g), field = pbody.querySelector('[data-patterns]');
  if (bad) field.setAttribute('aria-invalid', 'true'); else field.removeAttribute('aria-invalid');
  $('#patNote').innerHTML = noteHtml(g);
  pbody.querySelector('[data-file=patterns]').hidden = !canTake(g);
}

// The groups that are not as in the file: [{ name, key, what }].
function differences(v) {
  const e = fileView(v.id), out = [];
  if (!e) return out;
  const moved = new Set();
  for (const k of new Set([...Object.keys(v.assign), ...Object.keys(e.assign)])) {
    const now = hasOwn(v.assign, k) ? v.assign[k] : null, was = hasOwn(e.assign, k) ? e.assign[k] : null;
    if (now !== was) { moved.add(now); moved.add(was); }
  }
  for (const g of v.groups) {
    const eg = e.groups.find(x => x.id === g.id);
    const what = !eg ? ['only in this browser'] : [...[['name', 'name'], ['color', 'colour'], ['parent', 'parent']].filter(([k]) => (g[k] || '') !== (eg[k] || '')).map(x => x[1]),
      ...(sameList(g.match, eg.match) ? [] : ['patterns']), ...(moved.has(g.id) ? ['assignments'] : [])];
    if (what.length) out.push({ name: g.name, key: 'G:' + g.id, what });
  }
  for (const eg of e.groups) if (!v.groups.some(g => g.id === eg.id)) out.push({ name: eg.name, what: ['only in the file'] });
  if (moved.has('')) out.push({ name: 'Not in a group', what: ['assignments'] });
  if (v.name !== e.name) out.push({ name: v.name, what: ['name of the view'] });
  return out;
}
function differsHtml(v) {
  const l = v && !drafting() ? differences(v) : [];   // the draft has undo and discard
  if (!l.length) return '';
  return `<section class="differs"><h3>Not as in the architecture file (${l.length})</h3><ul>${l.map(d => `<li${d.key ? ` data-k="${esc(d.key)}"` : ''}>${
    d.key ? `<button class="ref">${esc(d.name)}</button>` : `<span class="ref">${esc(d.name)}</span>`}<span class="where">${d.what.join(', ')}</span></li>`).join('')}</ul>
    <p class="help">What you changed in this browser counts. Export views writes it to a file.</p><button data-file="view">Take the file’s version</button></section>`;
}
function takeFile(what) {
  const v = curView();
  if (what === 'patterns') {
    const field = pbody.querySelector('[data-patterns]'), g = v.groups.find(x => x.id === field.dataset.patterns);
    takeFilePatterns(g, fileGroup(v, g.id).match);
    saveViews();
    // The details stay as they are, also beside the arc of a reference the user followed.
    field.value = listOf(g.match).join('\n'); renderNote(g);
    field.focus();
    announce('The file’s patterns are back');
    return;
  }
  if (!confirm(`Replace the view "${v.name}" with the one in the architecture file? What you changed in it in this browser is lost.`)) return;
  V.views[V.views.indexOf(v)] = fileView(v.id);
  switchView(v.id);
  focusHeading();
}
