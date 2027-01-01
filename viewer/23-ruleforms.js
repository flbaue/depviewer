// ------------------------------------------------------------------ the forms for rules
// spec/wiki/functional-requirements/FR-152-edit-rules-with-forms.md
//
// The markup of the open form and what its controls do. `form` and what happens to it are in 28-rules.js.

const EDGE_KINDS = ['uses', 'extends', 'implements', 'call', 'new', 'access'];   // as in internal/model/model.go
// The name of a kind, what it checks and its picture: grey is what counts, red what breaks the rule.
const RULE_KINDS = {
  layers: ['Layers', 'Each layer may depend only on the layers below it.', 'M8 9h28M8 22h28M8 35h28', 'M31 31v-5M28.5 28.5l2.5-2.5 2.5 2.5'],
  forbid: ['Forbidden dependency', 'One part may not depend on another.', 'M5 16h10v12H5zM29 16h10v12H29z', 'M19 22h6M19.5 19.5l5 5M24.5 19.5l-5 5'],
  'allow-only': ['Allowed dependencies', 'A part may depend only on what you list.', 'M5 16h10v12H5zM29 5h10v12H29zM15 20L27 12', 'M29 27h10v12H29zM15 25l4 3M21 28l4 4M25 28l-4 4'],
  independent: ['Independent groups', 'None of these groups may depend on another.', 'M17 5h10v10H17zM5 28h10v10H5zM29 28h10v10H29z', 'M19 31l6 5M25 31l-6 5'],
  'no-cycles': ['No cycles', 'Packages, files or types may not depend on each other in a circle.', 'M5 17h10v10H5zM29 17h10v10H29zM12 13C17 7 27 7 32 13', 'M32 31C27 37 17 37 12 31M12 35.5V31h4.5'],
  'no-ungrouped': ['No code without a group', 'All code must be in a group.', 'M5 8h20v28H5zM10 14h10v6H10zM10 24h10v6H10z', 'M31 19h8v6h-8z'],
};

// data-f names what a control does and its argument. It also finds the control again after the form is drawn anew.
const f_ = (what, arg = '') => `data-f="${esc(`${what} ${arg}`)}"`;
const swatch = (v, x) => { const g = v.groups.find(y => y.id === x); return `<span class="sw"${g ? ` style="--gc:${safeColor(g.color)}"` : ''} aria-hidden="true"></span>`; };
const segHtml = (what, label, on, options) => `<div class="field"><span class="lbl" id="${what}Name">${label}</span><div class="seg" role="group" aria-labelledby="${what}Name">${
  options.map(([id, name]) => `<button ${f_(what, id)}${id === on ? ' class="on"' : ''} aria-pressed="${id === on}">${name}</button>`).join('')}</div></div>`;
const checkHtml = (what, arg, on, name, style = '') => `<label class="chk"${style}><input type="checkbox" ${f_(what, arg)}${on ? ' checked' : ''}> ${name}</label>`;
const addHtml = (v, part, label, more = '') => `<select ${f_('add', part)} aria-label="${esc(label)}"><option value="">Add a group…</option>${
  shownGroups().filter(({ g }) => !listIn(form.rule[part]).includes(g.id)).map(({ g }) => `<option value="${esc(`g ${g.id}`)}">${esc(groupPath(v, g))}</option>`).join('')}${more}</select>`;

