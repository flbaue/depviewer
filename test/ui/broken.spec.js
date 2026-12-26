// The panel starts with the broken rules (spec/wiki/functional-requirements/FR-142-work-through-the-broken-rules-in-the-panel.md).
const { test, expect } = require('@playwright/test');
const { openChecked, noCycleRule, strict, row, reach, arcList, clickArc } = require('./helpers');

const title = page => page.locator('#pbody h2').first();
const rule = (page, id) => page.locator('#pbody details[data-rule]').filter({ has: page.locator('summary', { hasText: id }) });
const place = (page, from, to) => page.locator('#pbody li[data-place]:visible').filter({ hasText: `${from} → ${to}` });
const inView = (page, name) => row(page, name).evaluate(r => { const b = r.getBoundingClientRect(), v = document.querySelector('#view').getBoundingClientRect(); return b.top >= v.top && b.bottom <= v.bottom; });
const nav = (page, name) => page.locator('#pbody .nav').getByRole('button', { name });
const pages = page => page.locator('#pbody .nav .at');
const shownArcs = async page => (await arcList(page)).length;

test('FR-142: one place shows with its line and its rules, and selecting it at Members leads to both ends', async ({ page }, info) => {
  await openChecked(page, info, { rules: noCycleRule, query: '?level=4' });
  await expect(title(page)).toHaveText('One place breaks two rules');
  const card = page.locator('#pbody .card');
  await expect(card).toContainText('Order.java → PriceCalculator.java');
  await expect(card).toContainText('Order.java:25');
  await expect(card.locator('.viol')).toHaveText(['layering · exact', 'domain-pure · exact']);
  const all = await shownArcs(page);
  await card.getByRole('button').click();
  expect(await arcList(page)).toMatchObject([{ from: 'total()', to: 'gross(double)' }]);
  for (const name of ['total()', 'gross(double)']) expect(await inView(page, name)).toBe(true);
  await expect(page.locator('#pbody .viol')).toHaveText(['layering · error · exact', 'domain-pure · error · exact']);
  await expect(nav(page, 'Next')).toHaveCount(0);
  await page.keyboard.press('Escape');
  expect(await shownArcs(page)).toBe(all);
  await expect(card.getByRole('button')).toBeFocused();
});

test('FR-142: several places are grouped by rule, and the buttons step through each once', async ({ page }, info) => {
  await openChecked(page, info, { rules: strict });
  await expect(title(page)).toHaveText('Six places break rules');
  await expect(rule(page, 'layering').locator('summary .cnt')).toHaveText('6');
  await expect(rule(page, 'domain-pure').locator('summary .cnt')).toHaveText('1');
  await expect(rule(page, 'layering')).toHaveAttribute('open', '');
  await expect(rule(page, 'domain-pure')).not.toHaveAttribute('open', '');
  const entries = page.locator('#pbody details[data-rule]').first().locator('li');
  await expect(entries).toHaveCount(6);
  await expect(entries.first()).toContainText('Order.java → PriceCalculator.java');   // it breaks two rules
  await entries.first().getByRole('button').click();
  await expect(pages(page)).toHaveText('1 of 6');
  await expect(nav(page, 'Previous')).toHaveAttribute('aria-disabled', 'true');
  const seen = new Set();
  for (let i = 2; i <= 6; i++) {
    await nav(page, 'Next').click();
    await expect(pages(page)).toHaveText(`${i} of 6`);
    await expect(nav(page, 'Next')).toBeFocused();
    const [a] = await arcList(page);
    seen.add(a.from + ' > ' + a.to);
    await expect(page.locator('#live')).toContainText(`${i} of 6`);
  }
  expect(seen.size).toBe(5);
  await expect(nav(page, 'Next')).toHaveAttribute('aria-disabled', 'true');
  await nav(page, 'Overview').click();
  await expect(page.locator('#pbody li[data-place] button').nth(5)).toBeFocused();   // the place shown last
  // Another order of the rows changes no list.
  const list = await entries.allTextContents();
  await page.click('#showMenu > summary');
  await page.click('#sort button[data-v=alpha]');
  expect(await entries.allTextContents()).toEqual(list);
});

