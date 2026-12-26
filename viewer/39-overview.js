// ------------------------------------------------------------------ the broken rules in the panel
// spec/wiki/functional-requirements/FR-142-work-through-the-broken-rules-in-the-panel.md
//
// In the focus Rules the panel starts with the places that break rules, by rule, then the code in no group.
// `M.places` is their order (36-rules.js), in the lists as with "Previous" and "Next".

const LIST_MAX = 20;
const WORDS = ['no', 'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine', 'ten'];
const amount = (n, one, many = one + 's') => `${WORDS[n] || n} ${n === 1 ? one : many}`;
const capital = s => s[0].toUpperCase() + s.slice(1);

let ruleLists = { open: null, all: new Set() };   // what the user opened: `open` is null until the first change
const resetLists = () => { ruleLists = { open: null, all: new Set() }; allCycles = false; };

// The elements that violations name themselves, by rule: code in no group.
function ungroupedOf(v, accepted) {
  const rules = new Map();
  for (const x of Array.isArray(v.violations) ? v.violations : []) if (!!x.baselined === accepted) for (const k of x.keys || []) {
    const o = D.byOKey.get(k); if (!o) continue;
    if (!rules.has(x.rule)) rules.set(x.rule, { severity: x.severity || 'error', items: new Set() });
    rules.get(x.rule).items.add(o);
  }
  return rules;
}

// Do files, types or external packages have another group than in the scan? The rules were checked with those.
let changed = { gen: -1, is: false };
function groupsChanged(v) {
  if (drafting()) return false;   // the core checks each change
  if (changed.gen === gen) return changed.is;
  const file = EMBEDDED_VIEWS && Array.isArray(EMBEDDED_VIEWS.views) && EMBEDDED_VIEWS.views.find(x => x.id === v.id);
  let is = false;
  if (file) {
    const old = Object.assign({}, file, { groups: file.groups || [], assign: Object.assign({}, file.assign), matched: file.matched || {} });
    migrateAndroid(old);
    // A group with its parents: a rule on a group holds for those inside it.
    const chains = view => { const at = new Map(); return id => {
      if (!id) return '';
      if (!at.has(id)) { const l = []; for (let g = view.groups.find(x => x.id === id); g && !l.includes(g.id); g = view.groups.find(x => x.id === g.parent)) l.push(g.id); at.set(id, l.join(' ')); }
      return at.get(id);
    }; };
    const was = chains(old), now = chains(v);
    is = D.nodes.some(o => (o.k === 'file' || o.k === 'ext-package' || isType(o)) && was(decide(old, o).gid) !== now(decide(v, o).gid));
  }
  changed = { gen, is };
  return is;
}

const placeName = p => `${esc(short(p.f))} → ${esc(short(p.t))}`;
const byName = x => x.exact ? '' : ' · by name';
function placeLi(p, rule, what) {
  const x = [...p.errors, ...p.warnings].find(r => r.rule === rule), e = p.edges.find(e => e[what].some(h => h.rule === rule));
  return `<li data-place="${esc(p.key)}"><button class="ref">${placeName(p)}<span class="where">${esc(where(e))}${byName(x)}</span></button></li>`;
}
function ruleDetails({ id, name, warn, items }, first) {
  const open = ruleLists.open ? ruleLists.open.has(id) : first, all = ruleLists.all.has(id);
  return `<details data-rule="${esc(id)}"${open ? ' open' : ''}><summary><b class="nm">${esc(name)}</b>${warn ? '<span class="sub">warning</span>' : ''}<span class="cnt">${items.length}</span></summary><ul>` +
    `${(all ? items : items.slice(0, LIST_MAX)).join('')}</ul>${all || items.length <= LIST_MAX ? '' : `<button data-all="rule ${esc(id)}">Show all ${items.length}</button>`}</details>`;
}