function layersHtml(v, r) {
  const l = listIn(r.order), b = (what, g, i, off, text, label) => `<button class="x" ${f_(what, g)}${off ? ' aria-disabled="true"' : ''} aria-label="${esc(label)}">${text}</button>`;
  return `<fieldset data-part="order"><legend>Layers, top to bottom</legend><ol>${l.map((g, i) => { const n = nameOfEnd(v, g); return `<li class="line" draggable="true" data-layer="${i}"><span class="grip" aria-hidden="true">⋮⋮</span>${swatch(v, g)}<span class="nm">${esc(n)}</span>${
    b('up', g, i, !i, '↑', `Move ${n} up`)}${b('down', g, i, i === l.length - 1, '↓', `Move ${n} down`)}${b('drop', `order ${g}`, i, false, '✕', `Remove ${n}`)}</li>`; }).join('')}</ol>
    <div class="acts">${addHtml(v, 'order', 'Add a layer')}<button ${f_('shown')}>Take the order shown</button></div>${checkHtml('strict', '', r.strict === true, 'No dependency may skip a layer')}</fieldset>`;
}
function endHtml(v, r, part, label) {
  const typing = form.typing === part;
  return `<fieldset data-part="${part}"><legend>${label}</legend><ul>${listIn(r[part]).map(x => { const n = nameOfEnd(v, x); return `<li class="line">${swatch(v, x)}<span class="nm">${esc(n)}</span><button class="x" ${f_('drop', `${part} ${x}`)} aria-label="${esc(`Remove ${n}`)}">✕</button></li>`; }).join('')}</ul>
    ${addHtml(v, part, `Add to: ${label}`, '<option value="ext">External code…</option>')}
    ${typing ? `<div class="acts"><input type="text" class="mono" ${f_('ext', part)} aria-label="Selector for external code" aria-describedby="extHelp" value="${esc(form.ext)}" spellcheck="false" autocapitalize="off"><button ${f_('addExt', part)}>Add</button></div><p id="extHelp" class="help">${form.extError ? `<span class="red">This ${esc(form.extError)}.</span>` : 'Such as <code>ext:java.**</code>.'}</p>` : ''}</fieldset>`;
}
const PARTS = {
  layers: layersHtml,
  forbid: (v, r) => endHtml(v, r, 'from', 'Code in') + endHtml(v, r, 'to', 'may not depend on'),
  'allow-only': (v, r) => endHtml(v, r, 'from', 'Code in') + endHtml(v, r, 'to', 'may only depend on') + '<section id="ruleUses"></section>',
  independent: (v, r) => `<fieldset data-part="groups"><legend>Groups that may not depend on each other</legend>${shownGroups().map(({ g, depth }) =>
    checkHtml('member', g.id, listIn(r.groups).includes(g.id), `${swatch(v, g.id)}${esc(g.name)}`, ` style="padding-left:${depth * 20}px"`)).join('')}${
    listIn(r.groups).filter(x => !v.groups.some(g => g.id === x)).map(x => checkHtml('member', x, true, esc(x))).join('')}</fieldset>`,
  'no-cycles': (v, r) => segHtml('level', 'No cycles between', r.level, [['package', 'Packages'], ['file', 'Files'], ['type', 'Types']]) +
    `<div class="field"><label for="within">Where</label><select id="within" ${f_('within')}><option value="">In the whole project</option>${shownGroups().map(({ g }) => `<option value="${esc(g.id)}"${g.id === r.within ? ' selected' : ''}>Only in ${esc(groupPath(v, g))}</option>`).join('')}</select></div>`,
  'no-ungrouped': (v, r) => `<div class="field"><label for="scope">Only check (optional)</label><input type="text" id="scope" class="mono" ${f_('scope')} value="${esc(r.scope || '')}" aria-describedby="scopeHelp" spellcheck="false" autocapitalize="off"><p id="scopeHelp" class="help">A selector such as <code>package:com.example.**</code>. Leave it empty to check all code.</p></div>`,
};
const moreText = r => `${r.tests === true ? 'with' : 'without'} tests, ${r.edgeKinds ? `${r.edgeKinds.length} of ${EDGE_KINDS.length} kinds` : 'all kinds'}`;
function ruleHtml(v, r) {
  const [name, about] = RULE_KINDS[r.kind], warn = r.severity === 'warning';
  return `<h2>${form.was === null ? 'New rule' : `Edit ${esc(form.was)}`}</h2><p class="help">${name}. ${about}</p>${form.beside || ''}${PARTS[r.kind](v, r)}
    ${segHtml('severity', 'If it is broken', warn ? 'warning' : 'error', [['error', 'Error'], ['warning', 'Warning']])}<p class="help under">${warn ? 'The check passes, unless it runs with <code>--fail-on warning</code>.' : 'The check fails.'}</p>
    <div class="field"><label for="ruleId">Name</label><input type="text" id="ruleId" ${f_('id')} value="${esc(r.id)}" aria-describedby="idHelp" spellcheck="false" autocapitalize="off"><p id="idHelp" class="help"></p></div>
    <div class="field"><label for="ruleWhy">Why this rule exists (optional)</label><textarea id="ruleWhy" class="prose" rows="2" ${f_('description')}>${esc(r.description || '')}</textarea></div>
    <details${form.more ? ' open' : ''} data-more><summary ${f_('more')}><span class="lbl">More options</span><span class="help" id="moreText">${moreText(r)}</span></summary>${checkHtml('tests', '', r.tests === true, 'Check test code too')}
      <fieldset data-part="edgeKinds"><legend>Kinds of dependency that count</legend><div class="two">${EDGE_KINDS.map(k => checkHtml('edge', k, !r.edgeKinds || r.edgeKinds.includes(k), k)).join('')}</div></fieldset></details>
    ${form.was === null ? '' : `<div class="acts"><button ${f_('remove')}>Delete rule</button></div>`}<section id="ruleBreaks"></section>
    <div class="bar"><div role="status"><div id="ruleCount"></div><div id="ruleChange" class="help"></div></div><p id="ruleProblem" class="red" role="alert"></p>
      <div class="acts"><button class="pri" ${f_('put')}>Put into the draft</button><button ${f_('cancel')}>Cancel</button></div></div>`;
}
const kindsHtml = () => `<div class="head"><h2>What should the rule check?</h2><button ${f_('cancel')}>Cancel</button></div>${Object.entries(RULE_KINDS).map(([k, [name, text, grey, red]]) =>
  `<button class="kindOf" ${f_('kind', k)}><svg aria-hidden="true" width="44" height="44" viewBox="0 0 44 44"><path d="${grey}"/><path class="bad" d="${red}"/></svg><span><b>${name}</b> <code class="help">${k}</code><span class="help">${text}</span></span></button>`).join('')}`;
