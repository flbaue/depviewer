// The focus Rules or Cycles (spec/wiki/functional-requirements/FR-140-switch-the-viewer-between-rules-and-cycles.md).
const { test, expect } = require('@playwright/test');
const { byName, page_, row, openPhysical, arcList, clickArc } = require('./helpers');

const seg = (page, name) => page.locator('#focus button', { hasText: name });
const red = async page => (await arcList(page)).filter(a => ['cyc', 'viol'].includes(a.cls)).map(a => a.from + ' > ' + a.to).sort();
const UP = ['OrderService.java > Order.java', 'OrderService.java > OrderRepository.java', 'OrderService.java > Status.java'];
const note = (page, name) => row(page, name).locator('.note');

test('FR-140: a view with rules opens in Rules, and the active depth and focus look the same', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  await expect(seg(page, 'Rules')).toHaveAttribute('aria-pressed', 'true');
  const look = sel => page.locator(sel).evaluate(e => { const s = getComputedStyle(e); return [s.backgroundColor, s.color]; });
  expect(await look('#focus [aria-pressed=true]')).toEqual(await look('#levels [aria-pressed=true]'));
  // A cycle has a grey text on its rows and no bar.
  for (const name of ['Domain', 'Service']) {
    await expect(note(page, name).filter({ hasText: 'in a cycle' })).toHaveCount(1);
    expect(await row(page, name).evaluate(e => getComputedStyle(e, '::before').content)).toBe('none');
  }
  await expect(page.locator('#caps')).toContainText('broken rule');
});

test('FR-140: in the focus Cycles the upward arcs of a cycle are red and labelled, and broken rules get no mark', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  await page.click('#showMenu > summary');
  await page.click('#sort button[data-v=alpha]');
  await page.keyboard.press('Escape');
  await seg(page, 'Cycles').click();
  await expect(page.locator('#sort [aria-pressed=true]')).toHaveText('Levelize'); // the order it starts with
  const names = await page.locator('#rows .row .nm').allTextContents();
  expect(names.indexOf('Domain')).toBeLessThan(names.indexOf('Service'));
  expect(await red(page)).toEqual(UP);
  expect((await arcList(page)).find(a => a.from === 'Order.java' && a.to === 'PriceCalculator.java').cls).toBe('down');
  await expect(page.locator('#labels .lab')).toHaveText(['Cycle', 'Cycle', 'Cycle']);
  await expect(page.locator('#rows .note')).toHaveCount(0);
  await clickArc(page, 'Order.java', 'PriceCalculator.java');
  await expect(page.locator('#pbody .viol')).toHaveCount(0);
});

test('FR-140: the panel lists the cycles, and selecting one shows only its arcs by direction', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  await seg(page, 'Cycles').click();
  const entry = page.locator('#pbody li[data-cyc]');
  await expect(entry).toHaveCount(1);
  await expect(entry).toContainText('Domain');
  await expect(entry).toContainText('Service');
  await expect(entry).toContainText('3 arcs up, 1 down');
  await entry.locator('button').click();
  expect((await arcList(page)).map(a => a.from + ' > ' + a.to).sort()).toEqual(['Order.java > PriceCalculator.java', ...UP]);
  await expect(page.locator('#hiddenArcs')).toHaveText('27 arcs are hidden.');
  await expect(page.locator('#pbody h3')).toHaveText(['Up (3)', 'Down (1)']);
  await expect(page.locator('#pbody details')).toHaveCount(4);
  // It stays selected at another depth, and Esc leads back to its entry.
  await page.click('#levels button[data-v="0"]');
  expect((await arcList(page)).map(a => a.from + ' > ' + a.to).sort()).toEqual(['Domain > Service', 'Service > Domain']);
  await page.locator('#pbody [data-nav]').focus();
  await page.keyboard.press('Escape');
  await expect(entry.locator('button')).toBeFocused();
});

const node = (n, k, p, more) => ({ n, k, ...(p == null ? {} : { p }), ...more });
// The page reads the file after the event, so this waits until it shows.
const loadModel = async (page, title, nodes, pairs) => {
  await page.setInputFiles('#file', { name: title + '.json', mimeType: 'application/json',
    buffer: Buffer.from(JSON.stringify({ title, edgeKinds: ['uses'], nodes, edges: pairs.map(([f, t]) => [f, t, 0, 1, [1]]) })) });
  await expect(page.locator('#rows .row').first()).toBeVisible();
};

