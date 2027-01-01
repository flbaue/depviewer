// ------------------------------------------------------------------ saving the draft of edit mode
// spec/wiki/functional-requirements/FR-153-save-the-draft-to-the-architecture-file.md
//
// Save writes the draft only when the file is as this session knows it. Else the answer lists what changed in the
// file, and the user takes or rejects each change. The answers are one step of the draft, which the next save writes.

const reviewEl = $('#review');
let review = null;   // the list to answer: { id, list }
let picked = new Map();   // the answers by entry, so that they stay when the list changes

// The page's part of an answer: what the server says about saving.
function takeAnswer(what, r) {
  if (r.saved) effect = ` Saved to ${r.saved}.`;
  if (r.gone) showStrip('gone', '', r.gone);
  else if (/^save/.test(what)) { if (r.problem && r.edit) { problem = ''; showStrip('save', r.problem); } else hideStrip('save', 'gone', 'changed', 'broken'); }
  if (r.changes) showReview(r.changes);
  else if (what !== 'draft' && !what.startsWith('accept')) closeReview();
}

const kindText = { view: 'View', group: 'Group', rule: 'Rule', field: '' };
const valueHtml = x => x === null ? '<i>nothing</i>' : `<span class="val">${esc(x)}</span>`;
function changeHtml(c, i) {
  const pick = picked.get(JSON.stringify(c));
  const name = `${kindText[c.kind]} <b>${esc(c.name)}</b>`.trim(), radio = (v, label) =>
    `<label><input type="radio" name="change${i}" value="${v}"${pick === v ? ' checked' : ''}> ${label}</label>`;
  const cols = [...(c.what === 'added' ? [] : [['was', 'Before']]), ...(c.what === 'deleted' ? [] : [['file', 'In the file now']]), ...(c.both ? [['draft', 'In your draft']] : [])];
  return `<fieldset data-change="${i}"><legend>${name} ${esc(c.what)}${c.view ? ` in ${esc(c.view)}` : ''}</legend>
    ${c.both ? '<p>You changed it too. Pick one version.</p>' : ''}
    ${c.details.map(d => `<dl><dt>${esc(d.what)}</dt>${cols.map(([k, label]) => `<dd><span class="help">${label}:</span> ${valueHtml(d[k])}</dd>`).join('')}</dl>`).join('')}
    <div class="picks">${radio('take', c.both ? 'Take the file’s version' : 'Take')} ${radio('reject', c.both ? 'Keep mine' : 'Reject')}</div></fieldset>`;
}
function showReview(changes) {
  const first = !review;
  review = changes;
  const n = review.list.length;
  reviewEl.innerHTML = `<h2 tabindex="-1">The architecture file changed</h2>
    <p>Nothing was saved. Take or reject what changed in the file. Your own changes stay in the draft.</p>
    ${review.list.map(changeHtml).join('')}
    <div class="end"><button id="takeChanges">Put into the draft</button> <button id="closeReview">Decide later</button> <span id="reviewText" role="status"></span></div>`;
  reviewEl.setAttribute('aria-label', `${n} change${n === 1 ? '' : 's'} in the architecture file`);
  reviewEl.hidden = false;
  countPicks();
  if (first) { reviewEl.scrollTop = 0; reviewEl.querySelector('h2').focus(); }
}
function closeReview() {
  if (!review) return;
  const had = reviewEl.contains(document.activeElement);
  review = null; picked = new Map();
  reviewEl.hidden = true; reviewEl.innerHTML = '';
  if (had) $('#save').focus();
}
const picks = () => review.list.map(c => picked.get(JSON.stringify(c)));
function countPicks() {
  const open = picks().filter(p => !p).length, b = $('#takeChanges');
  if (open) b.setAttribute('aria-disabled', 'true'); else b.removeAttribute('aria-disabled');
  $('#reviewText').textContent = open ? `${open} of ${review.list.length} to decide` : 'Then save again.';
}
reviewEl.addEventListener('change', ev => {
  picked.set(JSON.stringify(review.list[ev.target.closest('[data-change]').dataset.change]), ev.target.value);
  countPicks();
});
reviewEl.addEventListener('click', ev => {
  const b = ev.target.closest('button');
  if (!b || b.hasAttribute('aria-disabled')) return;
  if (b.id === 'closeReview') return closeReview();
  if ([asking, ...queue.map(q => q.what)].includes('take')) return;   // a second click
  sendDraft();
  ask('take', JSON.stringify({ id: review.id, take: picks().map(p => p === 'take') }));
});
