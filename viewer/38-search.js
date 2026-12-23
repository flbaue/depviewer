// ------------------------------------------------------------------ search
// spec/wiki/functional-requirements/FR-136-step-through-search-matches-without-selecting-them.md

let hits = [];           // the elements whose name contains the query, in the order of the tree
let hit = null;          // the match the user stepped to
let opened = null;       // what stepping opened: { expanded, part, bare } and the open rows before, closed again with the search

// Before each drawing: the matches, and how many of them each closed row holds.
function findMatches() {
  for (const h of hits) if (h.rp) h.rp.found = 0;
  for (const r of rows) r.found = 0;
  hits = [];
  if (!st.query) return;
  const walk = l => l.forEach(n => { if (isMatch(n)) hits.push(n); walk(n.sorted); });
  walk(M.sorted);
  for (const h of hits) if (h.rp && h.rp !== h) h.rp.found++;
  // A new tree has new rows for packages and modules.
  if (hit && !hits.includes(hit)) hit = hits.find(h => h.key === hit.key) || hits.find(h => h.origin && h.origin === hit.origin) || null;
}
function showCount() {
  const at = hits.indexOf(hit);
  $('#findCount').textContent = !st.query ? '' : at >= 0 ? `${at + 1} of ${hits.length}` : `${hits.length} found`;
}

const openRows = () => JSON.stringify([[...st.expanded].sort(), [...st.part].sort()]);
function closeFound() {
  hit = null;
  if (!opened) return;
  for (const k of opened.expanded) st.expanded.delete(k);
  for (const k of opened.part) st.part.add(k);
  // The depth Groups comes back only if everything else is as it was.
  if (opened.bare && M.groups.length && opened.before === openRows()) { st.bare = true; press('#levels button', b => b.dataset.v === '0'); }
  opened = null;
}

function step(by) {
  if (!hits.length) return;
  const at = hits.indexOf(hit), n = hits[at < 0 ? (by > 0 ? 0 : hits.length - 1) : (at + by + hits.length) % hits.length];
  const was = { expanded: new Set(st.expanded), part: new Set(st.part), bare: st.bare };
  opened = opened || { expanded: new Set(), part: new Set(), bare: false, before: openRows() };
  openTo(n);
  for (const k of st.expanded) if (!was.expanded.has(k)) opened.expanded.add(k);
  for (const k of was.part) if (!st.part.has(k)) opened.part.add(k);
  opened.bare = opened.bare || was.bare && !st.bare;
  hit = n;
  draw();
  if (st.pick) showPanel();   // another row can stand for the selection now
  goTo(n);
  announce(`Match ${hits.indexOf(n) + 1} of ${hits.length}: ${rowLabel(n)}`);
}

$('#find').addEventListener('input', ev => {
  const query = ev.target.value.trim().toLowerCase();
  if (query === st.query) return;
  st.query = query;
  closeFound();
  if (!M) return;
  draw();
  if (st.pick) showPanel();
  if (query) announce(`${hits.length || 'No'} match${hits.length === 1 ? '' : 'es'}`); // Esc empties the field and has its own text
});
function clearSearch() {
  if (!st.query) return;
  $('#find').value = ''; $('#find').dispatchEvent(new Event('input'));
  announce('Search cleared');   // unless a selection goes too
}
$('#find').addEventListener('keydown', ev => {
  if (!M || !st.query) return;
  if (ev.key === 'Enter') step(ev.shiftKey ? -1 : 1);
  else if (ev.key === 'Tab' && !ev.shiftKey && hit) { ev.preventDefault(); if (hit.rp) setActive(hit.rp); focusTree(); }   // into the tree, at the match
});