test('FR-142: a list opened right before the details change is open again', async ({ page }, info) => {
  await openChecked(page, info, { rules: strict });
  await page.evaluate(() => {
    [...document.querySelectorAll('#pbody details[data-rule]')].find(d => d.dataset.rule === 'domain-pure').querySelector('summary').click();
    document.querySelector('#pbody li[data-place] button').click();
  });
  await nav(page, 'Overview').click();
  await expect(rule(page, 'domain-pure')).toHaveAttribute('open', '');
});

test('FR-142: the list comes back as the user left it', async ({ page }, info) => {
  await page.setViewportSize({ width: 1000, height: 380 });
  await openChecked(page, info, { rules: strict });
  await rule(page, 'layering').locator('summary').click();
  await rule(page, 'domain-pure').locator('summary').click();
  await page.evaluate(() => { document.querySelector('aside').scrollTop = 40; });
  const top = await page.evaluate(() => document.querySelector('aside').scrollTop);
  expect(top).toBeGreaterThan(0);
  const entry = place(page, 'Order.java', 'PriceCalculator.java').getByRole('button');
  await entry.focus();
  await page.keyboard.press('Enter');
  await nav(page, 'Overview').click();
  await expect(rule(page, 'layering')).not.toHaveAttribute('open', '');
  await expect(rule(page, 'domain-pure')).toHaveAttribute('open', '');
  await expect(entry).toBeFocused();
  expect(await page.evaluate(() => document.querySelector('aside').scrollTop)).toBe(top);
  // A place that no open rule lists leads to the heading.
  await entry.click();
  await nav(page, 'Next').click();
  await nav(page, 'Overview').click();
  await expect(title(page)).toBeFocused();
});

const noCall = m => {
  const at = n => m.nodes.findIndex(x => x.n === n), total = at('total()'), gross = at('gross(double)');
  m.edges = m.edges.filter(e => !(e[0] === total && (e[1] === gross || e[1] === m.nodes[gross].p)));
};
test('FR-142: a skipped module makes the scan incomplete, also without errors', async ({ page }, info) => {
  const clean = skipped => m => { noCall(m); m.errors = 0; m.skipped = skipped; for (const a of m.analysis) { delete a.errors; delete a.causes; } };
  const hint = page.locator('#pbody', { hasText: 'The scan is incomplete, so a violation could be missing' });
  await openChecked(page, info, { rules: noCycleRule, model: clean([]) });
  await expect(title(page)).toHaveText('No rule is broken');
  await expect(hint).toHaveCount(0);
  await openChecked(page, info, { rules: noCycleRule, model: clean([{ module: 'app', language: 'dart', reason: 'no SDK' }]) });
  await expect(title(page)).toHaveText('No rule is broken');
  await expect(hint).toBeVisible();
});

test('FR-142: without a violation it says so, until a group differs from the scan', async ({ page }, info) => {
  await openChecked(page, info, { rules: noCycleRule, model: noCall });
  await expect(title(page)).toHaveText('No rule is broken');
  await expect(page.locator('#pbody .checked li')).toHaveText([/^layering/, /^domain-pure/]);
  await expect(page.locator('#pbody')).toContainText('The scan is incomplete, so a violation could be missing');
  const move = async to => {
    await page.locator('.row .nm', { hasText: /^(com\.example\.)?notify$/ }).click();   // shorter next to com.example.service
    await page.locator('#pbody select[data-assign]').selectOption({ label: to });
    await page.keyboard.press('Escape');
  };
  await move('Core › Service');
  await expect(title(page)).toHaveText('The groups changed since the scan');
  await expect(page.locator('#pbody')).not.toContainText('No rule is broken');
  await expect(page.locator('#pbody')).toContainText('The rules were checked with the old groups');
  await move('Not in a group');
  await expect(title(page)).toHaveText('No rule is broken');
});

test('FR-142: with warnings only the title says so and the card is not red', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { noCycleRule(v); v.rules.forEach(r => { r.severity = 'warning'; }); } });
  await expect(title(page)).toHaveText('One place has two warnings');
  await expect(page.locator('#pbody .card')).toHaveClass(/\bwarn\b/);
});

test('FR-142: code in no group counts apart from the places, and selecting it selects its row', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { noCycleRule(v); v.rules.push({ id: 'all-grouped', kind: 'no-ungrouped' }); } });
  await expect(title(page)).toHaveText('One place breaks two rules, one package is in no group');
  const entry = rule(page, 'all-grouped').locator('li');
  if (!await entry.isVisible()) await rule(page, 'all-grouped').locator('summary').click();
  await entry.getByRole('button').click();
  await expect(page.locator('.row.sel')).toContainText('com.example.notify');
  await page.keyboard.press('Escape');
  await expect(entry.getByRole('button')).toBeFocused();
});

