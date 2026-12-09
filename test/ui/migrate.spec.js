// Saved views follow the renamed Android module of a Flutter app (FR-107). build/fixture-flutter.html:
// test/fixture-flutter (title flutter); fixture-flutter-app.html: the app beside a module named app;
// fixture-flutter-two.html: two Flutter apps.
const { test, expect } = require('@playwright/test');
const { page_, row, tree } = require('./helpers');

const view = assign => ({ views: [{ id: 'native', name: 'Native', groups: [
  { id: 'g', name: 'Old app code', color: '#cc3333' }, { id: 'h', name: 'New app code', color: '#3366cc' },
], assign }], current: 'native' });

// Stores a view as an earlier visit did, then opens the page with it.
async function openStored(page, file, title, v, query = '') {
  await page.goto(page_(file) + query);
  await page.evaluate(([k, v]) => localStorage.setItem(k, JSON.stringify(v)), ['depviewer:views:' + title, v]);
  await page.reload();
  await expect(page.locator('#viewSel')).toHaveValue('native');
}

// The group a row sits in: the group row among its ancestors, or null.
async function groupOf(page, name) {
  const t = await tree(page);
  const i = t.findIndex(x => x.split('@')[0] === name);
  expect(i, name + ' shown').toBeGreaterThanOrEqual(0);
  let depth = +t[i].split('@')[1];
  for (let j = i - 1; j >= 0 && depth > 0; j--) {   // up through the ancestors
    const [n, dj] = t[j].split('@');
    if (+dj >= depth) continue;
    if (/app code$/.test(n)) return n;
    depth = +dj;
  }
  return null;
}

test('FR-107: a view saved with the keys of the module app shows them on android (my_app)', async ({ page }) => {
  await openStored(page, 'fixture-flutter.html', 'flutter', view({ 'R:app': 'g' }));
  expect(await groupOf(page, 'android (my_app)')).toBe('Old app code');
  expect(await groupOf(page, 'android/lib (my_app)')).toBe(null);
  // A package key moves too: the package is in the group, its module only as the way to it.
  await openStored(page, 'fixture-flutter.html', 'flutter', view({ 'P:app:com.example.my_app': 'h' }), '?level=2');
  expect(await groupOf(page, 'com.example.my_app')).toBe('New app code');
});

test('FR-107: with a module app, or two android (…) modules, the keys of app stay on app', async ({ page }) => {
  await openStored(page, 'fixture-flutter-app.html', 'flutter-app', view({ 'R:app': 'g' }));
  expect(await groupOf(page, 'app')).toBe('Old app code');
  expect(await groupOf(page, 'android (my_app)')).toBe(null);
  await openStored(page, 'fixture-flutter-two.html', 'flutter-two', view({ 'R:app': 'g' }));
  expect(await groupOf(page, 'android (my_app)')).toBe(null);
  expect(await groupOf(page, 'android (other_app)')).toBe(null);
});

test('FR-107: an imported views file is migrated, and an assignment of the new key wins', async ({ page }) => {
  await page.goto(page_('fixture-flutter.html'));
  await page.click('#viewMenu summary');
  const v = view({ 'R:app': 'g', 'R:android (my_app)': 'h' });
  await page.setInputFiles('#viewFile', { name: 'views.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(v)) });
  await expect(page.locator('#viewSel')).toHaveValue('native');
  expect(await groupOf(page, 'android (my_app)')).toBe('New app code');
  await page.click('#viewMenu summary');
  const w = view({ 'R:app': 'g' }); w.views[0].id = 'other';
  await page.setInputFiles('#viewFile', { name: 'views.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(w)) });
  await expect(page.locator('#viewSel')).toHaveValue('other');
  expect(await groupOf(page, 'android (my_app)')).toBe('Old app code');
});
