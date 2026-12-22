// What Export views writes back. Each test title names the requirement it checks.
// build/fixture-fields.html: test/fixture with --views build/views/fields.json, which is
// test/fixture-architecture.json with $schema, exclude and fields depviewer does not know.
// build/fixture-bare.html: test/fixture without views.
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const { page_ } = require('./helpers');

const build = process.env.DEPVIEWER_BUILD || path.resolve(__dirname, '../../build');
const file = path.join(build, 'views/fields.json');
const source = () => JSON.parse(fs.readFileSync(file, 'utf8'));

async function exported(page) {
  await page.locator('#viewMenu summary').click();
  const [download] = await Promise.all([page.waitForEvent('download'), page.locator('#viewMenu button[data-m="export"]').click()]);
  return JSON.parse(fs.readFileSync(await download.path(), 'utf8'));
}

// Changes the copy of the views an earlier visit stored in the browser, then loads the page again.
async function withStored(page, change) {
  await page.locator('#viewSel').selectOption('');   // switching views saves
  await page.evaluate(body => {
    const k = Object.keys(localStorage).find(x => x.startsWith('depviewer:views:'));
    const s = JSON.parse(localStorage.getItem(k));
    new Function('s', body)(s);
    localStorage.setItem(k, JSON.stringify(s));
  }, change);
  await page.reload();
}

test('FR-026: Export views writes an unchanged architecture file back with every field, in the same order', async ({ page }) => {
  await page.goto(page_('fixture-fields.html'));
  expect(JSON.stringify(await exported(page))).toBe(JSON.stringify(source()));
});

test('FR-026: Export views writes the first view of the file, not the one selected now', async ({ page }) => {
  await page.goto(page_('fixture-fields.html'));
  await page.locator('#viewSel').selectOption('');
  expect(await exported(page)).toEqual(source());
});

test('FR-026: Export views leaves out "current" when its view was deleted', async ({ page }) => {
  await page.goto(page_('fixture-fields.html'));
  page.on('dialog', d => d.accept());
  await page.locator('#viewMenu summary').click();
  await page.locator('#viewMenu button[data-m="delete"]').click();
  const { current, ...rest } = source();
  expect(await exported(page)).toEqual({ ...rest, views: [] });
});

test('FR-026: Export views takes fields new in the file over an older copy in browser storage', async ({ page }) => {
  await page.goto(page_('fixture-fields.html'));
  await withStored(page, `delete s.$schema; delete s.exclude; delete s['x-owner'];
    delete s.views[0]['x-note']; delete s.views[0].groups[0]['x-note'];`);
  expect(await exported(page)).toEqual(source());
});

test('FR-026: Export views does not bring back fields the file no longer has, and keeps the edits of this browser', async ({ page }) => {
  await page.goto(page_('fixture-fields.html'));
  await withStored(page, `s.old = 1; s.exclude = ['old/**']; s.views[0].old = 1; s.views[0].groups[0].old = 1;
    s.views[0].name = 'Mine'; s.views[0].groups[0].name = 'My group'; s.views[0].groups[0].color = '#123456';`);
  const want = source();
  want.views[0].name = 'Mine';
  Object.assign(want.views[0].groups[0], { name: 'My group', color: '#123456' });
  expect(await exported(page)).toEqual(want);
});

test('FR-026: an imported architecture file keeps its fields on export, also after a reload', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  await page.locator('#viewFile').setInputFiles(file);
  await expect(page.locator('#viewSel')).toHaveValue('layers');
  const { current, ...want } = source();   // an import opens its first view and drops "current"
  expect(await exported(page)).toEqual(want);
  await page.reload();
  expect(await exported(page)).toEqual(want);
});

test('FR-026: an import does not replace the fields of the embedded file', async ({ page }, info) => {
  await page.goto(page_('fixture-fields.html'));
  const other = info.outputPath('other.json');
  fs.writeFileSync(other, JSON.stringify({ exclude: ['other/**'], views: [{ id: 'other', name: 'Other', groups: [], assign: {} }] }));
  await page.locator('#viewFile').setInputFiles(other);
  await expect(page.locator('#viewSel')).toHaveValue('other');
  const out = await exported(page);
  expect(out.exclude).toEqual(source().exclude);
  expect(out.views.map(v => v.id)).toEqual(['layers', 'other']);
});

test('FR-026: views drawn in the browser are exported with no other field', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  await page.locator('#addGroup').click();
  expect(Object.keys(await exported(page))).toEqual(['views']);
});

// Imports `content` as a file.
async function importFile(page, info, content) {
  const f = info.outputPath('import.json');
  fs.writeFileSync(f, JSON.stringify(content));
  await page.locator('#viewFile').setInputFiles(f);
}

test('FR-026: a second import replaces the fields of the first, so a removed exclude does not come back', async ({ page }, info) => {
  await page.goto(page_('fixture-bare.html'));
  await page.locator('#viewFile').setInputFiles(file);
  await expect(page.locator('#viewSel')).toHaveValue('layers');
  const { current, exclude, 'x-owner': owner, ...edited } = source();
  edited.views[0].id = 'edited';
  await importFile(page, info, edited);
  await expect(page.locator('#viewSel')).toHaveValue('edited');
  const { views, ...fields } = await exported(page);
  const { views: _, ...want } = edited;
  expect(fields).toEqual(want);
});

test('FR-026: the fields of an imported file go with its last view', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  page.on('dialog', d => d.accept());
  await page.locator('#viewFile').setInputFiles(file);
  await expect(page.locator('#viewSel')).toHaveValue('layers');
  await page.locator('#viewMenu summary').click();
  await page.locator('#viewMenu button[data-m="delete"]').click();
  await page.locator('#addGroup').click();
  expect(Object.keys(await exported(page))).toEqual(['views']);
});

test('FR-026: an import with an unknown version is rejected with a message', async ({ page }, info) => {
  await page.goto(page_('fixture-bare.html'));
  const [dialog] = await Promise.all([
    page.waitForEvent('dialog').then(async d => { const m = d.message(); await d.accept(); return m; }),
    importFile(page, info, { ...source(), version: 2 })]);
  expect(dialog).toContain('version 2 is not supported');
  await expect(page.locator('#viewSel option')).toHaveCount(1);
});

test('FR-026: importing a bare list of views drops the fields of the file imported before', async ({ page }, info) => {
  await page.goto(page_('fixture-bare.html'));
  await page.locator('#viewFile').setInputFiles(file);
  await expect(page.locator('#viewSel')).toHaveValue('layers');
  await importFile(page, info, [{ id: 'list', name: 'List', groups: [], assign: {} }]);
  await expect(page.locator('#viewSel')).toHaveValue('list');
  expect(Object.keys(await exported(page))).toEqual(['views']);
});

test('FR-026: the fields of an imported file without views are still there after a reload', async ({ page }, info) => {
  await page.goto(page_('fixture-bare.html'));
  await page.locator('#viewFile').setInputFiles(file);
  await expect(page.locator('#viewSel')).toHaveValue('layers');
  await importFile(page, info, { exclude: ['other/**'], views: [] });
  await expect(page.locator('#viewFile')).toHaveValue('');   // the import is done
  const want = { exclude: ['other/**'], views: source().views };
  expect(await exported(page)).toEqual(want);
  await page.reload();
  expect(await exported(page)).toEqual(want);
});
