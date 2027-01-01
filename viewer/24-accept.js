// ------------------------------------------------------------------ accepting violations in edit mode
// spec/wiki/functional-requirements/FR-154-accept-violations-in-edit-mode.md
//
// The panel says what the baseline accepts. "Accept current violations…" asks the core what a new baseline would change,
// and that takes the place of the panel's content, as a form does (28-rules.js). Only "Write baseline" writes the file.
// It is no step of the draft, so undo does not take it back.
//
// form: { screen: 'accept', found: the answer of the core, sure: accept without the skipped code?, notice, all }

let acceptAnswer = null;   // { r, ok }: the latest answer about accepting that the page does not show yet

const ACCEPT = 'accept ';   // data-r of the button, which gets the focus back
const total = l => l.reduce((n, x) => n + x.count, 0);
const fileName = path => path.split(/[\\/]/).pop();

// Why the button does nothing, or ''.
function acceptOff(b) {
  if (EDIT.unsaved || sentViews === null) return 'Save first. The baseline must fit the saved rules.';
  if (EDIT.rescan) return 'The exclude list is not the one of the scan. End depviewer edit and start it again first.';
  return b.problem || b.open || b.gone || b.new ? '' : 'There is nothing new to accept.';
}
const entries = n => `${n} ${n === 1 ? 'entry' : 'entries'}`;
const oldText = n => `Nothing new breaks a rule. ${entries(n).replace(' ', ' old ')} ${D.skipped.length ? `${n === 1 ? 'was' : 'were'} not found in this scan` : `no longer ${n === 1 ? 'occurs' : 'occur'}`}, so ${n === 1 ? 'it' : 'they'} would be dropped.`;
// The problem starts with the path as the user gave it.
const unreadHtml = b => b.problem ? `<p class="red">The baseline cannot be used as it is now. ${esc(b.problem)}.</p>` : '';
// Without a view there are no rules to accept violations of, but the user has to know that the file is missing.
const noBaselineHtml = () => EDIT.baseline && EDIT.baseline.problem ? unreadHtml(EDIT.baseline) : EDIT.baseline && EDIT.baseline.new ? `<p class="help">${esc(fileName(EDIT.baseline.file))} does not exist yet. You can write it once you have saved rules.</p>` : '';
function baselineHtml(places = '') {   // places: the list of those the file accepts
  const b = EDIT.baseline;
  if (!b) return `<section class="base"><h3>Baseline</h3><p>A baseline accepts the violations of today, so that only new ones fail the check. To use one, start edit mode with its file:</p><p class="cmd">depviewer edit --baseline baseline.json</p></section>`;
  const file = esc(fileName(b.file)), off = acceptOff(b), left = b.new ? 'violation' : 'new violation';
  const now = b.problem ? `${b.new ? '' : 'The numbers are those of the file before. '}Correct it, then choose this again.` : b.open ? b.errors === b.open ? `${plural(b.open, left)} ${b.open === 1 ? 'fails' : 'fail'} the check.` : `${plural(b.open, left)} ${b.open === 1 ? 'is' : 'are'} not accepted yet.` : b.gone ? oldText(b.gone) : 'There is nothing to accept yet. The file starts empty.';
  return `<section class="base"><h3>Baseline</h3>${b.new && b.problem ? '' : `<p title="${esc(b.file)}">${b.new ? `${file} does not exist yet. Accept the violations of today to write it. Then only new ones fail the check.` : `${file} accepts ${plural(b.accepted, 'violation')}.`}</p>`}
    ${unreadHtml(b)}
    <div class="acts"><button data-r="${ACCEPT}" aria-describedby="baseWhy"${off ? ' aria-disabled="true"' : ''}>Accept current violations…</button></div>
    <p id="baseWhy" class="help">${off || now}</p>${places}</section>`;
}

