// What Export views of edit mode writes back, and what an import takes. Each test title names the requirement it checks.
// build/views/fields.json: test/fixture-architecture.json with $schema, exclude and fields depviewer does not know.
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const { endAll } = require('./editing');
const { open, text, exported } = require('./drafts');

test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);

const build = process.env.DEPVIEWER_BUILD || path.resolve(__dirname, '../../build');
const file = path.join(build, 'views/fields.json');
const source = () => JSON.parse(fs.readFileSync(file, 'utf8'));

test('FR-026: Export views writes an unchanged architecture file back with every field, in the same order', async ({ page }, info) => {
  await open(page, info, { rules: file });
  expect(JSON.stringify(await exported(page))).toBe(JSON.stringify(source()));
});

test('FR-026: Export views writes the first view of the file, not the one selected now', async ({ page }, info) => {
  await open(page, info, { rules: file });
  await page.locator('#viewSel').selectOption('');
  expect(await exported(page)).toEqual(source());
});

test('FR-026: Export views leaves out "current" when its view was deleted', async ({ page }, info) => {
  await open(page, info, { rules: file });
  page.on('dialog', d => d.accept());
  await page.locator('#viewMenu summary').click();
  await page.locator('#viewMenu button[data-m="delete"]').click();
  const { current, ...rest } = source();
  expect(await exported(page)).toEqual({ ...rest, views: [] });
});

test('FR-026: an imported architecture file keeps its fields on export, also after a reload', async ({ page }, info) => {
  await open(page, info, {});
  await page.locator('#viewFile').setInputFiles(file);
  await expect(page.locator('#viewSel')).toHaveValue('layers');
  const want = source();
  expect(await exported(page)).toEqual(want);
  await page.reload();
  expect(await exported(page)).toEqual(want);
});

test('FR-026: an import does not replace the fields of the embedded file', async ({ page }, info) => {
  await open(page, info, { rules: file });
  const other = info.outputPath('other.json');
  fs.writeFileSync(other, JSON.stringify({ exclude: ['other/**'], views: [{ id: 'other', name: 'Other', groups: [], assign: {} }] }));
  await page.locator('#viewFile').setInputFiles(other);
  await expect(page.locator('#viewSel')).toHaveValue('other');
  const out = await exported(page);
  expect(out.exclude).toEqual(source().exclude);
  expect(out.views.map(v => v.id)).toEqual(['layers', 'other']);
});

test('FR-026: views drawn without a file are exported as an architecture file', async ({ page }, info) => {
  await open(page, info, {});
  await page.locator('#addGroup').click();
  expect(Object.keys(await exported(page))).toEqual(['version', 'views', 'current']);
});

// Imports `content` as a file.
async function importFile(page, info, content) {
  const f = info.outputPath('import.json');
  fs.writeFileSync(f, JSON.stringify(content));
  await page.locator('#viewFile').setInputFiles(f);
}

test('FR-026: an import with an unknown version is rejected with a message', async ({ page }, info) => {
  await open(page, info, {});
  const [dialog] = await Promise.all([
    page.waitForEvent('dialog').then(async d => { const m = d.message(); await d.accept(); return m; }),
    importFile(page, info, { ...source(), version: 2 })]);
  expect(dialog).toContain('version 2 is not supported');
  await expect(page.locator('#viewSel option')).toHaveCount(1);
});

test('FR-026: importing a second file keeps the views of the first, also after a reload', async ({ page }, info) => {
  const view = id => ({ version: 1, current: 'gone', views: [{ id, name: id, groups: [], assign: {} }] });
  const ids = () => page.locator('#viewSel option').evaluateAll(l => l.map(o => o.value));
  await open(page, info, {});
  for (const id of ['mine', 'other']) {
    await importFile(page, info, view(id));
    await expect(page.locator('#viewSel')).toHaveValue(id);
  }
  expect(await ids()).toEqual(['', 'mine', 'other']);
  await expect(text(page)).toContainText('Not saved.');
  await page.reload();
  await expect.poll(ids).toEqual(['', 'mine', 'other']);
});
