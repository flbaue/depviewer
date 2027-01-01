// ------------------------------------------------------------------ header
// spec/wiki/functional-requirements/FR-134-choose-view-depth-and-order-in-one-header.md

// One menu is open at a time. It moves sideways as far as it takes to stay in the window.
const menus = [...document.querySelectorAll('header .menu')];
for (const m of menus) {
  m.addEventListener('toggle', () => {
    if (!m.open) return;
    for (const o of menus) if (o !== m) o.open = false;
    const list = m.querySelector('.menu-list');
    list.style.transform = '';
    const r = list.getBoundingClientRect(), dx = Math.max(8 - r.left, Math.min(0, window.innerWidth - 8 - r.right));
    if (dx) list.style.transform = `translateX(${dx}px)`;
  });
  m.addEventListener('focusout', ev => { if (ev.relatedTarget && !m.contains(ev.relatedTarget)) m.open = false; });
}
document.addEventListener('click', ev => { for (const m of menus) if (m.open && !m.contains(ev.target)) m.open = false; });
// A menu ends in the window, and scrolls if it is longer.
function fitMenu(m) { const l = m.querySelector('.menu-list'); l.style.maxHeight = Math.max(96, window.innerHeight - l.getBoundingClientRect().top - 8) + 'px'; }
for (const m of menus) m.addEventListener('toggle', () => { if (m.open) fitMenu(m); });
window.addEventListener('resize', () => menus.filter(m => m.open).forEach(fitMenu));
// Closes the open menu and leads back to its button. False without an open menu.
function closeMenu() {
  const m = menus.find(x => x.open);
  if (!m) return false;
  m.open = false; m.querySelector('summary').focus();
  return true;
}

$('#sort').addEventListener('click', ev => {
  const b = ev.target.closest('button'); if (!b || !M) return;
  st.sort = b.dataset.v;
  press('#sort button', x => x === b);
  refresh();
});
$('#levels').addEventListener('click', ev => {
  const b = ev.target.closest('button'); if (!b || !M) return;
  expandTo(+b.dataset.v); draw(); showPanel();
});
const opt = (id, key, rebuild) => $(id).addEventListener('change', ev => {
  st[key] = ev.target.checked;
  frozen = false;   // a list that stays would name what is hidden now
  if (!M) return;
  if (rebuild) build();
  analyze();
  draw(); showPanel();
});
opt('#optTests', 'tests'); opt('#optExt', 'ext'); opt('#optNest', 'nest'); opt('#optOnly', 'only', true);

$('#viewSel').addEventListener('change', ev => { if (!D) return; if (mayLeave()) switchView(ev.target.value); else renderViewSel(); });
$('#addGroup').addEventListener('click', () => addGroup());
const openModel = () => { if (mayLeave()) $('#file').click(); };
$('#open').addEventListener('click', openModel);
// What edits the architecture is in the header only while the page has a draft.
function showMode() {
  const may = drafting();
  $('#viewMenu').hidden = $('#addGroup').hidden = !may;
  $('#open').hidden = may;
  $('#mode').textContent = may ? 'Edit mode' : 'Viewer' + (D && D.generated ? `, scanned ${D.generated}` : '');
}
$('#viewMenu').addEventListener('click', ev => {
  const b = ev.target.closest('button[data-m]'); if (!b) return;
  $('#viewMenu').open = false;
  if (b.dataset.m === 'open') return openModel();
  if (['import', 'new', 'dup', 'delete'].includes(b.dataset.m) && !mayLeave()) return;
  if (!D) return;
  const v = curView();
  switch (b.dataset.m) {
    case 'new': { const name = prompt('Name of the new view:', 'View ' + (V.views.length + 1)); if (name) newView(name.trim() || 'View'); break; }
    case 'dup': {
      if (!v) return alert('Select a view first.');
      const c = JSON.parse(JSON.stringify(v)); c.id = uid(); c.name = v.name + ' (copy)';
      delete c.violations;   // the scan checked the original, whose groups can now differ
      V.views.push(c); switchView(c.id); break;
    }
    case 'rename': {
      if (!v) return alert('Select a view first.');
      const name = prompt('Rename view:', v.name);
      if (name && name.trim()) { v.name = name.trim(); saveDraft(); renderViewSel(); }
      break;
    }
    case 'delete':
      if (!v) return alert('Select a view first.');
      if (confirm(`Delete view "${v.name}" with ${v.groups.length} group(s)?`)) { V.views = V.views.filter(x => x !== v); if (!fileViews && !V.views.length) V = { views: [], current: null }; switchView(null); }
      break;
    case 'export': {
      // Resolved pattern assignments and violations are the scanner's, not part of the file
      // (spec/wiki/functional-requirements/FR-043-keep-rules-and-patterns-on-export.md).
      const blob = new Blob([JSON.stringify(exportFile(), null, 2)], { type: 'application/json' });
      const a = document.createElement('a');
      a.href = URL.createObjectURL(blob);
      a.download = D.title.replace(/[^\w.-]+/g, '_') + '-views.json';
      document.body.appendChild(a); a.click(); a.remove();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
      break;
    }
    case 'import': $('#viewFile').click(); break;
  }
});
$('#viewFile').addEventListener('change', ev => {
  const f = ev.target.files[0]; if (!f || !drafting()) return;
  const r = new FileReader();
  r.onload = () => {
    try {
      const data = JSON.parse(r.result);
      const views = Array.isArray(data) ? data : data.views;
      if (!Array.isArray(views)) throw new Error('no "views" array');
      if (data.version != null && data.version !== 1) throw new Error(`version ${data.version} is not supported`);
      const wrong = importError(views); if (wrong) throw new Error(wrong);
      for (const v of views) {
        complete(v);
        V.views = V.views.filter(x => x.id !== v.id).concat(v);
      }
      // Without an embedded file the last imported one's other fields count, so that an export keeps them and
      // brings none back that the file no longer has (FR-026). A spread, unlike Object.assign, does not
      // set the prototype from a field __proto__ (ISS-207).
      if (!fileViews) { V = { ...(Array.isArray(data) ? null : data), views: V.views, current: V.current }; firstView = data.current; }
      if (views.length) switchView(views[0].id); else saveDraft();
    } catch (e) { alert('Could not import ' + f.name + ': ' + e.message); }
    ev.target.value = '';
  };
  r.readAsText(f);
});
