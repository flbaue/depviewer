// ------------------------------------------------------------------ reviewing changes in edit mode
// spec/wiki/functional-requirements/FR-158-review-changes-to-the-architecture-one-by-one.md
//
// Two lists take the place of the panel's content, as a form does (28-rules.js). "Changes" lists what differs between
// the architecture file and the last commit: the user keeps a change or puts it back. A save whose file changed outside
// lists those changes (FR-153): the user takes them into the draft or leaves them out. The core makes both lists and
// their numbers. EDIT.changes and EDIT.outside say how each entry stands beside the draft:
// { id: of the list, open: how many are to decide, states, left: how many of its violations the draft has, both and edited:
// the versions of what the draft changed too, numbers: what taking each entry of a save does to the draft now }.
//
// form: { screen: 'changes' | 'change', list: the answer of the core, filter: 'open' | 'all', at: the entry that shows,
//   asks: { how, needs }: which entries turn with it }

let reviewAnswer = null;   // { what, r, ok }: the latest answer about a list that the page does not show yet
let decision = null;       // { how, name, turned }: what the user decided last

const reviewing = () => !!form && (form.screen === 'changes' || form.screen === 'change');
const standing = () => (form.list.outside ? EDIT.outside : EDIT.changes) || { states: [], open: 0 };
// An entry with its numbers. Those of a save follow the draft.
function entryAt(i) {
  const x = form.list.entries[i], s = standing(), now = s.id === form.list.id && s.numbers && s.numbers[i];
  return now ? { ...x, added: 0, removed: 0, adds: [], removes: [], with: [], why: '', ...now } : x;
}
// The entry that shows: the tree marks its violations alone, and the row of its group.
// None while its list and the tree are of two scans, as the numbers of its elements are those of one model.
const openEntry = () => formOn() && form.screen === 'change' && !newModel && standing().id === form.list.id ? entryAt(form.at) : null;
const showsIn = (p, v) => !!v && p.view === v.id || !V.views.some(y => y.id === p.view);   // a view that the draft does not have shows in the current one
const addedFound = v => { const x = openEntry(); return x ? (x.adds || []).filter(p => p.found && showsIn(p, v)).map(p => p.found) : []; };
const isItsGroup = n => { const x = n.k === 'group' && formOn() && form.screen === 'change' && form.list.entries[form.at]; return !!x && x.kind === 'group' && x.view === V.current && String(x.id) === String(n.gid); };
const isOpen = s => s === 'open' || s === 'both';
const KINDS = { view: 'View', group: 'Group', rule: 'Rule', field: 'Field' };
const STATES = { open: 'to decide', both: 'to decide', kept: 'kept', back: 'put back, not saved', edited: 'edited, not saved', taken: 'taken', left: 'left out', mine: 'yours' };
const stateText = (s, i) => s === 'taken' && hasOwn(standing().both || {}, String(i)) ? 'the file’s' : STATES[s] || '';
// The order of the entries: the fields of the whole file come last.
const inFile = x => x.kind === 'field' && !x.viewName;
const sequence = () => form.list.entries.map((x, i) => i).sort((a, b) => inFile(form.list.entries[a]) - inFile(form.list.entries[b]) || a - b);
const joined = l => l.join(', ').replace(/, ([^,]*)$/, ' and $1');

// ------------------------------------------------------------------ the list

