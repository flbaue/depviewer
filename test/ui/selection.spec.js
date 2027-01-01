// Hovering and selecting (spec/wiki/functional-requirements/FR-135-isolate-the-arcs-of-a-selection.md).
const { test, expect } = require('@playwright/test');
const { page_, row, arcList, clickArc, openPhysical } = require('./helpers');
const { endAll } = require('./editing');
const { VIEWS, open } = require('./drafts');

test.afterEach(endAll);

const pick = (page, name) => row(page, name).locator('.nm').click();
const heading = page => page.locator('#pbody h2').first();
const depth = (page, name) => page.locator('#levels').getByRole('button', { name, exact: true }).click();
const arcs = page => page.locator('#arcs path.hit').count();
const hidden = page => page.locator('#hiddenArcs');
const overview = page => page.locator('#pbody').getByRole('button', { name: 'Overview' });
const width = (page, i) => page.locator(`#arcs path.arc[data-a="${i}"]`).evaluate(e => parseFloat(getComputedStyle(e).strokeWidth));
const inView = (page, name) => row(page, name).evaluate(e => {
  const r = e.getBoundingClientRect(), v = document.querySelector('#view').getBoundingClientRect(), pins = document.querySelectorAll('#pins .pin').length * 24;
  return r.top >= v.top + pins - 1 && r.bottom <= v.bottom + 1;
});

test('FR-135: selecting a row hides the arcs that do not belong to it, and the panel says how many', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  expect(await arcs(page)).toBe(31);
  await pick(page, 'Order.java');
  await expect(hidden(page)).toHaveText('21 arcs are hidden.');
  const list = await arcList(page);
  expect(list).toHaveLength(10);
  expect(list.every(a => [a.from, a.to].includes('Order.java'))).toBe(true);
  await overview(page).click();
  expect(await arcs(page)).toBe(31);
  await expect(heading(page)).toHaveText('Overview');
  await expect(heading(page)).toBeFocused();
});

test('FR-135: to an open group belong the arcs that enter or leave it, and it lists the other groups with their rows', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await pick(page, 'Domain');
  await expect(hidden(page)).toHaveText('19 arcs are hidden.');
  const list = await arcList(page), inner = ['OrderPlaced.java', 'OrderRepository.java', 'Order.java', 'Status.java'];
  expect(list).toHaveLength(12);
  expect(list.every(a => inner.includes(a.from) !== inner.includes(a.to))).toBe(true);
  const out = page.locator('#pbody .deps').first();
  const service = out.locator('> details', { has: page.locator('> summary .nm', { hasText: /^Service$/ }) });
  await expect(service).toHaveCount(1);
  await service.locator('> summary').click();
  await service.locator('details > summary', { hasText: 'PriceCalculator.java' }).click();
  await expect(service.locator('li', { hasText: 'gross(double)' })).toContainText('Order.java:25');
});

test('FR-135: a selected row survives a change of depth, and the nearest visible parent stands in', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await pick(page, 'Order.java');
  for (const [d, name] of [['Types', 'Order.java'], ['Packages', 'com.example.domain'], ['Files', 'Order.java']]) {
    await depth(page, d);
    await expect(heading(page), d).toHaveText(name);
    await expect(page.locator('#rows .row.sel .nm')).toHaveText(name);
  }
  // Also when the user closes the row it is in.
  await row(page, 'com.example.domain').locator('.tog').click();
  await expect(heading(page)).toHaveText('com.example.domain');
});

test('FR-135: a selected arc survives a change of depth, and the overview stands in while both ends are in one row', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await clickArc(page, 'Order.java', 'PriceCalculator.java');
  const ends = async () => (await arcList(page)).map(a => a.from + ' → ' + a.to);
  expect(await ends()).toEqual(['Order.java → PriceCalculator.java']);
  await depth(page, 'Members');
  expect(await ends()).toEqual(['total() → gross(double)']);
  await depth(page, 'Packages');
  expect(await ends()).toEqual(['com.example.domain → com.example.service']);
  for (const g of ['Core']) await row(page, g).locator('.tog').click();
  await expect(heading(page)).toHaveText('Overview');
  expect((await ends()).length).toBeGreaterThan(1);
  await depth(page, 'Files');
  expect(await ends()).toEqual(['Order.java → PriceCalculator.java']);
});

test('FR-135: Esc and Overview show all arcs again from everywhere, and Esc first closes an open menu', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  for (const focus of ['#rows', '#find', '#viewSel', '#showMenu > summary', '#pbody button']) {
    await pick(page, 'Order.java');
    await expect(hidden(page)).toBeVisible();
    await page.locator(focus).first().focus();
    await page.keyboard.press('Escape');
    await expect(hidden(page), focus).toHaveCount(0);
    expect(await arcs(page)).toBe(31);
  }
  await pick(page, 'Order.java');
  await page.click('#showMenu > summary');
  await page.keyboard.press('Escape');
  expect(await arcs(page)).toBe(10);
  await page.keyboard.press('Escape');
  expect(await arcs(page)).toBe(31);
});

