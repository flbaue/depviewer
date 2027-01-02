// ------------------------------------------------------------------ the words of a change
// spec/wiki/functional-requirements/FR-158-review-changes-to-the-architecture-one-by-one.md
//
// What the lists of changes (27-changes.js) say about an entry: in the words of the form for rules (23-ruleforms.js),
// with the default of an option that the file leaves out. A detail of the core is { what: the field, was, file, draft },
// with each list as one line per item and groups by their names.

const YES_NO = { true: 'yes', false: 'no' };
const OPTIONS = {   // the values of an option, and under '' what it is without one
  strict: { ...YES_NO, '': 'no' }, tests: { ...YES_NO, '': 'no' }, severity: { error: 'Error', warning: 'Warning', '': 'Error' },
  level: { package: 'Packages', file: 'Files', type: 'Types' }, within: { '': 'In the whole project' }, scope: { '': 'All code' }, edgeKinds: { '': 'all kinds' },
};
const RULE_WORDS = {
  kind: 'What the rule checks', order: 'Layers, top to bottom', strict: 'No dependency may skip a layer', from: 'Code in', groups: 'Groups that may not depend on each other', level: 'No cycles between',
  within: 'Where', scope: 'Only check', severity: 'If it is broken', tests: 'Check test code too', edgeKinds: 'Kinds of dependency that count', description: 'Why this rule exists',
};
const IN_RULE_TEXT = ['kind', 'order', 'strict', 'from', 'to', 'groups', 'level', 'within', 'scope'];   // what ruleText() says

const linesOf = s => s === null || s === undefined || s === '' ? [] : String(s).split('\n');
const missingIn = (l, other) => { const left = [...other]; return l.filter(x => { const i = left.indexOf(x); if (i >= 0) left.splice(i, 1); return i < 0; }); };

function fieldWords(x, what) {
  if (x.kind === 'rule') return what === 'to' ? `may ${x.rule === 'allow-only' ? 'only' : 'not'} depend on` : hasOwn(RULE_WORDS, what) ? RULE_WORDS[what] : what;
  return /^(patterns|name|colour|parent|description|groups|rules|assignment .*|order of .*)$/.test(what) ? capital(what) : what;
}
// A value as the form says it. `there` tells whether that version has the entry: only then a missing option has its default.
function valueWords(x, what, v, there = true) {
  const none = v === null || v === undefined || v === '';
  if (x.kind !== 'rule') return none ? null : v;
  if (hasOwn(OPTIONS, what) && (!none || there) && hasOwn(OPTIONS[what], none ? '' : v)) return OPTIONS[what][none ? '' : v];
  if (none) return null;
  return what === 'kind' && hasOwn(RULE_KINDS, v) ? RULE_KINDS[v][0] : what === 'within' ? `Only in ${v}` : what === 'order' ? linesOf(v).join(' › ') : ['from', 'to', 'groups', 'edgeKinds'].includes(what) ? linesOf(v).join(', ') : v;
}
// An option in one line, as "no → yes", or null for another field or a version without a value.
function arrowWords(x, d, was, now, there = true) {
  if (x.kind !== 'rule' || !['strict', 'tests', 'severity', 'level'].includes(d.what)) return null;
  const a = valueWords(x, d.what, d[was], there), b = valueWords(x, d.what, d[now]);
  return a && b ? `${a} → ${b}` : null;
}
// The whole rule in one sentence, from the details of an added or deleted one.
function sentenceOf(x, side) {
  const r = Object.fromEntries(x.details.map(d => [d.what, ['order', 'from', 'to', 'groups'].includes(d.what) ? linesOf(d[side]) : d[side]]));
  return ruleText({ groups: [] }, { ...r, strict: r.strict === 'true' });
}

