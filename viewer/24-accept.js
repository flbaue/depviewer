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
  return b.open || b.gone || b.new ? '' : 'There is nothing new to accept.';
}
const goneText = n => `${n === 1 ? '1 entry' : `${n} entries`} of the baseline ${D.skipped.length ? `${n === 1 ? 'was' : 'were'} not found in this scan` : `no longer ${n === 1 ? 'occurs' : 'occur'}`}.`;
function baselineHtml() {
  const b = EDIT.baseline;
  if (!b) return `<section class="base"><h3>Baseline</h3><p>A baseline accepts the violations of today, so that only new ones fail the check. To use one, start edit mode with its file:</p><p class="cmd">depviewer edit --baseline baseline.json</p></section>`;
  const file = esc(fileName(b.file)), off = acceptOff(b), left = b.new ? 'violation' : 'new violation';
  const now = b.open ? b.errors === b.open ? `${plural(b.open, left)} ${b.open === 1 ? 'fails' : 'fail'} the check.` : `${plural(b.open, left)} ${b.open === 1 ? 'is' : 'are'} not accepted yet.` : '';
  return `<section class="base"><h3>Baseline</h3><p title="${esc(b.file)}">${b.new ? `${file} does not exist yet. Accept the violations of today to write it. Then only new ones fail the check.` : `${file} accepts ${plural(b.accepted, 'violation')}.`}</p>
    <div class="acts"><button data-r="${ACCEPT}" aria-describedby="baseWhy"${off ? ' aria-disabled="true"' : ''}>Accept current violations…</button></div>
    <p id="baseWhy" class="help">${off || [now, b.gone ? goneText(b.gone) : ''].filter(Boolean).join(' ')}</p></section>`;
}

// The page's part of an answer. It waits until the page shows the draft of that answer.
function takeAccepted(what, r, ok) {
  if (r.wrote) effect = ` Wrote ${fileName(r.wrote.file)}: ${acceptText(r.wrote)}.`;
  if (what.startsWith('accept')) acceptAnswer = { r, ok };
}
function showAccepted() {
  const a = acceptAnswer, open = formOn() && form.screen === 'accept', found = a && a.r.accept;
  acceptAnswer = null;
  if (!open) { if (found && !formOn() && !EDIT.unsaved) openForm({ screen: 'accept', found, sure: false, notice: '', from: ACCEPT }); return; }
  if (a && a.r.wrote) closeForm();
  else if (EDIT.unsaved || a && !a.ok) { closeForm(); announce('The draft changed, so this step is closed'); }
  else if (a || problem) {
    if (found) { form.found = found; form.sure = false; }
    form.notice = problem;
    paintForm();
  }
}
function writeAccepted() {
  if ([asking, ...queue.map(q => q.what)].includes('accept/write')) return;   // a second click
  sendDraft();
  ask('accept/write', JSON.stringify({ id: form.found.id, skipped: form.sure }));
}

function acceptText({ added, dropped, new: first }) {
  const n = total(added);
  return `${n} ${first ? '' : 'newly '}accepted${dropped.length ? `, ${dropped.length} dropped` : ''}`;
}
// Places by rule. A rule of another view than the one that shows is named with its view.
function acceptedByRule(list) {
  const rules = new Map(), nameOfView = id => (V.views.find(v => v.id === id) || { name: id }).name;
  for (const x of list) {
    const name = x.view === V.current ? x.rule : `${x.rule} (${nameOfView(x.view)})`;
    if (!rules.has(name)) rules.set(name, []);
    rules.get(name).push(x);
  }
  return [...rules];
}
const cut = l => form.all ? l : l.slice(0, LIST_MAX);
const moreHtml = (l, what) => form.all || l.length <= LIST_MAX ? '' : `<button ${f_('all', what)}>Show all ${l.length}</button>`;
function acceptHtml() {
  const { file, added, dropped, still, others, skipped } = form.found, gap = !skipped || skipped.length > 0;
  const place = x => `<li>${esc(x.what)}<span class="where">${esc([x.at.replace(/^.*\//, ''), x.count > 1 ? plural(x.count, 'violation') : ''].filter(Boolean).join(' · '))}</span></li>`;
  return `<h2>Accept the current violations?</h2><p>They no longer fail the check. A new violation still does.</p>
    ${gap ? `<section class="part skipped"><h3>The scan skipped code</h3><ul>${(skipped || [{ module: 'The model does not say which', language: '', reason: '' }]).map(s => `<li>${esc(s.module || '(no name)')}${s.language ? ` (${esc(langLabel(s.language))}): ${esc(s.reason)}` : ''}</li>`).join('')}</ul>
      <p class="help">Violations in this code are not in the numbers. Entries the baseline has for it are dropped.</p>${checkHtml('sure', '', form.sure, 'Accept without the skipped code')}</section>` : ''}
    <section class="part"><h3>Newly accepted (${total(added)})</h3>${acceptedByRule(added).map(([rule, l]) => `<details open><summary><b class="nm">${esc(rule)}</b><span class="cnt">${total(l)}</span></summary><ul class="plain">${cut(l).map(place).join('')}</ul>${moreHtml(l, `added ${rule}`)}</details>`).join('')}</section>
    ${dropped.length ? `<section class="part"><h3>Dropped (${dropped.length})</h3><p class="help">${gap ? 'Not found in this scan.' : dropped.length === 1 ? 'It no longer occurs.' : 'They no longer occur.'}</p><ul class="plain">${cut(dropped).map(x => `<li>${esc(x.what)}<span class="where">${esc(acceptedByRule([x])[0][0])}</span></li>`).join('')}</ul>${moreHtml(dropped, 'dropped')}</section>` : ''}
    ${still.length || others ? `<section class="part"><h3>Still accepted (${total(still)})</h3><p class="help">${acceptedByRule(still).map(([rule, l]) => `${esc(rule)}: ${total(l)}`).join(', ')}</p>${others ? `<p class="help">${others === 1 ? '1 entry of a view without rules stays' : `${others} entries of views without rules stay`} as ${others === 1 ? 'it is' : 'they are'}.</p>` : ''}</section>` : ''}
    <div class="bar"><div role="status"><div class="sum">${acceptText(form.found)}</div><div class="help">Writes ${esc(fileName(file))} at once. Undo does not take it back.</div></div><p class="red" role="alert">${esc(form.notice)}</p>
      <div class="acts"><button class="pri" ${f_('write')}${gap && !form.sure ? ' aria-disabled="true"' : ''}>Write baseline</button><button ${f_('cancel')}>Cancel</button></div></div>`;
}