function deleteHtml(v) {
  const g = v.groups.find(x => x.id === form.gid), l = rulesWithout(v, form.gid), drop = l.filter(x => fate(x) === 'drop').length, change = l.length - drop, loses = groupLoses(v, form.gid);
  const radio = (x, to, text) => `<label class="chk"><input type="radio" name="fate${x.i}" ${f_('fate', `${x.i} ${to}`)}${fate(x) === to ? ' checked' : ''}> <span>${text}</span></label>`;
  return `<h2>Delete ${esc(g.name)}?</h2><p>${l.length === 1 ? 'One rule names this group. Decide what happens to it.' : `${l.length} rules name this group. Decide what happens to them.`} The code stays${loses.length ? `; ${loses.join('; ')}` : ''}.</p>
    ${l.map(x => `<fieldset class="boxed"><legend>${esc(x.r.id || x.r.kind)}</legend><p class="help">${esc(ruleText(v, x.r))}</p>${x.after ? radio(x, 'change', `${x.wider ? 'Change it: it then checks the whole project' : 'Change it'}<span class="help">${esc(ruleText(v, x.after))}</span>`) + radio(x, 'drop', 'Delete the rule') : `<p>${x.why}</p>`}</fieldset>`).join('')}
    <div class="bar"><p role="status"><b>${[...(change ? [`${plural(change, 'rule')} changed`] : []), ...(drop ? [`${plural(drop, 'rule')} deleted`] : [])].join(', ')}</b></p>
      <div class="acts"><button class="pri" ${f_('delete')}>Delete group and apply</button><button ${f_('cancel')}>Cancel</button></div></div>`;
}

const SCREENS = { kinds: kindsHtml, rule: v => ruleHtml(v, form.rule), delete: deleteHtml, accept: () => acceptHtml(), changes: () => changesHtml(), change: () => changeHtml() };
// Draws the form anew. The control that had the focus keeps it. If it is gone, the next one of its part gets it.
const byF = f => [...pbody.querySelectorAll('[data-f]')].find(e => e.dataset.f === f);
function paintForm() {
  const v = curView(), had = pbody.contains(document.activeElement) ? document.activeElement : null, top = aside.scrollTop;
  const part = had && had.closest('[data-part]'), at = had && 'selectionStart' in had ? had.selectionStart : null, focus = had && had.dataset.f;
  pbody.innerHTML = `<div class="rform">${SCREENS[form.screen](v)}</div>`;
  if (previewing()) paintEffect();
  aside.scrollTop = top;
  if (!had) return;
  const same = focus && byF(focus), near = part && pbody.querySelector(`[data-part="${part.dataset.part}"]`), to = same || near && near.querySelector('select, button:not([aria-disabled]), input');
  if (!to) return focusHeading();
  to.focus({ preventScroll: true });
  if (same && at !== null && to.type === 'text') to.setSelectionRange(at, at);
}

