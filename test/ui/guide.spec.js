// FR-094: without a view the viewer guides first-time users, until they close the guide.
// build/fixture-bare.html is the fixture built without an architecture file.
const { test, expect } = require('@playwright/test');
const { page_, row, openPhysical } = require('./helpers');

const guide = page => page.locator('#pbody .guide');
const close = page => guide(page).getByRole('button', { name: 'Close the guide' });

test('FR-094: the guide shows without a view and explains arcs and the first group', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  await expect(guide(page)).toBeVisible();
  await expect(guide(page)).toContainText('Read the arcs');
  await expect(guide(page)).toContainText('Draw your first group');
  // The captions name the colours. The help stays, folded, but New group is explained once.
  await expect(page.locator('#caps')).toBeVisible();
  await expect(page.locator('#pbody .fold')).toContainText('How to use');
  await expect(page.locator('#pbody .fold')).not.toContainText('Click New group');
});

test('FR-094: a viewer with embedded views shows no guide, in a view or in the physical structure', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await expect(page.locator('#pbody .fold')).toBeVisible();
  await expect(guide(page)).toHaveCount(0);
  await page.selectOption('#viewSel', '');
  await expect(page.locator('#pbody .fold')).toContainText('Click New group');
  await expect(guide(page)).toHaveCount(0);
});

test('FR-094: a closed guide stays closed, also in the viewer of another project', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  await close(page).click();
  await expect(guide(page)).toHaveCount(0);
  await expect(page.locator('#pbody .fold')).toContainText('Click New group');
  for (const name of ['fixture-bare.html', 'fixture-ts.html']) {
    await page.goto(page_(name));
    await expect(page.locator('#pbody .fold')).toBeVisible();
    await expect(guide(page)).toHaveCount(0);
  }
});

test('FR-094: closing the guide with the keyboard moves the focus to the overview', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  await expect(guide(page).getByRole('heading', { name: 'First steps', exact: true })).toBeVisible();
  await close(page).focus();
  await page.keyboard.press('Enter');
  await expect(page.getByRole('heading', { name: 'Overview' })).toBeFocused();
});

test('FR-094: without browser storage the guide still closes', async ({ page }) => {
  await page.addInitScript(() => Object.defineProperty(window, 'localStorage', { get() { throw new Error('no storage'); } }));
  await page.goto(page_('fixture-bare.html'));
  await close(page).click();
  await expect(guide(page)).toHaveCount(0);
  await row(page, 'domain').click();
  await page.keyboard.press('Escape');
  await expect(page.locator('#pbody .fold')).toBeVisible();
  await expect(guide(page)).toHaveCount(0);
});

test('FR-094: the first group ends the guide', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  await expect(guide(page)).toBeVisible();
  await page.click('#addGroup');
  await page.keyboard.press('Enter');
  await expect(page.locator('#pbody .fold')).toContainText('You are in the view');
  await expect(guide(page)).toHaveCount(0);
});

test('FR-022: a group added with the toolbar button is a top-level group named Group 1', async ({ page }) => {
  await openPhysical(page, 'fixture-bare.html');
  await page.click('#addGroup');
  await page.keyboard.press('Enter');
  await expect(row(page, 'Group 1')).toHaveClass(/\bd0\b/);
  const stored = await page.evaluate(() => Object.keys(localStorage).map(k => localStorage.getItem(k)).filter(v => v.includes('Group 1')).map(v => JSON.parse(v)));
  expect(stored.length).toBe(1);
  expect(stored[0].views[0].groups[0]).not.toHaveProperty('parent');
});
