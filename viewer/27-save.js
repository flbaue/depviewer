// ------------------------------------------------------------------ saving the draft of edit mode
// spec/wiki/functional-requirements/FR-153-save-the-draft-to-the-architecture-file.md
//
// Save writes the draft only when the file is as this session knows it. Else the answer lists what changed in the
// file, and the user decides about each change (27-changes.js). Each answer is a step of the draft, which the next
// save writes.

// The page's part of an answer: what the server says about saving.
function takeAnswer(what, r) {
  if (r.saved) { effect = ` Saved to ${r.saved}.`; problem = leftOut(); }
  if (r.gone) showStrip('gone', '', r.gone);
  else if (/^save/.test(what)) { if (r.problem && r.edit) { problem = ''; showStrip('save', r.problem); } else hideStrip('save', 'gone', 'changed', 'broken'); }
}

// The lines of patterns that are no selectors: the file does not have them.
function leftOut() {
  const lines = V.views.flatMap(v => v.groups.flatMap(g => wrongIn(v, g).map(({ line, at }) => `line ${at} in the patterns of ${g.name}${v.id === V.current ? '' : ` in ${v.name}`} (${line})`)));
  return lines.length ? `Not in the file: ${lines.join(', ')}.` : '';
}
