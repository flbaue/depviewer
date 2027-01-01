// ------------------------------------------------------------------ focus
// spec/wiki/functional-requirements/FR-140-switch-the-viewer-between-rules-and-cycles.md
//
// A view with rules has the focus Rules, where red means a broken rule, or Cycles, where red means an upward arc
// that closes a cycle. Every other view has the focus Cycles.

const rulesOf = v => v && Array.isArray(v.rules) ? v.rules.filter(r => r && typeof r === 'object') : [];
const rulesFocus = () => st.focus === 'rules' && rulesOf(curView()).length > 0;
const inRules = () => previewing() || formOn() && (form.screen === 'accept' || reviewing()) && rulesOf(curView()).length > 0 || rulesFocus();   // an open form shows what its rule breaks, the accept step and the lists of changes all

// The focus a view opens with, or the one the user chose, in the order it starts with.
function startFocus(focus = 'rules') {
  st.focus = focus;
  st.sort = rulesOrder(curView()) ? 'rules' : 'levelize';
  press('#sort button', b => b.dataset.v === st.sort);
  if (st.pick && st.pick.cycle) st.pick = null;
  entry = null;
  resetLists();
}
// The order "As in the rules": the rank of a sibling by the first rule for layers (FR-144), or null without one.
// A parent has the rank of its highest listed subgroup. What the rule does not list stays below, levelized.
function rulesOrder(v) {
  const rule = rulesFocus() && rulesOf(v).find(r => r.kind === 'layers' && r.order);
  if (!rule) return null;
  const order = [].concat(rule.order), ranks = new Map(), last = order.length + 1;   // a single group can be a string
  order.forEach((id, i) => {
    const seen = new Set();
    for (let g = v.groups.find(x => x.id === id); g && !seen.has(g.id); g = v.groups.find(x => x.id === g.parent)) { seen.add(g.id); if (!ranks.has(g.id)) ranks.set(g.id, i); }
  });
  return n => n.k !== 'group' ? last + (n.k === 'ext-root' ? 1 : 0) : ranks.has(n.gid) ? ranks.get(n.gid) : last - 1;
}
const byLevel = (n = null) => st.sort === 'levelize' || st.sort === 'rules' && !(n && n.k === 'group');   // are siblings levelized?

function showFocus() {
  $('#sort [data-v="rules"]').hidden = !rulesOrder(curView());
  $('#focus').hidden = !rulesOf(curView()).length;
  press('#focus button', b => b.dataset.v === (inRules() ? 'rules' : 'cycles'));
}
$('#focus').addEventListener('click', ev => {
  const b = ev.target.closest('button'); if (!b || !M) return;
  startFocus(b.dataset.v);
  refresh();
});

// What the arcs show of the focus: `red`, and their colour.
function colourArcs() {
  const rules = inRules();
  for (const a of allArcs) {
    const up = a.to.row < a.from.row;
    a.broken = rules ? broken(a.edges) : null;
    a.accepted = rules ? broken(a.edges, 'acc') : null;
    a.red = rules ? a.broken.errors.length > 0 : a.cyc && up && !a.nest;
    a.warn = rules && !a.red && a.broken.warnings.length > 0;
    a.cls = a.red ? (rules ? 'viol' : 'cyc') : a.nest ? 'nest' : up ? 'up' : 'down';
  }
}

// ------------------------------------------------------------------ labels
// One label stands for all marked arcs of a place (DT-027). With more than three, only those of hovered or
// selected arcs show. A label keeps clear of the names and of other labels, and one that finds no room is left out.

const labelsEl = $('#labels'), LABEL = { k: 'label' }, LABEL_H = 18;
let labels = [];   // { arcs, text, cls, w }
function findLabels() {
  const at = new Map();
  for (const a of allArcs) {
    if (!a.red && !a.warn) continue;
    const hits = a.broken ? a.edges.filter(e => e.hits && (a.warn || e.hits.some(isError))) : a.edges, e = firstEdge(hits), place = placeOf(e);
    if (a.broken && inClosedFile({ f: e.f.unit, t: e.t.unit })) continue;   // its row says it
    const l = at.get(place); if (l) l.arcs.push(a); else at.set(place, { arcs: [a] });
  }
  labels = [...at.values()];
  const most = phone() ? 110 : 170;
  for (const l of labels) {
    l.text = inRules() ? breaksText(broken(l.arcs.flatMap(a => a.edges))) : 'Cycle'; l.cls = l.arcs.some(a => a.red) ? 'viol' : 'warn';
    l.w = Math.min(most, Math.ceil(textWidth(l.text, LABEL)) + 14);
  }
}
const labelRoom = () => labels.reduce((w, l) => Math.max(w, l.w + 16), 0);

