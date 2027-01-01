// ------------------------------------------------------------------ edit mode
// spec/wiki/functional-requirements/FR-150-open-a-project-in-edit-mode.md
// depviewer edit serves this page and says so here. A viewer file has null. The key of the session is in the address.
// at: the number of the state of the draft, undo, redo, unsaved, and start while there is no architecture (26-draft.js).
// next: after the start with a draft until the first save, the groups that share a layer.

const EDIT = /*DEPS_EDIT*/null;

const andText = l => l.length > 1 ? `${l.slice(0, -1).join(', ')} and ${l[l.length - 1]}` : l.join('');
const someOf = (l, max = 8) => andText(l.length > max + 1 ? [...l.slice(0, max), `${l.length - max} more`] : l);

// Without an architecture file the user chooses a start. Neither writes a file.
const startShown = () => !!(EDIT && EDIT.start && D && D.own && !V.views.length);
function startHtml() {
  const s = EDIT.start;
  return `<section id="start" aria-label="Start an architecture"><h2>Start an architecture</h2>
    <p>There is no <code>${esc(s.file)}</code> yet. Nothing is written before you save.</p>
    ${s.draft ? `<div class="boxed"><h3>From the code</h3><p>${s.groups.length === 1 ? 'One group for the only' : 'One group for each'} ${esc(s.per)}${s.below ? ` below ${esc(s.below)}` : ''}: ${esc(someOf(s.groups))}. A rule keeps the order they have today, and one forbids cycles.</p>
      ${s.ungrouped ? `<p class="help">The files directly in ${esc(s.ungrouped)} are in no group.</p>` : ''}<p class="help">${brokenToday(s)}</p>
      <button class="pri" data-start="draft">Start with a draft</button></div>` : ''}
    <div class="boxed"><h3>From scratch</h3><p>An empty view. You make the groups and the rules.</p><button${s.draft ? '' : ' class="pri"'} data-start="empty">Start with an empty view</button></div>
    ${s.draft ? '' : '<p class="help">The scan found no code outside tests to draft from.</p>'}</section>`;
}
function brokenToday({ violations, accepted, what }) {
  if (!violations) return accepted ? `The baseline accepts the ${plural(accepted, 'violation')} of today.` : 'The code breaks neither rule today.';
  const parts = what.slice(0, 3).map(x => x.startsWith('cycle ') ? `${someOf(x.slice(6).split(', '))} depend on each other` : x);
  if (what.length > 3) parts.push(`${what.length - 3} more`);
  return esc(`${plural(violations, 'violation')} today: ${parts.join('; ')}.${accepted ? ` The baseline accepts ${accepted} more.` : ''}`);
}

// A start is a step of the draft, so undo leads back here.
function startWith(how) { nextOpen = true; draftStep('start/' + how); }

// ------------------------------------------------------------------ after the start

let nextOpen = true;   // does the panel show the next steps, or the rules?
const DRAFT_VIEW = 'architecture';   // the id of the view a draft has
const hasNext = v => drafting() && !!EDIT.next && !!v && v.id === DRAFT_VIEW && v.groups.length > 0;
const nextShown = v => nextOpen && hasNext(v);

function nextHtml(v) {
  const kids = g => v.groups.filter(x => x.parent === g.id), shared = v.groups.filter(g => EDIT.next.shared.includes(g.id) && kids(g).length > 1);
  const first = shared[0] || v.groups[0], layers = rulesOf(v).find(r => r.kind === 'layers');
  const names = shared.length ? shared.slice(0, 3).map(g => `“${esc(g.name)}” holds ${numberOf(kids(g).length)} ${esc(EDIT.next.per)}s that depend on each other, so they share a layer.`).join(' ')
    : 'They have the names of the code. Give them the names your team uses.';
  const step = (name, text, button = '') => `<li><div><b>${name}</b><p class="help">${text}</p></div>${button}</li>`;
  return `<div class="nav"><button data-nav="overview">Overview</button><span>Rules and violations</span></div>
    <h2>Check the draft</h2><p>It describes the code as it is. Make it what you want it to be.</p>
    <ol class="next">${step('1. Name the groups', names, `<button data-rename="${esc(first.id)}" aria-label="Rename ${esc(first.name)}">Rename</button>`)}
    ${step('2. Correct the order', layers ? esc(ruleText(v, layers)) : 'No rule keeps an order.', layers ? rButton('edit', layers.id, 'Edit layers') : '')}
    ${step('3. Save', `Writes ${esc(fileName(EDIT.next.file))}. <code>depviewer check</code> then uses it, also in CI.`)}</ol>`;
}
const numberOf = n => ['', 'one', 'two', 'three', 'four', 'five', 'six'][n] || String(n);

// A view without a group and a rule leads to the first group.
const firstGroup = v => drafting() && !v.groups.length && !rulesOf(v).length;
const firstGroupHtml = () => `<h2>Make your first group</h2><p>A group holds code that belongs together, such as a layer or a feature. The code itself does not change.</p>
    <div class="acts"><button class="pri" data-guide="group">New group</button></div><p class="help">Then drag packages or files onto it, or select one and pick its group here.</p>
    <section class="rules"><h3>Rules</h3><p class="help">They come after the groups. A rule says which group may depend on which.</p></section>${cyclesHtml()}${EDIT.baseline ? baselineHtml() : ''}`;