// What is still missing before the core can check the rule.
function missing(r) {
  if (r.kind === 'layers') return listIn(r.order).length ? '' : 'Add at least one group';
  if (r.kind === 'independent') return listIn(r.groups).length > 1 ? '' : 'Pick at least two groups';
  return r.kind !== 'forbid' && r.kind !== 'allow-only' || listIn(r.from).length && listIn(r.to).length ? '' : r.kind === 'forbid' ? 'Add a group on both sides' : 'Add what the rule is about and what it may use';
}
// Only what the answer of the core changes, so that a field the user writes in stays as it is.
function paintEffect() {
  if (!$('#ruleCount')) return;
  const { rule: r, was, old, found, foundId } = form, v = curView(), say = (id, text) => { if ($(id).textContent !== text) $(id).textContent = text; };
  const hint = !form.tried && missing(r), late = form.scopeOpen, ok = found && !found.problem && !hint && !late, mine = listOf(v.violations).filter(x => old && x.rule === was);
  const items = !ok ? [] : [...M.places.map(p => placeLi(p, foundId, 'hits')), ...M.accepted.map(p => placeLi(p, foundId, 'acc'))]
    .concat([false, true].flatMap(a => itemsOf(ungroupedOf(v, a))).map(o => `<li data-o="${esc(o.okey)}"><button class="ref">${icon(o)}${esc(origLabel(o))}<span class="where">in no group</span></button></li>`));
  say('#ruleCount', late ? 'Checking when you leave the field' : hint || (!found ? 'Checking…' : found.problem ? 'Not a valid rule' : countText(found.count, found.accepted, items.length, r.kind)));
  $('#ruleCount').className = ok && found.count > found.accepted && r.severity !== 'warning' ? 'red' : '';
  const diff = ok ? found.count - mine.length : 0;
  say('#ruleChange', !ok ? hint || found && found.problem ? 'Once it is complete, you see what it breaks.' : '' : !old ? 'If you put it into the draft' : diff ? `${Math.abs(diff)} ${diff > 0 ? 'more' : 'fewer'} than in the draft now (${mine.length})` : 'As in the draft now');
  say('#ruleProblem', [form.notice, !hint && !late && found && found.problem].filter(Boolean).join(' '));
  const accepted = mine.filter(x => x.baselined).length;
  say('#idHelp', accepted && r.id !== was ? `${accepted === 1 ? 'Its accepted violation counts' : `Its ${accepted} accepted violations count`} as new under another name.` : '');
  const bad = (id, is) => { const e = $(id); if (e) { if (is) e.setAttribute('aria-invalid', 'true'); else e.removeAttribute('aria-invalid'); } };
  bad('#ruleId', !r.id || r.id.includes('|') || rulesOf(v).some(x => x.id === r.id && x.id !== was));
  bad('#scope', !late && !!r.scope && !!selectorError(r.scope));
  const had = pbody.contains(document.activeElement) && document.activeElement.closest('#ruleBreaks, #ruleUses'), li = had && document.activeElement.closest('li');
  paintBreaks(items);
  if ($('#ruleUses')) $('#ruleUses').innerHTML = ok ? usesHtml(v, found.violations) : '';
  const to = li && [...pbody.querySelectorAll('#ruleBreaks li')].find(x => li.dataset.place ? x.dataset.place === li.dataset.place : x.dataset.o === li.dataset.o);
  if (to && to.querySelector('button')) to.querySelector('button').focus({ preventScroll: true }); else if (had && !pbody.contains(document.activeElement)) focusHeading();
}
function paintBreaks(items) {
  const more = !form.all && items.length > LIST_MAX;
  $('#ruleBreaks').innerHTML = items.length ? `<h3>What it breaks</h3><ul>${(more ? items.slice(0, LIST_MAX) : items).join('')}</ul>${more ? `<button ${f_('all')}>Show all ${items.length}</button>` : ''}` : '';
  for (const li of pbody.querySelectorAll('#ruleBreaks li')) {
    const b = li.querySelector('button');
    if (phone()) { const s = document.createElement('span'); s.innerHTML = b.innerHTML; b.replaceWith(s); }   // the form hides the tree there
    else if (st.pick && st.pick.place && st.pick.place === li.dataset.place) b.setAttribute('aria-current', 'true');
  }
}

