// Opening models and view files in the viewer. Each test title names the requirement it checks.
// build/fixture.html and build/fixture.json: test/fixture. build/fixture-ts.html: test/fixture-ts.
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const { page_, row, openPhysical, tree } = require('./helpers');

const build = process.env.DEPVIEWER_BUILD || path.resolve(__dirname, '../../build');

// Drops a file on the page as the browser does for a file dragged from the desktop.
async function dropFile(page, name, text) {
  await page.evaluate(([name, text]) => {
    const dt = new DataTransfer();
    dt.items.add(new File([text], name, { type: 'application/json' }));
    window.dispatchEvent(new DragEvent('dragover', { dataTransfer: dt, bubbles: true, cancelable: true }));
    window.dispatchEvent(new DragEvent('drop', { dataTransfer: dt, bubbles: true, cancelable: true }));
  }, [name, text]);
}

test('FR-020: deps.json dropped on a viewer written by another scan shows the same tree as the HTML of the same scan', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=4');
  const want = await tree(page);
  const rows = await page.evaluate(() => document.body.dataset.rows);
  expect(want.some(n => n.startsWith('total()@')), 'members shown').toBe(true);

  await page.goto(page_('fixture-ts.html') + '?level=4');
  expect(await tree(page)).not.toEqual(want);
  await dropFile(page, 'deps.json', fs.readFileSync(path.join(build, 'fixture.json'), 'utf8'));
  await expect(row(page, 'total()')).toHaveCount(1);
  expect(await tree(page)).toEqual(want);
  expect(await page.evaluate(() => document.body.dataset.rows)).toBe(rows);
});

test('FR-020: Open… loads a deps.json into a viewer written by another scan', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  const want = await tree(page);

  await page.goto(page_('fixture-ts.html') + '?level=2');
  await page.setInputFiles('#file', path.join(build, 'fixture.json'));
  await expect(row(page, 'Order.java')).toHaveCount(1);
  expect(await tree(page)).toEqual(want);
});

test('FR-022: a hand-edited view file with a parent loop loads, and both groups become top-level groups', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=1');
  const views = { version: 1, views: [{ id: 'loop', name: 'Loop', groups: [
    { id: 'a', name: 'Alpha', color: '#3366cc', parent: 'b' },
    { id: 'b', name: 'Beta', color: '#cc6633', parent: 'a' },
  ], assign: { 'P:fixture:com.example.app': 'a', 'P:fixture:com.example.infra': 'b' } }] };
  await page.click('#viewMenu summary');
  await page.setInputFiles('#viewFile', { name: 'loop.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(views)) });
  await expect(page.locator('#viewSel')).toHaveValue('loop');
  await expect(row(page, 'Alpha')).toHaveClass(/\bd0\b/);
  await expect(row(page, 'Beta')).toHaveClass(/\bd0\b/);
  const names = (await tree(page)).map(n => n.split('@')[0]);
  expect(names.indexOf('com.example.app')).toBeGreaterThan(names.indexOf('Alpha'));
  expect(names.indexOf('com.example.infra')).toBeGreaterThan(names.indexOf('Beta'));
});
