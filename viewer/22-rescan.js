// ------------------------------------------------------------------ the strip above the tree
// What went wrong outside the page, or changed there, stands above the tree with what the user can do. On a phone it
// stands above an open step. One message shows at a time: the latest.

const stripEl = $('#strip');
let stripKind = '';   // its kind, '' for none
// kind: [the text with the name of the file, { the label of a button: what it does }, the label of the one that closes it]
const STRIPS = {
  accept: [() => '<b class="red">The baseline was not written.</b> The file is as it was. Your draft is not affected.', { 'Write it again': () => writeAccepted() }],
  save: [() => '<b class="red">Nothing was saved.</b> Your changes stay in the draft.', { 'Save again': () => draftStep('save') }],
  scan: [() => `<b class="red">The scan failed.</b> You still see the scan${scanTime() ? ` of ${esc(scanTime())}` : ''}. The draft is as it was.`, { Rescan: () => rescan() }],
  changed: [() => '<b>The architecture file changed too.</b> Your draft is as it was. Decide what to take into it.', { 'See the changes': () => { if (mayLeave()) { form = null; draftStep('review/file'); } } }, 'Later'],
  gone: [f => `<b class="red">${f} is gone.</b> It was there when you opened the project. The draft still has everything.`, { 'Write it anew': () => draftStep('save/anew') }, 'Not now'],
  broken: [f => `<b class="red">${f} cannot be used as it is now.</b> Your draft is as it was.`, {}],
};
function showStrip(kind, message = '', file = '') {
  const had = stripEl.contains(document.activeElement), [text, acts, close = 'Close'] = STRIPS[kind];
  stripKind = kind;
  stripEl.innerHTML = `<p>${text(esc(fileName(file)))}${message ? `<br><code>${esc(message)}</code>` : ''}</p><div class="acts">${Object.keys(acts).map(a => `<button data-strip="${esc(a)}">${a}</button>`).join('')}<button data-strip="">${close}</button></div>`;
  stripEl.hidden = false;
  if (had) stripEl.querySelector('button').focus();
}
function hideStrip(...kinds) {   // no kind: whatever it says
  if (!stripKind || kinds.length && !kinds.includes(stripKind)) return;
  const had = stripEl.contains(document.activeElement);
  stripKind = ''; stripEl.hidden = true; stripEl.innerHTML = '';
  if (had) focusHeading();
}
stripEl.addEventListener('click', ev => {
  const b = ev.target.closest('[data-strip]'); if (!b) return;
  const act = STRIPS[stripKind][1][b.dataset.strip];
  if (!act || stripKind === 'scan') hideStrip();
  if (act) act();
});

// ------------------------------------------------------------------ scanning again
// spec/wiki/functional-requirements/FR-155-rescan-in-edit-mode.md
//
// The scan runs beside the steps of the draft, and the page stays usable. When it is done, the page asks for the model
// with a step of its own ("rescan/show"). What the user opened and selected stays where its elements still exist.

let scanning = false;
const ofScan = () => /^ (The scan|Scan:)/.test(effect);   // does the bar say what a scan changed?
let newModel = null;     // came with an answer that the page does not show yet
let rescanned = null;    // the result, until the user closes it: { appeared, gone, skipped, all: the lists that show in full, open: what the user opened or closed }
const scanTime = () => String(D.generated).split(' ')[1] || '';

async function rescan(how = '') {
  if (scanning) return;
  scanning = true; effect = '';
  hideStrip('scan');
  showDraft();
  let r;
  try {
    r = await post(how ? 'rescan/wait' : 'rescan');
    while (r.json.running) r = await post('rescan/wait');
    r = r.json;
  } catch (e) { r = { problem: noAnswer(e) }; }
  scanning = false;
  if (!drafting()) return;   // another model is open. A reload shows the scan
  if (r.problem) showStrip('scan', r.problem); else draftStep('rescan/show');
  showDraft();
}