function brokenTitle(places, ungrouped) {
  const errors = places.filter(p => p.errors.length).length, warnings = places.length - errors, parts = [];
  const rules = p => p.errors.length || p.warnings.length;
  if (errors) parts.push(errors > 1 ? `${amount(errors, 'place')} break rules` : `one place breaks ${rules(places[0]) > 1 ? amount(rules(places[0]), 'rule') : 'a rule'}`);
  if (warnings) {
    const n = places[places.length - 1].warnings.length;
    parts.push(warnings > 1 ? `${amount(warnings, 'place')} have warnings` : `one place has ${n > 1 ? amount(n, 'warning') : 'a warning'}`);
  }
  if (ungrouped.length) {
    const kinds = new Set(ungrouped.map(o => ({ package: 'package', 'ext-package': 'external package', module: 'module', file: 'file' }[o.k] || 'type')));
    parts.push(`${amount(ungrouped.length, kinds.size > 1 ? 'element' : [...kinds][0])} ${ungrouped.length === 1 ? 'is' : 'are'} in no group`);
  }
  return capital(parts.join(', '));
}

// The rules with their entries, in the order of the file, those of severity error first, then the code in no group.
// `more` names the lists of the accepted ones apart.
function byRule(v, places, apart, what, more = '') {
  const rules = new Map(), order = rulesOf(v).map(r => r.id);
  for (const p of places) for (const x of [...p.errors, ...p.warnings]) {
    if (!rules.has(x.rule)) rules.set(x.rule, { id: more + x.rule, name: x.rule, warn: !isError(x), items: [] });
    rules.get(x.rule).items.push(placeLi(p, x.rule, what));
  }
  return [...[...rules.values()].sort((a, b) => a.warn - b.warn || order.indexOf(a.name) - order.indexOf(b.name)),
    ...[...apart].map(([name, r]) => ({ id: more + name, name, warn: r.severity === 'warning', items: [...r.items].map(o => `<li data-o="${esc(o.okey)}" data-by="${esc(name)}"><button class="ref">${icon(o)}${esc(origLabel(o))}</button></li>`) }))];
}
const itemsOf = apart => [...new Set([...apart.values()].flatMap(x => [...x.items]))];

function brokenHtml(v) {
  const places = M.places, apart = ungroupedOf(v, false), ungrouped = itemsOf(apart), acceptedApart = ungroupedOf(v, true), accepted = M.accepted.length + itemsOf(acceptedApart).length;
  const old = groupsChanged(v), note = old ? '<p class="help note-old">The rules were checked with the old groups. Scan again to check them with the new ones.</p>' : '';
  if (!Array.isArray(v.violations)) return '<h2>The rules were not checked</h2><p class="help">This view has rules, but no result of a scan. Scan with its architecture file to check them.</p>';
  if (!places.length && !ungrouped.length && !accepted) {
    if (old) return `<h2>The groups changed since the scan</h2>${note}`;
    const partly = D.errors || D.skipped.length || [...languages().values()].some(l => l.errors);
    return `<h2>No rule is broken</h2>${partly ? '<p class="help">The scan is incomplete, so a violation could be missing.</p>' : ''}<h3>Rules checked</h3><ul class="checked">${rulesOf(v).map(r => `<li>${esc(r.id || r.kind)}${r.description ? `<span class="where">${esc(r.description)}</span>` : ''}</li>`).join('')}</ul>`;
  }
  const head = `<h2>${places.length || ungrouped.length ? brokenTitle(places, ungrouped) : 'Nothing new breaks a rule'}</h2>${note}`, only = places.length === 1 ? places[0] : null;
  const card = only ? `<div class="card ${only.errors.length ? 'viol' : 'warn'}"><ul><li data-place="${esc(only.key)}"><button class="ref">${placeName(only)}<span class="where">${esc(where(only.edges[0]))}</span></button></li></ul>` +
    `<ul>${[...only.errors, ...only.warnings].map(x => `<li class="viol"><b>${esc(x.rule)}</b>${only.errors.length && !isError(x) ? ' · warning' : ''} · ${x.exact ? 'exact' : 'by name'}</li>`).join('')}</ul></div>` : '';
  const lists = byRule(v, only ? [] : places, apart, 'hits'), kept = byRule(v, M.accepted, acceptedApart, 'acc', 'accepted ');
  const html = (l, from) => `<div class="deps">${l.map((r, i) => ruleDetails(r, i + from === 0)).join('')}</div>`;
  return `${head}${card}${html(lists, 0)}${accepted ? `<section class="accepted"><h3>Accepted in the baseline (${accepted})</h3>${html(kept, lists.length)}</section>` : ''}`;
}

