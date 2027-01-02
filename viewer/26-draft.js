// ------------------------------------------------------------------ the draft of edit mode
// spec/wiki/functional-requirements/FR-151-group-code-on-a-draft.md
//
// depviewer edit holds the draft and its undo steps. What the user changes shows at once. The page then sends its
// views, and the answer brings them back with what the core resolved and checked.

const draftEl = $('#draft');
let sentViews = '';      // the views as the server has them or gets them, null when that is not known
let queue = [], asking = '';   // the steps still to send, in their order, and the one that waits for its answer
let answered = null;     // the latest answer that the page does not show yet
let problem = '', effect = '';
let silent = false;   // the last step got no answer: the page then asks for nothing by itself
let lost = false;        // did the user change views that an undo or a refusal had already replaced?
let firstView;           // `current` of a file imported where there is no architecture

// Will the page get views that are not its own with more? A change of the old ones must not go to the server then:
// it would bring back what was undone, or what another tab changed.
const replaced = () => !!(answered && answered.moved) || [asking, ...queue.map(q => q.what)].some(w => w && !keeps(w));
// Does a step leave the views as the page has them?
const keeps = what => what === 'draft' || /^(save|accept|rescan|review|leave)|^keep\/all$/.test(what);

// Another model that the user opened in this page is not the project's: its groups are no draft.
const drafting = () => !!(EDIT && D && D.own);
const viewsText = () => JSON.stringify(exportFile());

// Sends the views once the present action is done, so that each action is one step.
function saveDraft() { queueMicrotask(sendDraft); }
function sendDraft() {
  if (!drafting() || st.editing) return;   // a new group is sent with its name
  const text = viewsText();
  if (text === sentViews) return settle();
  if (replaced()) { lost = true; return settle(); }
  const pick = changedPick(sentViews, text);
  sentViews = text;
  ask('draft', text, pick);
}
// One request to the server. Its answer is JSON, also a refusal.
async function post(what, body = '') {
  const r = await fetch(`/${what}?at=${EDIT.at}&scan=${EDIT.scan || 0}`, { method: 'POST', body, headers: { 'X-Depviewer-Key': new URLSearchParams(location.search).get('key') || '' } });
  if (!/json/.test(r.headers.get('Content-Type'))) throw new Error(capital(await r.text()));
  return { ok: r.ok, status: r.status, json: await r.json() };
}
const noAnswer = e => e instanceof TypeError ? 'No answer. Is depviewer edit still running?' : e.message;
function ask(what, body = '', pick = null) { if (!/^review/.test(what)) dropEffect(); queue.push({ what, body, pick }); if (!asking) answerAll(); showDraft(); }

async function answerAll() {
  const slow = setTimeout(() => { draftEl.setAttribute('aria-busy', 'true'); $('#draftText').textContent = 'Checking the rules…'; }, 400);
  let moved = false;   // by a step that is no change of this page
  while (queue.length) {
    const { what, body, pick } = queue.shift();
    const starting = !!EDIT.start;
    asking = what;
    try {
      const r = await post(what, body);
      answered = r.json; silent = false;
      moved = moved || !keeps(what) || !r.ok;
      answered.moved = moved;
      if (!r.ok) { lost = lost || queue.some(q => q.what === 'draft'); queue = []; }   // the later steps build on this one
      problem = r.ok ? answered.problem ? `${capital(answered.problem)}.` : '' : r.status === 422 ? `The draft does not take this: ${answered.problem}` : `${capital(answered.problem)}.`;
      if (!/^review/.test(what) && !(what === 'accept' && ofScan())) effect = r.ok && !answered.needs && !/^(save|accept|leave)|^keep\/all/.test(what) ? starting && !answered.edit.start ? ' Undo leads back to the two starts.' : effectText(answered) : '';
      takeEffect(what, answered, r.ok && !queue.length && pick);
      takeAnswer(what, answered);
      takeRescan(what, answered);
      takeAccepted(what, answered, r.ok);
      takeReview(what, answered, r.ok);
      for (const k of Object.keys(EDIT)) delete EDIT[k];
      Object.assign(EDIT, answered.edit);
    } catch (e) {
      effect = ''; stepEffect = null; silent = true;
      problem = noAnswer(e);
      hideStrip('accept');
      // Views that have more than the server's stay, and the next step takes them along. Not if an undo before this
      // step has replaced them: settle() shows its views then.
      if (!(answered && answered.moved) && (lost || [what, ...queue.map(q => q.what)].includes('draft'))) {
        answered = null; sentViews = null; lost = false;
        problem += ' Your last step is only in this page.';
      }
      queue = [];
    }
  }
  clearTimeout(slow);
  asking = '';
  settle();
  triedAgain();
  showAccepted();
  showReviewed();
  if (formOn() && form.screen === 'accept' && form.scan !== EDIT.scan) { form.scan = EDIT.scan; draftStep('accept'); }   // the numbers are those of the former scan
}
function effectText({ added, removed }) {
  const n = (x, word) => x ? [`${word} ${x} violation${x === 1 ? '' : 's'}`] : [];
  return ` The last step ${[...n(added, 'added'), ...n(removed, 'removed')].join(' and ') || 'changed no violation'}.`;
}

