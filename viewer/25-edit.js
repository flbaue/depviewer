// ------------------------------------------------------------------ edit mode
// spec/wiki/functional-requirements/FR-150-open-a-project-in-edit-mode.md
// depviewer edit serves this page and says so here. A viewer file has null. The key of the session is in the address.

const EDIT = /*DEPS_EDIT*/null;

// Without an architecture file the user chooses a start. Neither writes a file.
const startShown = () => !!(EDIT && EDIT.start && D && D.own);
const startHtml = () => `<section class="guide" id="start" aria-label="Start an architecture">
      <div class="head"><h2>Start an architecture</h2></div>
      <p>There is no <code>${esc(EDIT.start.file)}</code> yet. Neither start writes a file.</p>
      <ul>${EDIT.start.draft ? `<li><button data-start="draft">Start with a draft</button><br>Groups and rules that follow the order the code has today.</li>` : ''}
      <li><button data-start="empty">Start with an empty view</button><br>You add the groups yourself.</li></ul>
      ${EDIT.start.draft ? '' : '<p class="help">The scan found no code outside tests to draft from.</p>'}<p id="startError" role="alert"></p></section>`;

async function startWith(how) {
  // The page loads again with the start, and with it go the groups made or imported before.
  if (V.views.length && !confirm('Your groups and views in this page are lost with a start. To keep them, cancel and use Export views first. Start anyway?')) return;
  const buttons = pbody.querySelectorAll('[data-start]');
  buttons.forEach(b => { b.disabled = true; });
  let problem;
  try {
    const r = await fetch('/start/' + how, { method: 'POST', headers: { 'X-Depviewer-Key': new URLSearchParams(location.search).get('key') || '' } });
    if (r.ok) return location.reload();
    problem = await r.text();
  } catch (e) { problem = 'No answer. Is depviewer edit still running?'; }
  buttons.forEach(b => { b.disabled = false; });
  const at = $('#startError'); if (at) at.textContent = problem;
}