const numberText = x => x.why ? /scan/.test(x.why) ? 'needs a scan' : 'no number' : [x.added && `+${x.added}`, x.removed && `−${x.removed}`].filter(Boolean).join(' ') || 'no effect';
function baseText(l) {
  const file = fileName(l.file), b = l.base || {};
  if (l.outside) return 'Nothing was saved. Decide what to take into your draft. Your own changes stay in it.';
  if (b.opened) return `${b.problem ? `The last commit cannot be compared with: ${b.problem}. This` : 'There is no Git commit to compare with, so this'} is the file as you opened it. To compare with another file, start edit mode with --since-file <file>.`;
  return `${file}, compared with ${b.file ? b.file : `commit ${b.commit}${b.branch ? `, where your branch left ${b.branch}` : ''}`}`;
}
function listTitle(l) {
  const n = l.entries.length, b = l.base || {};
  if (l.outside) return 'The architecture file changed';
  return !n ? b.opened ? 'Nothing changed' : 'No changes left' : `${plural(n, 'change')} since ${b.opened ? 'you opened the file' : b.file ? fileName(b.file) : b.branch ? `your branch left ${b.branch}` : b.named ? `commit ${b.commit}` : 'the last commit'}`;
}
const draftTotal = () => V.views.reduce((n, v) => n + (Array.isArray(v.violations) ? v.violations.length : 0), 0);
function changesHtml() {
  const l = form.list, s = standing(), n = l.entries.length, top = `<div><button ${f_('home')}>Overview</button></div><h2>${esc(listTitle(l))}</h2><p class="help">${esc(baseText(l))}</p>`;
  if (!n) return top;
  const some = s.open > 0, only = some && form.filter !== 'all', order = sequence().filter(i => !only || isOpen(s.states[i])).sort((a, b) => isOpen(s.states[b]) - isOpen(s.states[a]));
  const page = form.all ? order : order.slice(0, LIST_MAX), part = i => inFile(l.entries[i]) ? 'In the whole file' : `In the view ${l.entries[i].viewName || l.entries[i].name}`;
  const sr = t => `<span class="sr">${t}</span>`;   // for screen readers
  const row = i => {
    const x = entryAt(i), state = stateText(s.states[i], i);
    return `<li><button class="chg" ${f_('entry', i)}><span><span class="help">${KINDS[x.kind]}</span> <b>${esc(x.name)}</b>${sr(', ')}<span class="help">${esc(whatText(x))}${s.states[i] === 'both' ? '. You changed it too' : ''}</span></span>${sr(', violations: ')}<span><b class="${x.added ? 'red' : x.why ? 'help' : ''}">${esc(numberText(x))}</b>${sr(', ')}<span class="help">${esc(state)}</span></span></button></li>`;
  };
  const before = l.outside ? '' : ` ${l.base.opened ? 'When you opened it' : l.base.file ? `In ${fileName(l.base.file)}` : 'At the commit'}: ${l.before}.`;
  return `${top}<div class="head"><div class="seg" role="group" aria-label="Which changes">${[['open', `To decide (${s.open})`, only], ['all', `All (${n})`, !only]].map(([id, name, on]) =>
    `<button ${f_('filter', id)}${on ? ' class="on"' : ''} aria-pressed="${on}"${id === 'open' && !some ? ' aria-disabled="true"' : ''}>${name}</button>`).join('')}</div><span class="help">Violations</span></div>
    ${[...new Set(page.map(part))].map(p => `<section data-part="${esc(p)}"><h3>${esc(p)}</h3><ul class="chgs">${page.filter(i => part(i) === p).map(row).join('')}</ul></section>`).join('')}
    ${order.length > page.length ? `<div><button ${f_('all')}>Show all ${order.length}</button></div>` : ''}
    <p class="help">Plus: violations this change alone adds. Minus: violations it removes. One violation can need two changes, so the numbers do not add up to the total.</p>
    <div class="bar"><div role="status"><div class="sum">${some ? `${s.open} of ${n} to decide` : 'All changes are decided'}</div><div class="help">In your draft: ${plural(draftTotal(), 'violation')}.${esc(before)}</div></div>
      <div class="acts">${some ? `<button class="pri" ${f_('go')}>Go through them</button>${!l.outside && s.open > 1 ? `<button ${f_('keepRest')}>Keep ${s.open === n ? 'all' : 'the other'} ${s.open}</button>` : ''}`
    : EDIT.unsaved || l.outside ? `<button class="pri" ${f_('saveAll')}>Save</button>` : `<button class="pri" ${f_('home')}>Overview</button>`}</div></div>`;
}

// ------------------------------------------------------------------ one entry

