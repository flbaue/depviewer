// ------------------------------------------------------------------ rows, captions and the rows at the top
// spec/wiki/functional-requirements/FR-133-show-a-plain-tree-with-captioned-arcs.md

let measureCtx = null, bodyFont = null;
const widths = new Map();
const fontOf = n => n.k === 'label' ? '600 11.5px ' : n.k === 'group' || n === M.free ? '600 ' : n.st ? 'italic ' : '';
function measure(s, font) {
  if (!measureCtx) {
    const c = getComputedStyle(document.body);
    measureCtx = document.createElement('canvas').getContext('2d'); bodyFont = `${c.fontSize} ${c.fontFamily}`;
  }
  measureCtx.font = font + (font.includes('px') ? bodyFont.slice(bodyFont.indexOf(' ') + 1) : bodyFont);   // a size of its own, as .lab has
  return measureCtx.measureText(s).width;
}
// The text is larger on a phone. A resize comes before the layout of the new width.
window.addEventListener('resize', () => { if (measureCtx && parseFloat(bodyFont) !== parseFloat(getComputedStyle(document.body).fontSize)) { measureCtx = null; widths.clear(); } });
// The width of a text in the font of the row of `n`.
function textWidth(s, n) {
  const font = fontOf(n), key = font + s;
  let w = widths.get(key);
  if (w === undefined) widths.set(key, w = measure(s, font));
  return w;
}

// Where a row's name starts, and the width it may take.
const hasIcon = n => LEVEL[n.k] !== 4;
const rowX = n => Math.min(12 + n.depth * geo.ind, Math.max(12, geo.limit - 90));
const nameX = n => rowX(n) + 19 + (hasIcon(n) ? 22 : 0);
const nameRoom = n => Math.max(12, geo.limit - nameX(n) - extraWidth(n));
// Short texts after the name. The layout keeps room for them, so no arc covers them.
const notes = n => [...n.marks, ...(n.cyc && inRules() ? [{ text: phone() ? 'cycle' : 'in a cycle' }] : []), ...(n.found ? [{ text: `${n.found} match${n.found === 1 ? '' : 'es'}` }] : [])];
const extraWidth = n => geo.metric + notes(n).reduce((w, m) => w + noteWidth(m) + 10, 0);
const plainRow = { k: 'file' };
const smallWidth = (s, n) => textWidth(s, n) * (phone() ? 11.5 / parseFloat(bodyFont) : 1);   // on a phone only the name is larger, and its room is scarce
const noteWidth = m => m.cls ? Math.min(170, smallWidth(m.text, plainRow) + 14) : smallWidth(m.text, plainRow);

// A name that is too long: a signature becomes name(…), any other loses its middle.
function shortName(n) {
  const room = nameRoom(n), font = fontOf(n);
  if (textWidth(n.n, n) <= room) return n.n;
  const at = LEVEL[n.k] === 4 ? n.n.indexOf('(') : -1, tail = at > 0 ? '(…)' : '';
  const name = [...(at > 0 ? n.n.slice(0, at) : n.n)], cut = k => name.slice(0, Math.ceil(k / 2)).join('') + '…' + (k > 1 ? name.slice(-Math.floor(k / 2)).join('') : '') + tail;
  if (tail && measure(name.join('') + tail, font) <= room) return name.join('') + tail;
  let lo = 0, hi = name.length - 1;
  while (lo < hi) { const k = Math.ceil((lo + hi) / 2); if (measure(cut(k), font) <= room) lo = k; else hi = k - 1; }
  return lo ? cut(lo) : '…';
}

// File icon by language: J (default, Java), K, TS, JS, D, GO
const LANG_ICON = { kotlin: ' kt', typescript: ' ts', dart: ' dart', go: ' go' };
const fileLang = n => n.lang === 'typescript' && /\.[cm]?jsx?$/.test(n.n) ? ' js' : hasOwn(LANG_ICON, n.lang) ? LANG_ICON[n.lang] : '';
// A group's colour goes into a style attribute, where esc() stops neither ; nor url(). The browser reads it and writes it
// anew, so only a colour gets through (ISS-205). One that depends on the page, such as var() or light-dark(), does not.
const paint = document.createElement('canvas').getContext('2d'), colors = new Map();
function safeColor(c) {
  if (!colors.has(c)) { paint.fillStyle = 'transparent'; paint.fillStyle = String(c); colors.set(c, paint.fillStyle); }
  return colors.get(c);
}
const icon = n => n.k === 'group'
  ? `<span class="ic k-group" style="--gc:${safeColor(n.color)}" aria-hidden="true"></span>`
  : hasIcon(n) ? `<span class="ic k-${esc(n.k)}${n.k === 'file' ? fileLang(n) : ''}" aria-hidden="true"></span>` : '';

