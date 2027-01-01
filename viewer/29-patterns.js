// ------------------------------------------------------------------ patterns, and the views of the file
// spec/wiki/functional-requirements/FR-087-edit-patterns-in-the-viewer.md
// The page never resolves a pattern (spec/wiki/constraints/CON-005-selectors-are-resolved-only-in-the-scanner-core.md).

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
  return v;
}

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

// The text of a group's field while a line in it is wrong: { text, error }. Each answer brings new groups, so the id counts.
const wrongLines = { at: new Map(), key: g => JSON.stringify([V.current, g.id]),
  get(g) { return this.at.get(this.key(g)); }, set(g, x) { this.at.set(this.key(g), x); }, delete(g) { this.at.delete(this.key(g)); }, clear() { this.at.clear(); } };
// The lines that are selectors go to the draft, where the core resolves them.
function draftPatterns(g, text) {
  const lines = text.split('\n').map(l => listOf(g.match).includes(l) ? l : l.trim()), errors = lines.map(l => l && selectorError(l));
  const match = lines.filter((l, i) => l && !errors[i]), wrong = errors.flatMap((e, i) => e ? [`Line ${i + 1} ${e}.`] : []);
  if (wrong.length) wrongLines.set(g, { text, error: `${wrong.join(' ')} Not in the draft.` }); else wrongLines.delete(g);
  if (!sameList(match, g.match)) { if (match.length) g.match = match; else delete g.match; }
  saveDraft();
}

const noteHtml = g => { const d = wrongLines.get(g); return d ? `<b class="red">${esc(d.error)}</b>` : ''; };
function patternsHtml(g) {
  if (!drafting()) return listOf(g.match).length ? `<h3>Patterns</h3><ul class="patterns">${g.match.map(m => `<li><code>${esc(m)}</code></li>`).join('')}</ul>` : '';
  const d = wrongLines.get(g), text = d ? d.text : listOf(g.match).join('\n');
  return `<h3 id="patName">Patterns</h3><textarea data-patterns="${esc(g.id)}" rows="${Math.min(10, listOf(g.match).length + 3)}" spellcheck="false" autocapitalize="off" aria-labelledby="patName" aria-describedby="patHelp patNote"${d ? ' aria-invalid="true"' : ''}>\n${esc(text)}</textarea>
    <div id="patNote" class="help">${noteHtml(g)}</div>
    <p id="patHelp" class="help">One per line, such as <code>package:com.example.**</code>. They place code once you leave the field.</p>`;
}
// While the user writes, only the note changes, so the field keeps the focus and leaving it moves nothing.
function renderNote(g) {
  const bad = !!wrongLines.get(g), field = pbody.querySelector('[data-patterns]');
  if (bad) field.setAttribute('aria-invalid', 'true'); else field.removeAttribute('aria-invalid');
  $('#patNote').innerHTML = noteHtml(g);
}
