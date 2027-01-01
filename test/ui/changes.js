// What the scenarios share that go through a list of changes (changes.spec.js, save.spec.js).
const { expect } = require('@playwright/test');
const axe = require('axe-core');

const panel = page => page.locator('#pbody');
const heading = page => panel(page).locator('h2').first();
const act = (page, name) => panel(page).getByRole('button', { name, exact: true });
const shows = (page, list) => expect(panel(page).locator('.chg')).toHaveText(list, { useInnerText: false });
const entry = (page, name) => panel(page).locator('.chg').filter({ hasText: name });

// The page fits and axe-core finds nothing, in light and dark, also on a phone. There the controls are large enough.
async function fits(page) {
  await page.evaluate(axe.source);
  for (const colorScheme of ['light', 'dark']) for (const width of [1400, 320]) {
    await page.emulateMedia({ colorScheme });
    await page.setViewportSize({ width, height: 800 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    if (width === 320) {
      for (const b of await page.locator('#pbody button:visible, #draft button:visible').all()) expect((await b.boundingBox()).height, await b.textContent()).toBeGreaterThanOrEqual(44);
      await expect(page.locator('#draft button:visible')).toHaveText(['Save', 'Undo']);
      await expect(page.locator('#tree')).toBeHidden();
    }
    const found = await page.evaluate(() => window.axe.run(document, { resultTypes: ['violations'], runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'] }).then(r => r.violations.map(v => v.id)));
    expect(found, `${colorScheme} at ${width}`).toEqual([]);
  }
  await page.setViewportSize({ width: 1400, height: 800 });
}

module.exports = { panel, heading, act, shows, entry, fits };