const boxHtml = (name, lines) => `<div class="box"><div class="help">${esc(name)}</div>${lines.map(([label, v]) => `<div class="val"><span class="help">${esc(label)}: </span>${v === null || v === undefined ? '<i>nothing</i>' : esc(v)}</div>`).join('')}</div>`;
// The lines that came and went between two versions of the patterns. Another order alone shows both versions.
const patternLines = (was, now, added, removed) => {
  const a = linesOf(was), b = linesOf(now);
  return [...missingIn(a, b).map(p => [removed, p]), ...missingIn(b, a).map(p => [added, p])];
};
function changedBox(x, d, was, now, there = true) {
  const name = fieldWords(x, d.what), a = valueWords(x, d.what, d[was], there), b = valueWords(x, d.what, d[now]), arrow = arrowWords(x, d, was, now, there);
  if (arrow) return `<div class="box"><div class="val"><span class="help">${esc(name)}: </span>${esc(arrow)}</div></div>`;
  const lines = d.what === 'patterns' ? patternLines(d[was], d[now], 'Added', 'Removed') : [];
  return boxHtml(name, lines.length ? lines : [['Before', a], ['Now', b]]);
}
// What changed in an entry. Of an added or deleted one the description shows as the reason, and the name of a group is the
// heading above.
function diffHtml(x) {
  if (x.what === 'changed') return x.details.map(d => changedBox(x, d, 'was', 'file')).join('');
  const side = x.what === 'added' ? 'file' : 'was', label = x.what === 'added' ? 'New' : 'Deleted', rest = x.details.filter(d => d.what !== 'description' && (x.kind !== 'group' || !['name', 'colour'].includes(d.what)));
  const one = d => boxHtml(fieldWords(x, d.what), [[label, valueWords(x, d.what, d[side])]]);
  if (x.kind !== 'rule' || !hasOwn(RULE_KINDS, x.rule)) return rest.map(one).join('');
  return boxHtml(RULE_KINDS[x.rule][0], [[label, sentenceOf(x, side)]]) + rest.filter(d => !IN_RULE_TEXT.includes(d.what)).map(one).join('');
}
// The versions of an entry that the draft and the file changed.
function bothHtml(x, both) {
  const mine = x.kind !== 'rule' && x.kind !== 'group' || !!draftOf(x);
  return both.map(d => {
    const lines = d.what === 'patterns' ? [...patternLines(d.was, d.file, 'The file added', 'The file removed'), ...patternLines(d.was, d.draft, 'You added', 'You removed')] : [];
    return boxHtml(fieldWords(x, d.what), lines.length ? lines : [['Before', valueWords(x, d.what, d.was, x.what !== 'added')],
      ['In the file now', valueWords(x, d.what, d.file, x.what !== 'deleted')], ['In your draft', valueWords(x, d.what, d.draft, mine)]]);
  }).join('');
}
// What the user changed in an entry since, with the file's version as the one before.
function editedHtml(x, edited) {
  if ((x.kind === 'rule' || x.kind === 'group') && !draftOf(x)) return viewGone(x) ? '' : `<section class="part"><h3>In your draft</h3><p>The ${x.kind} is deleted.</p></section>`;
  const l = edited.filter(d => d.draft !== d.file);
  return l.length ? `<section class="part"><h3>In your draft</h3>${l.map(d => changedBox(x, d, 'file', 'draft', x.what !== 'deleted')).join('')}</section>` : '';
}

// ------------------------------------------------------------------ in a row of the list

const some_ = (n, one, many, did) => n === 1 ? `${capital(one)} ${did}` : `${n} ${many} ${did}`;
function shortWords(x, d) {
  if (d.what === 'patterns') {
    const added = missingIn(linesOf(d.file), linesOf(d.was)).length, gone = missingIn(linesOf(d.was), linesOf(d.file)).length;
    return added && !gone ? some_(added, 'pattern', 'patterns', 'added') : gone && !added ? some_(gone, 'pattern', 'patterns', 'removed') : 'Patterns changed';
  }
  if (x.kind === 'rule') {
    const arrow = arrowWords(x, d, 'was', 'file');
    if (arrow) return `${fieldWords(x, d.what)}: ${arrow}`;
    if (d.what === 'order') return missingIn(linesOf(d.file), linesOf(d.was)).length || missingIn(linesOf(d.was), linesOf(d.file)).length ? 'Layers changed' : 'Order of the layers changed';
    if (d.what === 'description') return 'Reason changed';
    return `“${fieldWords(x, d.what)}” changed`;
  }
  return `${fieldWords(x, d.what)} changed`;
}
// What a row says about its entry.
function whatText(x) {
  const of = what => { const d = x.details.find(y => y.what === what); return d && (x.what === 'deleted' ? d.was : d.file); }, parent = of('parent');
  if (x.what === 'added' && x.kind === 'rule' && hasOwn(RULE_KINDS, x.rule)) return `added: ${sentenceOf(x, 'file')}`;
  if (x.what !== 'changed' && x.kind === 'group' && parent) return x.what === 'added' ? `added, in ${parent}` : `deleted, was in ${parent}`;
  if (x.what === 'added' && x.kind === 'view') {
    const parts = [['groups', 'group'], ['rules', 'rule']].map(([k, one]) => [linesOf(of(k)).length, one]).filter(([n]) => n).map(([n, one]) => plural(n, one));
    return parts.length ? `added, with ${joined(parts)}` : 'added';
  }
  if (x.what !== 'changed' || x.kind === 'field' || !x.details.length) return x.what;
  const moved = x.details.filter(d => d.what.startsWith('assignment ')).length, l = x.details.filter(d => !d.what.startsWith('assignment ')).map(d => shortWords(x, d));
  if (moved) l.push(some_(moved, 'assignment', 'assignments', 'changed'));
  return l.length > 2 ? `${l.length} things changed` : l.join(', ');
}
