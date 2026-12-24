// Models of format 1 in the viewer, older ones and newer ones
// (spec/wiki/functional-requirements/FR-160-write-the-model-in-one-versioned-format.md).
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const { page_, row, openPhysical, tree } = require('./helpers');

const build = process.env.DEPVIEWER_BUILD || path.resolve(__dirname, '../../build');
const model = () => JSON.parse(fs.readFileSync(path.join(build, 'fixture.json'), 'utf8'));
const asFile = (name, data) => ({ name, mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(data)) });

// Opens a model that the viewer must refuse, and returns the message.
async function refused(page, data) {
  const before = await tree(page);
  const dialog = page.waitForEvent('dialog');
  const set = page.setInputFiles('#file', asFile('other.json', data));
  const d = await dialog, message = d.message();
  await d.accept();
  await set;
  expect(await tree(page)).toEqual(before);
  await expect(page.locator('#title')).toHaveText('fixture');
  await row(page, 'Order.java').click();   // the page still works on its own model
  await expect(page.locator('#pbody h2').first()).toContainText('Order.java');
  await page.keyboard.press('Escape');
  return message;
}

test('FR-160: Open… refuses a model with a higher format, names both numbers and keeps the tree', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  expect(await refused(page, { format: 2, title: 'newer', elements: [] })).toBe('Could not read other.json: the model has format 2, '
    + 'this depviewer reads up to format 1: use a newer depviewer, or scan again with this one');
  expect(await refused(page, { ...model(), title: 'odd', format: '1' })).toBe('Could not read other.json: "format" must be a whole number from 1');
  const noKey = { ...model(), title: 'no key' };
  delete noKey.nodes[3].key;
  expect(await refused(page, noKey)).toBe('Could not read other.json: node 3 needs a "key" that is a non-empty string');
});

test('FR-160: a key changed by hand in the model is the key the viewer uses', async ({ page }) => {
  const own = 'F:fixture:src/main/java/com/example/domain/Order.java', data = model();
  data.nodes.find(n => n.key === own).key = 'F:fixture:changed';
  const views = { version: 1, views: [{ id: 'v', name: 'V', groups: [{ id: 'a', name: 'Alpha', color: '#3366cc' }, { id: 'b', name: 'Beta', color: '#cc6633' }],
    assign: { 'F:fixture:changed': 'a', [own]: 'b' } }] };
  // The group row above Order.java in the tree.
  const groupOf = async () => {
    const rows = await tree(page);
    return rows.slice(0, rows.findIndex(r => r.startsWith('Order.java@'))).filter(r => r.endsWith('@0')).pop();
  };
  await page.goto(page_('fixture-ts.html') + '?level=2');
  await page.setInputFiles('#file', asFile('changed.json', data));
  await expect(row(page, 'Order.java')).toHaveCount(1);
  await page.click('#viewMenu summary');
  await page.setInputFiles('#viewFile', asFile('views.json', views));
  await expect(page.locator('#viewSel')).toHaveValue('v');
  expect(await groupOf()).toBe('Alpha@0');
});

test('FR-160: a model without a format shows the same tree, icons and groups as one with it', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=4');
  const icons = () => page.evaluate(() => [...document.querySelectorAll('#rows .row .ic')].map(i => i.className));
  const want = [await tree(page), await icons()];
  const old = model();
  delete old.format; delete old.skipped;
  for (const n of old.nodes) { delete n.key; delete n.lang; delete n.eco; }
  await page.goto(page_('fixture-ts.html') + '?level=4');
  await page.setInputFiles('#file', asFile('old.json', old));
  await expect(row(page, 'total()')).toHaveCount(1);
  expect([await tree(page), await icons()]).toEqual(want);
});

test('FR-160: the icon of a file shows the language of the model', async ({ page }) => {
  const data = model();
  data.nodes.find(n => n.n === 'Order.java').lang = 'kotlin';
  await page.goto(page_('fixture-ts.html') + '?level=2');
  await page.setInputFiles('#file', asFile('kotlin.json', data));
  await expect(row(page, 'Order.java').locator('.ic.kt')).toHaveCount(1);
});