test('FR-142: code in no group that two rules report leads back to the list it was selected in', async ({ page }, info) => {
  const ids = ['all-grouped', 'grouped-too'];
  await openChecked(page, info, { rules: v => { noCycleRule(v); v.rules.push(...ids.map(id => ({ id, kind: 'no-ungrouped' }))); } });
  for (const id of ids) if (!await rule(page, id).locator('li').isVisible()) await rule(page, id).locator('summary').click();
  for (const id of ids) {
    await rule(page, id).locator('li button').click();
    await expect(page.locator('.row.sel')).toContainText('com.example.notify');
    await page.keyboard.press('Escape');
    for (const x of ids) await expect(rule(page, x).locator('li')).toBeVisible();
    await expect(rule(page, id).locator('li button')).toBeFocused();
  }
});

test('FR-142: a rule with more than 20 entries shows 20 and a button for all', async ({ page }, info) => {
  await openChecked(page, info, { rules: strict, model: m => {
    const main = m.nodes.findIndex(n => n.n === 'Main.java'), order = m.nodes.findIndex(n => n.n === 'Order.java');
    for (let i = 0; i < 25; i++) { m.nodes.push({ ...m.nodes[main], n: `Main${i}.java`, path: m.nodes[main].path.replace('Main', 'Main' + i), key: m.nodes[main].key.replace('Main', 'Main' + i) }); m.edges.push([m.nodes.length - 1, order, 0, 1, [3]]); }
  } });
  await expect(title(page)).toHaveText('31 places break rules');
  await expect(rule(page, 'layering').locator('li')).toHaveCount(20);
  await rule(page, 'layering').getByRole('button', { name: 'Show all 31' }).click();
  await expect(rule(page, 'layering').locator('li')).toHaveCount(31);
  await expect(rule(page, 'layering').locator('li').nth(20).getByRole('button')).toBeFocused();
});

for (const first of ['external', 'only']) test(`FR-142: a place that a toggle hides opens it, ${first} first`, async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { noCycleRule(v); v.rules = [{ id: 'no-util', kind: 'forbid', from: 'infra', to: 'ext:java.util.**' }]; } });
  await page.click('#showMenu > summary');
  // Whatever the user switched first.
  if (first === 'only') { await page.check('#optOnly'); await page.uncheck('#optExt'); }
  else { await page.uncheck('#optExt'); await page.check('#optOnly'); }
  await page.keyboard.press('Escape');
  await page.locator('#pbody li[data-place] button, #pbody .card button').first().click();
  await expect(page.locator('#optExt')).toBeChecked();
  expect(await arcList(page)).toHaveLength(1);
  expect((await arcList(page))[0].cls).toBe('viol');
});

for (const toggle of ['only groups', 'tests']) test(`FR-142: selecting code in no group shows it again, hidden by ${toggle}`, async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { noCycleRule(v); v.rules.push({ id: 'all-grouped', kind: 'no-ungrouped', tests: true }); },
    model: m => { if (toggle === 'tests') for (const n of m.nodes) if (/^(Channel|Notifications)\.kt$/.test(n.n)) n.t = 1; } });
  if (toggle === 'only groups') { await page.click('#showMenu > summary'); await page.check('#optOnly'); await page.keyboard.press('Escape'); }
  await expect(row(page, 'Channel.kt')).toHaveCount(0);
  const list = rule(page, 'all-grouped');
  if (!await list.locator('li').first().isVisible()) await list.locator('summary').click();
  await list.locator('li button').first().click();
  await expect(page.locator('.row.sel')).toContainText('com.example.notify');
});

