// Accepted violations apart from new ones (spec/wiki/functional-requirements/FR-143-show-accepted-violations-apart-from-new-ones.md).
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const { openChecked, strict, row, arcList } = require('./helpers');

const red = async page => (await arcList(page)).filter(a => a.cls === 'viol').map(a => a.from + ' > ' + a.to);
const old = page => page.locator('#pbody .accepted');
const others = v => !/Order\.java$/.test(v.from.path);

test('FR-143: only the new place is red, and the panel lists the accepted ones after it', async ({ page }, info) => {
  await openChecked(page, info, { rules: strict, accept: others });
  expect(await red(page)).toEqual(['Order.java > PriceCalculator.java']);
  await expect(page.locator('#labels .lab')).toHaveText(['Breaks 2 rules']);
  await expect(row(page, 'Application').locator('.note.lab')).toHaveCount(0);
  await expect(page.locator('#pbody h2')).toHaveText('One place breaks two rules');
  await expect(old(page).locator('h3')).toHaveText('Accepted in the baseline (5)');
  await expect(old(page).locator('li[data-place]')).toHaveCount(5);
  // They have a round of their own.
  await old(page).locator('li[data-place] button').first().click();
  await expect(page.locator('#pbody .nav .at')).toHaveText('1 of 5 accepted');
  await expect(page.locator('#pbody li.viol')).toHaveCount(0);
  await expect(page.locator('#pbody li.accepted')).toHaveText('layering · error · exact');
  expect(await red(page)).toEqual([]);
  await page.keyboard.press('Escape');
  await row(page, 'Main.java').locator('.nm').click();
  const first = page.locator('#pbody .deps').first().locator('summary').first();
  await expect(first).toContainText('Accepted: layering');
  await expect(first.locator('.red')).toHaveCount(0);
});

test('FR-143: an arc with a new and an accepted violation is drawn by the new one', async ({ page }, info) => {
  await openChecked(page, info, { rules: strict, accept: v => others(v) || v.rule === 'layering' });
  expect(await red(page)).toEqual(['Order.java > PriceCalculator.java']);
  await expect(page.locator('#labels .lab')).toHaveText(['domain-pure']);
  await page.locator('#pbody .card button').click();
  await expect(page.locator('#pbody li.viol')).toHaveText(['domain-pure · error · exact']);
  await expect(page.locator('#pbody li.accepted')).toHaveText(['layering · error · exact']);
});

test('FR-143: with nothing new the panel does not say that no rule is broken', async ({ page }, info) => {
  await openChecked(page, info, { rules: strict, accept: () => true });
  expect(await red(page)).toEqual([]);
  await expect(page.locator('#pbody h2')).toHaveText('Nothing new breaks a rule');
  await expect(old(page).locator('h3')).toHaveText('Accepted in the baseline (6)');
});

test('FR-143: neither an export nor the browser storage holds the mark', async ({ page }, info) => {
  await openChecked(page, info, { rules: strict, accept: others });
  await page.locator('.row .nm', { hasText: 'com.example.notify' }).click();
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Application' });
  const stored = await page.evaluate(() => JSON.stringify(localStorage));
  expect(stored).toContain('layering');
  expect(stored).not.toContain('baselined');
  await page.click('#viewMenu > summary');
  const [download] = await Promise.all([page.waitForEvent('download'), page.click('#viewMenu [data-m=export]')]);
  expect(fs.readFileSync(await download.path(), 'utf8')).not.toContain('baselined');
});

for (const tests of [false, true]) {
  test(`FR-143: an accepted entry leads to test code in no group, with tests ${tests ? 'shown' : 'hidden'}`, async ({ page }, info) => {
    await openChecked(page, info, { rules: v => { strict(v); v.rules.push({ id: 'all-grouped', kind: 'no-ungrouped', tests: true }); }, accept: () => true });
    for (const name of ['Channel.kt', 'Notifications.kt']) {
      await row(page, name).locator('.nm').click();
      await page.locator('#pbody select[data-assign]').selectOption({ label: 'Core › Service' });
      await page.keyboard.press('Escape');
    }
    await page.click('#showMenu > summary');
    await page.setChecked('#optTests', tests);
    await page.check('#optOnly');
    await page.keyboard.press('Escape');
    const list = old(page).locator('details').filter({ has: page.locator('summary', { hasText: 'all-grouped' }) }), entry = list.locator('li button').filter({ hasText: 'com.example.notify' });
    if (!await entry.isVisible()) await list.locator('summary').click();
    await entry.click();
    await expect(page.locator('#optOnly')).not.toBeChecked();
    await expect(page.locator('#optTests')).toBeChecked();
    await expect(page.locator('.row.sel')).toContainText('com.example.notify');
  });
}
