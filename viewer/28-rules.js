// ------------------------------------------------------------------ the rules
// spec/wiki/functional-requirements/FR-152-edit-rules-with-forms.md
//
// The panel lists the rules of the view, in a viewer file without the buttons that change them. In edit mode a form for a rule, the choice of its kind and the question what happens to the
// rules of a deleted group take the place of the panel's content (23-ruleforms.js). While the form of a rule is open, the core
// checks that rule alone, and the tree shows what it breaks. The rule reaches the draft only with "Put into the draft".

// { screen: 'kinds' | 'rule' | 'delete' | 'accept' (24-accept.js) | 'changes' | 'change' (27-changes.js), view, back: the selection to come back to, from: the button that opened it }
// 'rule': foundId: the id the rule had when it was checked, notice: what the user must know first, rule, old: as it is in the draft or null, was: its id, found: { count, accepted, violations } or { problem }, and what
// the user did: dirty, tried (to put it into the draft), typing (`from` or `to`, for external code), ext (its text), more, all.
// 'delete': gid, answers: the index of a rule -> 'change' or 'drop'.
let form = null;
const formOn = () => {
  if (form && reviewing() && drafting()) form.view = V.current;   // a list is about all views
  if (form && (!drafting() || form.view !== V.current || form.screen === 'delete' && !curView().groups.some(g => g.id === form.gid))) form = null;   // another view or model, or no group
  return !!form;
};
// Asks before something else than its buttons closes a form the user changed.
const mayLeave = () => !formOn() || !form.dirty || confirm('Leave the form? What you changed in it is lost.');
const previewing = () => formOn() && form.screen === 'rule';
// The violations that count now: those of the open form's rule or of the open change, else those of the view.
const foundOf = v => { const l = previewing() ? form.found && form.found.violations : openEntry() ? addedFound(v) : v && v.violations; return Array.isArray(l) ? l : []; };

const listIn = x => x == null ? [] : [].concat(x);   // one group can be a text
const plural = (n, word) => `${n} ${word}${n === 1 ? '' : 's'}`;
const GROUP_FIELDS = { layers: ['order'], forbid: ['from', 'to'], 'allow-only': ['from', 'to'], independent: ['groups'], 'no-cycles': ['within'] };
const fieldsOf = r => hasOwn(GROUP_FIELDS, r.kind) ? GROUP_FIELDS[r.kind] : [];
const namesGroup = (r, gid) => fieldsOf(r).some(f => listIn(r[f]).includes(gid));

const nameOfEnd = (v, x) => { const g = v.groups.find(y => y.id === x); return g ? g.name : String(x); };
// What a rule says, in one line.
function ruleText(v, r) {
  const names = f => listIn(r[f]).map(x => nameOfEnd(v, x));
  switch (r.kind) {
    case 'layers': return names('order').join(' › ') + (r.strict ? ' · no skipping' : '');
    case 'forbid': return `${names('from').join(', ')} may not depend on ${names('to').join(', ')}`;
    case 'allow-only': return `${names('from').join(', ')} may only depend on ${names('to').join(', ')}`;
    case 'independent': return `${names('groups').join(', ')} may not depend on each other`;
    case 'no-cycles': return `No cycles between ${r.level}s${r.within ? ` in ${nameOfEnd(v, r.within)}` : ' in the whole project'}`;
  }
  return `All code is in a group${r.scope ? ` (${r.scope})` : ''}`;
}
// The number is that of check. The viewer lists places (DT-027), which can be fewer.
function countText(n, accepted, places, kind) {
  if (!n) return 'No violation';
  return plural(n, 'violation') + (places && places !== n && kind !== 'no-cycles' ? ` at ${plural(places, 'place')}` : '') + (accepted ? `, ${accepted} accepted` : '');
}

// ------------------------------------------------------------------ the list