// Did the scan skip code, or is that not known? Violations can then be missing, so nothing says that none appeared.
const skippedCode = () => !rescanned.skipped || rescanned.skipped.length > 0;
// The page's part of an answer: a new model, and what the scan changed.
function takeRescan(what, r) {
  if (r.model) newModel = r.model;
  if (!r.rescanned) return;
  rescanned = { ...r.rescanned, all: new Set(), open: {} };
  const n = total(rescanned.appeared), m = total(rescanned.gone), missed = skippedCode();
  const numbers = [n ? `${plural(n, 'violation')} appeared` : '', m ? `${n ? m : plural(m, 'violation')} went away` : ''].filter(Boolean).join(', ');
  effect = missed ? ` The scan skipped code.${numbers && ` ${numbers}.`}` : ` Scan: ${numbers || 'no violation appeared or went away'}.`;
  hideStrip('changed', 'gone', 'broken');
  if (rescanned.outside) showStrip(rescanned.outside, rescanned.changes ? `${fileName(rescanned.file)}: ${plural(rescanned.changes, 'change')}` : rescanned.why, rescanned.file);
}

// A name for an element that a new scan gives it again, as `key` of a type or a member is its number.
const stable = n => n.okey || `${n.op ? stable(n.op) : ''}/${n.n}`;
// Takes the new model over. The rows keep their state by their keys, the selection by its elements.
function showModel(model) {
  const old = D.nodes, now = new Map();
  const had = new Set(M.nodes.filter(n => n.children.length).map(n => n.key)), pick = st.pick, back = formOn() ? form.back : null;
  const cycle = p => p && p.cycle && M.cycles.find(c => c.key === p.cycle), members = [pick, back].map(cycle);
  readModel(model, true);
  for (const n of D.nodes) if (!now.has(stable(n))) now.set(stable(n), n);
  const same = o => o && now.get(stable(o));
  const key = k => { const m = /^n(\d+)$/.exec(k), n = m && same(old[+m[1]]); return m ? n ? n.key : null : k; };
  const keys = s => new Set([...s].map(key).filter(k => k !== null));
  const again = (p, c) => {
    if (!p) return null;
    if (p.cycle) return c ? { ...p, cycle: c.members.map(n => key(n.key)).sort().join(' ') } : null;
    if (!p.arc) return key(p.row) === null ? null : { ...p, row: key(p.row), o: same(p.o) || null };
    const ends = p.place.split('>').map(i => same(old[+i])), at = p.arc.split('>').map(key);
    return ends.every(Boolean) && !at.includes(null) ? { arc: at.join('>'), place: ends.map(n => n.i).join('>'), refs: new Set(), viaPanel: p.viaPanel, fade: p.fade } : null;
  };
  st.expanded = keys(st.expanded); st.part = keys(st.part);
  st.pick = again(pick, members[0]);
  if (reviewing()) form.stays = form.spot && pick && pick.fade ? [form.spot.split(' ')[0], form.spotOf] : [];
  st.active = null; st.hover = st.hoverArc = null; hit = opened = entry = null; frozen = false;
  if (form) { form.back = again(back, members[1]); form.found = form.screen === 'rule' ? null : form.found; }
  return keys(had);
}

// ------------------------------------------------------------------ the result in the panel

const keyName = k => { const [kind, mod, ...rest] = k.split(':'); return ['P', 'F', 'T'].includes(kind) && rest.length ? rest.join(':') : [mod, ...rest].join(':') || 'External'; };
// The assignments of the draft that lead to no code, of all views.
const lostAssignments = () => V.views.flatMap(v => Object.keys(v.assign).filter(k => !D.byOKey.has(k)).map(key => ({ v, key, group: v.groups.find(g => g.id === v.assign[key]) })));

