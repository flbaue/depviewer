// ------------------------------------------------------------------ broken rules
// spec/wiki/functional-requirements/FR-141-label-the-arcs-and-rows-that-break-rules.md
//
// `e.viol` holds the violations a reference is part of, `e.hits` those it breaks. They differ for `no-cycles`,
// which names every dependency of a cycle: only those that point upward count, in the order the focus starts with.
// If none does, as with a package and its subpackage, all of them count: no violation goes unseen.
// `e.acc` holds those the baseline accepts instead (FR-143): they mark nothing.
// The viewer counts places (DT-027): all references from one file to another are one.

const isError = x => x.severity !== 'warning';
const startAt = n => n.gen === gen ? n.start : 1e9 + n.i;   // also of what the tree leaves out
const upStart = (f, t) => startAt(t) < startAt(f);

function findPlaces(v) {
  M.places = []; M.accepted = [];
  for (const e of D.edges) e.viol = e.hits = e.acc = null;
  if (!inRules()) return;
  const found = new Map(), whole = new Set();   // the violations per pair of elements, and those that count as a whole
  for (const x of Array.isArray(v.violations) ? v.violations : []) for (const [f, t] of x.edges || []) {
    const k = f + '>' + t, l = found.get(k);
    if (!l) found.set(k, [x]); else if (!l.some(y => y.rule === x.rule && !!y.baselined === !!x.baselined)) l.push(x);
  }
  for (const x of new Set([...found.values()].flat())) if (x.kind !== 'no-cycles' || !x.edges.some(([a, b]) => upStart(D.nodes[a], D.nodes[b]))) whole.add(x);
  if (found.size) for (const e of D.edges) {
    e.viol = found.get(e.f.i + '>' + e.t.i) || null;
    if (!e.viol) continue;
    const hits = e.viol.filter(x => whole.has(x) || upStart(e.f, e.t)), now = hits.filter(x => !x.baselined), acc = hits.filter(x => x.baselined);
    if (now.length) e.hits = now;
    if (acc.length) e.acc = acc;
  }
  M.places = placesOf('hits');
  const fresh = new Set(M.places.map(p => p.key));
  M.accepted = placesOf('acc').filter(p => !fresh.has(p.key));   // a place that also breaks a rule anew counts there
}
function placesOf(what) {
  const at = new Map();
  for (const e of D.edges) if (e[what]) {
    const key = placeOf(e);
    let p = at.get(key); if (!p) at.set(key, p = { key, f: e.f.unit || e.f, t: e.t.unit || e.t, edges: [] });
    p.edges.push(e);
  }
  const before = (a, b) => startAt(a) - startAt(b);
  for (const p of at.values()) {
    p.edges.sort((a, b) => before(a.f, b.f) || before(a.t, b.t));
    Object.assign(p, broken(p.edges, what));
  }
  // Errors come before warnings, then what breaks more rules, then the order of the tree at the start.
  return [...at.values()].sort((a, b) => !!b.errors.length - !!a.errors.length
    || b.errors.length + b.warnings.length - a.errors.length - a.warnings.length || before(a.f, b.f) || before(a.t, b.t));
}

// The rules some references break, each once: { rule, severity, exact }. By name if one of its violations is.
function broken(edges, what = 'hits') {
  const rules = new Map();
  for (const e of edges) for (const x of e[what] || []) {
    const r = rules.get(x.rule);
    if (!r) rules.set(x.rule, { rule: x.rule, severity: x.severity || 'error', exact: x.exact !== false }); else if (x.exact === false) r.exact = false;
  }
  const l = [...rules.values()];
  return { errors: l.filter(isError), warnings: l.filter(x => !isError(x)) };
}
// The label of an arc or a closed file. Next to errors, warnings do not count.
const breaksText = ({ errors, warnings }) => errors.length > 1 ? `Breaks ${errors.length} rules` : errors.length ? errors[0].rule
  : `${warnings.length} warning${warnings.length === 1 ? '' : 's'}`;

const listText = b => (b.errors.length === 1 ? 'Breaks ' : '') + breaksText(b);   // in a list of the panel

// What the rows say: how many places that start in a group break rules, and what a closed file breaks inside.
function markRows() {
  const count = new Map();
  for (const p of M.places) {
    const groups = new Map();
    for (const e of p.edges) {
      const g = e.f.gen === gen && rep(e.f.group || M.free || e.f), k = g && ['group', 'ungrouped'].includes(g.k) ? g : null;
      if (k) groups.set(k, groups.get(k) || e.hits.some(isError));
    }
    for (const [g, error] of groups) { const c = count.get(g) || { errors: 0, warnings: 0 }; c[error ? 'errors' : 'warnings']++; count.set(g, c); }
    if (inClosedFile(p)) { const file = p.f; file.marks.push({ text: breaksText(p), cls: p.errors.length ? 'viol' : 'warn' }); }
  }
  for (const [g, c] of count) g.marks.unshift(c.errors ? { text: `${c.errors} broken`, cls: 'viol' } : { text: `${c.warnings} to check`, cls: 'warn' });
}
const inClosedFile = p => p.f === p.t && p.f.gen === gen && p.f.row >= 0 && !st.expanded.has(p.f.key);
