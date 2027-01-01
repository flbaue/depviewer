// ------------------------------------------------------------------ what the scan missed
// spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md
// The overview lists each cause of an incomplete scan once, and a line in the header leads there.

const NO_CAUSE = 'The tool of the language reported errors, and this model does not say why.';
// The causes as { message, fixes, langs: language -> errors, modules, skipped: the skipped modules }. Entries with the same
// message and the same advice are one, whatever their code. A skipped module counts with its reason.
function scanCauses() {
  const all = new Map(), at = (message, fixes, more = []) => {
    const key = JSON.stringify([message, fixes]);
    if (!all.has(key)) all.set(key, { message, fixes, more: new Set(), langs: new Map(), modules: new Set(), skipped: [] });
    const c = all.get(key);
    for (const m of more) c.more.add(m);
    return c;
  };
  const real = l => (Array.isArray(l) ? l : []).filter(c => c && c.message), langs = languages();
  for (const [l, { errors, causes }] of langs) if (errors) {
    const known = real(causes);
    for (const x of known.length ? known : [{ message: NO_CAUSE }]) {
      const c = at(x.message, x.fix ? [x.fix] : []);
      c.langs.set(l, errors);
      if (x.module) c.modules.add(x.module);
    }
  }
  for (const s of D.skipped) {
    const known = real(s.causes);
    at(s.reason || 'A module was skipped.', [...new Set(known.map(c => c.fix).filter(Boolean))], known.map(c => c.message)).skipped.push(`${s.module || '(no name)'} (${langLabel(s.language || 'unknown language')})`);
  }
  if (!langs.size && D.errors) at(`The scan reported ${plural(D.errors, 'compile error')}.`, []);
  return [...all.values()];
}

function causeHtml({ message, fixes, more, langs, modules, skipped }) {
  const [, first, rest] = /^([^]*?[.!?])(\s[^]*)?$/.exec(message) || [0, message, ''];
  const where = [[...langs].map(([l, n]) => `${langLabel(l)} ${plural(n, 'error')}`).join(', '), modules.size ? `in ${[...modules].join(', ')}` : ''].filter(Boolean).join(', ');
  const help = t => `<p class="help">${esc(t)}</p>`;
  return `<li class="card"><b>${esc(capital(first))}</b>${where ? help(where) : ''}${skipped.length ? help(`Skipped: ${skipped.join(', ')}`) : ''}${[rest, ...more].filter(Boolean).map(t => `<p>${esc(t.trim())}</p>`).join('')}` +
    `${fixes.map(f => `<p><span class="help">Try:</span> ${esc(f)}</p>`).join('')}</li>`;
}

// The causes, the languages that were read, and what is no gap: Kotlin code read with another version (spec FR-164).
function scanHtml() {
  const langs = languages(), causes = scanCauses(), help = t => `<p class="help">${esc(t)}</p>`, lines = versionLines(langs);
  const list = [...langs].filter(([, l]) => !l.errors || !l.exact).map(([l, { exact, errors }]) => {
    const state = errors || !exact ? [] : [D.skipped.some(s => s.language === l) ? 'complete except for skipped modules' : 'complete'];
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
