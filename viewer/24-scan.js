// ------------------------------------------------------------------ what the scan missed
// spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md
// The overview lists each cause of an incomplete scan once, and a line in the header leads there.

const NO_CAUSE = 'The tool of the language reported errors, and this model does not say why.';
const NO_TOOL = 'toolchain-missing';
const textOf = x => typeof x === 'string' ? x : '';   // another program can have written the model
// Errors that no language has, as the core counts them: a model of v0.5 or older names only their sum.
const otherErrors = langs => Math.max(0, D.errors - [...langs.values()].reduce((n, l) => n + l.errors, 0));
// The causes as { message, fixes, langs: language -> errors, modules, skipped: the skipped modules }. Entries with the same
// message and the same advice are one, whatever their code. A skipped module counts with its reason. Without a toolchain the
// advice alone decides, because errors of other code follow from the skipped module.
function scanCauses() {
  const all = [], at = (message, fixes, more = [], noTool = false) => {
    const advice = JSON.stringify(fixes), one = noTool && fixes.length > 0;
    let c = all.find(x => x.advice === advice && (x.message === message || one && x.one));
    if (!c) all.push(c = { message, advice, one, fixes, more: new Set(), langs: new Map(), modules: new Set(), skipped: [] });
    c.one = c.one || one;
    for (const m of message === c.message || more.length ? more : [message]) c.more.add(m);
    return c;
  };
  const real = l => (Array.isArray(l) ? l : []).filter(c => c && textOf(c.message)), langs = languages();
  for (const [l, { errors, causes }] of langs) if (errors) {
    const known = real(causes);
    for (const x of known.length ? known : [{ message: NO_CAUSE }]) {
      const c = at(x.message, textOf(x.fix) ? [x.fix] : [], [], x.code === NO_TOOL);
      c.langs.set(l, errors);
      if (textOf(x.module)) c.modules.add(x.module);
    }
  }
  for (const s of D.skipped) {
    const known = real(s.causes);
    at(textOf(s.reason) || 'A module was skipped.', [...new Set(known.map(c => textOf(c.fix)).filter(Boolean))], known.map(c => c.message), known.length > 0 && known.every(c => c.code === NO_TOOL)).skipped.push(`${s.module || '(no name)'} (${langLabel(textOf(s.language) || 'unknown language')})`);
  }
  const others = otherErrors(langs);
  if (others) at(`The scan reported ${plural(others, 'compile error')}${langs.size ? ' and does not say in which language' : ''}.`, []);
  return all;
}

function causeHtml({ message, fixes, more, langs, modules, skipped }) {
  const [, first, rest] = /^([^]*?[.!?])(\s[^]*)?$/.exec(message) || [0, message, ''];
  const where = [[...langs].map(([l, n]) => `${langLabel(l)} ${plural(n, 'error')}`).join(', '), modules.size ? `in ${[...modules].join(', ')}` : ''].filter(Boolean).join(', ');
  const help = t => `<p class="help">${esc(t)}</p>`;
  return `<li class="card"><b>${esc(capital(first))}</b>${where ? help(where) : ''}${skipped.length ? help(`Skipped: ${skipped.join(', ')}`) : ''}${[...new Set([rest || '', ...[...more].map(m => m.startsWith(first) ? m.slice(first.length) : m)].map(t => t.trim()))].filter(Boolean).map(t => `<p>${esc(t)}</p>`).join('')}` +
    `${fixes.map(f => `<p><span class="help">Try:</span> ${esc(f)}</p>`).join('')}</li>`;
}

// The causes, the languages that were read, and what is no gap: Kotlin code read with another version (spec FR-164).
function scanHtml() {
  const langs = languages(), causes = scanCauses(), help = t => `<p class="help">${esc(t)}</p>`, lines = versionLines(langs);
  const others = otherErrors(langs), list = [...langs].filter(([, l]) => !l.exact || !l.errors && !others).map(([l, { exact, errors }]) => {
    const state = errors || others || !exact ? [] : [D.skipped.some(s => s.language === l) ? 'complete except for skipped modules' : 'complete'];
    return `<li>${esc(langLabel(l))}: ${[...state, ...(exact ? [] : ['approximate, read by name'])].join(', ')}</li>`;
  });
  const notes = [...(D.skipsKnown ? [] : ['This model does not say whether modules were skipped.']), ...kotlinByName(langs), ...(D.errors ? ['References that could not be resolved are listed under External › (unresolved).'] : [])];
  const html = (causes.length ? `<section class="gaps"><h3 id="gaps">Scan incomplete</h3><p class="help">Dependencies and violations can be missing.</p><ul>${causes.map(causeHtml).join('')}</ul></section>` : '') +
    (list.length || notes.length ? `<section class="read"><h3>Scan</h3>${list.length ? `<ul>${list.join('')}</ul>` : ''}${notes.map(help).join('')}</section>` : '') +
    (lines.length ? `<section class="versions"><h3>Kotlin version</h3>${lines.map(t => `<p>${esc(t)}</p>`).join('')}</section>` : '');
  return html && `<div class="scan">${html}</div>`;
}

// The line of the header. It leads to the list, also from a selection or a form.
function showGaps() {
  const n = scanCauses().length;
  $('#incomplete').hidden = !n;
  $('#incomplete').textContent = `Scan incomplete: ${plural(n, 'cause')}`;
}
$('#incomplete').addEventListener('click', () => {
  if (!mayLeave()) return;
  form = null; st.pick = null;
  refresh(); showDraft();
  const h = $('#gaps');
  h.tabIndex = -1;
  h.focus({ preventScroll: true });
  h.scrollIntoView({ block: 'start' });
});