test('FR-142: a place whose test type the user moved back into the type around it shows its arc', async ({ page }, info) => {
  await openChecked(page, info, { query: '?level=3', rules: v => { v.assign['T:fixture:OuterTest.InnerTest'] = 'dom'; v.rules = [{ id: 'not-up', kind: 'forbid', from: 'dom', to: 'svc', tests: true }]; }, model: m => {
    const file = m.nodes.findIndex(n => n.n === 'OrderService.java'), i = m.nodes.length;
    m.nodes.push({ k: 'class', n: 'OuterTest', q: 'OuterTest', key: 'T:fixture:OuterTest', t: 1, l: 90, p: file }, { k: 'class', n: 'InnerTest', q: 'OuterTest.InnerTest', key: 'T:fixture:OuterTest.InnerTest', t: 1, l: 91, p: i });
    m.edges = [[i + 1, i, 0, 1, [91]]];
  } });
  await expect(title(page)).toHaveText('One place breaks a rule');
  await page.click('#showMenu > summary');
  await page.check('#optTests');
  await page.keyboard.press('Escape');
  await row(page, 'InnerTest').locator('.nm').click();
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Core › Service' });
  await page.reload();   // tests are hidden again
  await page.locator('#pbody li[data-place] button').first().click();
  await expect(page.locator('#optTests')).toBeChecked();
  await expect(page.locator('#optNest')).toBeChecked();
  await expect(page.locator('#pbody h2')).toHaveText(['InnerTest', 'OuterTest']);
});

test('FR-142: the lists of a selected row show first what breaks a rule, with the rule', async ({ page }, info) => {
  await openChecked(page, info, { rules: strict });
  await row(page, 'Main.java').locator('.nm').click();
  const items = page.locator('#pbody .deps').first().locator(':scope > details > summary');
  for (const [i, name] of ['OrderService.java', 'Order.java', 'Status.java'].entries()) {
    await expect(items.nth(i)).toContainText(name);
    await expect(items.nth(i)).toContainText('Breaks layering');
  }
  await expect(items.nth(3)).not.toContainText('Breaks');
});

test('FR-142: a copy of a view was not checked', async ({ page }, info) => {
  await openChecked(page, info, { rules: noCycleRule });
  await page.click('#viewMenu > summary');
  await page.click('#viewMenu [data-m=dup]');
  await expect(title(page)).toHaveText('The rules were not checked');
});

test('FR-142: rules without a result are not called kept', async ({ page }, info) => {
  await openChecked(page, info, { rules: noCycleRule, model: noCall });
  const html = require('fs').readFileSync(info.outputPath('checked.html'), 'utf8').replace(/"violations":\[\]/, '"x":[]');
  await page.route('http://localhost/unchecked.html', route => route.fulfill({ contentType: 'text/html', body: html }));
  await page.goto('http://localhost/unchecked.html');
  await expect(title(page)).toHaveText('The rules were not checked');
  await expect(page.locator('#pbody')).not.toContainText('No rule is broken');
});

test('FR-142: a cycle without an upward arc is listed, too', async ({ page }, info) => {
  const file = (n, dir, p) => ({ k: 'file', n, path: dir + n, p });
  await openChecked(page, info, { rules: v => { v.groups = []; v.assign = {}; v.rules = [{ id: 'cyc', kind: 'no-cycles', level: 'package' }]; }, model: m => {
    for (const k of Object.keys(m)) delete m[k];
    Object.assign(m, { title: 'sub', edgeKinds: ['uses'], nodes: [{ k: 'module', n: 'sub' }, { k: 'package', n: 'a', q: 'a', p: 0 }, { k: 'package', n: 'b', q: 'a.b', p: 1 },
      file('X.java', 'a/', 1), file('Z.java', 'a/', 1), file('Y.java', 'a/b/', 2)], edges: [[3, 5, 0, 1, [1]], [5, 4, 0, 1, [2]]] });
  } });
  await expect(title(page)).toHaveText('Two places break rules');
});

test('FR-142: another model loaded into the page was not checked', async ({ page }, info) => {
  await openChecked(page, info, { rules: strict });
  const model = JSON.parse(require('fs').readFileSync(info.outputPath('checked.json'), 'utf8'));
  await page.setInputFiles('#file', { name: 'other.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify({ ...model, title: 'other' })) });
  await expect(page.locator('#title')).toHaveText('other');
  await expect(title(page)).toHaveText('The rules were not checked');
  expect((await arcList(page)).filter(a => a.cls === 'viol')).toEqual([]);
});

test('FR-142: a rule may be named like the list of the cycles', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { strict(v); v.rules.find(r => r.id === 'layering').id = 'cycles'; }, model: m => {
    const main = m.nodes.findIndex(n => n.n === 'Main.java'), order = m.nodes.findIndex(n => n.n === 'Order.java');
    for (let i = 0; i < 25; i++) { m.nodes.push({ ...m.nodes[main], n: `Main${i}.java`, path: m.nodes[main].path.replace('Main', 'Main' + i), key: m.nodes[main].key.replace('Main', 'Main' + i) }); m.edges.push([m.nodes.length - 1, order, 0, 1, [3]]); }
  } });
  await rule(page, 'cycles').getByRole('button', { name: 'Show all 31' }).click();
  await expect(rule(page, 'cycles').locator('li')).toHaveCount(31);
});

