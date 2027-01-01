// FR-094: without a view the viewer guides first-time users, until they close the guide.
// build/fixture-bare.html is the fixture built without an architecture file.
const { test, expect } = require('@playwright/test');
const { page_, row } = require('./helpers');
const { endAll } = require('./editing');
const { open, emptyViews, exported } = require('./drafts');

test.afterEach(endAll);

const guide = page => page.locator('#pbody .guide');
const close = page => guide(page).getByRole('button', { name: 'Close the guide' });

test('FR-094: the guide shows without a view and explains arcs and names depviewer edit', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  await expect(guide(page)).toBeVisible();
  await expect(guide(page)).toContainText('Read the arcs');
  await expect(guide(page)).toContainText('Set the architecture');
  await expect(guide(page).locator('pre')).toHaveText('depviewer edit');
  // The captions name the colours. The help stays, folded, and the command is named once.
  await expect(page.locator('#caps')).toBeVisible();
  await expect(page.locator('#pbody .fold')).toContainText('How to use');
  await expect(page.locator('#readOnly')).toHaveCount(0);
});

test('FR-094: a viewer with embedded views shows no guide, in a view or in the physical structure', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await expect(page.locator('#pbody .fold')).toBeVisible();
  await expect(guide(page)).toHaveCount(0);
  await page.selectOption('#viewSel', '');
  await expect(page.locator('#readOnly')).toContainText('run depviewer edit in the project');
  await expect(guide(page)).toHaveCount(0);
});

test('FR-094: a closed guide stays closed, also in the viewer of another project', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  await close(page).click();
  await expect(guide(page)).toHaveCount(0);
  await expect(page.locator('#readOnly')).toContainText('run depviewer edit in the project');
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

test('FR-094: in edit mode without a view the guide explains the first group, which ends it', async ({ page }, info) => {
  await open(page, info, emptyViews(info));
  await expect(guide(page)).toContainText('Draw your first group');
  await expect(guide(page)).toBeVisible();
  await page.click('#addGroup');
  await page.keyboard.press('Enter');
  await page.keyboard.press('Escape');   // from the details of the new group to the overview
  await expect(page.locator('#pbody .fold')).toContainText('You are in the view');
  await expect(guide(page)).toHaveCount(0);
});

test('FR-022: a group added with the toolbar button is a top-level group named Group 1', async ({ page }, info) => {
  await open(page, info, {});
  await page.click('#addGroup');
  await page.keyboard.press('Enter');
  await expect(row(page, 'Group 1')).toHaveClass(/\bd0\b/);
  expect((await exported(page)).views[0].groups).toEqual([{ id: expect.any(String), name: 'Group 1', color: expect.any(String) }]);
});