// `taken` holds the labels that have a spot, by strips as high as a label, so each is compared with its neighbours only.
const strip = y => Math.floor(y / (LABEL_H + 2));
function labelSpot(l, a, taken) {
  const { ax, maxL, maxR } = geo, W = view.clientWidth, names = +document.body.dataset.labels + 6;
  const y1 = a.from.row * H + H / 2, y2 = a.to.row * H + H / 2, up = y2 < y1;
  const rx = Math.max(5, Math.min(Math.abs(y2 - y1) / 2, up ? maxR : maxL));
  const right = x => Math.max(ax + 10, Math.min(x, W - l.w - 4)), left = ax - 10 - l.w;
  const x = up ? right(ax + 8 + rx - l.w / 2) : left < names ? right(ax + 10) : Math.max(names, Math.min(left, ax - 8 - rx - l.w / 2));
  const mid = (y1 + y2) / 2 - LABEL_H / 2, end = Math.max(rows.length * H, view.clientHeight) - LABEL_H;
  const free = y => [-1, 0, 1].every(d => !(taken.get(strip(y) + d) || []).some(t => Math.abs(y - t.y) < LABEL_H + 1 && x < t.x + t.l.w + 2 && t.x < x + l.w + 2));
  for (let i = 0; i < 24; i++) {
    const y = mid + (i % 2 ? 1 : -1) * Math.ceil(i / 2) * (LABEL_H + 2);
    if (y < 0 || y > end || !free(y)) continue;
    const spot = { l, x, y }, k = strip(y);
    if (taken.has(k)) taken.get(k).push(spot); else taken.set(k, [spot]);
    return spot;
  }
  return null;
}
function spotsOf(list) {
  const taken = new Map();
  return list.map(({ l, a }) => labelSpot(l, a, taken)).filter(Boolean);
}
// The labels of the arcs that show. They have their spots until the arcs or the layout change, not on every hover.
let laid = { arcs: null, geo: null, list: [], spots: null };
function drawLabels(on) {
  if (laid.arcs !== arcs || laid.geo !== geo) {
    const shown = new Set(arcs), list = labels.map(l => ({ l, a: l.arcs.find(a => shown.has(a)) })).filter(x => x.a);
    laid = { arcs, geo, list, spots: list.length <= 3 || st.sel || st.selArc || st.selCyc ? spotsOf(list) : null };
  }
  const spots = laid.spots || (on.size ? spotsOf(laid.list.map(({ l }) => ({ l, a: l.arcs.find(a => on.has(a)) })).filter(x => x.a)) : []);
  // As with rows and arcs, many are in the DOM only around the visible part.
  const html = spots.filter(s => spots.length <= 50 || s.y >= (win.lo - 1) * H && s.y <= (win.hi + 1) * H).map(({ l, x, y }) =>
    `<span class="lab ${l.cls}" style="left:${x.toFixed(1)}px;top:${y.toFixed(1)}px;max-width:${l.w}px">${esc(l.text)}</span>`).join('');
  if (html !== labelsHtml) labelsEl.innerHTML = labelsHtml = html;
}
let labelsHtml = '';

// ------------------------------------------------------------------ cycles