// What an allow-only rule could also allow, because the code uses it today.
const JVM_ROOTS = new Set(['java', 'javax', 'jdk', 'kotlin', 'kotlinx', 'android', 'androidx']);
function extSelector(e) {
  const q = e.t.unit ? e.t.unit.q : e.t.q, at = q.split('.');
  if (/^[?(]|\*/.test(q)) return '';   // not resolved, or no selector can name it
  if (!['java', 'kotlin'].includes(e.f.unit && e.f.unit.lang)) return `ext:${q}`;
  const n = JVM_ROOTS.has(at[0]) ? 1 : 2;
  return at.length > n ? `ext:${at.slice(0, n).join('.')}.**` : `ext:${q}.**`;
}
function usesHtml(v, violations) {
  const uses = new Map();
  for (const x of violations) if (x.edges && x.edges.length) {
    const [f, t] = x.edges[0].map(i => D.nodes[i]), to = t.k.startsWith('ext') ? extSelector({ f, t }) : decide(v, t).gid;
    if (to) uses.set(to, (uses.get(to) || 0) + 1);
  }
  return uses.size ? `<h3>Also used today</h3><ul>${[...uses].map(([to, n]) => `<li class="use"><span class="nm">${esc(nameOfEnd(v, to))}</span><span class="help">${plural(n, 'violation')}</span><button ${f_('allow', to)} aria-label="${esc(`Allow ${nameOfEnd(v, to)}`)}">Allow</button></li>`).join('')}</ul>` : '';
}

// ------------------------------------------------------------------ what the controls do

// A change of the rule. A field the user writes in is not drawn anew.
function changeRule(set, writing = false) {
  set(form.rule);
  form.dirty = true;
  if (!writing) paintForm();
  tryRule(writing ? 200 : 0);
}
// One group stays a text if it was one, and a switch that was in the file stays there.
const setList = (r, k, l) => { r[k] = l.length === 1 && form.old && typeof form.old[k] === 'string' ? l[0] : l; };
const setSwitch = (r, k, x, usual) => { if (x === usual && !(form.old && hasOwn(form.old, k))) delete r[k]; else r[k] = x; };
const addTo = (part, x) => changeRule(r => { if (!listIn(r[part]).includes(x)) setList(r, part, [...listIn(r[part]), x]); });
const setText = (r, k, x) => { if (x) r[k] = x; else delete r[k]; };
function moveLayer(from, to) {
  const l = listIn(form.rule.order).slice();
  if (to < 0 || to >= l.length || from === to) return;
  l.splice(to, 0, ...l.splice(from, 1));
  changeRule(r => setList(r, 'order', l));
  announce(`${nameOfEnd(curView(), l[to])}: layer ${to + 1} of ${l.length}`);
}
// Takes the selector for external code from its field. False if it is none.
function takeExt() {
  const part = form.typing, x = form.ext.trim();
  form.extError = !x.startsWith('ext:') ? 'must start with ext: and a pattern, such as ext:java.**' : selectorError(x);
  if (form.extError) { paintForm(); byF(`ext ${part}`).focus(); return false; }
  form.typing = null; form.ext = 'ext:';
  addTo(part, x);
  return true;
}

const FORM_ACTS = {
  kind: k => newRule(NEW_RULE[k]()),
  cancel: () => closeForm(form.back),
  put: () => {
    if (form.typing && !['', 'ext:'].includes(form.ext.trim()) && !takeExt()) return;
    form.tried = true; form.scopeOpen = false; form.notice = ''; form.putting = true;
    paintEffect(); tryRule();
  },
  remove: dropRule,
  delete: deleteWithRules,
  write: writeAccepted,
  place: pickAccepted,
  up: g => { const i = listIn(form.rule.order).indexOf(g); moveLayer(i, i - 1); },
  down: g => { const i = listIn(form.rule.order).indexOf(g); moveLayer(i, i + 1); },
  drop: arg => { const at = arg.indexOf(' '), part = arg.slice(0, at), x = arg.slice(at + 1); changeRule(r => setList(r, part, listIn(r[part]).filter(y => y !== x))); },
  shown: () => changeRule(r => setList(r, 'order', shownOrder())),
  level: x => changeRule(r => { r.level = x; }),
  severity: x => changeRule(r => setSwitch(r, 'severity', x, 'error')),
  addExt: () => takeExt(),
  allow: x => addTo('to', x),
  all: () => { form.all = true; paintForm(); },
};
const FORM_CHANGES = {
  strict: (_, e) => changeRule(r => setSwitch(r, 'strict', e.checked, false)),
  tests: (_, e) => changeRule(r => setSwitch(r, 'tests', e.checked, false)),
  member: (g, e) => changeRule(r => setList(r, 'groups', e.checked ? [...listIn(r.groups), g] : listIn(r.groups).filter(x => x !== g))),
  edge: (k, e) => changeRule(r => {
    const l = EDGE_KINDS.filter(x => x === k ? e.checked : !r.edgeKinds || r.edgeKinds.includes(x));
    if (l.length === EDGE_KINDS.length) delete r.edgeKinds; else r.edgeKinds = l;
  }),
  within: (_, e) => changeRule(r => setText(r, 'within', e.value)),
  fate: arg => { const [i, to] = arg.split(' '); form.answers.set(+i, to); paintForm(); },
  sure: (_, e) => { form.sure = e.checked; paintForm(); },
  add: (part, e) => { if (!addKey) addChosen(part, e); else announce('Press Enter to add it'); },
};
const FORM_INPUTS = {
  id: e => changeRule(r => { r.id = e.value; }, true),
  description: e => { setText(form.rule, 'description', e.value); form.dirty = true; },
  scope: e => { form.scopeOpen = true; changeRule(r => setText(r, 'scope', e.value.trim()), true); paintEffect(); },
  ext: e => { form.ext = e.value; },
};
// In a closed list a key such as ArrowDown chooses at once. The group is then added with Enter, not in passing.
let addKey = false;
function addChosen(part, e) {
  if (e.value === 'ext') { form.typing = part; form.extError = ''; paintForm(); byF(`ext ${part}`).focus(); }
  else if (e.value) addTo(part, e.value.slice(2));
}

const actOf = (el, acts) => { const f = el.dataset.f, at = f.indexOf(' '), what = f.slice(0, at); return hasOwn(acts, what) ? [acts[what], f.slice(at + 1)] : null; };
pbody.addEventListener('click', ev => {
  if (!formOn()) return;
  const b = ev.target.closest('button[data-f]'), li = ev.target.closest('#ruleBreaks li'), a = b && actOf(b, FORM_ACTS);
  ev.stopImmediatePropagation();
  if (ev.target.closest('[data-more] > summary')) form.more = !ev.target.closest('details').open;
  else if (a) { if (!b.hasAttribute('aria-disabled')) a[0](a[1]); }
  else if (li && !phone()) {
    if (li.dataset.place) { if (st.pick && st.pick.place === li.dataset.place) setPick(null); else selectPlace(li.dataset.place, form.foundId); }
    else { const n = shownRow(D.byOKey.get(li.dataset.o), form.foundId); if (n) reveal(n, true); }
    entry = null;
  }
});
pbody.addEventListener('change', ev => {
  const a = formOn() && ev.target.dataset.f && actOf(ev.target, FORM_CHANGES);
  if (a) a[0](a[1], ev.target);
});
pbody.addEventListener('input', ev => {
  const a = formOn() && ev.target.dataset.f && actOf(ev.target, FORM_INPUTS);
  if (a) a[0](ev.target);
});
pbody.addEventListener('keydown', ev => {
  if (!formOn() || !ev.target.dataset.f) return;
  const [what, part] = ev.target.dataset.f.split(' ');
  if (what === 'ext' && ev.key === 'Enter') { ev.preventDefault(); takeExt(); }
  if (what !== 'add') return;
  if (ev.key === 'Enter' && ev.target.value) { ev.preventDefault(); return addChosen(part, ev.target); }
  addKey = ev.key !== 'Enter' && ev.key !== ' ';
  setTimeout(() => { addKey = false; });
});
pbody.addEventListener('focusout', ev => {
  if (!formOn() || !ev.target.isConnected || !ev.target.dataset.f) return;
  const what = ev.target.dataset.f.split(' ')[0];
  if (what === 'add') ev.target.value = '';
  if (what === 'scope' && form.scopeOpen) { form.scopeOpen = false; paintEffect(); }
});
// A layer can be dragged to another place. The buttons do the same.
let layerFrom = -1;
const layerAt = ev => { const li = formOn() && ev.target.closest && ev.target.closest('[data-layer]'); return li ? +li.dataset.layer : -1; };
pbody.addEventListener('dragstart', ev => { layerFrom = layerAt(ev); if (layerFrom >= 0) { ev.dataTransfer.setData('text/plain', ''); ev.dataTransfer.effectAllowed = 'move'; } });
pbody.addEventListener('dragover', ev => { if (layerFrom >= 0 && layerAt(ev) >= 0) ev.preventDefault(); });
pbody.addEventListener('drop', ev => { const to = layerAt(ev); if (layerFrom >= 0 && to >= 0) { ev.preventDefault(); moveLayer(layerFrom, to); } layerFrom = -1; });
pbody.addEventListener('dragend', () => { layerFrom = -1; });