function rescanHtml() {
  if (!rescanned || !drafting()) return '';
  const { appeared, gone, skipped } = rescanned, lost = lostAssignments(), full = x => rescanned.all.has(x);
  const list = (what, l, html) => `<ul class="plain">${(full(what) ? l : l.slice(0, LIST_MAX)).map(html).join('')}</ul>${full(what) || l.length <= LIST_MAX ? '' : `<button data-scan="all ${what}">Show all ${l.length}</button>`}`;
  const place = (x, i, link) => { const html = `<b>${esc(acceptedByRule([x])[0][0])}</b> ${esc(x.what)}<span class="where">${esc([x.at.replace(/^.*\//, ''), x.count > 1 ? plural(x.count, 'violation') : ''].filter(Boolean).join(' · '))}</span>`; return `<li>${link ? `<button class="ref" data-scan="place ${i}">${html}</button>` : html}</li>`; };
  const part = (what, l, verb, link) => l.length ? `<details data-by="${what}"${(what in rescanned.open ? rescanned.open[what] : link) ? ' open' : ''}><summary><b class="nm${link ? ' red' : ''}">${plural(total(l), 'violation')} ${verb}</b></summary>${list(what, l, (x, i) => place(x, i, link))}</details>` : skippedCode() ? '' : `<p>No violation ${verb}.</p>`;
  return `<section class="guide rescanned" aria-label="Result of the scan"><div class="head"><h2>Rescanned${scanTime() ? ` at ${esc(scanTime())}` : ''}</h2><button data-scan="close" aria-label="Close the result" title="Close the result">✕</button></div>
    ${skippedCode() ? `<div class="part skipped"><b class="red">The scan skipped code</b>${skipped ? `<ul>${skipped.map(s => `<li>${esc(s.module || '(no name)')} (${esc(langLabel(s.language))}): ${esc(s.reason)}${whyOf(s.causes, s.module).map(t => `<p class="help">${esc(t)}</p>`).join('')}</li>`).join('')}</ul>` : ''}<p class="help">Violations in this code can be missing, and its assignments look as if their code were gone.</p></div>` : ''}
    ${part('appeared', appeared, 'appeared', true)}${part('gone', gone, 'went away', false)}
    ${lost.length ? `<p>${lost.length === 1 ? 'One assignment has' : `${lost.length} assignments have`} no code any more. ${lost.length === 1 ? 'It stays' : 'They stay'} in the draft until you remove ${lost.length === 1 ? 'it' : 'them'}.</p>${list('lost', lost, ({ v, key, group }, i) =>
      `<li class="item"><span class="ref">${esc(keyName(key))}<span class="where">${group ? `was in ${esc(groupPath(v, group))}` : 'was in no group'}${v.id === V.current ? '' : ` (${esc(v.name)})`}</span></span><button data-scan="remove ${i}" aria-label="Remove the assignment of ${esc(keyName(key))}">Remove</button></li>`)}` : ''}</section>`;
}

// Selects a reference that a list of the core names: its place among the broken rules, or else the arc itself.
function pickPlace(x, removed = false) {
  if (x.view !== V.current && V.views.some(v => v.id === x.view)) { if (formOn()) { form.view = x.view; form.back = null; } switchView(x.view); }   // the step stays open
  const p = !removed && placeOfAccepted(x), e = !p && x.edge && D.edges.find(y => y.f.i === x.edge[0] && y.t.i === x.edge[1]), o = x.key && D.byOKey.get(x.key);
  if (p) selectPlace(p.key, x.rule);
  else if (e && x.found && reviewing()) showPlace(removedPlace(x, e), removed);
  else if (e) { showHidden(e.f); showHidden(e.t); analyze(); followRef(e.i); }
  else if (o && shownRow(o, x.rule)) reveal(shownRow(o, x.rule), true);
}
// A place that breaks no rule of the draft: the references of its violations.
function removedPlace(x, e) {
  const key = placeOf(e), its = new Set(x.found.edges.map(String));
  return { key, f: e.f.unit || e.f, t: e.t.unit || e.t, edges: [e, ...D.edges.filter(y => y !== e && placeOf(y) === key && its.has(`${y.f.i},${y.t.i}`))] };
}
function showResult() {
  if (!mayLeave()) return;
  form = null; st.pick = null;
  refresh(); showDraft();
  aside.scrollTop = 0;
  focusHeading();
}
pbody.addEventListener('click', ev => {
  const s = ev.target.closest('.rescanned summary');
  if (s) { const d = s.parentElement; rescanned.open[d.dataset.by] = !d.open; return; }
  const b = ev.target.closest('[data-scan]'); if (!b || formOn()) return;
  ev.stopImmediatePropagation();
  const [what, arg] = b.dataset.scan.split(' ');
  if (what === 'close') { rescanned = null; showPanel(); focusHeading(); }
  else if (what === 'all') { rescanned.all.add(arg); showPanel(); focusHeading(); }
  else if (what === 'place') { leaveOverview('', li => !!li.querySelector(`[data-scan="place ${arg}"]`)); pickPlace(rescanned.appeared[arg]); }
  else if (what === 'remove') { const { v, key } = lostAssignments()[arg]; delete v.assign[key]; saveDraft(); showPanel(); }
});
