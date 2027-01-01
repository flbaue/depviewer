// The order "As in the rules" (spec/wiki/functional-requirements/FR-144-order-the-groups-as-in-the-rules.md).
const { test, expect } = require('@playwright/test');
const { openChecked, page_, row, arcList } = require('./helpers');

const red = async page => (await arcList(page)).filter(a => a.cls === 'viol').map(a => a.from + ' > ' + a.to).sort();
const groups = page => page.locator('#rows .row').filter({ has: page.locator('.ic.k-group, .ic.k-ungrouped, .ic.k-ext-root') }).locator('.nm');
const PICTURE = ['Application', 'Infrastructure', 'Core', 'Service', 'Domain', 'Not in a group', 'External'];
const BROKEN = 'Order.java > PriceCalculator.java';
const order = (page, name) => page.locator('#sort').getByRole('button', { name });
const seg = (page, name) => page.locator('#focus button').filter({ hasText: name });
const full = v => { v.rules.find(r => r.id === 'layering').strict = true; };
const title = page => page.locator('#pbody h2').first();

test('FR-144: the view opens as in the rules, and the one arc that points upward is red', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  await expect(groups(page)).toHaveText(PICTURE);
  expect(await red(page)).toEqual([BROKEN]);
  const up = await page.evaluate(() => { const y = n => [...document.querySelectorAll('.row')].find(r => r.querySelector('.nm').textContent === n).getBoundingClientRect().top; return y('PriceCalculator.java') < y('Order.java'); });
  expect(up).toBe(true);
  await expect(page.locator('#labels .lab')).toHaveText(['Breaks 3 rules']);
  for (const name of ['Service', 'Domain']) await expect(row(page, name)).toContainText('in a cycle');
  const down = (await arcList(page)).filter(a => a.from === 'OrderService.java' && ['Order.java', 'Status.java', 'OrderRepository.java'].includes(a.to));
  expect(down.map(a => a.cls)).toEqual(['down', 'down', 'down']);
  await page.click('#showMenu > summary');
  await expect(order(page, 'As in the rules')).toHaveAttribute('aria-pressed', 'true');
  await order(page, 'Levelize').click();
  await expect(groups(page)).not.toHaveText(PICTURE);
  expect(await red(page)).toEqual([BROKEN]);
  await expect(title(page)).toHaveText('One place breaks three rules');
});

test('FR-144: with warnings only no arc is red', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => v.rules.forEach(r => { r.severity = 'warning'; }) });
  expect(await red(page)).toEqual([]);
  await expect(page.locator('#labels .lab')).toHaveText(['3 warnings']);
});

test('FR-144: only the focus Rules offers the order, and coming back brings it back', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  await seg(page, 'Cycles').click();
  await page.click('#showMenu > summary');
  await expect(order(page, 'As in the rules')).toBeHidden();
  await expect(order(page, 'Levelize')).toHaveAttribute('aria-pressed', 'true');
  await order(page, 'A–Z').click();
  await page.keyboard.press('Escape');
  await seg(page, 'Rules').click();
  await expect(groups(page)).toHaveText(PICTURE);
  expect(await red(page)).toEqual([BROKEN]);
  // A view without a rule for layers starts with Levelize.
  await page.goto(page_('fixture-forbid.html'));
  await page.selectOption('#viewSel', '');
  await page.click('#showMenu > summary');
  await expect(order(page, 'As in the rules')).toBeHidden();
  await expect(order(page, 'Levelize')).toHaveAttribute('aria-pressed', 'true');
});

test('FR-144: what skips a layer is red too, and Next follows the order of the rules', async ({ page }, info) => {
  await openChecked(page, info, { rules: full });
  expect(await red(page)).toHaveLength(6);
  for (const [id, n] of [['layering', /6 places/], ['domain-pure', '1 violation'], ['no-pkg-cycles', '1 violation']])
    await expect(page.locator(`#pbody details[data-rule="${id}"] > summary`)).toHaveText(n);
  await page.locator('#pbody li[data-place] button').first().click();
  await page.locator('#pbody .nav').getByRole('button', { name: 'Next' }).click();
  await expect(page.locator('#pbody .nav .at')).toHaveText('2 of 6');
  await expect(page.locator('#pbody h2')).toHaveText(['Main.java', 'OrderService.java']);
});

test('FR-144: without the call upward no rule is broken', async ({ page }, info) => {
  await openChecked(page, info, { model: m => {
    const at = n => m.nodes.findIndex(x => x.n === n), total = at('total()'), gross = at('gross(double)');
    m.edges = m.edges.filter(e => !(e[0] === total && (e[1] === gross || e[1] === m.nodes[gross].p)));
  } });
  expect(await red(page)).toEqual([]);
  await expect(title(page)).toHaveText('No rule is broken');
});

test('FR-144: a selected group lists first the group it breaks rules with', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  await row(page, 'Domain').locator('.nm').click();
  const first = page.locator('#pbody .deps').first().locator(':scope > details').first();
  await expect(first.locator(':scope > summary')).toContainText('Service');
  await expect(first.locator(':scope > summary')).toContainText('Breaks 3 rules');
  if (await first.getAttribute('open') === null) await first.locator(':scope > summary').click();
  const file = first.locator('details > summary').first();
  await expect(file).toContainText('PriceCalculator.java');
  await expect(file).toContainText('Breaks 3 rules');
});

test('FR-144: with a baseline only the new place is red', async ({ page }, info) => {
  await openChecked(page, info, { rules: full, accept: v => !((v.lines || []).includes(25) && /Order\.java$/.test(v.from.path)) });
  expect(await red(page)).toEqual([BROKEN]);
});

test('FR-144: a group the rule does not list stands below the listed ones', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => {
    v.groups.unshift({ id: 'talk', name: 'Notify', color: '#d62828', match: ['package:com.example.notify.**'] });
    v.rules = [{ id: 'some', kind: 'layers', order: ['dom', 'app'] }, { id: 'later', kind: 'layers', order: ['app', 'dom'] }];
  } });
  const names = await groups(page).allTextContents();
  expect(names.slice(0, 4)).toEqual(['Core', 'Domain', 'Service', 'Application']);
  expect(names.slice(4, 6).sort()).toEqual(['Infrastructure', 'Notify']);
});

test('FR-144: the first rule for layers counts, also with a single group', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { v.rules = [{ id: 'one', kind: 'layers', order: 'dom' }, { id: 'later', kind: 'layers', order: ['app', 'dom'] }]; } });
  expect((await groups(page).allTextContents()).slice(0, 2)).toEqual(['Core', 'Domain']);
});
