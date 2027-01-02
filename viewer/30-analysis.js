// ------------------------------------------------------------------ analysis

// Levelization: per parent, collapse dependencies onto siblings, find cycles (SCCs) and
// assign each sibling a level (0 = depends on no sibling). Sorted top = highest level.
function analyze() {
  for (const n of M.nodes) {
    n.hid = (!st.tests && n.test) || (!st.ext && n.ext);
    n.level = 0; n.scc = null; n.cyc = false; n.sep = false; n.sorted = [];
  }
  const shown = e => e.f.gen === gen && e.t.gen === gen;
  // Hide external types nothing visible depends on (e.g. test libraries when tests are hidden).
  const used = new Set();
  for (const e of D.edges) if (shown(e) && !e.f.hid && e.t.ext) used.add(e.t);
  for (let i = M.nodes.length - 1; i >= 0; i--) {
    const n = M.nodes[i];
    if (!n.ext) continue;
    if (n.k === 'ext-type' ? !used.has(n) : n.children.every(c => c.hid)) n.hid = true;
  }
  active = D.edges.filter(e => shown(e) && !e.f.hid && !e.t.hid);
  // "Not in a group" is only a row, no part of the structure: what stands under it counts as a sibling of
  // the groups. Otherwise two unrelated modules under it could close a cycle.
  const path = n => n.anc[0] === M.free ? n.anc.slice(1) : n.anc;
  const sib = new Map();
  for (const e of active) {
    const A = path(e.f), B = path(e.t);
    let i = 0;
    while (i < A.length && i < B.length && A[i] === B[i]) i++;
    if (i === A.length || i === B.length) { e.nest = true; e.a = e.b = null; continue; }
    e.nest = false; e.a = A[i]; e.b = B[i];
    const key = i ? A[i - 1] : null;
    let g = sib.get(key); if (!g) sib.set(key, g = new Map());
    let s = g.get(e.a); if (!s) g.set(e.a, s = new Set());
    s.add(e.b);
  }
  const cycles = {};
  M.cycles = [];
  const cycName = n => n.k === 'group' ? 'group' : ['module', 'package', 'file', 'type', 'member'][LEVEL[n.k]];
  const byName = (a, b) => (KRANK[a.k] - KRANK[b.k]) || a.n.localeCompare(b.n);
  // Groups (and subgroups) stay above other siblings, levelized among themselves; External at the bottom.
  const groupsFirst = l => l.filter(c => c.k === 'group').concat(l.filter(c => c.k !== 'group' && c.k !== 'ext-root'), l.filter(c => c.k === 'ext-root'));
  const rank = rulesOrder(curView());
  if (!rank && st.sort === 'rules') { st.sort = 'levelize'; press('#sort button', b => b.dataset.v === st.sort); }   // the rule for layers is gone
  const start = new Map();   // the order the focus starts with, whatever the user chose since
  let sccN = 0;
  const proc = (parent, kids) => {
    kids = kids.filter(c => !c.hid);
    const g = sib.get(parent) || new Map();
    let index = 0;
    const stack = [], idx = new Map(), low = new Map(), on = new Set(), comps = [];
    const strong = v => { // Tarjan; emits SCCs sinks-first
      idx.set(v, index); low.set(v, index); index++; stack.push(v); on.add(v);
      for (const w of g.get(v) || []) {
        if (!idx.has(w)) { strong(w); low.set(v, Math.min(low.get(v), low.get(w))); }
        else if (on.has(w)) low.set(v, Math.min(low.get(v), idx.get(w)));
      }
      if (low.get(v) === idx.get(v)) {
        const comp = []; let w;
        do { w = stack.pop(); on.delete(w); comp.push(w); } while (w !== v);
        comps.push(comp);
      }
    };
    for (const v of kids) if (!idx.has(v)) strong(v);
    for (const comp of comps) {
      const id = ++sccN;
      for (const v of comp) v.scc = id;
      let lv = 0;
      for (const v of comp) for (const w of g.get(v) || []) if (w.scc !== id && w.scc != null) lv = Math.max(lv, w.level + 1);
      const sk = comp.map(v => (KRANK[v.k] + 1) + '|' + v.n).sort()[0];
      for (const v of comp) { v.level = lv; v.cyc = comp.length > 1; v.sccKey = sk; }
      if (comp.length > 1) {
        const c = cycName(comp[0]); cycles[c] = (cycles[c] || 0) + 1;
        M.cycles.push({ scc: id, key: comp.map(v => v.key).sort().join(' '), members: comp });
      }
    }
    kids.sort((a, b) => (b.level - a.level) || (a.sccKey < b.sccKey ? -1 : a.sccKey > b.sccKey ? 1 : 0) || byName(a, b));
    kids = groupsFirst(kids);
    const asRules = rank ? [...kids].sort((a, b) => rank(a) - rank(b)) : kids;
    start.set(parent, asRules);
    if (st.sort === 'rules') kids = asRules;
    else if (st.sort !== 'levelize') kids = groupsFirst([...kids].sort(st.sort === 'loc' ? (a, b) => (b.loc - a.loc) || byName(a, b)
      : st.sort === 'elems' ? (a, b) => (b.elems - a.elems) || byName(a, b) : byName));
    for (const c of kids) c.sorted = proc(c, c.children);
    return kids;
  };
  const free = M.free && M.roots.includes(M.free) && !M.free.hid ? M.free : null;
  M.top = proc(null, M.roots.flatMap(r => r === M.free ? r.children : [r]));   // the siblings at the top level
  M.sorted = M.top;
  if (free) {
    free.sorted = M.top.filter(n => n.parent === free);
    M.sorted = [...M.top.filter(n => n.k === 'group'), ...(free.sorted.length ? [free] : []), ...M.top.filter(n => n.k === 'ext-root')];
  }
  const separate = kids => {
    for (let i = 1; i < kids.length; i++) kids[i].sep = kids[i].level !== kids[i - 1].level || kids[i].k === 'ungrouped' || kids[i - 1].k === 'ungrouped' || kids[i].k === 'group' && st.sort === 'rules' || (kids[i].k === 'group') !== (kids[i - 1].k === 'group');
    for (const k of kids) separate(k.sorted);
  };
  if (byLevel()) separate(M.sorted);
  for (const e of active) e.cyc = !e.nest && e.a.scc === e.b.scc;
  // Every element's place in the order at the start: first what shows, then the rest.
  let at = 0;
  for (const n of M.nodes) n.start = -1;
  const place = l => { for (const n of l) { n.start = at++; place(start.get(n) || []); } };
  const top = start.get(null);
  place(free ? top.filter(n => n.k === 'group') : top);
  if (free) { free.start = at++; place(top.filter(n => n.start < 0)); }
  for (const n of M.nodes) if (n.start < 0) n.start = at++;
  findPlaces(curView());
  countReferences();

  const vis = M.nodes.filter(n => !n.hid && !n.ext);
  const count = f => vis.filter(f).length;
  const deps = active.filter(e => !e.f.ext).reduce((s, e) => s + e.c, 0);
  let ord = 0;   // the order of the tree, also of what is closed
  const number = l => { for (const n of l) { n.ord = ord++; number(n.sorted); } };
  number(M.sorted);
  // The cycles in the order of the tree, the outermost first, and their arcs between their own elements.
  const pairs = new Map();
  for (const e of active) if (e.cyc) { let s = pairs.get(e.a.scc); if (!s) pairs.set(e.a.scc, s = new Map()); s.set(e.a.key + '>' + e.b.key, e.b.ord < e.a.ord); }
  for (const c of M.cycles) {
    c.members.sort((a, b) => a.ord - b.ord);
    const ups = [...(pairs.get(c.scc) || new Map()).values()];
    c.up = ups.filter(Boolean).length; c.down = ups.length - c.up;
  }
  M.cycles.sort((a, b) => a.members[0].depth - b.members[0].depth || a.members[0].ord - b.members[0].ord);
  const cyc = ['group', 'module', 'package', 'file', 'type', 'member'].filter(k => cycles[k]).map(k => `${cycles[k]} ${k}`).join(', ');
  M.stats = `${count(n => n.k === 'file')} files · ${count(n => LEVEL[n.k] === 3)} types · ${count(n => LEVEL[n.k] === 4)} members · ${deps} deps · ` +
    (cyc ? `<span class="${inRules() ? '' : 'red'}">cycles: ${cyc}</span>` : 'no cycles') + (D.generated ? ` · ${esc(D.generated)}` : '');
}