const rButton = (what, arg, text, label) => !drafting() ? '' : `<button data-r="${esc(`${what} ${arg}`)}"${label ? ` aria-label="${esc(label)}"` : ''}>${text}</button>`;
// A viewer file opens with the entries of the first broken rule, edit mode with all of them closed.
function ruleRow(v, r, entries, opened) {
  const mine = Array.isArray(v.violations) ? v.violations.filter(x => x.rule === (r.id || r.kind)) : null, warn = r.severity === 'warning';
  const accepted = mine ? mine.filter(x => x.baselined).length : 0, name = r.id || r.kind, all = ruleLists.all.has(name);
  const text = mine ? countText(mine.length, accepted, mine.length === accepted ? 0 : entries.length, r.kind) : drafting() ? 'Checking…' : '', cls = mine && mine.length > accepted ? warn ? ' warns' : ' red' : '';
  const open = ruleLists.open ? ruleLists.open.has(name) : opened;
  const count = entries.length ? `<details data-rule="${esc(name)}"${open ? ' open' : ''}><summary class="count${cls}">${text}</summary><ul>${(all ? entries : entries.slice(0, LIST_MAX)).join('')}</ul>${
    all || entries.length <= LIST_MAX ? '' : `<button data-all="rule ${esc(name)}">Show all ${entries.length}</button>`}</details>` : text && `<div class="count${cls}">${text}</div>`;
  return `<div class="rule"><div><b>${esc(name)}</b> <span class="help">${warn ? 'warning' : 'error'}</span><div class="help">${esc(ruleText(v, r))}</div>${r.description ? `<div class="why">${esc(r.description)}</div>` : ''}${count}</div>${rButton('edit', r.id, 'Edit', `Edit ${r.id}`)}</div>`;
}
function rulesSection(v, lists) {
  const rules = rulesOf(v), may = drafting();
  if (may && !v.groups.length) return `<section class="rules"><h3>Rules (${rules.length})</h3>${rules.map(r => ruleRow(v, r, lists.filter(l => l.name === (r.id || r.kind)).flatMap(l => l.items), false)).join('')}<p class="help">To add a rule, make a group first.</p></section>`;
  if (!rules.length) return !may ? '' : `<section class="rules"><h3>Rules</h3><p>This view has no rules yet. A rule says which code may depend on which, and <code>depviewer check</code> reports what breaks it.</p>
    <div class="acts">${rButton('add', '', 'Add rule')}${shownOrder().length > 1 ? rButton('layers', '', 'Use this order as layers') : ''}</div></section>`;
  const entries = r => lists.filter(l => l.name === (r.id || r.kind)).flatMap(l => l.items), first = may || !lists.length ? null : lists[0].name;
  return `<section class="rules"><div class="head"><h3>Rules (${rules.length})</h3>${rButton('add', '', 'Add rule')}</div>${rules.map(r => ruleRow(v, r, entries(r), (r.id || r.kind) === first)).join('')}</section>`;
}
// The panel of a view without a selection. It lists all rules, also those nobody breaks.
function rulesPanel(v) {
  const end = accepted => drafting() ? baselineHtml(accepted) : accepted || '';
  const next = hasNext(v) ? '<div class="nav"><button data-next>Next steps</button></div>' : '';
  if (firstGroup(v)) return firstGroupHtml();
  if (!inRules()) return `${next}<h2>Overview</h2>${cyclesHtml()}${rulesSection(v, [])}${end()}`;
  const apart = ungroupedOf(v, false), ungrouped = itemsOf(apart), places = M.places, acceptedApart = ungroupedOf(v, true), accepted = M.accepted.length + itemsOf(acceptedApart).length;
  const broken = places.length || ungrouped.length, known = Array.isArray(v.violations);
  const partly = known && !broken && (D.errors || D.skipped.length || [...languages().values()].some(l => l.errors));
  const title = !known ? drafting() ? 'Rules' : 'The rules were not checked' : broken ? brokenTitle(places, ungrouped) : accepted ? 'Nothing new breaks a rule' : 'No rule is broken';
  const unchecked = known || drafting() ? '' : '<p class="help">This view has rules, but no result of a scan. Scan with its architecture file to check them.</p>';
  const kept = byRule(v, M.accepted, acceptedApart, 'acc', 'accepted '), lists = byRule(v, places, apart, 'hits');
  const alone = !ungrouped.length && places.length < 2;   // no list of new places needs the room
  return `${next}<h2>${title}</h2>${unchecked}${partly ? '<p class="help">The scan is incomplete, so a violation could be missing.</p>' : ''}${places.length === 1 ? cardHtml(places[0]) : ''}${rulesSection(v, lists)}` +
    end(accepted ? `<section class="accepted"><h4>Accepted in the baseline (${accepted})</h4><div class="deps">${kept.map(r => ruleDetails(r, !drafting() && alone && r === kept[0])).join('')}</div></section>` : '');
}

