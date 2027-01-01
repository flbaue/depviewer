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

// The line with the right word, when the one before the colon is an abbreviation or a typo of it, else ''.
const WORDS_OF_SELECTORS = ['module', 'package', 'path', 'type', 'ext'];
function suggestion(text) {
  const m = /^(!?)([a-z]+)\s*:\s*(.+)$/i.exec(text); if (!m) return '';
  const word = m[2].toLowerCase(), close = WORDS_OF_SELECTORS.map(w => [w, typos(word, w)]).filter(([w, n]) => n <= (w.length > 4 ? 2 : 1)).sort((a, b) => a[1] - b[1]);
  const short = WORDS_OF_SELECTORS.filter(w => word.length > 1 && word[0] === w[0] && new RegExp('^' + [...word].join('.*')).test(w));
  const best = close.length && close[0][1] < 2 && !(close[1] && close[1][1] === close[0][1]) ? close[0][0] : short.length === 1 ? short[0] : !short.length && close.length ? close[0][0] : '';
  const line = `${m[1]}${best}:${m[3]}`;
  return best && !selectorError(line) ? line : '';
}
// How many letters to add, leave out, replace or swap with the next one lead from a to b.
function typos(a, b) {
  const d = Array.from({ length: a.length + 1 }, (_, i) => [i, ...Array(b.length).fill(0)]);
  for (let j = 1; j <= b.length; j++) d[0][j] = j;
  for (let i = 1; i <= a.length; i++) for (let j = 1; j <= b.length; j++) {
    d[i][j] = Math.min(d[i - 1][j] + 1, d[i][j - 1] + 1, d[i - 1][j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1));
    if (i > 1 && j > 1 && a[i - 1] === b[j - 2] && a[i - 2] === b[j - 1]) d[i][j] = Math.min(d[i][j], d[i - 2][j - 2] + 1);
  }
  return d[a.length][b.length];
}

// The text of a group's field while a line in it is wrong: { text, error }. Each answer brings new groups, so the id counts.
const wrongLines = { at: new Map(), key: (g, view = V.current) => JSON.stringify([view, g.id]),
  get(g) { return this.at.get(this.key(g)); }, set(g, x) { this.at.set(this.key(g), x); }, delete(g) { this.at.delete(this.key(g)); }, clear() { this.at.clear(); } };
// The wrong lines of a group: { line, at }, at from 1.
function wrongIn(v, g) {
  const d = wrongLines.at.get(wrongLines.key(g, v.id));
  return d ? d.text.split('\n').map((l, i) => ({ line: l.trim(), at: i + 1 })).filter(x => x.line && !listOf(g.match).includes(x.line) && selectorError(x.line)) : [];
}
// The lines that are selectors go to the draft, where the core resolves them.
function draftPatterns(g, text) {
  const lines = text.split('\n').map(l => listOf(g.match).includes(l) ? l : l.trim()), errors = lines.map(l => l && selectorError(l));
  const match = lines.filter((l, i) => l && !errors[i]), wrong = errors.flatMap((e, i) => e ? [`Line ${i + 1} ${e}.`] : []);
  if (wrong.length) wrongLines.set(g, { text, error: `${wrong.join(' ')} Not in the draft.` }); else wrongLines.delete(g);
  if (!sameList(match, g.match)) { if (match.length) g.match = match; else delete g.match; }
  saveDraft();
}

function noteHtml(g) {
  const d = wrongLines.get(g); if (!d) return '';
  return `<b class="red">${esc(d.error)}</b>` + wrongIn(curView(), g).map(x => ({ ...x, to: suggestion(x.line) })).filter(x => x.to)
    .map(({ at, to }) => `<div class="item"><span class="ref">Did you mean <code>${esc(to)}</code>?</span><button data-use="${at}" aria-label="Use it: ${esc(to)}">Use it</button></div>`).join('');
}
function useSuggestion(at) {
  const field = pbody.querySelector('[data-patterns]'), g = curView().groups.find(x => x.id === field.dataset.patterns), lines = field.value.split('\n');
  const to = suggestion((lines[at - 1] || '').trim());
  if (to) lines[at - 1] = to;
  draftPatterns(g, lines.join('\n'));
  showPanel();
  pbody.querySelector('[data-patterns]').focus();
}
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
  const html = noteHtml(g), now = document.createElement('div');
  now.innerHTML = html;
  if ($('#patNote').innerHTML !== now.innerHTML) $('#patNote').innerHTML = html;   // else a click on a button in it would miss
}