// What each version of an entry that both changed would lose.
function losesHtml(x, both) {
  const only = (mine, theirs) => both.filter(d => d[mine] !== d.was && d[mine] !== d[theirs]).map(d => x.kind === 'rule' ? `“${fieldWords(x, d.what)}”` : d.what);
  const say = l => l.length ? esc(joined(l)) : 'nothing';
  return `<section class="part"><h3>What gets lost</h3><p><b>Take the file’s:</b> what you changed in ${say(only('draft', 'file'))}.</p><p><b>Keep mine:</b> what the file changed in ${say(only('file', 'draft'))}.</p></section>`;
}
function effectOf(x) {
  if (x.why) return 'No number';
  return x.added ? `Adds ${plural(x.added, 'violation')}${x.removed ? `, removes ${x.removed}` : ''}` : x.removed ? `Removes ${plural(x.removed, 'violation')}` : 'Changes no violation';
}
function noteOf(x, i, state) {
  const { left } = standing(), rest = left && left[i], names = (x.with || []).map(j => form.list.entries[j].name), at = (x.added ? x.adds : x.removes || []).length;
  const OWN = { both: 'You changed it too. Pick one version, or combine them.', open: 'Only in the file so far, not in your draft.', taken: 'It is in your draft.', mine: 'You kept your version.', left: 'You left it out. Save then removes it from the file.' };
  if (viewGone(x)) return `Your draft does not have the view ${x.viewName || x.name} any more. ${form.list.outside ? 'Take the file’s' : 'Keep change or Put back'} brings it back.`;
  const with_ = names.length ? `The number is with ${joined(names)}, which ${names.length === 1 ? 'goes' : 'go'} along.` : '';
  if (form.list.outside) return [OWN[state], x.why ? `${capital(x.why)}.` : with_].filter(Boolean).join(' ');
  const first = { back: 'You put it back. Not saved yet. The number is for the file as it is.', edited: 'You edited it. Not saved yet. The number is for the file as it is.', kept: 'You kept it.' }[state] || '';
  return [first, x.why && `${capital(x.why)}.`, state === 'back' || state === 'edited' ? '' : rest < x.added ? `In the file. Your other decisions leave ${rest} of them in the draft.` : with_ || (at > 1 ? `At ${at} places.` : '')].filter(Boolean).join(' ');
}
// Is the entry a part of a view that the draft does not have any more? An added or deleted view is no part, but all of it.
const viewGone = x => (x.kind === 'rule' || x.kind === 'group' || x.kind === 'view' && x.what === 'changed') && !V.views.some(v => v.id === x.view);
// An entry that is a rule names what turns with it. Everything else is named by it, unless the entry comes into being.
// Groups need the group that they or their elements are in.
function asksHtml(x) {
  const { how, needs } = form.asks, l = needs.map(i => form.list.entries[i]), one = l.length === 1, all = one ? 'both' : `all ${l.length + 1}`;
  const names = joined(l.map(y => `the ${y.kind} ${y.name}`)), goes = how === 'back' ? x.what === 'added' : x.what === 'deleted';
  const must = `${one ? 'it' : 'they'} must be ${{ back: 'put back', keep: 'kept', take: 'taken' }[how]} too`;
  const verb = (goes ? l : [x]).every(y => y.kind === 'rule') ? 'name' : 'need';
  const text = viewGone(x) ? `Your draft does not have the view ${x.viewName || x.name} any more, so ${names} ${must.replace(/^\w+ /, '')}.` : goes ? `${names} ${verb}${one ? 's' : ''} this ${x.kind}, so ${must}.` : `It ${verb}s ${names}, so ${must}.`;
  return `<p id="asks" tabindex="-1" role="alert">${esc(capital(text))}</p><div class="acts"><button class="pri" ${f_('sure')}>${{ back: `Put ${all} back`, keep: `Keep ${all}`, take: `Take ${all}` }[how]}</button><button ${f_('unasked')}>Cancel</button></div>`;
}
const canEdit = (x, state) => (x.kind === 'rule' || x.kind === 'group') && (!form.list.outside || state === 'both' || state === 'mine') && !!draftOf(x);
// What the draft has of an entry: its rule or its group.
function draftOf(x) {
  const v = V.views.find(y => y.id === x.view);
  return v && (x.kind === 'rule' ? rulesOf(v) : v.groups).find(y => String(y.id) === x.id);
}
function changeHtml() {
  const l = form.list, i = form.at, x = entryAt(i), s = standing(), state = s.states[i], both = s.both && s.both[i], edited = state === 'edited' && s.edited && s.edited[i], n = l.entries.length, order = sequence(), at = order.indexOf(i);
  const step = (what, to, off) => `<button ${f_('entry', to)}${off ? ' aria-disabled="true"' : ''}>${what}</button>`;
  const places = (what, title) => {
    const all = x[what] || [];
    return all.length ? `<section class="part"><h3>${title}</h3><ul>${(form.all ? all : all.slice(0, LIST_MAX)).map((p, j) => {
      const html = `${esc(p.what)}<span class="where">${esc([p.at.replace(/^.*\//, ''), p.rule, p.count > 1 ? plural(p.count, 'violation') : ''].filter(Boolean).join(' · '))}</span>`;
      return `<li>${phone() ? html : `<button class="ref" ${f_('spot', `${what} ${j}`)}${form.spot === `${what} ${j}` && st.pick && st.pick.fade ? ' aria-current="true"' : ''}>${html}</button>`}</li>`;
    }).join('')}</ul>${form.all || all.length <= LIST_MAX ? '' : `<button ${f_('all')}>Show all ${all.length}</button>`}</section>` : '';
  };
  const [yes, no, yesTo, noTo] = both ? ['Take the file’s', 'Keep mine', 'take', 'leave'] : l.outside ? ['Take into my draft', 'Leave out', 'take', 'leave'] : ['Keep change', 'Put back', 'keep', 'back'];
  const what = (both ? bothHtml(x, both) : diffHtml(x)) + (x.reason ? `<p><span class="help">Reason given:</span> ${esc(x.reason)}</p>` : '');
  return `<div class="head"><button ${f_('list')}>All changes</button><span class="steps">${step('Previous', order[at - 1], !at)} <span class="help">${at + 1} of ${n}</span> ${step('Next', order[at + 1], at === n - 1)}</span></div>
    <h2>${esc(x.name)}</h2><p class="help under">${KINDS[x.kind]} ${x.kind === 'view' ? '' : x.viewName ? `in the view ${esc(x.viewName)}` : 'of the whole file'}${x.kind === 'view' ? '' : ','} ${esc(x.what)}</p>
    ${what ? `<section class="part"><h3>What changed</h3>${what}</section>` : ''}
    ${both ? losesHtml(x, both) : ''}${edited ? editedHtml(x, edited) : ''}${places('adds', 'Violations it adds')}${places('removes', 'Violations it removes')}
    <div class="bar"><div role="status"><div class="sum${x.added ? ' red' : ''}">${effectOf(x)}</div><div class="help">${esc(noteOf(x, i, state))}</div></div>
      ${form.asks ? asksHtml(x) : `<div class="acts"><button class="pri" ${f_('decide', yesTo)}>${yes}</button>${canEdit(x, state) ? `<button ${f_('editEntry')}>${both ? 'Combine…' : 'Edit'}</button>` : ''}<button ${f_('decide', noTo)}>${no}</button></div>`}</div>`;
}

// ------------------------------------------------------------------ what the controls do

const showList = more => openForm({ screen: 'changes', list: form.list, filter: form.filter, ...more });
function showChange(i, more) {
  const x = form.list.entries[i]; if (!x) return;
  openForm({ screen: 'change', list: form.list, filter: form.filter, at: i, asks: null, ...more });
  if (x.view !== V.current && V.views.some(v => v.id === x.view)) { form.back = null; switchView(x.view); focusHeading(); }
}
// The next entry to decide, after the one that shows, or the list when none is left.
function showNext() {
  const s = standing().states, order = sequence(), from = form.screen === 'change' ? order.indexOf(form.at) + 1 : 0;
  const next = [...order.slice(from), ...order.slice(0, from)].find(i => isOpen(s[i]));
  if (next === undefined) showList(); else showChange(next);
}
const waiting = what => [asking, ...queue.map(q => q.what)].includes(what);   // a second click
const DONE = { keep: ['kept'], back: ['back'], take: ['taken'], leave: ['left', 'mine'] };
function answerWith(how, sure = false) {
  if (waiting(how)) return;
  if (DONE[how].includes(standing().states[form.at])) return showNext();   // as it is already
  const x = form.list.entries[form.at], also = sure && form.asks ? form.asks.needs.map(i => form.list.entries[i].name) : [];
  const both = hasOwn(standing().both || {}, String(form.at));
  decision = { how, name: both ? `${how === 'take' ? 'the file’s' : 'your'} version of ${x.name}` : joined([x.name, ...also]), both, turned: how !== 'keep' || standing().states[form.at] !== 'open' };
  sendDraft();
  ask(how, JSON.stringify({ id: form.list.id, entry: form.at, sure }));
}
Object.assign(FORM_ACTS, {
  home: () => closeForm(),
  list: () => showList(),
  entry: i => showChange(+i),
  go: () => showNext(),
  filter: x => { form.filter = x; form.all = false; paintForm(); },
  keepRest: () => { if (waiting('keep/all')) return; decision = { how: 'keep', name: plural(standing().open, 'change'), turned: false }; sendDraft(); ask('keep/all', JSON.stringify({ id: form.list.id })); },
  saveAll: () => draftStep('save'),
  decide: how => answerWith(how),
  sure: () => answerWith(form.asks.how, true),
  unasked: () => { const { how } = form.asks; form.asks = null; paintForm(); byF(`decide ${how}`).focus(); },
  spot: arg => {
    if (!openEntry()) return;   // the new list is on its way
    const [what, j] = arg.split(' '), again = form.spot === arg && st.pick && st.pick.fade, p = entryAt(form.at)[what][j];
    if (!p) return;   // a step took it away, and the next one is not answered yet
    form.spot = again ? '' : arg; form.spotOf = spotKey(p); form.stays = null;
    if (again) setPick(null); else pickPlace(p, what === 'removes');
    entry = null;
  },
  editEntry: () => {
    const x = form.list.entries[form.at], both = (standing().both || {})[form.at], y = draftOf(x), then = { ...form, asks: null };
    if (x.view !== V.current) switchView(x.view);
    if (x.kind === 'group') { form = null; reveal(M.byKey.get('G:' + y.id)); refresh(); showDraft(); return focusHeading(); }
    openRule(JSON.parse(JSON.stringify(y)), y);
    form.then = then;
    if (both) { form.beside = `<section class="part"><h3>The file’s version</h3>${both.map(d => `<div class="box"><div class="help">${esc(fieldWords(x, d.what))}</div><div class="val">${esc(valueWords(x, d.what, d.file, x.what !== 'deleted') || '') || '<i>nothing</i>'}</div></div>`).join('')}</section>`; paintForm(); }
  },
});

// The chosen violation after a step, which can change the lists of an entry. One that is gone is not chosen any more.
// A place in words that a scan does not change, as the files of the same name differ by their keys.
const spotKey = p => JSON.stringify([p.view, p.rule, p.what, p.key, ...(p.edge || []).map(i => D.nodes[i]).map(n => n.ext ? '' : stable(n.unit || n))]);
const spotIn = (x, what, of) => (x[what] || []).findIndex(p => spotKey(p) === of);
function keepSpot() {
  const x = openEntry();
  if (!x || !form.spot) return;
  const [what] = form.spot.split(' '), j = spotIn(x, what, form.spotOf);
  form.spot = j < 0 ? '' : `${what} ${j}`;
  if (j < 0 && st.pick && st.pick.fade) st.pick = null;
}

function openChanges() {
  if (!mayLeave()) return;
  form = null;   // also an entry makes place for the list
  draftStep('review');
}

// The page's part of an answer. It waits until the page shows the draft of that answer.
function takeReview(what, r, ok) {
  if (ok && decision && what === decision.how + (what === 'keep/all' ? '/all' : '') && !r.problem && !r.needs) {
    const { how, name, both, turned } = decision;
    effect = ` ${{ keep: 'Kept', back: 'Put back', take: 'Took', leave: both ? 'Kept' : 'Left out' }[how]} ${name}.${turned && how !== 'leave' ? effect : ''}`;
  }
  reviewAnswer = { what, r, ok };
}
// The same entry in a new list, or -1.
const sameEntry = (l, x) => l.entries.findIndex(y => y.kind === x.kind && y.view === x.view && y.id === x.id);
const askList = () => { const what = form.list.outside ? 'review/file' : 'review'; if (!waiting(what)) draftStep(what); };
function showReviewed() {
  const a = reviewAnswer, l = a && a.r.review, open = formOn() && reviewing();
  reviewAnswer = null;
  if (l && !open && formOn() && form.dirty) { if (l.outside) showStrip('changed'); return; }   // the form stays
  if (l) hideStrip('changed');
  if (l && (!open || l.outside !== form.list.outside)) return openForm({ screen: 'changes', list: l, filter: 'open' });
  if (!open) return;
  const now = form.list.outside ? EDIT.outside : EDIT.changes;
  if (!l && !now) { closeForm(); if (!(a && a.r.saved)) announce('There are no changes to decide any more'); return; }
  if (l) {
    const at = form.screen === 'change' ? sameEntry(l, form.list.entries[form.at]) : -1;
    form.list = l;
    const said = effect, { stays } = form, pick = st.pick, v = V.current;   // such as the save that changed the list
    if (at < 0) showList(); else showChange(at);
    if (stays && pick && !pick.fade) { if (V.current === v) setPick(pick); }   // what the user chose before the scan
    else if (stays && stays.length && openEntry()) { const j = spotIn(openEntry(), ...stays); if (j >= 0) FORM_ACTS.spot(`${stays[0]} ${j}`); }
    effect = said;
    return showDraft();
  }
  if (now.id !== form.list.id) { if (!silent && (!a || !a.what.startsWith('review'))) askList(); return; }
  if (!a || !a.ok || a.r.problem || !decision || !/^(keep|back|take|leave)/.test(a.what)) return paintForm();
  if (a.r.needs) { form.asks = { how: decision.how, needs: a.r.needs }; paintForm(); return $('#asks').focus(); }
  showNext();
}