// The arcs of a cycle at the depth shown. While its rows are closed away: the pairs of its elements.
function cycleArcs(c) {
  const list = allArcs.filter(a => a.sccs.has(c.scc) && !a.nest);
  return { list, up: list.length ? list.filter(a => a.to.row < a.from.row).length : c.up, down: list.length ? list.filter(a => a.to.row > a.from.row).length : c.down };
}
const cycleName = c => c.members.map(n => n.n).join(', ');
const arcsText = (up, down) => `${up} arc${up === 1 ? '' : 's'} up, ${down} down`;
let allCycles = false;   // whether the list shows more than the first 20
function cyclesHtml() {
  const l = allCycles ? M.cycles : M.cycles.slice(0, 20);
  return `<h3>Cycles (${M.cycles.length})</h3>` + (!l.length ? '<p class="help">Nothing depends on each other in a circle.</p>'
    : `<ul class="cycles">${l.map(c => { const { up, down } = cycleArcs(c); return `<li data-cyc="${esc(c.key)}"><button class="ref">${c.members.slice(0, 6).map(n => `<span class="one">${icon(n)}${esc(n.n)}</span>`).join('')}` +
      `${c.members.length > 6 ? ` and ${c.members.length - 6} more` : ''}<span class="where">${arcsText(up, down)}</span></button></li>`; }).join('')}</ul>` +
      (l.length < M.cycles.length ? `<button data-all="cycles">Show all ${M.cycles.length}</button>` : ''));
}
function cycleHtml(c) {
  const { list } = cycleArcs(c), name = n => `${icon(n)}<span class="nm">${esc(n.n)}</span>`;
  const part = (title, l) => l.length ? `<h3>${title} (${l.length})</h3><div class="deps">${l.map(a =>
    `<details><summary>${name(a.from)}<span class="to">→</span>${name(a.to)}<span class="cnt">${a.count}</span></summary><ul>${a.edges.slice(0, 300).map(edgeLi).join('')}</ul></details>`).join('')}</div>` : '';
  return `<h2>Cycle</h2><ul class="cycles">${c.members.map(n => `<li data-k="${esc(n.key)}"><button class="ref">${icon(n)}${esc(n.n)}</button></li>`).join('')}</ul>` +
    part('Up', list.filter(a => a.to.row < a.from.row)) + part('Down', list.filter(a => a.to.row > a.from.row));
}
function selectCycle(key) {
  const c = M.cycles.find(x => x.key === key); if (!c) return;
  for (const n of c.members) openTo(n);
  leaveOverview('[data-cyc]', li => li.dataset.cyc === key);
  st.pick = { cycle: key, viaPanel: true };
  draw(); showEnds(); showPanel();
}

// The entry of the overview that led to the details, and how far the overview was scrolled. Coming back finds both.
let entry = null;
const aside = pbody.parentElement;
// The rule whose list an entry is in, if any: two lists can hold the same entry.
const ruleIn = li => { const l = li.closest('[data-rule]'); return l ? l.dataset.rule : undefined; };
function leaveOverview(sel, is, rule) { entry = { sel, is, rule, top: st.pick ? entry ? entry.top : 0 : aside.scrollTop }; }
function backInOverview(focused) {
  if (!entry || st.pick) return false;
  aside.scrollTop = entry.top;
  const l = [...pbody.querySelectorAll('li' + entry.sel)].filter(li => entry.is(li) && li.checkVisibility()), { rule } = entry;
  const li = l.find(x => rule && ruleIn(x) === rule) || l[0], b = li && li.querySelector('button');
  entry = null;
  if (b && focused) b.focus();
  return !!b;
}

// ------------------------------------------------------------------ how complete the scan is

// Each language with the causes of its errors, then the skipped modules, as text for those without a mouse (spec FR-148, FR-164).
function scanHtml() {
  const langs = languages(), skipped = D.skipped, help = t => `<p class="help">${esc(t)}</p>`;
  const list = [...langs].map(([l, { exact, errors, causes }]) => {
    const state = errors ? [`incomplete, ${errors} error${errors === 1 ? '' : 's'}`] : exact ? [skipped.some(s => s.language === l) ? 'complete except for skipped modules' : 'complete'] : [];
    return `<li>${esc(langLabel(l))}: ${[...state, ...(exact ? [] : ['approximate, read by name'])].join(', ')}${(errors ? whyOf(causes) : []).map(help).join('')}</li>`;
  });
  list.push(...skipped.map(s => `<li>${esc(s.module || '(no name)')} (${esc(langLabel(s.language || 'unknown language'))}): skipped${s.reason ? `, ${esc(s.reason)}` : ''}${whyOf(s.causes, s.module).map(help).join('')}</li>`));
  const old = !langs.size && D.errors ? help(`The scan reported ${D.errors} compile errors.`) : '';
  if (!list.length && !old && D.skipsKnown) return '';
  return `<section class="scan"><h3>Scan</h3>${old}${list.length ? `<ul>${list.join('')}</ul>` : ''}` +
    (D.skipsKnown ? '' : help('This model does not say whether modules were skipped.')) + [...kotlinByName(langs), ...versionLines(langs)].map(help).join('') +
    `${D.errors ? help('References that could not be resolved are listed under External › (unresolved).') : ''}</section>`;
}