// One rail per group the row is in, the outermost first.
const rails = n => n.anc.filter(a => a.k === 'group').map((g, i) => `<i class="rail" style="--gc:${safeColor(g.color)};left:${i * 6}px" aria-hidden="true"></i>`).join('');
const isMatch = n => !!st.query && n !== M.free && n.n.toLowerCase().includes(st.query);

function rowHTML(n) {
  const cls = ['row', 'd' + Math.min(n.depth, 7)];
  if (n.sep) cls.push('sep');
  if (n.cyc && !inRules()) cls.push('cyc');
  if (st.sel === n) cls.push('sel');
  if (isItsGroup(n)) cls.push('about');
  if (n.group) cls.push('ing');
  if (n.k === 'group') cls.push('grp');
  if (n === M.free) cls.push('free');
  if (isMatch(n)) cls.push('match');
  if (n === hit) cls.push('now');
  const open = st.expanded.has(n.key), has = n.sorted.length > 0;
  const drag = drafting() && curView() && (assignTarget(n) || n.k === 'group') && st.editing !== n.key ? ' draggable="true"' : '';
  const bar = n.cyc && !inRules() ? `--bar:${n.anc.filter(a => a.k === 'group').length * 6}px;` : '';
  const style = `${bar}--room:${Math.ceil(nameRoom(n))}px;top:${n.row * H}px;padding-left:${rowX(n)}px${n.group ? `;--gc:${safeColor(n.group.color)}` : ''}`;
  const name = shortName(n), cut = name !== n.n;
  const nm = `<span class="nm${n.test ? ' test' : ''}${n.st ? ' stat' : ''}"${cut ? ' aria-hidden="true"' : ''}>${esc(name)}</span>`;
  const note = notes(n).map(m => `<span class="note${m.cls ? ' lab ' + m.cls : ''}" aria-hidden="true">${esc(m.text)}</span>`).join('');
  let body;
  if (n.k === 'group') {
    body = (st.editing === n.key ? `<input class="gname" value="${esc(n.n)}" spellcheck="false" aria-label="Name of the group">` : nm) + note +
      (n.children.length ? '' : `<span class="metric hint" aria-hidden="true">empty${phone() || !drafting() ? '' : ' — drag packages, files or types here'}</span>`) +
      (!drafting() ? '' : `<span class="gact" aria-hidden="true"><button tabindex="-1" data-act="sub" title="Add a subgroup inside this group">+ Sub</button><button tabindex="-1" data-act="rename" title="Rename group">Rename</button><button tabindex="-1" data-act="delete" title="Delete group">Delete</button></span>`);
  } else {
    const metric = st.sort === 'loc' ? n.loc : st.sort === 'elems' ? n.elems : '';
    body = nm + note + (metric !== '' ? `<span class="metric" aria-hidden="true">${metric}</span>` : '');
  }
  const title = `${KIND_LABEL[n.k] || n.k}: ${n.q}${n.cyc ? ' — part of a cycle' : ''}${drag ? ' — drag onto a group to assign' : ''}`;
  return `<div class="${cls.join(' ')}" data-r="${n.row}"${drag} style="${style}" title="${esc(title)}"${rowAria(n)}>${rails(n)}` +
    `<span class="tog${has ? '' : ' none'}" aria-hidden="true">${open ? '−' : '+'}</span>${icon(n)}${body}<span class="sr">${cut ? esc(n.n) : ''}, ${esc(rowText(n))}</span><span class="lead" aria-hidden="true"></span></div>`;
}