// ------------------------------------------------------------------ from the picture

// The two groups an arc joins: its rows, or the groups all of its references join. Null when that is no single pair.
function groupsOfArc(a) {
  const v = curView();
  if (!v || !drafting()) return null;
  const ends = a.from.k === 'group' && a.to.k === 'group' ? [[a.from.gid, a.to.gid]] : a.edges.map(e => [decide(v, e.f).gid, decide(v, e.t).gid]), [f, t] = ends[0];
  return f && t && !inGroup(v, f, t) && !inGroup(v, t, f) && ends.every(([x, y]) => x === f && y === t) ? [f, t] : null;
}
function arcRuleHtml(a) {
  const p = groupsOfArc(a), v = curView();
  return p ? `<div class="offer">${rButton('forbid', '', 'Forbid this dependency…')}<p class="help">Makes a rule: ${esc(nameOfEnd(v, p[0]))} may not depend on ${esc(nameOfEnd(v, p[1]))}.</p></div>` : '';
}
function groupRulesHtml(v, g) {
  const l = rulesOf(v).filter(r => namesGroup(r, g.id));
  return (!drafting() ? '' : `<div class="offer">${rButton('only', g.id, 'May only depend on…')}<p class="help">Makes a rule that lists what ${esc(g.name)} may use.</p></div>`) +
    (l.length ? `<section class="rules"><h3>Rules that name it (${l.length})</h3>${l.map(r => `<div class="rule"><div><b>${esc(r.id || r.kind)}</b><div class="help">${esc(ruleText(v, r))}</div></div>${rButton('edit', r.id, 'Edit', `Edit ${r.id}`)}</div>`).join('')}</section>` : '');
}

// The groups as the tree shows them: [{ g, depth }]. Those it leaves out, such as groups of hidden tests, come last.
function shownGroups() {
  const v = curView(), out = [], byId = new Map(v.groups.map(g => [g.id, g]));
  const walk = (list, depth) => { for (const n of list) if (n.k === 'group') { out.push({ g: byId.get(n.gid), depth }); walk(n.sorted, depth + 1); } };
  walk(M.sorted, 0);
  const l = out.filter(x => x.g), seen = new Set(l.map(x => x.g));
  return l.concat(v.groups.filter(g => !seen.has(g)).map(g => ({ g, depth: 0 })));
}
// The present order as layers: the innermost groups, top to bottom.
const shownOrder = () => shownGroups().map(x => x.g.id).filter(id => !curView().groups.some(g => g.parent === id));

const slug = s => String(s).toLowerCase().replace(/[^\p{L}\p{N}]+/gu, '-').replace(/^-|-$/g, '') || 'group';
function freshId(id) {
  const had = new Set(rulesOf(curView()).map(r => r.id));
  let n = id;
  for (let i = 2; had.has(n); i++) n = `${id}-${i}`;
  return n;
}
const NEW_RULE = {
  layers: () => ({ id: 'layers', kind: 'layers', order: shownOrder() }),
  forbid: () => ({ id: 'forbidden', kind: 'forbid', from: [], to: [] }),
  'allow-only': () => ({ id: 'allowed', kind: 'allow-only', from: [], to: [] }),
  independent: () => ({ id: 'independent-groups', kind: 'independent', groups: [] }),
  'no-cycles': () => ({ id: 'no-cycles', kind: 'no-cycles', level: 'package' }),
  'no-ungrouped': () => ({ id: 'all-in-groups', kind: 'no-ungrouped' }),
};

