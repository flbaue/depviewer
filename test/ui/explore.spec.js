// Exploring the dependency structure. Each test title names the requirement it checks.
// build/fixture.html: test/fixture with the "Layers" view. build/fixture-ts.html: test/fixture-ts.
const { test, expect } = require('@playwright/test');
const { page_, row, openPhysical, arcList, clickArc, tree, iconText } = require('./helpers');

test('FR-014: a collapsed package carries the dependencies of its classes in one arc', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=1');
  // domain has a subpackage, so Packages shows its files; Order.java depends on service.
  const before = (await arcList(page)).filter(a => a.to === 'service' && /\.java$/.test(a.from));
  expect(before.map(a => a.from)).toEqual(['Order.java']);

  await row(page, 'domain').locator('.tog').click();
  await expect(row(page, 'Order.java')).toHaveCount(0);
  const arcs = await arcList(page);
  const rolled = arcs.filter(a => a.from === 'domain' && a.to === 'service');
  expect(rolled).toHaveLength(1);
  expect(rolled[0].count).toBe(before.reduce((s, a) => s + a.count, 0));
  expect(arcs.filter(a => a.to === 'service' && /\.java$/.test(a.from))).toHaveLength(0);
});

test('FR-015: the packages of the domain/service cycle share one level', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=1');
  const names = await tree(page);
  const d = names.indexOf('domain@2'), s = names.indexOf('service@2');
  expect(d).toBeGreaterThanOrEqual(0);
  expect(s).toBeGreaterThan(d);
  // A separator line starts a new level: none on the rows from domain's sibling after it up to service.
  const seps = await page.evaluate(() => [...document.querySelectorAll('#rows .row.d2')]
    .sort((a, b) => a.dataset.r - b.dataset.r).map(r => [r.querySelector('.nm').textContent, r.classList.contains('sep')]));
  const di = seps.findIndex(([n]) => n === 'domain'), si = seps.findIndex(([n]) => n === 'service');
  expect(si, 'service follows domain directly').toBe(di + 1);
  expect(seps[si][1], 'separator between domain and service').toBe(false);
});

test('FR-016: the domain/service cycle shows red arcs and red bars on both packages', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=1');
  await row(page, 'domain').locator('.tog').click();
  await expect(row(page, 'domain')).toHaveClass(/\bcyc\b/);
  await expect(row(page, 'service')).toHaveClass(/\bcyc\b/);
  await expect(row(page, 'app')).not.toHaveClass(/\bcyc\b/);
  const arcs = (await arcList(page)).filter(a => [a.from, a.to].sort().join() === 'domain,service');
  expect(arcs.find(a => a.from === 'service' && a.to === 'domain').cls).toBe('cyc');
  expect(arcs.find(a => a.from === 'domain' && a.to === 'service').cls).toBe('down');
  // Red is the colour of --cyc, which is distinct from the blue of other upward arcs (--up).
  const [cyc, up] = await page.evaluate(() => ['--cyc', '--up'].map(v => {
    const e = document.body.appendChild(document.createElement('i')); e.style.color = `var(${v})`;
    const c = getComputedStyle(e).color; e.remove(); return c;
  }));
  expect(cyc).not.toBe(up);
  expect(await page.locator('#arcs path.arc.cyc').first().evaluate(e => getComputedStyle(e).stroke)).toBe(cyc);
  for (const name of ['domain', 'service']) expect(await row(page, name).evaluate(e => getComputedStyle(e, '::before').backgroundColor)).toBe(cyc);
});

test('FR-017: clicking the arc from Order to PriceCalculator lists the call at Order.java:25', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=3');
  await clickArc(page, 'Order', 'PriceCalculator');
  const ref = page.locator('#pbody li', { hasText: 'gross(double)' });
  await expect(ref).toHaveCount(1);
  await expect(ref.locator('.kind')).toHaveText('call');
  await expect(ref).toContainText('Order.total() → PriceCalculator.gross(double)');
  await expect(ref.locator('.where')).toContainText('Order.java:25');
  // Clicking the reference jumps to its element.
  await ref.click();
  await expect(page.locator('#pbody h2')).toContainText('total()');
});

test('FR-018: Find expands the tree to the first match and scrolls to it', async ({ page }) => {
  // A tree area of a few rows, so the match starts below the visible part and Find must scroll to it.
  await page.setViewportSize({ width: 1400, height: 260 });
  await openPhysical(page, 'fixture.html', '?level=1');
  await expect(row(page, 'InMemoryOrderRepository.java')).toHaveCount(0);
  await page.evaluate(() => { const v = document.getElementById('view'); v.scrollTop = v.scrollHeight; });
  await expect(row(page, 'infra')).not.toBeInViewport();
  await page.fill('#find', 'Repository');
  await page.press('#find', 'Enter');
  const hit = row(page, 'InMemoryOrderRepository.java');
  await expect(hit).toHaveClass(/\bsel\b/);
  await expect(hit).toBeInViewport();
  // Shift+Enter goes back from the next match to this one.
  await page.press('#find', 'Enter');
  await expect(hit).not.toHaveClass(/\bsel\b/);
  await page.press('#find', 'Shift+Enter');
  await expect(hit).toHaveClass(/\bsel\b/);
  // Esc in the field clears the selection.
  await page.press('#find', 'Escape');
  await expect(page.locator('#rows .row.sel')).toHaveCount(0);
  await expect(page.locator('#pbody h2')).toHaveText('Overview');
  // So does Esc outside the field.
  await page.fill('#find', 'Repository');
  await page.press('#find', 'Enter');
  await expect(hit).toHaveClass(/\bsel\b/);
  await page.locator('#find').blur();
  await page.keyboard.press('Escape');
  await expect(page.locator('#rows .row.sel')).toHaveCount(0);
});

test('FR-019: turning Tests off removes the rows of src/test/ and their arcs', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  const without = await page.evaluate(() => document.body.dataset.arcs);
  await page.click('#showMenu > summary');
  await page.check('#optTests');
  await expect(row(page, 'OrderTest.java')).toHaveCount(1);
  const withTests = (await arcList(page)).filter(a => a.from === 'OrderTest.java' || a.to === 'OrderTest.java').length;
  expect(withTests).toBeGreaterThan(0);
  const arcs = +await page.evaluate(() => document.body.dataset.arcs);

  await page.uncheck('#optTests');
  await expect(page.locator('#rows .nm.test')).toHaveCount(0);
  await expect(row(page, 'OrderTest.java')).toHaveCount(0);
  await expect(row(page, 'FormatTest.kt')).toHaveCount(0);
  expect(+without).toBeLessThan(arcs);
  expect(await page.evaluate(() => document.body.dataset.arcs)).toBe(without);
});

test('FR-068: file rows show their language, and folder packages join with a slash', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  expect(await iconText(page, 'Channel.kt')).toBe('K');
  expect(await iconText(page, 'Order.java')).toBe('J');

  await page.goto(page_('fixture-ts.html') + '?level=2');
  const ts = (await tree(page)).map(n => n.split('@')[0]).find(n => /\.tsx?$/.test(n));
  expect(ts, 'a TypeScript file row').toBeTruthy();
  expect(await iconText(page, ts)).toBe('TS');

  await page.goto(page_('fixture-ts.html') + '?level=1');
  await expect(row(page, 'features/payments')).toHaveCount(1);
});