// The captions above the arcs name the sides and colours. They stand left and right of the anchors, in a
// narrow window in one short row.
function drawCaptions() {
  const narrow = phone(), cap = (cls, text, short) => `<span class="${cls}"><i></i>${narrow ? short : text}</span>`;
  $('#caps').hidden = !rows.length;
  showFocus();
  $('#capsL').innerHTML = `${st.nest ? cap('nest', 'Dashed: own parent', 'Dashed: own parent') : ''}${cap('down', 'Grey, left: downward', 'Grey left: down')}`;
  $('#capsR').innerHTML = cap('up', 'Blue, right: upward', 'Blue right: up') + (inRules() ? cap('cyc', ...(openEntry() ? ['Red: broken by this change', 'Broken by this'] : ['Red: broken rule', 'Broken rule'])) : cap('cyc', 'Red, right: closes a cycle', 'Cycle'));
}

// While scrolling, the innermost group and the file of the topmost row stay visible at the top. A group
// or file that ends there is pushed out by the row after it.
const pinsEl = $('#pins');
let pinned = '';
const pinning = () => view.clientHeight >= 5 * H;
const outer = (n, k) => n && n[k] !== n ? n[k] : null;   // the group or file a row is in, not the row itself
// How many rows can stand above `n` at the top.
const pinsAbove = n => !pinning() ? 0 : n.k === 'group' ? 0 : (n.group ? 1 : 0) + (outer(n, 'file') ? 1 : 0);

function pinsAt(s) {
  const at = y => rows[Math.min(rows.length - 1, Math.floor(y / H))], list = [];
  const slot = (kind, y) => {           // one row high, from y pixels below the upper edge
    const next = at(s + y + H), n = outer(next, kind);
    if (n) { if (n.row * H < s + y) list.push({ n, y, kind }); return; }
    const last = outer(at(s + y), kind);
    if (last && last.row * H < s + y) list.push({ n: last, y: Math.min(y, next.row * H - s - H), kind });
  };
  slot('group', 0);
  slot('file', list.length ? list[0].y + H : 0);
  return list;
}

function drawPins() {
  if (!M || !geo || !rows.length) { pinsEl.innerHTML = pinned = ''; endEl.hidden = true; return; }
  const s = view.scrollTop;
  let list = s > 0 && pinning() ? pinsAt(s) : [];
  // They never cover the row with the keyboard focus.
  const a = document.activeElement === rowsEl && st.active;
  if (a) { const y = a.row * H - s; if (y > -H && list.some(p => p.y < y + H && p.y + H > y)) list = []; }
  const html = list.map(({ n, kind }) => `<div class="pin ${kind}" data-r="${n.row}" style="padding-left:${rowX(n) + 19}px;--gc:${safeColor(n.group ? n.group.color : '')}" title="Scroll to ${esc(n.n)}">` +
    `${rails(n)}${icon(n)}<span class="nm">${esc(shortName(n))}</span></div>`).join('');
  if (html !== pinned) pinsEl.innerHTML = pinned = html;
  list.forEach((p, i) => { pinsEl.children[i].style.top = p.y + 'px'; });
  drawEnd();
}
pinsEl.addEventListener('mousedown', ev => ev.preventDefault());   // the focus stays where it is
pinsEl.addEventListener('click', ev => {
  const p = ev.target.closest('.pin'), n = p && rows[+p.dataset.r];
  if (!n) return;
  view.scrollTop = (n.row - pinsAbove(n)) * H;
  renderWindow(false);
  setActive(n);
});

// The full name of the hovered row or of the row with the keyboard focus, whichever moved last, over the
// arcs beside it. Esc hides it until it belongs to another row.
let byKey = false, dismissed = null;
function fullNameRow() {
  const focused = rowsEl.matches(':focus-visible') ? st.active : null;
  return byKey && focused || st.hover || focused;
}
function showFullName() {
  const el = $('#full'), n = fullNameRow();
  if (n !== dismissed) dismissed = null;
  el.hidden = !n || n === dismissed || n.row < 0 || st.editing === n.key || shortName(n) === n.n;
  if (el.hidden) return;
  const x = nameX(n) - 7, up = n.row > rows.length - 5 && n.row > 5;   // upwards at the end: it must not lengthen the tree
  el.textContent = n.n;
  el.style.cssText = `left:${x}px;max-width:${view.clientWidth - x - 4}px;top:${n.row * H}px${up ? `;transform:translateY(calc(${H}px - 100%))` : ''}`;
}
function hideFullName() { dismissed = fullNameRow(); showFullName(); }