// The toggle event comes a moment after the change, when the panel can already show something else. So the click counts,
// which Enter and Space send, too.
pbody.addEventListener('click', ev => {
  const s = ev.target.closest('details[data-rule] > summary'); if (!s) return;
  ruleLists.open = new Set([...pbody.querySelectorAll('details[data-rule]')].filter(d => d.open !== (d === s.parentElement)).map(d => d.dataset.rule));
});
function showAll(button) {
  const cycles = button.dataset.all === 'cycles', id = button.dataset.all.slice(5);
  if (cycles) allCycles = true; else ruleLists.all.add(id);
  const list = () => cycles ? pbody.querySelector('ul.cycles') : [...pbody.querySelectorAll('details[data-rule]')].find(d => d.dataset.rule === id);
  renderPanel();
  const next = list() && list().querySelectorAll('li button')[LIST_MAX];
  if (next) next.focus(); else focusHeading();
}

// Selects a place: its files open to their rows, or to the elements if both are one file. What hides it shows again.
function selectPlace(key, rule) {
  const p = M.places.find(x => x.key === key) || M.accepted.find(x => x.key === key); if (!p) return;
  leaveOverview('[data-place]', li => li.dataset.place === key, rule);
  const e = p.edges[0];
  if (st.only && [e.f, e.t].some(n => n.gen !== gen || !n.group)) showAllCode();
  showHidden(e.f); showHidden(e.t);
  analyze();
  if (e.nest && !st.nest) { st.nest = true; $('#optNest').checked = true; analyze(); }   // only now it is known of both ends
  const row = n => p.f === p.t ? n : n.unitRow || n;
  openTo(row(e.f)); openTo(row(e.t));
  st.pick = { arc: row(e.f).key + '>' + row(e.t).key, place: key, refs: new Set(p.edges), viaPanel: true };
  draw(); showEnds(); showPanel();
}
function showAllCode() { st.only = false; $('#optOnly').checked = false; build(); analyze(); }
// The row of an original element, also if "Only groups" leaves it out now or it is hidden. Of code that the rule
// with this id reports in no group, it is the part that still has none. A rule checks test code only with `tests`.
function shownRow(o, rule) {
  const v = curView(), tests = rule !== undefined && rulesOf(v).some(r => (r.id || r.kind) === rule && r.tests);
  const none = rule !== undefined && D.nodes.some(x => UNIT.has(x.k) && (tests || !x.test0) && isOrigDesc(x, o) && !decide(v, x).gid);
  if (st.only && (none || !findDisplay(o))) showAllCode();
  const n = none && M.nodes.find(x => !x.group && (x === o || x.origins && x.origins.includes(o))) || findDisplay(o);
  if (n && n.hid) { showHidden(n); analyze(); }
  return n;
}
function showHidden(n) {
  if (!n.hid) return;
  if (!n.ext) { st.tests = true; $('#optTests').checked = true; }
  if (n.ext) { st.ext = true; $('#optExt').checked = true; }
}

// The place of the selected arc among all of its round, and the buttons to the ones beside it.
function placeAt() {
  // An arc between the files of a place can have only references that break nothing.
  if (!st.selArc || !st.pick || !inRules() || !st.selArc.edges.some(e => (e.hits || e.acc) && placeOf(e) === st.pick.place)) return null;
  for (const list of [M.places, M.accepted]) { const i = list.findIndex(p => p.key === st.pick.place); if (i >= 0) return { list, i, of: `${list.length}${list === M.accepted ? ' accepted' : ''}` }; }
  return null;
}
function stepHtml() {
  const at = placeAt();
  if (!at || at.list.length < 2) return '';
  const b = (step, name, off) => `<button data-step="${step}"${off ? ' aria-disabled="true"' : ''}>${name}</button>`;
  return `<span class="steps">${b(-1, 'Previous', !at.i)}<span class="at">${at.i + 1} of ${at.of}</span>${b(1, 'Next', at.i === at.list.length - 1)}</span>`;
}
function stepPlace(by) {
  const at = placeAt(), p = at && at.list[at.i + by];
  if (!p) return;
  selectPlace(p.key, entry && entry.rule);
  const b = pbody.querySelector(`[data-step="${by}"]`);
  if (b) b.focus();
  announce(`${at.i + 1 + by} of ${at.of}: ${p.f.n} depends on ${p.t.n}. ${breaksText(p)}`);
}