test('FR-140: a cycle closed away is opened, so its arcs show', async ({ page }) => {
  const nodes = [node('m1', 'module'), node('a', 'package', 0, { q: 'a' }), node('A.java', 'file', 1, { path: 'm1/a/A.java' }), node('b', 'package', 0, { q: 'b' }), node('B.java', 'file', 3, { path: 'm1/b/B.java' }), node('m2', 'module'), node('C.java', 'file', 5, { path: 'm2/C.java' })];
  await page.goto(page_('viewer.html') + '?level=0');
  await loadModel(page, 'closed', nodes, [[2, 4], [4, 2]]);
  await row(page, 'm1').locator('.tog').click();
  expect(await arcList(page)).toEqual([]);
  await expect(page.locator('#pbody li[data-cyc]')).toContainText('1 arc up, 1 down');
  await page.locator('#pbody li[data-cyc] button').click();
  expect((await arcList(page)).map(a => a.cls).sort()).toEqual(['cyc', 'down']);
});

test('FR-140: an arc that holds more than the references of the cycle still belongs to it', async ({ page }) => {
  // One.java and Two.java are in no group, in two modules. Only Two.java is in a cycle with the group.
  const nodes = [node('m1', 'module'), node('One.java', 'file', 0, { path: 'm1/One.java' }), node('m2', 'module'), node('Two.java', 'file', 2, { path: 'm2/Two.java' }), node('G.java', 'file', 2, { path: 'm2/G.java' })];
  await page.goto(page_('viewer.html') + '?level=0');
  await page.evaluate(() => localStorage.setItem('depviewer:views:mix', JSON.stringify({ current: 'v', views: [{ id: 'v', name: 'V', groups: [{ id: 'g', name: 'G', color: '#d62828' }], assign: { 'F:m2:m2/G.java': 'g' } }] })));
  await loadModel(page, 'mix', nodes, [[1, 4], [3, 4], [4, 3]]);
  const arcs = await arcList(page);
  expect(arcs).toHaveLength(2);
  await expect(page.locator('#pbody li[data-cyc]')).toContainText('1 arc up, 1 down');
  await page.locator('#pbody li[data-cyc] button').click();
  expect(await arcList(page)).toHaveLength(2);
});
test('FR-140: without rules there is no switch, and cycles are red', async ({ page }) => {
  await openPhysical(page, 'fixture.html');
  await expect(page.locator('#focus')).toBeHidden();
  expect(await red(page)).toEqual(UP);
  await page.goto(page_('fixture-arch.html'));
  await page.selectOption('#viewSel', { label: 'Layers' });
  await seg(page, 'Cycles').click();
  await page.selectOption('#viewSel', '');
  await expect(page.locator('#focus')).toBeHidden();
  await page.selectOption('#viewSel', { label: 'Layers' });
  await expect(seg(page, 'Rules')).toHaveAttribute('aria-pressed', 'true');
});

test('FR-140: the panel ends with how complete the scan is per language', async ({ page }, info) => {
  for (const [url, kotlin] of [[page_('fixture-arch.html'), 'incomplete, 2 errors'], [byName('fixture-arch.html', info), 'approximate, read by name']]) {
    await page.goto(url);
    for (const name of ['Rules', 'Cycles']) {
      await seg(page, name).click();
      const last = page.locator('#pbody > :last-child');
      await expect(last).toContainText('Java: incomplete, 5 errors');
      await expect(last).toContainText('Kotlin: ' + kotlin);
    }
  }
});

test('FR-140: at 390 pixels a caption names what is red, and the switch is 44 pixels high', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(page_('fixture-arch.html'));
  await expect(page.locator('#caps')).toContainText('Broken rule');
  expect((await seg(page, 'Cycles').boundingBox()).height).toBeGreaterThanOrEqual(44);
  await seg(page, 'Cycles').click();
  await expect(page.locator('#caps')).toContainText('Cycle');
  await expect(page.locator('#caps')).not.toContainText('Broken rule');
});

test('FR-140: an arc that breaks a rule is never labelled "Cycle"', async ({ page }) => {
  await page.goto(page_('fixture-forbid.html'));
  await expect(seg(page, 'Rules')).toHaveAttribute('aria-pressed', 'true');
  expect((await red(page)).length).toBeGreaterThan(0);
  await expect(page.locator('#labels .lab', { hasText: 'Cycle' })).toHaveCount(0);
});