test('FR-135: a reference opens both ends and selects the arc between them, and the list and the focus stay', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await pick(page, 'Order.java');
  await page.locator('#pbody details > summary', { hasText: 'PriceCalculator.java' }).click();
  const ref = page.locator('#pbody li', { hasText: 'gross(double)' }).locator('button');
  await ref.focus();
  await page.keyboard.press('Enter');
  await expect(row(page, 'total()')).toHaveCount(1);
  await expect(row(page, 'gross(double)')).toHaveCount(1);
  expect((await arcList(page)).map(a => a.from + ' → ' + a.to)).toEqual(['total() → gross(double)']);
  await expect(heading(page)).toHaveText('Order.java');
  await expect(ref).toBeFocused();
  await expect(ref).toHaveAttribute('aria-current', 'true');
  await expect(page.locator('#live')).toHaveText(/total\(\) depends on gross\(double\)/);
  // The next entry of the same list moves the mark.
  await page.locator('#pbody li button.ref:not([aria-current]):visible').first().click();
  await expect(page.locator('#pbody [aria-current=true]')).toHaveCount(1);
  await expect(ref).not.toHaveAttribute('aria-current', 'true');
  await page.keyboard.press('Escape');
  await expect(heading(page)).toHaveText('Overview');
});

test('FR-135: selecting an arc scrolls to both ends, or to its start with a button to the other end', async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 1000 });
  await page.goto(page_('fixture.html') + '?level=4');
  await clickArc(page, 'total()', 'gross(double)');
  const button = page.locator('#otherEnd');
  expect([await inView(page, 'total()'), await inView(page, 'gross(double)')]).toEqual([true, true]);
  await expect(button).toBeHidden();
  await page.setViewportSize({ width: 1400, height: 330 });
  await page.keyboard.press('Escape');
  await clickArc(page, 'total()', 'gross(double)');
  expect(await inView(page, 'total()')).toBe(true);
  await expect(button).toBeVisible();
  await expect(button).toContainText('gross(double)');
  await button.click();
  await expect.poll(() => inView(page, 'gross(double)')).toBe(true);
  await expect(button).toContainText('total()');
  await page.keyboard.press('Escape');
  await expect(button).toBeHidden();
});

test('FR-135: hovering thickens the arcs of a row and fades the others but not the red ones, and tints only that row', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  const list = await arcList(page), own = list.find(a => a.from === 'Main.java' && a.cls === 'down');
  const far = list.find(a => a.from !== 'Main.java' && a.to !== 'Main.java' && a.cls === 'down'), red = list.find(a => a.cls === 'cyc');
  const colour = i => page.locator(`#arcs path.arc[data-a="${i}"]`).evaluate(e => getComputedStyle(e).stroke);
  const before = { own: await width(page, own.i), far: await colour(far.i), red: await colour(red.i) };
  await row(page, 'Main.java').locator('.nm').hover();
  expect(await width(page, own.i)).toBeGreaterThan(before.own + 0.5);
  expect(await colour(far.i)).not.toBe(before.far);
  expect(await colour(red.i)).toBe(before.red);
  expect(await arcs(page)).toBe(31); // hovering hides nothing
  const plain = await row(page, 'InMemoryOrderRepository.java').evaluate(e => getComputedStyle(e).backgroundColor);
  expect(await row(page, 'Order.java').evaluate(e => getComputedStyle(e).backgroundColor)).toBe(plain);
  expect(await row(page, 'Main.java').evaluate(e => getComputedStyle(e).backgroundColor)).not.toBe(plain);
  // An open row: arcs that enter or leave it, not those inside it.
  await row(page, 'Domain').locator('.nm').hover();
  expect(await page.locator('#arcs path.arc.on').count()).toBe(12);
});