// The page's part of an answer. It waits until the page shows the draft of that answer.
function takeAccepted(what, r, ok) {
  if (r.unwritten) { problem = ''; showStrip(r.problem); } else hideStrip();
  if (r.wrote) effect = ` Wrote ${fileName(r.wrote.file)}: ${acceptText(r.wrote)}.`;
  if (what.startsWith('accept')) acceptAnswer = { r, ok };
}
function showAccepted() {
  const a = acceptAnswer, open = formOn() && form.screen === 'accept', found = a && a.r.accept;
  acceptAnswer = null;
  if (found && !open && formOn()) { problem = 'The step to accept violations did not open, because another form is open. Close it and choose the step again.'; return showDraft(); }
  if (!open) { if (found && !EDIT.unsaved) openForm({ screen: 'accept', found, sure: false, notice: '', from: ACCEPT }); return; }
  if (a && a.r.wrote) closeForm();
  else if (EDIT.unsaved || a && !a.ok) { closeForm(); announce('The draft changed, so this step is closed'); }
  else if (a || problem) {
    if (found) { form.found = found; form.sure = false; }
    form.notice = problem;
    paintForm();
  }
}
// What went wrong with the file stands above the tree, with a way to try again. On a phone it stands above the step.
const stripEl = $('#strip');
function showStrip(message) {
  const again = stripEl.contains(document.activeElement);
  stripEl.innerHTML = `<p><b class="red">The baseline was not written.</b> The file is as it was. Your draft is not affected.<br><code>${esc(message)}</code></p><div class="acts"><button data-strip="again">Write it again</button> <button data-strip="close">Close</button></div>`;
  stripEl.hidden = false;
  if (again) stripEl.querySelector('[data-strip=again]').focus();
}
function hideStrip() {
  if (stripEl.hidden) return;
  const had = stripEl.contains(document.activeElement);
  stripEl.hidden = true; stripEl.innerHTML = '';
  if (had) focusHeading();
}
stripEl.addEventListener('click', ev => {
  const b = ev.target.closest('[data-strip]'); if (!b) return;
  if (b.dataset.strip === 'close') hideStrip(); else writeAccepted();
});

// The place in the tree of what would be accepted, if its view shows.
const placeOfAccepted = x => {
  if (x.view !== V.current || !x.edge || !inRules()) return;
  const same = listOf(curView().violations).filter(y => y.rule === x.rule && !y.baselined && (y.edges || []).some(([f, t]) => f === x.edge[0] && t === x.edge[1]));
  return M.places.find(p => p.edges.some(e => (e.hits || []).some(h => same.includes(h))));
};
function pickAccepted(i) {
  const x = form.found.added[i];
  if (x.view !== V.current) { form.view = x.view; form.back = null; switchView(x.view); }   // the step stays open
  const p = placeOfAccepted(x);
  if (form.picked === x && p && st.pick && st.pick.place === p.key) setPick(null);
  else if (p) { form.picked = x; selectPlace(p.key, x.rule); }
  else { const n = D.byOKey.get(x.key) && shownRow(D.byOKey.get(x.key), x.rule); if (n) reveal(n, true); }
  entry = null;
}

function writeAccepted() {
  if ([asking, ...queue.map(q => q.what)].includes('accept/write')) return;   // a second click
  sendDraft();
  ask('accept/write', JSON.stringify({ id: form.found.id, skipped: form.sure }));
}