// ------------------------------------------------------------------ opening and closing

function openForm(f) {
  form = { view: V.current, back: form ? form.back : st.pick, from: form ? form.from : '', ...f };
  st.pick = null; st.hover = null; entry = null;
  if (/^ (Saved|Wrote)/.test(effect)) effect = '';   // was about an earlier save or baseline
  refresh(); showDraft();
  aside.scrollTop = 0;
  focusHeading();
  if (previewing()) tryRule();
}
const openRule = (rule, old = null, from) => openForm({ screen: 'rule', rule, old, was: old ? old.id : null, ext: 'ext:', ...(from === undefined ? {} : { from }) });
const newRule = (rule, from) => openRule({ ...rule, id: freshId(rule.id) }, null, from);
function closeForm(pick = null) {
  const from = form && form.from, then = form && form.then;   // then: the entry of a list that led to the form of a rule
  form = null; st.pick = pick; entry = null;
  if (then) { openForm(then); if (standing().id !== then.list.id) askList(); return; }   // the list of before a scan
  refresh(); showDraft();
  const b = from && [...pbody.querySelectorAll('[data-r]')].find(x => x.dataset.r === from);
  if (b) b.focus(); else focusHeading();
}

// What the buttons of the list and the details do.
pbody.addEventListener('click', ev => {
  const b = ev.target.closest('[data-r]');
  if (!b || formOn() || b.hasAttribute('aria-disabled')) return;
  ev.stopImmediatePropagation();
  const v = curView(), from = b.dataset.r, at = from.indexOf(' '), what = from.slice(0, at), arg = from.slice(at + 1);
  if (what === 'add') openForm({ screen: 'kinds', from });
  else if (what === 'accept') draftStep('accept');
  else if (what === 'layers') newRule(NEW_RULE.layers(), from);
  else if (what === 'edit') { const r = rulesOf(v).find(x => String(x.id) === arg); if (r) openRule(JSON.parse(JSON.stringify(r)), r, from); }
  else if (what === 'only') newRule({ id: `${slug(nameOfEnd(v, arg))}-only`, kind: 'allow-only', from: [arg], to: [arg] }, from);
  else if (what === 'forbid') {
    const p = st.selArc && groupsOfArc(st.selArc);
    if (p) newRule({ id: `no-${p.map(g => slug(nameOfEnd(v, g))).join('-to-')}`, kind: 'forbid', from: [p[0]], to: [p[1]] }, from);
  }
});

// ------------------------------------------------------------------ the effect of the open form

let tryTimer = 0, tries = 0;
function tryRule(wait = 0) {
  clearTimeout(tryTimer);
  const n = ++tries;
  tryTimer = setTimeout(() => askTry(n), wait);
}
// While a step waits for its answer nothing is asked: that answer changes the draft, and triedAgain() follows it.
async function askTry(n) {
  if (!previewing() || asking) return;
  const f = form, id = f.rule.id;
  let found, stale = false;
  const scan = EDIT.scan;
  try {
    const r = await post('try', JSON.stringify({ view: f.view, was: f.was, rule: f.rule }));
    found = r.json; stale = r.status === 409;
  } catch (e) { found = { problem: noAnswer(e) }; }
  if (n !== tries || form !== f || !formOn() || scan !== EDIT.scan) return;
  if (stale) {
    if (f.putting) f.notice = 'The draft changed meanwhile. Look at the effect and put the rule in again.';
    f.putting = false;
    if (!asking) ask('draft', sentViews || '');   // brings the draft of the other tab, and leaves it as it is
    return;
  }
  f.found = found; f.foundId = id;
  analyze(); draw();
  if (f.putting && !found.problem) return putRule(f);
  f.putting = false;
  paintEffect();
}
// After a step of the draft, such as an undo: the rule can be gone, and its effect can be another one.
function triedAgain() {
  if (!formOn()) return;
  const v = curView(), r = form.was === null ? null : rulesOf(v).find(x => x.id === form.was);
  if (form.screen === 'rule' && form.was !== null && !r) {
    closeForm();
    announce('The draft changed, so the form is closed');
  } else if (previewing()) {
    if (r && JSON.stringify(r) !== JSON.stringify(form.old)) {
      form.putting = false;
      form.notice = 'This rule changed in the draft meanwhile. Put this one in to replace it, or cancel to keep the other.';
    }
    form.old = r;
    tryRule();
  }
}

