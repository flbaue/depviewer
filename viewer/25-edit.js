// ------------------------------------------------------------------ edit mode
// spec/wiki/functional-requirements/FR-150-open-a-project-in-edit-mode.md
// depviewer edit serves this page and says so here. A viewer file has null. The key of the session is in the address.
// at: the number of the state of the draft, undo, redo, unsaved, and start while there is no architecture (26-draft.js).

const EDIT = /*DEPS_EDIT*/null;

// Without an architecture file the user chooses a start. Neither writes a file.
const startShown = () => !!(EDIT && EDIT.start && D && D.own && !V.views.length);
const startHtml = () => `<section class="guide" id="start" aria-label="Start an architecture">
      <div class="head"><h2>Start an architecture</h2></div>
      <p>There is no <code>${esc(EDIT.start.file)}</code> yet. Neither start writes a file.</p>
      <ul>${EDIT.start.draft ? `<li><button data-start="draft">Start with a draft</button><br>Groups and rules that follow the order the code has today.</li>` : ''}
      <li><button data-start="empty">Start with an empty view</button><br>You add the groups yourself.</li></ul>
      ${EDIT.start.draft ? '' : '<p class="help">The scan found no code outside tests to draft from.</p>'}</section>`;

// A start is a step of the draft, so undo leads back here.
function startWith(how) { draftStep('start/' + how); }