// ------------------------------------------------------------------ panel

const within = (x, n) => x.anc[n.depth] === n;
const short = n => n.ext ? n.q : LEVEL[n.k] === 4 && n.parent ? n.parent.n + '.' + n.n : n.n;
const fileOf = n => { let o = n; while (o && o.k !== 'file') o = o.op; return o; };   // also of a type that stands in another group
const where = e => {
  const f = fileOf(e.f);
  return f ? `${f.n}:${e.lines.slice(0, 6).join(', ')}${e.lines.length > 6 ? '…' : ''}` : '';
};
const edgeLi = e => `<li data-e="${e.i}"><button class="ref"><span class="kind">${esc(e.k)}</span>${esc(short(e.f))} → ${esc(short(e.t))}` +
  `${e.c > 1 ? ` <span class="cnt">×${e.c}</span>` : ''}<span class="where">${esc(where(e))}</span></button></li>`;
const origLabel = o => o.k === 'file' ? (o.path || o.n) : o.q || o.n;

// The dependencies of a row by the visible row on the other side. For a selected group: by the other group, and
// in it by its rows, or by its files while it is closed.
function groupList(edges, side, byGroup) {
  const bucket = (list, rowOf) => {
    const groups = new Map();
    for (const e of list) {
      const r = rowOf(side === 'out' ? e.t : e.f);
      let g = groups.get(r); if (!g) groups.set(r, g = { n: r, c: 0, edges: [], cyc: false, hit: 0 });
      g.c += e.c; g.edges.push(e); g.cyc = g.cyc || e.cyc;
      if (e.hits) g.hit = Math.max(g.hit, e.hits.some(isError) ? 3 : 2); else if (e.acc) g.hit = Math.max(g.hit, 1);
    }
    // What breaks a rule comes first, and so do its references.
    for (const g of groups.values()) if (g.hit) g.edges.sort((a, b) => !!b.hits - !!a.hits || !!b.acc - !!a.acc);
    return [...groups.values()].sort((a, b) => b.hit - a.hit || b.c - a.c);
  };
  const item = (g, open, inner) => `<details${open ? ' open' : ''}><summary>${icon(g.n)}<span class="nm${g.cyc && !inRules() ? ' red' : ''}">${esc(g.n.n)}</span>${g.cyc ? ' <span class="cnt">cycle</span>' : ''}${g.hit ? ` <span class="brk${g.hit > 2 ? ' red' : g.hit > 1 ? '' : ' sub'}">${esc(g.hit > 1 ? listText(broken(g.edges)) : 'Accepted: ' + [...broken(g.edges, 'acc').errors, ...broken(g.edges, 'acc').warnings].map(x => x.rule).join(', '))}</span>` : ''} <span class="cnt">${g.c}</span></summary>${inner}</details>`;
  const byRow = (list, rowOf) => { const l = bucket(list, rowOf); return l.map(g => item(g, l.length === 1, `<ul>${g.edges.slice(0, 300).map(edgeLi).join('')}</ul>`)).join(''); };
  const visible = o => rep(o) || (o.ext ? o.anc[0] : o), inside = o => ['group', 'ungrouped', 'ext-root'].includes(visible(o).k) ? o.unitRow || o : visible(o);   // at the depth Groups, External has no row
  return `<div class="deps">${!edges.length ? '<p class="help">None.</p>' : !byGroup ? byRow(edges, visible)
    : bucket(edges, o => o.group || o.anc[0]).map((g, i, l) => item(g, l.length === 1, byRow(g.edges, inside))).join('')}</div>`;
}