// Is the user writing, dragging or asked for a new group (40-panel.js)? What the answer changes then waits. An undo takes the question away.
const writing = () => { const e = document.activeElement; return !!e && !!e.dataset.patterns && e.value !== e.defaultValue; };
const asked = () => !!pbody.querySelector('.sub.ask') && !(answered && answered.moved);
const pressed = () => pbody.matches(':active');   // a button there must still be the same when the click comes
const occupied = () => !!st.editing || writing() || asked() || pressed() || document.body.classList.contains('dragging');

for (const e of ['mouseup', 'dragend', 'pointercancel', 'touchend', 'keyup']) window.addEventListener(e, () => { if (answered) setTimeout(settle); });

// Shows the latest answer.
function settle() {
  if (answered && !asking && !occupied() && drafting()) {
    const { views, moved } = answered, model = newModel, was = V.current, old = new Map(V.views.map(v => [v.id, JSON.stringify(scanFree(v))]));
    answered = null;
    if (lost) problem = `${problem} What you changed meanwhile is not in the draft. Do it again.`.trim();
    lost = false;
    fileViews = views;
    const had = model && showModel(model);
    newModel = null;
    loadViews();
    if (moved) {   // an undo shows what it changed
      wrongLines.clear();
      const other = V.views.filter(v => old.get(v.id) !== JSON.stringify(scanFree(v)));
      if (other.length && !other.some(v => v.id === V.current)) V.current = other[0].id;
      renderViewSel();
    }
    sentViews = viewsText();
    if (moved && startShown()) st.pick = null;   // an undo leads back to the choice
    if (V.current !== was) { st.pick = null; startFocus(); build(); expandTo(st.level); } else rebuildOpen(had);
    keepView();
    keepSpot();
    refresh();
  }
  showDraft();
}

// Builds the tree anew and opens the rows that have code only now, as far as the depth shows it.
function rebuildOpen(before) {   // before: the rows that had code, when they are not those of this model
  const had = before || new Set(M.nodes.filter(n => n.children.length).map(n => n.key));
  const moved = rebuild();
  if (!st.bare) for (const n of M.nodes) if (n.children.length && !n.ext && !had.has(n.key) && !moved.has(n.key) && LEVEL[n.k] < st.level) st.expanded.add(n.key);
}

function showDraft() {
  draftEl.hidden = !drafting();
  if (draftEl.hidden) return;
  const off = (id, is) => { if (is) $(id).setAttribute('aria-disabled', 'true'); else $(id).removeAttribute('aria-disabled'); };
  const unsent = sentViews === null || [asking, ...queue.map(q => q.what)].includes('draft');   // or without its answer yet
  off('#rescan', scanning); off('#changes', !EDIT.changes);
  const changes = EDIT.changes && EDIT.changes.open ? `Changes (${EDIT.changes.open} to decide)` : 'Changes';
  if ($('#changes').textContent !== changes) $('#changes').textContent = changes;
  off('#undo', !EDIT.undo && !unsent); off('#redo', !EDIT.redo); off('#discard', !EDIT.unsaved && !unsent);
  off('#save', !!EDIT.start);
  draftEl.classList.toggle('idle', !problem && !EDIT.redo);   // nothing a phone must show before a start
  if (asking) return;
  draftEl.removeAttribute('aria-busy');
  const rescan = EDIT.rescan ? ' The exclude list is not the one of the scan, so the violations are old. Rescan to see what it changes.' : '';
  const text = previewing() && !effect.startsWith(' Saved') ? 'You see what this rule breaks. It is not in the draft yet.' + (ofScan() ? effect : '') + rescan : (EDIT.unsaved || unsent ? 'Not saved.' : EDIT.start ? 'No changes.' : 'No changes in your draft.') + effect + (scanning ? ' Scanning. You can go on working.' : rescan);
  if ($('#draftText').textContent !== text) $('#draftText').textContent = text;
  if ($('#draftProblem').textContent !== problem) $('#draftProblem').textContent = problem;
}

function draftStep(what) { sendDraft(); ask(what); }
draftEl.addEventListener('click', ev => {
  const b = ev.target.closest('button');
  if (!b || b.hasAttribute('aria-disabled')) return;
  if (b.id === 'rescan') rescan(); else if (b.id === 'changes') openChanges(); else if (b.id === 'showResult') showResult(); else draftStep(b.id);
});
document.addEventListener('keydown', ev => {
  if (!drafting() || !(ev.ctrlKey || ev.metaKey) || ev.altKey || ev.target.matches('textarea, input:not([type=checkbox], [type=radio])')) return;
  const key = ev.key.toLowerCase(), what = key === 'z' ? ev.shiftKey ? 'redo' : 'undo' : key === 'y' && !ev.shiftKey ? 'redo' : '';
  if (!what) return;
  ev.preventDefault();
  if (!$('#' + what).hasAttribute('aria-disabled')) draftStep(what);
});
// The server keeps the draft until it ends, also when this asks in vain: a browser does not tell a reload from leaving.
window.addEventListener('beforeunload', ev => {
  if (EDIT && (EDIT.unsaved || sentViews === null || asking || st.editing || writing() || form && form.dirty)) ev.preventDefault();
});

// The address names the view that shows, so that a reload shows it too.
function keepView() {
  if (!drafting()) return;
  const u = new URL(location.href);
  u.searchParams.set('view', V.current || '');
  history.replaceState(null, '', u);
}
function keptView(first) {
  const id = new URLSearchParams(location.search).get('view');
  return id === null || (id && !V.views.some(v => v.id === id)) ? first : id || null;
}