function acceptText({ added, dropped, new: first }) {
  const n = total(added);
  return !n && dropped.length ? `${dropped.length} dropped` : `${n} ${first ? '' : 'newly '}accepted${dropped.length ? `, ${dropped.length} dropped` : ''}`;
}
// Places by rule. A rule of another view than the one that shows is named with its view.
function acceptedByRule(list) {
  const rules = new Map(), nameOfView = id => (V.views.find(v => v.id === id) || { name: id }).name;
  for (const x of list) {
    const id = `${x.view}|${x.rule}`;   // two views can have the same name
    if (!rules.has(id)) rules.set(id, [x.view === V.current ? x.rule : `${x.rule} (${nameOfView(x.view)})`, []]);
    rules.get(id)[1].push(x);
  }
  return [...rules.values()];
}
const cut = l => form.all ? l : l.slice(0, LIST_MAX);
const moreHtml = (l, what) => form.all || l.length <= LIST_MAX ? '' : `<button ${f_('all', what)}>Show all ${l.length}</button>`;
function acceptHtml() {
  const { file, added, dropped, still, others, skipped } = form.found, gap = !skipped || skipped.length > 0;
  const n = total(added), only = !n && dropped.length, shut = new Set([...pbody.querySelectorAll('.rform details:not([open])')].map(d => d.dataset.by)), by = l => `${l[0].view}|${l[0].rule}`;
  const place = x => {
    const p = placeOfAccepted(x), html = `${esc(x.what)}<span class="where">${esc([x.at.replace(/^.*\//, ''), x.count > 1 ? plural(x.count, 'violation') : ''].filter(Boolean).join(' · '))}</span>`;
    const shows = !phone() && V.views.some(v => v.id === x.view) && (x.edge || D.byOKey.get(x.key));   // the step hides the tree on a phone
    return `<li>${shows ? `<button class="ref" ${f_('place', added.indexOf(x))}${form.picked === x && p && st.pick && st.pick.place === p.key ? ' aria-current="true"' : ''}>${html}</button>` : html}</li>`;
  };
  return `<h2>${only ? `Drop the old ${only === 1 ? 'entry' : 'entries'}?` : 'Accept the current violations?'}</h2><p>${only ? 'There is nothing new to accept. The file gets shorter.' : n ? 'They no longer fail the check. A new violation still does.' : still.length || others ? 'The file accepts all current violations already.' : 'There is nothing to accept yet. The file starts empty, and a new violation fails the check.'}</p>
    ${gap ? `<section class="part skipped"><h3>The scan skipped code</h3><ul>${(skipped || [{ module: 'The model does not say which', language: '', reason: '' }]).map(s => `<li>${esc(s.module || '(no name)')}${s.language ? ` (${esc(langLabel(s.language))}): ${esc(s.reason)}` : ''}</li>`).join('')}</ul>
      <p class="help">Violations in this code are not in the numbers. Entries the baseline has for it are dropped, and those violations are new again after the next full scan.</p>${checkHtml('sure', '', form.sure, 'Accept without the skipped code')}</section>` : ''}
    ${n ? `<section class="part"><h3>Newly accepted (${n})</h3>${acceptedByRule(added).map(([rule, l]) => `<details data-by="${esc(by(l))}"${shut.has(by(l)) ? '' : ' open'}><summary><b class="nm">${esc(rule)}</b><span class="cnt">${total(l)}</span></summary><ul class="plain">${cut(l).map(place).join('')}</ul>${moreHtml(l, `added ${rule}`)}</details>`).join('')}</section>` : ''}
    ${dropped.length ? `<section class="part"><h3>Dropped (${dropped.length})</h3><p class="help">${gap ? 'Not found in this scan. Those in the skipped code may still occur.' : dropped.length === 1 ? 'It no longer occurs.' : 'They no longer occur.'}</p><ul class="plain">${cut(dropped).map(x => `<li>${esc(x.what)}${x.rule ? `<span class="where">${esc(acceptedByRule([x])[0][0])}</span>` : ''}</li>`).join('')}</ul>${moreHtml(dropped, 'dropped')}</section>` : ''}
    ${still.length || others ? `<section class="part"><h3>Still accepted (${total(still)})</h3><p class="help">${acceptedByRule(still).map(([rule, l]) => `${esc(rule)}: ${total(l)}`).join(', ')}</p>${others ? `<p class="help">${others === 1 ? '1 entry of a view without rules stays' : `${others} entries of views without rules stay`} as ${others === 1 ? 'it is' : 'they are'}.</p>` : ''}</section>` : ''}
    <div class="bar"><div role="status"><div class="sum">${only ? `${only} dropped, nothing new accepted` : acceptText({ ...form.found, new: true })}</div><div class="help">Writes ${esc(fileName(file))} at once. Undo does not take it back.</div></div><p class="red" role="alert">${esc(form.notice)}</p>
      <div class="acts"><button class="pri" ${f_('write')}${gap && !form.sure ? ' aria-disabled="true"' : ''}>Write baseline</button><button ${f_('cancel')}>Cancel</button></div></div>`;
}