function putRule(f) {
  if (JSON.stringify(f.rule) === JSON.stringify(f.old)) return closeForm();
  const v = curView(), rules = listOf(v.rules).slice(), at = f.was === null ? -1 : rules.findIndex(r => r && r.id === f.was), first = !rulesOf(v).length;
  if (at < 0) rules.push(f.rule); else rules[at] = f.rule;
  v.rules = rules;
  if (first) startFocus();
  f.from = '';
  closeForm();
  saveDraft();
}
function dropRule() {
  const v = curView(), was = form.was;
  v.rules = v.rules.filter(r => !(r && r.id === was));
  form.from = '';
  closeForm();
  saveDraft();
}

// ------------------------------------------------------------------ deleting a group

// What becomes of the rules that name a group: { r, i, after: the rule without it, or null, why, wider }.
function rulesWithout(v, gid) {
  return listOf(v.rules).flatMap((r, i) => {
    if (!r || typeof r !== 'object' || !namesGroup(r, gid)) return [];
    const after = JSON.parse(JSON.stringify(r)), wider = r.kind === 'no-cycles';
    let why = '';
    for (const f of fieldsOf(r)) {
      if (wider) { delete after.within; continue; }
      if (!listIn(r[f]).includes(gid)) continue;
      after[f] = listIn(r[f]).filter(x => x !== gid);
      if (f === 'groups' ? after[f].length < 2 : !after[f].length) why = f === 'groups' ? 'It would name fewer than two groups, so it is deleted too.' : f === 'order' ? 'No layer would be left, so it is deleted too.' : 'One side of the rule would be empty, so it is deleted too.';
    }
    return [{ r, i, after: why ? null : after, why, wider }];
  });
}
// A rule for one group never becomes one for the whole project unless the user says so.
const fate = x => !x.after ? 'drop' : form.answers.get(x.i) || (x.wider ? 'drop' : 'change');

// What a group takes along: its assignments, and its subgroups, which move up.
function groupLoses(v, gid) {
  const n = Object.values(v.assign).filter(x => x === gid).length, subs = v.groups.filter(x => x.parent === gid).length;
  return [...(n ? [`its ${n} assignment(s) are removed and the elements go back to where they were`] : []), ...(subs ? [`its ${subs} subgroup(s) move up one level`] : [])];
}
function deleteGroup(gid) {
  const v = curView(); if (!v) return;
  if (drafting() && rulesOf(v).some(r => namesGroup(r, gid))) return mayLeave() ? openForm({ screen: 'delete', gid, answers: new Map() }) : undefined;
  const g = v.groups.find(x => x.id === gid), parts = groupLoses(v, gid);
  if (parts.length && !confirm(`Delete group "${g.name}"? ${parts.join('; ')}.`)) return;
  removeGroup(v, gid);
  saveDraft(); rebuild(); refresh();
}
function removeGroup(v, gid) {
  const g = v.groups.find(x => x.id === gid);
  for (const s of v.groups.filter(x => x.parent === gid)) { if (g.parent) s.parent = g.parent; else delete s.parent; }
  v.groups = v.groups.filter(x => x.id !== gid);
  for (const k of Object.keys(v.assign)) if (v.assign[k] === gid) delete v.assign[k];
}
function deleteWithRules() {
  const v = curView(), gid = form.gid, next = new Map(rulesWithout(v, gid).map(x => [x.i, fate(x) === 'drop' ? null : x.after]));
  v.rules = v.rules.flatMap((r, i) => !next.has(i) ? [r] : next.get(i) ? [next.get(i)] : []);
  removeGroup(v, gid);
  form.from = '';
  rebuild();
  closeForm();
  saveDraft();
}
