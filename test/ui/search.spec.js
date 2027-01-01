// Search (spec/wiki/functional-requirements/FR-136-step-through-search-matches-without-selecting-them.md).
const { test, expect } = require('@playwright/test');
const { page_, row, tree, openViews } = require('./helpers');
const { endAll } = require('./editing');
const { open, emptyViews } = require('./drafts');

test.afterEach(endAll);

const find = page => page.locator('#find');
const says = page => page.locator('#findCount');
const now = page => page.locator('#rows .row.now .nm');
const arcs = page => page.locator('#arcs path.hit').count();
const note = (page, name) => row(page, name).locator('.note');

test('FR-136: Enter steps through the matches in the order of the tree, and clearing the search closes what it opened', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  const before = await tree(page), all = await arcs(page);
  await find(page).fill('total');
  await expect(says(page)).toHaveText('2 found');
  expect(await tree(page)).toEqual(before); // it opens no row
  await expect(note(page, 'Order.java')).toHaveText('1 match');
  for (const [name, text] of [['total()', '1 of 2'], ['totals(List<Order>)', '2 of 2'], ['total()', '1 of 2']]) {
    await find(page).press('Enter');
    await expect(now(page)).toHaveText(name);
    await expect(now(page)).toBeInViewport();
    await expect(says(page)).toHaveText(text);
    await expect(page.locator('#rows .row.sel')).toHaveCount(0);
    await expect(page.locator('#hiddenArcs')).toHaveCount(0);
    expect(await arcs(page)).toBeGreaterThanOrEqual(all);
  }
  await find(page).press('Shift+Enter');
  await expect(now(page)).toHaveText('totals(List<Order>)');
  await find(page).fill('');
  expect(await tree(page)).toEqual(before);
  await expect(says(page)).toBeEmpty();
  await expect(page.locator('#rows .note')).toHaveCount(0);
});

test('FR-136: an earlier selection stays while stepping, and rows the user opened stay open', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await row(page, 'Main.java').locator('.nm').click();
  await row(page, 'PriceCalculator.java').locator('.tog').click();
  const before = await tree(page), shown = await arcs(page);
  await find(page).fill('gross');
  await find(page).press('Enter');
  await expect(now(page)).toHaveText('gross(double)');
  await expect(page.locator('#pbody h2')).toHaveText('Main.java');
  expect(await arcs(page)).toBe(shown);
  await find(page).fill('');
  expect(await tree(page)).toEqual(before);
});

test('FR-136: Tab enters the tree at the match', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await find(page).fill('total');
  await find(page).press('Enter');
  await find(page).press('Tab');
  await expect(page.locator('#rows')).toBeFocused();
  await expect(page.locator('#rows .row.act .nm')).toHaveText('total()');
  // The row that a match is closed in stands for it.
  await page.locator('#levels button[data-v="1"]').click();
  await find(page).press('Tab');
  await expect(page.locator('#rows')).toBeFocused();
  await expect(page.locator('#rows .row.act .nm')).toHaveText('com.example.domain');
});

test('FR-136: at the depth Groups the search opens a match, and clearing it brings the depth back', async ({ page }) => {
  await page.goto(page_('fixture.html') + '?level=0');
  const before = await tree(page), depth = page.locator('#levels button[data-v="0"]');
  await find(page).fill('total');
  await expect(note(page, 'Domain')).toHaveText('1 match');
  await find(page).press('Enter');
  await expect(row(page, 'total()')).toBeInViewport();
  await expect(depth).toHaveAttribute('aria-pressed', 'false');
  await find(page).press('Escape');
  expect(await tree(page)).toEqual(before);
  await expect(depth).toHaveAttribute('aria-pressed', 'true');
});

test('FR-136: the number of matches inside a closed row stands clear of the arcs at every width', async ({ page }) => {
  for (const width of [1400, 700, 320]) {
    await page.setViewportSize({ width, height: 700 });
    await page.goto(page_('fixture-long.html'));
    await find(page).fill('e');
    const [right, limit] = await page.evaluate(() => {
      const edge = +document.body.dataset.labels, v = document.querySelector('#view').getBoundingClientRect().left;
      return [Math.max(...[...document.querySelectorAll('#rows .note')].map(e => e.getBoundingClientRect().right - v)), edge];
    });
    expect(right, `${width}`).toBeLessThanOrEqual(limit + 1);
    expect(await page.evaluate(() => document.querySelector('#view').scrollWidth - document.querySelector('#view').clientWidth)).toBe(0);
  }
});

test('FR-136: the depth Groups comes back only if nothing else changed', async ({ page }, info) => {
  const depth = page.locator('#levels button[data-v="0"]');
  await page.goto(page_('fixture.html') + '?level=0');
  await find(page).fill('total');
  await find(page).press('Enter');
  await row(page, 'Application').locator('.tog').click();
  await find(page).fill('');
  await expect(depth).toHaveAttribute('aria-pressed', 'false');
  await expect(row(page, 'com.example.app')).toHaveCount(1);
  await expect(row(page, 'External')).toHaveCount(1);

  await open(page, info, emptyViews(info));
  await page.click('#addGroup');
  await page.keyboard.press('Enter');
  await depth.click();
  await find(page).fill('order');
  await find(page).press('Enter');
  await page.locator('#rows .row.grp .nm').click();
  await page.click('#pbody [data-act=delete]');
  await find(page).fill('');
  await expect(depth).toHaveAttribute('aria-pressed', 'false');
  await expect(row(page, 'External')).toHaveCount(1);
});

test('FR-136: the match stays the current one in a new tree, and Tab leads to it from anywhere', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await find(page).fill('example');
  while (await now(page).count() === 0 || await now(page).textContent() !== 'com.example.domain') await find(page).press('Enter');
  const text = await says(page).textContent();
  await page.click('#showMenu > summary');
  await page.check('#optOnly');
  await page.uncheck('#optOnly');
  await expect(now(page)).toHaveText('com.example.domain');
  await expect(says(page)).toHaveText(text);
  await page.keyboard.press('Escape');
  await row(page, 'Main.java').locator('.nm').click();
  await find(page).focus();
  await find(page).press('Tab');
  await expect(page.locator('#rows .row.act .nm')).toHaveText('com.example.domain');
});

test('FR-136: with forced colours the current match differs from the others', async ({ page }) => {
  await page.emulateMedia({ forcedColors: 'active' });
  await page.goto(page_('fixture.html'));
  await find(page).fill('order');
  await find(page).press('Enter');
  const bg = sel => page.locator(sel).first().evaluate(e => getComputedStyle(e).backgroundColor);
  expect(await bg('#rows .row.now .nm')).not.toBe(await bg('#rows .row.match:not(.now) .nm'));
});

test('FR-136: of a package split between groups the same part stays the current match in a new tree', async ({ page }, info) => {
  await openViews(page, info, v => {
    v.groups.push({ id: 'six', name: 'Group 6', color: '#3366cc' });
    v.assign['F:fixture:src/main/java/com/example/service/PriceCalculator.java'] = 'six';
  });
  await find(page).fill('example.service');
  await expect(says(page)).toHaveText('2 found');
  for (const at of ['1 of 2', '2 of 2']) {
    await find(page).press('Enter');
    await expect(says(page)).toHaveText(at);
    await page.click('#showMenu > summary');
    await page.check('#optOnly');
    await expect(says(page)).toHaveText(at);
    await page.uncheck('#optOnly');
    await expect(says(page)).toHaveText(at);
    await page.keyboard.press('Escape');
    await find(page).focus();
  }
});
