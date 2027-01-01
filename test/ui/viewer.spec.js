// The viewer file shows and never edits (spec/wiki/functional-requirements/FR-156-make-the-viewer-read-only.md).
// build/fixture-arch.html: test/fixture with test/fixture-architecture.json. build/fixture-bare.html: without one.
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const { page_, row, tree, openChecked, groupText } = require('./helpers');

const RULES = JSON.parse(fs.readFileSync(path.resolve(__dirname, '../fixture-architecture.json'), 'utf8')).views[0].rules;
const EDITS = /group|rename|delete|duplicate|new|add|import|export|move|remove|assign|edit|save|undo|accept|rescan/i;
// The names of all controls that show.
const controls = page => page.evaluate(() => [...document.querySelectorAll('button, input, select, textarea, [contenteditable], summary')].filter(e => e.checkVisibility())
  .map(e => e.getAttribute('aria-label') || e.labels && e.labels[0] && e.labels[0].textContent.trim() || e.textContent.trim() || e.id));
const select = (page, name) => row(page, name).first().locator('.nm').click();

test('FR-156: the viewer has no control that changes groups, views or rules', async ({ page }) => {
  for (const name of ['fixture-arch.html', 'fixture-bare.html', 'viewer.html']) {
    await page.goto(page_(name));
    for (const id of ['#addGroup', '#viewMenu', '#draft']) await expect(page.locator(id), id).toBeHidden();
    await expect(page.getByRole('button', { name: 'Open…' })).toBeVisible();
    await page.click('#showMenu > summary');
    // Depth and order have words that only look like it.
    expect((await controls(page)).filter(n => EDITS.test(n) && !['Groups', 'Only groups'].includes(n)), name).toEqual([]);
  }
  await page.goto(page_('fixture-arch.html') + '?level=4');
  for (const name of ['Domain', 'fixture', 'com.example.notify', 'Order.java', 'OrderRepository', 'total()', 'External']) {
    await select(page, name);
    await expect(page.locator('#pbody h2').first()).toContainText(name);
    expect(await page.locator('#pbody').locator('input, select, textarea, [data-act], [data-r], .x').count(), name).toBe(0);
  }
});

test('FR-156: dragging a row and a double click on a group change nothing', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  const before = await tree(page);
  await expect(page.locator('#rows [draggable=true], #rows [data-act]')).toHaveCount(0);
  await row(page, 'com.example.notify').dragTo(row(page, 'Service'));
  await row(page, 'Domain').dragTo(row(page, 'Infrastructure'));
  // A browser extension or a script can still send the events.
  await page.evaluate(() => {
    const at = n => [...document.querySelectorAll('#rows .row')].find(r => r.querySelector('.nm').textContent === n), dt = new DataTransfer();
    const fire = (e, type) => e.dispatchEvent(new DragEvent(type, { dataTransfer: dt, bubbles: true, cancelable: true }));
    fire(at('com.example.notify'), 'dragstart'); fire(at('Service'), 'dragover'); fire(at('Service'), 'drop');
  });
  // Nor does a views file, should something hand it to the hidden field of the import.
  await page.setInputFiles('#viewFile', { name: 'v.json', mimeType: 'application/json', buffer: Buffer.from('{"views": [{"id": "x", "name": "X", "groups": [], "assign": {}}]}') });
  await page.waitForTimeout(200);
  await expect(page.locator('#viewSel option')).toHaveCount(2);
  expect(await tree(page)).toEqual(before);
  await row(page, 'Domain').locator('.nm').dblclick();
  await expect(page.locator('.gname')).toHaveCount(0);
  await expect(row(page, 'com.example.domain')).toHaveCount(0);   // it closes the group, as with every row
});

test('FR-156: views in the browser storage are ignored and stay as they are', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  const old = JSON.stringify({ current: 'mine', views: [{ id: 'mine', name: 'Mine', groups: [{ id: 'g', name: 'Old', color: '#cc3333' }], assign: {} },
    { id: 'layers', name: 'My layers', groups: [], assign: {} }] });
  await page.evaluate(v => localStorage.setItem('depviewer:views:fixture', v), old);
  await page.reload();
  await expect(page.locator('#viewSel option')).toHaveText(['Physical structure', 'Layers']);
  await expect(page.locator('#viewSel option:checked')).toHaveText('Layers');
  await expect(row(page, 'Domain')).toHaveCount(1);
  await page.selectOption('#viewSel', '');
  expect(await page.evaluate(() => JSON.stringify({ ...localStorage }))).toBe(JSON.stringify({ 'depviewer:views:fixture': old }));
});

test('FR-156: the list names every rule with its number of violations, also those nobody breaks', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { v.rules.push({ id: 'infra-not-app', kind: 'forbid', from: 'infra', to: 'app', severity: 'warning', description: 'Adapters know no caller.' }); } });
  const rules = page.locator('#pbody .rule');
  await expect(page.locator('#pbody .rules h3')).toHaveText('Rules (4)');
  await expect(rules.locator('> div > b')).toHaveText([...RULES.map(r => r.id), 'infra-not-app']);
  await expect(rules.locator('.count')).toHaveText(['1 violation', '1 violation', '1 violation', 'No violation']);
  await expect(rules.last()).toContainText('Infrastructure may not depend on Application');
  await expect(rules.last()).toContainText('Adapters know no caller.');
  await expect(page.locator('#readOnly')).toHaveText('This file only shows the architecture. To change groups and rules, run depviewer edit in the project.');
});

test('FR-156: a group shows its parent, its patterns and the rules that name it as text', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  await select(page, 'Domain');
  await expect(page.locator('#pbody .kv')).toContainText('ParentCore');
  await expect(page.locator('#pbody .patterns li')).toHaveText(['package:com.example.domain.**', 'type:**Repository@interface']);
  await expect(page.locator('#pbody .rules h3')).toHaveText('Rules that name it (2)');
  await expect(page.locator('#pbody .rules b')).toHaveText(['layering', 'domain-pure']);
  await select(page, 'OrderRepository.java');
  await expect(groupText(page)).toHaveText('Core › Domain by pattern');
});

test('FR-156: the header says what the file is and when its code was scanned', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  await expect(page.locator('#mode')).toHaveText(/^Viewer, scanned \d{4}-\d\d-\d\d \d\d:\d\d$/);
  await page.goto(page_('viewer.html'));
  await expect(page.locator('#mode')).toHaveText('Viewer');
});

test('FR-156: the guide names depviewer edit', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  await expect(page.locator('#pbody .guide')).toContainText('This file only shows the code. To group it and make rules, run this in your project:');
  await expect(page.locator('#pbody .guide pre')).toHaveText('depviewer edit');
});
