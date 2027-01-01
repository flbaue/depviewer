// ------------------------------------------------------------------ groups in the details of edit mode
// spec/wiki/functional-requirements/FR-151-group-code-on-a-draft.md
// What the last step did to the selected element or group, and the code an empty group can take.

// { pick: the selection the step changed, added, removed, rules, places, all: does the list show everything? }
let stepEffect = null;

// The selection when a step from one text of the views to the next changes that row itself, else null.
function changedPick(from, to) {
  const p = st.pick;
  if (!p || !p.row || !from) return null;
  const at = text => JSON.parse(text).views.find(v => v.id === V.current) || { groups: [], assign: {} }, a = at(from), b = at(to);
  const gid = !p.o && p.row.startsWith('G:') ? p.row.slice(2) : null, key = p.o && p.o.okey;   // the row of an element can start with its group
  const about = v => gid ? [v.groups.filter(g => g.id === gid || g.parent === gid), Object.keys(v.assign).filter(k => v.assign[k] === gid).sort()] : key ? [hasOwn(v.assign, key) ? v.assign[key] : null] : [];
  return JSON.stringify(about(a)) === JSON.stringify(about(b)) ? null : p;
}
function takeEffect(what, r, pick) {
  if (/^review/.test(what)) return;
  stepEffect = pick && r.rules && (r.added || r.removed) ? { pick, added: r.added, removed: r.removed, rules: r.rules, places: r.places, all: false } : null;
}
function effectHtml() {
  const e = stepEffect;
  if (!e || e.pick !== st.pick || !drafting()) return '';
  const n = (x, word) => x ? [`${word} ${plural(x, 'violation')}`] : [];
  const rule = x => { const v = V.views.find(y => y.id === x.view), r = v && rulesOf(v).find(y => (y.id || y.kind) === x.rule); return `<p><b>${esc(x.rule)}</b> ${[x.added ? `+${x.added}` : '', x.removed ? `−${x.removed}` : ''].filter(Boolean).join(' ')}${r ? `<span class="help">${esc(ruleText(v, r))}</span>` : ''}</p>`; };
  const list = e.all ? e.places : e.places.slice(0, LIST_MAX);
  return `<section class="effect" aria-label="What this step changed"><div class="card${e.added ? ' viol' : ''}"><div class="item"><b class="ref${e.added ? ' red' : ''}">This step ${[...n(e.added, 'added'), ...n(e.removed, 'removed')].join(' and ')}</b><button data-effect="undo">Undo</button></div>${e.rules.map(rule).join('')}</div>` +
    (list.length ? `<h3>Violations it added</h3><ul>${list.map((x, i) => `<li><button class="ref" data-effect="${i}">${esc(x.what)}<span class="where">${esc([x.at.replace(/^.*\//, ''), x.count > 1 ? plural(x.count, 'violation') : ''].filter(Boolean).join(' · '))}</span></button></li>`).join('')}</ul>` : '') +
    (list.length < e.places.length ? `<button data-effect="all">Show all ${e.places.length}</button>` : '') + '</section>';
}
function inEffect(what) {
  if (!stepEffect) return;
  if (what === 'undo') draftStep('undo');
  else if (what === 'all') { stepEffect.all = true; showPanel(); pbody.querySelector(`[data-effect="${LIST_MAX}"]`).focus(); }
  else pickPlace(stepEffect.places[+what]);
}

// ------------------------------------------------------------------ the code in no group

let newGid = null;   // the group that gets its first name now

// What an empty group can take, in the order of the scan: each package with files of its own. Of a package with code
// in another group, only the files and types that are in none, because a group takes everything inside what it gets.
function freeCode(v) {
  const out = [], seen = o => st.tests || !o.test0;
  const clean = o => LEVEL[o.k] > 3 || !decide(v, o).gid && o.oc.every(clean);
  const walk = o => {
    const own = o.oc.filter(c => c.k === 'file' && seen(c));
    if (CONTAINER.has(o.k)) {
      const whole = clean(o);
      if (whole && own.length) out.push(o); else if (!whole) own.forEach(walk);
      o.oc.filter(c => CONTAINER.has(c.k)).forEach(walk);
    } else if (clean(o)) out.push(o);
    else if (o.k === 'file') o.oc.filter(isType).forEach(walk);
  };
  D.nodes.filter(n => n.k === 'module').forEach(walk);
  return out;
}
function freeCodeHtml(v, n) {
  if (n.children.length && !st.pick.adding) return '';
  const all = freeCode(v), shown = st.pick.shows || LIST_MAX, rest = all.length - shown, modules = D.nodes.filter(x => x.k === 'module').length;
  const files = o => (o.k === 'file' ? 1 : 0) + o.oc.reduce((s, c) => s + (c.k === 'file' && c.test0 && !st.tests ? 0 : files(c)), 0);
  const moduleOf = o => o.k === 'module' ? '' : o.op ? moduleOf(o.op) || (o.op.k === 'module' ? o.op.n : '') : '';
  const where = o => [CONTAINER.has(o.k) ? plural(files(o), 'file') : '', modules > 1 ? moduleOf(o) : ''].filter(Boolean).join(' · ');
  return `<section class="freecode"><h3>Code in no group${all.length ? ` (${all.length})` : ''}</h3>` + (all.length ? `<ul>${all.slice(0, shown).map(o =>
    `<li class="item"><span class="ref">${icon(o)}${esc(origLabel(o))}<span class="where">${esc(where(o))}</span></span><button data-add="${esc(o.okey)}" aria-label="Add ${esc(origLabel(o))}">Add</button></li>`).join('')}</ul>${rest > 0 ? `<button data-add="">Show ${Math.min(rest, LIST_MAX)} more</button>` : ''}`
    : `<p class="help">${n.children.length ? 'No other code is in no group.' : 'All code is in a group.'}</p>`) + '</section>';
}
// The focus goes to the entry that takes the place of the one that is gone.
function addFree(button) {
  const at = [...pbody.querySelectorAll('[data-add]')].indexOf(button), focused = button === document.activeElement;
  if (!button.dataset.add) st.pick.shows = (st.pick.shows || LIST_MAX) + LIST_MAX;
  else { st.pick.adding = true; assign(button.dataset.add, st.pick.row.slice(2)); }
  if (!button.dataset.add) showPanel();
  if (!focused) return;
  const left = pbody.querySelectorAll('[data-add]');
  if (left.length) left[Math.min(at, left.length - 1)].focus(); else focusHeading();
}