test('FR-142: an arc that breaks nothing has no place among the broken ones', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { strict(v); v.rules[0].edgeKinds = ['call']; }, query: '?level=4' });
  await clickArc(page, 'main(String[])', 'Order');
  await expect(page.locator('#pbody li.viol')).toHaveCount(0);
  await expect(pages(page)).toHaveCount(0);
});

test('FR-142: code in no group leads to the part that still has none', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { noCycleRule(v); v.rules.push({ id: 'all-grouped', kind: 'no-ungrouped' }); } });
  await row(page, 'Channel.kt').locator('.nm').click();
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Core › Service' });
  await page.keyboard.press('Escape');
  for (const only of [true, false]) {
    await page.click('#showMenu > summary');
    await page.setChecked('#optOnly', only);
    await page.keyboard.press('Escape');
    const list = rule(page, 'all-grouped');
    if (!await list.locator('li').isVisible()) await list.locator('summary').click();
    await list.locator('li button').click();
    await expect(page.locator('#optOnly')).not.toBeChecked();
    await expect(page.locator('.row.sel')).toContainText('com.example.notify');
    await page.keyboard.press('Escape');
  }
  // Without such a part it leads to the grouped code, and "Only groups" stays.
  await row(page, 'Notifications.kt').locator('.nm').click();
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Core › Service' });
  await page.keyboard.press('Escape');
  await page.click('#showMenu > summary');
  await page.check('#optOnly');
  await page.keyboard.press('Escape');
  await rule(page, 'all-grouped').locator('li button').click();
  await expect(page.locator('#optOnly')).toBeChecked();
  await expect(page.locator('.row.sel .nm')).toHaveText('notify');
});

const onlyGroups = async page => { await page.click('#showMenu > summary'); await page.check('#optOnly'); await page.keyboard.press('Escape'); };
const toService = async (page, name) => {
  await row(page, name).locator('.nm').click();
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Core › Service' });
  await page.keyboard.press('Escape');
};

test('FR-142: an external package in no group leads to the part that still has none', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { noCycleRule(v); v.rules.push({ id: 'all-grouped', kind: 'no-ungrouped', scope: 'ext:java.util.**' }); } });
  await page.click('#showMenu > summary');
  await page.check('#optExt');
  await page.keyboard.press('Escape');
  await (await reach(page, 'java.util')).locator('.nm').click();
  await page.locator('#view').focus();
  await page.keyboard.press('ArrowRight');
  await (await reach(page, 'List')).locator('.nm').click();
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Core › Service' });
  await page.keyboard.press('Escape');
  await onlyGroups(page);
  const list = rule(page, 'all-grouped');
  if (!await list.locator('li').first().isVisible()) await list.locator('summary').click();
  await list.locator('li button').filter({ hasText: /^java\.util$/ }).click();
  await expect(page.locator('#optOnly')).not.toBeChecked();
  await expect(page.locator('.row.sel')).toHaveCount(1);
  await expect(page.locator('#pbody select[data-assign]')).toHaveValue('');
});

test('FR-142: test code in no group shows if its rule checks tests', async ({ page }, info) => {
  await openChecked(page, info, { rules: v => { noCycleRule(v); v.rules.push({ id: 'all-grouped', kind: 'no-ungrouped', tests: true }); } });
  for (const name of ['Channel.kt', 'Notifications.kt']) await toService(page, name);
  await expect(page.locator('#optTests')).not.toBeChecked();
  await onlyGroups(page);
  const list = rule(page, 'all-grouped'), entry = list.locator('li button').filter({ hasText: 'com.example.notify' });
  if (!await entry.isVisible()) await list.locator('summary').click();
  await entry.click();
  await expect(page.locator('#optOnly')).not.toBeChecked();
  await expect(page.locator('#optTests')).toBeChecked();
  await expect(page.locator('.row.sel')).toContainText('com.example.notify');
});