for (const colorScheme of ['light', 'dark']) {
  test.describe(colorScheme, () => {
    test.use({ colorScheme });
    test(`QR-008: while a row is hovered, every other arc keeps 3:1 to each row colour it crosses in ${colorScheme}`, async ({ page }) => {
      await page.goto(page_('fixture.html') + '?level=3');
      await row(page, 'Order.java').first().locator('.nm').hover();
      const low = await page.evaluate(() => {
        const c = document.createElement('canvas').getContext('2d', { willReadFrequently: true });
        const rgb = s => { c.clearRect(0, 0, 1, 1); c.fillStyle = s; c.fillRect(0, 0, 1, 1); return [...c.getImageData(0, 0, 1, 1).data]; };
        const lum = s => rgb(s).slice(0, 3).map(x => x / 255).map(x => x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4).reduce((a, x, i) => a + x * [0.2126, 0.7152, 0.0722][i], 0);
        const page_ = getComputedStyle(document.body).backgroundColor;
        const rows = new Set([...document.querySelectorAll('#rows .row')].map(r => getComputedStyle(r).backgroundColor).map(b => /, 0\)$|transparent/.test(b) ? page_ : b));
        const strokes = new Set([...document.querySelectorAll('#arcs path.arc:not(.on)')].map(p => { const s = getComputedStyle(p); if (s.opacity !== '1') throw new Error('opacity ' + s.opacity); return s.stroke; }));
        const bad = [];
        for (const s of strokes) for (const b of rows) { const [x, y] = [lum(s), lum(b)].sort((p, q) => q - p); if ((x + 0.05) / (y + 0.05) < 3) bad.push([s, b, (x + 0.05) / (y + 0.05)]); }
        return { bad, n: strokes.size };
      });
      expect(low.bad).toEqual([]);
      expect(low.n).toBeGreaterThan(1);
    });
  });
}

test('FR-135: a selected package stays selected when it moves to another group', async ({ page }, info) => {
  await open(page, info, { rules: VIEWS });
  await pick(page, 'com.example.notify');
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Core › Service' });
  await expect(page.locator('#pbody .sub').first()).toHaveText('com.example.notify');
  await expect(page.locator('#rows .row.sel .nm')).toHaveText('notify'); // beside com.example.service
});

test('FR-135: at Packages a package with subpackages shows those and not its files', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=1');
  await expect(row(page, 'event')).toHaveCount(1);
  await expect(row(page, 'Order.java')).toHaveCount(0);
});

test('FR-135: beside a list that stays, the buttons of its group still work, and a toggle renews the details', async ({ page }, info) => {
  await open(page, info, { rules: VIEWS });
  const follow = async () => {
    await page.keyboard.press('Escape');
    await pick(page, 'Domain');
    await page.locator('#pbody .deps details > summary', { hasText: 'Service' }).first().click();
    await page.locator('#pbody li[data-e] button:visible').first().click();
    await expect(heading(page)).toHaveText(/^Domain/); // and the mark "cycle"
  };
  await follow();
  await page.locator('#pbody [data-act=rename]').click();
  await page.keyboard.type('Model');
  await page.keyboard.press('Enter');
  await expect(row(page, 'Model')).toHaveCount(1);
  await page.keyboard.press('Escape');
  await depth(page, 'Files');
  await pick(page, 'Main.java');
  await page.locator('#pbody .deps details > summary', { hasText: 'OrderService.java' }).click();
  await page.locator('#pbody li[data-e] button:visible').first().click();
  await expect(page.locator('#pbody')).toContainText('java.lang');
  await page.click('#showMenu > summary');
  await page.uncheck('#optExt');
  await expect(page.locator('#pbody')).not.toContainText('java.lang');
});

test('FR-135: selecting with the keyboard while the mouse rests on another arc fades nothing', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  const far = (await arcList(page)).find(a => a.from === 'Main.java' && a.to === 'java.lang');
  // The first drawing after loading can come late and forget the arc under the mouse.
  await expect(async () => {
    await page.evaluate(i => document.querySelector(`#arcs path.hit[data-a="${i}"]`).dispatchEvent(new MouseEvent('mouseover', { bubbles: true })), far.i);
    await expect(page.locator('#arcs')).toHaveClass(/focus/, { timeout: 300 });
  }).toPass();
  await page.locator('#rows').focus();
  while (await page.locator('#rows .row.act .nm').textContent() !== 'OrderRepository.java') await page.keyboard.press('ArrowDown');
  await page.keyboard.press('Enter');
  await expect(hidden(page)).toBeVisible();
  await expect(page.locator('#arcs')).not.toHaveClass(/focus/);
});

test('FR-135: the details of a group name the visible rows of the other groups', async ({ page }) => {
  await page.goto(page_('fixture.html') + '?level=1');
  await pick(page, 'Domain');
  const service = page.locator('#pbody .deps').first().locator('> details', { hasText: 'Service' });
  await expect(service.locator('details > summary .nm')).toHaveText(['com.example.service']);
});

test('FR-135: the button to the other end shows also when only the height of the window changes', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto(page_('fixture.html') + '?level=2');
  await clickArc(page, 'Main.java', 'java.lang');
  await expect(page.locator('#otherEnd')).toBeHidden();
  await page.setViewportSize({ width: 1280, height: 400 });
  await expect(page.locator('#otherEnd')).toBeVisible();
});
