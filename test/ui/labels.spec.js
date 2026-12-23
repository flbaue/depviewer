// Labels on arcs and rows (spec/wiki/functional-requirements/FR-141-label-the-arcs-and-rows-that-break-rules.md).
const { test, expect } = require('@playwright/test');
const { openChecked, noCycleRule, strict, row, arcList, clickArc } = require('./helpers');

const labels = page => page.locator('#labels .lab');
const red = async page => (await arcList(page)).filter(a => a.cls === 'viol').map(a => a.from + ' > ' + a.to).sort();
const mark = (page, name) => row(page, name).locator('.note.lab');
const BROKEN = 'Order.java > PriceCalculator.java';
const boxes = page => labels(page).evaluateAll(l => l.map(e => { const r = e.getBoundingClientRect(); return { x: r.x, y: r.y, w: r.width, h: r.height, cut: e.scrollWidth - e.clientWidth }; }));

test('FR-141: an arc that breaks two rules is red with one label, and with warnings only it is not', async ({ page }, info) => {
  await openChecked(page, info, { rules: noCycleRule });
  expect(await red(page)).toEqual([BROKEN]);
  await expect(labels(page)).toHaveText(['Breaks 2 rules']);
  await openChecked(page, info, { rules: v => { noCycleRule(v); v.rules.forEach(r => { r.severity = 'warning'; }); }, name: 'warn' });
  expect(await red(page)).toEqual([]);
  expect((await arcList(page)).find(a => a.from + ' > ' + a.to === BROKEN).cls).toBe('up');   // in the order of the rules (FR-144)
  await expect(labels(page)).toHaveText(['2 warnings']);
  await expect(mark(page, 'Domain')).toHaveText('1 to check');
  await expect(row(page, 'Domain').locator('.sr')).toContainText('1 to check');
  await clickArc(page, 'Order.java', 'PriceCalculator.java');
  await expect(page.locator('#pbody .viol')).toHaveCount(2);
});

test('FR-141: next to an error, a warning does not count in the label, but the details list it', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { noCycleRule(v); v.rules[1].severity = 'warning'; } });
  await expect(labels(page)).toHaveText(['layering']);
  await clickArc(page, 'Order.java', 'PriceCalculator.java');
  await expect(page.locator('#pbody .viol')).toHaveText(['layering · error · exact', 'domain-pure · warning · exact']);
});

test('FR-141: the rows of the groups count the places that start in them, and more than three labels wait for the mouse', async ({ page }, info) => {
  await openChecked(page, info, { rules: strict });
  expect(await red(page)).toHaveLength(6);
  await expect(mark(page, 'Application')).toHaveText('3 broken');
  await expect(mark(page, 'Infrastructure')).toHaveText('2 broken');
  await expect(mark(page, 'Domain')).toHaveText('1 broken');
  await expect(mark(page, 'Core')).toHaveCount(0);
  await expect(labels(page)).toHaveCount(0);
  await row(page, 'InMemoryOrderRepository.java').hover();
  await expect(labels(page)).toHaveText(['layering', 'layering']);
  await row(page, 'Main.java').locator('.nm').click();
  expect(await red(page)).toHaveLength(3);
  await expect(labels(page)).toHaveText(['layering', 'layering', 'layering']);
  const b = await boxes(page);
  for (const [i, p] of b.entries()) for (const q of b.slice(i + 1)) expect(p.x + p.w <= q.x || q.x + q.w <= p.x || p.y + p.h <= q.y || q.y + q.h <= p.y).toBe(true);
  // A closed group counts for those inside it.
  await page.keyboard.press('Escape');
  await row(page, 'Core').locator('.tog').click();
  await expect(mark(page, 'Core')).toHaveText('1 broken');
});

test('FR-141: of a cycle that a rule forbids only the arcs upward at the start are red, whatever the order', async ({ page }, info) => {
  // Without a rule for layers the view starts with Levelize (FR-144).
  await openChecked(page, info, { rules: v => { v.rules = v.rules.filter(r => r.id === 'no-pkg-cycles'); } });
  const before = await red(page);
  expect(before).toEqual(['OrderService.java > Order.java', 'OrderService.java > OrderRepository.java', 'OrderService.java > Status.java']);
  await page.click('#showMenu > summary');
  for (const order of ['alpha', 'loc', 'elems']) { await page.click(`#sort button[data-v=${order}]`); expect(await red(page)).toEqual(before); }
});

test('FR-141: a place inside one file is labelled on the row of the closed file', async ({ page }, info) => {
  const orders = JSON.parse(require('fs').readFileSync(require('path').join(__dirname, 'orders.json'), 'utf8'));
  orders.edges.push([3, 4, 0, 1, [5]]);
  await openChecked(page, info, {
    rules: v => { v.groups = [{ id: 'app', name: 'Application' }, { id: 'infra', name: 'Infrastructure' }];
      v.assign = { 'F:shop:orders/Orders.kt': 'app', 'T:shop:orders.Repository': 'infra' }; v.rules = [{ id: 'no-infra', kind: 'forbid', from: 'app', to: 'infra' }]; },
    model: m => { for (const k of Object.keys(m)) delete m[k]; Object.assign(m, orders); },
  });
  await expect(mark(page, 'Orders.kt')).toHaveText('no-infra');
  await expect(labels(page)).toHaveCount(0);
  await page.click('#levels button[data-v="3"]');
  await expect(mark(page, 'Orders.kt')).toHaveCount(0);
  expect(await red(page)).toEqual(['OrderService > Repository']);
  await expect(labels(page)).toHaveText(['no-infra']);
});

test('FR-141: the label is whole and inside the tree at every width, also next to long names', async ({ page }, info) => {
  const long = m => { for (const n of m.nodes) { if (n.n === 'Order.java') n.n = 'O' + 'r'.repeat(71) + '.java'; if (n.n === 'total()') n.n = 'total(' + 'x'.repeat(83) + ')'; } };
  for (const [name, model, widths, levels] of [['short', null, [1024, 860, 700], [2]], ['long', long, [1440, 1200, 1024, 700, 390, 320], [2, 4]]]) {
    for (const level of levels) {
      await page.setViewportSize({ width: 1440, height: 900 });
      await openChecked(page, info, { rules: noCycleRule, model, name: name + level, query: '?level=' + level });
      for (const width of widths) {
        await page.setViewportSize({ width, height: 900 });
        await page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))));
        await expect(labels(page)).toHaveText(['Breaks 2 rules']);
        const [b] = await boxes(page), view = await page.evaluate(() => { const v = document.querySelector('#view'), r = v.getBoundingClientRect(); return { l: r.left, r: r.left + v.clientWidth, side: v.scrollWidth - v.clientWidth, names: r.left + +document.body.dataset.labels }; });
        const at = `${name} ${level} ${width}`;
        expect(b.cut, at).toBeLessThanOrEqual(0);
        expect(b.x, at).toBeGreaterThanOrEqual(view.names);
        expect(b.x + b.w, at).toBeLessThanOrEqual(view.r);
        expect(view.side, at).toBe(0);
      }
    }
  }
});