function groupSelect(n) {
  const v = curView(), own = assignTarget(n), o = own || n.type || n.file, may = drafting();
  if (!o || n.k === 'group') return '';
  const more = '<option data-new>New group…</option>';
  if (!v) return !may || n.ext || !own ? '' : `<span>Group</span><span><select aria-label="Group" data-assign="${esc(o.okey)}"><option value="">Not in a group</option>${more}</select></span>`;
  const d = decide(v, o), pat = byPattern(v, d.at || o);
  let how = '';
  if (d.from === 'match') how = ' <span class="sub how">by pattern</span>';
  else if (d.from === 'manual' && pat !== undefined && pat !== d.gid) {
    how = ' <span class="sub how">manual (overrides pattern)</span>';
    if (may && own && d.at === o) how += ` <button class="x" data-unmanual="${esc(o.okey)}" title="Remove the manual assignment, so the pattern applies again" aria-label="Remove the manual assignment">✕</button>`;
  }
  const g = v.groups.find(x => x.id === d.gid), text = g ? esc(groupPath(v, g)) : 'Not in a group';
  if (!own) return `<span>Group</span><span>${text} <span class="sub">(as ${esc(o.n)})</span>${how}</span>`;   // a member
  const what = o === n || (n.origins && n.origins.includes(o)) ? '' : ` <span class="sub">(${esc(o.n)})</span>`;
  return `<span>Group</span><span>${may ? `<select aria-label="Group" data-assign="${esc(o.okey)}">${groupOptions(v, d.gid, null, 'Not in a group')}${more}</select>` : text}${what}${how}</span>`;
}
