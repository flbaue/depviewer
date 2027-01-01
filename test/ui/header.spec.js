// View, depth and order in one header (spec/wiki/functional-requirements/FR-134-choose-view-depth-and-order-in-one-header.md).
const { test, expect } = require('@playwright/test');
const { page_, row, arcList, tree, openPhysical, openViews } = require('./helpers');
const { endAll } = require('./editing');
const { VIEWS, open, emptyViews } = require('./drafts');

test.afterEach(endAll);

const depth = (page, name) => page.locator('#levels').getByRole('button', { name, exact: true });
const showMenu = page => page.locator('#showMenu > summary');
const inside = (box, w, h) => box.x >= 0 && box.y >= 0 && box.x + box.width <= w && box.y + box.height <= h;

test('FR-134: the depth Groups shows the groups and the arcs between them, and no package', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await depth(page, 'Groups').click();
  await expect(depth(page, 'Groups')).toHaveAttribute('aria-pressed', 'true');
  expect(await tree(page)).toEqual(['Application@0', 'Infrastructure@0', 'Core@0', 'Domain@1', 'Service@1', 'Not in a group@0']);
  const groups = ['Application', 'Infrastructure', 'Service', 'Domain'], arcs = await arcList(page);
  for (const [from, to] of [['Application', 'Service'], ['Application', 'Domain'], ['Service', 'Domain'], ['Domain', 'Service'], ['Infrastructure', 'Domain']])
    expect(arcs.some(a => a.from === from && a.to === to), `${from} → ${to}`).toBe(true);
  expect(arcs.some(a => groups.includes(a.from) && a.to === 'External')).toBe(false);
  // Opening a row leaves the depth: its code and External show.
  await row(page, 'Domain').locator('.tog').click();
  await expect(depth(page, 'Groups')).toHaveAttribute('aria-pressed', 'false');
  await expect(row(page, 'com.example.domain')).toHaveCount(1);
  await expect(row(page, 'External')).toHaveCount(1);
});

test('FR-134: at the depth Groups a group with code and subgroups shows only its subgroups until it is opened', async ({ page }, info) => {
  await openViews(page, info, v => { v.assign['P:fixture:com.example.notify'] = 'core'; });
  await depth(page, 'Groups').click();
  expect((await tree(page)).filter(r => /@1$/.test(r))).toEqual(['Domain@1', 'Service@1']);
  const core = row(page, 'Core');
  await expect(core.locator('.tog')).toHaveText('+');
  expect((await arcList(page)).some(a => a.from === 'Core' || a.to === 'Core')).toBe(true); // its own code
  await core.locator('.tog').click();
  await expect(row(page, 'com.example.notify')).toHaveCount(1);
  await expect(row(page, 'Service')).toHaveCount(1);
  // With the keyboard: right opens the code, left closes the group.
  await depth(page, 'Groups').click();
  await core.locator('.nm').click();
  await page.keyboard.press('ArrowRight');
  await expect(row(page, 'com.example.notify')).toHaveCount(1);
  await depth(page, 'Groups').click();
  await page.locator('#rows').focus();
  await page.keyboard.press('ArrowLeft');
  await expect(row(page, 'Service')).toHaveCount(0);
  // Closing it leaves the depth, as with every other row, and the details follow.
  await expect(depth(page, 'Groups')).toHaveAttribute('aria-pressed', 'false');
});

test('FR-134: at the depth Groups the details follow a closed group, name External once and keep the depth', async ({ page }, info) => {
  await openViews(page, info, v => { v.assign['P:fixture:com.example.notify'] = 'core'; });
  await row(page, 'Application').locator('.nm').click();
  await depth(page, 'Groups').click();
  const uses = page.locator('#pbody details:not(.fold) > summary .nm');
  await expect(uses.filter({ hasText: 'External' })).toHaveCount(1);
  await expect(uses.filter({ hasText: 'PrintStream' })).toHaveCount(0);
  await expect(uses.filter({ hasText: 'Domain' })).toHaveCount(1);
  await page.locator('#rows').focus();
  while (await page.locator('#rows .row.act .nm').textContent() !== 'Core') await page.keyboard.press('ArrowDown');
  await page.keyboard.press('ArrowLeft');
  await expect(row(page, 'Domain')).toHaveCount(0);
  await expect(uses.filter({ hasText: 'Domain' })).toHaveCount(1); // the details of a group name the groups, open or closed (FR-135)
});

test('FR-134: taking something out of a group at the depth Groups shows no code', async ({ page }, info) => {
  await open(page, info, { rules: VIEWS }, '&level=0');
  await row(page, 'Domain').locator('.nm').click();
  await page.locator('#pbody [data-unassign]').first().click();
  await expect(depth(page, 'Groups')).toHaveAttribute('aria-pressed', 'true');
  await expect(row(page, 'com.example')).toHaveCount(0);
});

test('FR-134: without groups the depth Groups is off, and a view without groups opens at Packages', async ({ page }) => {
  await page.goto(page_('fixture.html') + '?level=0');
  await expect(depth(page, 'Groups')).toHaveAttribute('aria-pressed', 'true');
  await expect(row(page, 'com.example.domain')).toHaveCount(0);
  await page.selectOption('#viewSel', '');
  await expect(depth(page, 'Groups')).toBeDisabled();
  await expect(depth(page, 'Packages')).toHaveAttribute('aria-pressed', 'true');
  await expect(row(page, 'External')).toHaveCount(1);
  await page.selectOption('#viewSel', { label: 'Layers' });
  await expect(depth(page, 'Groups')).toHaveAttribute('aria-pressed', 'true');
});

test('FR-134: deleting the last group at the depth Groups shows the packages', async ({ page }, info) => {
  await open(page, info, emptyViews(info));
  await page.getByRole('banner').getByRole('button', { name: 'New group' }).click();
  await page.keyboard.press('Enter');
  await depth(page, 'Groups').click();
  expect(await tree(page)).toEqual(['Group 1@0', 'Not in a group@0']);
  await row(page, 'Group 1').locator('.nm').click();
  await page.locator('#pbody [data-act=delete]').click();
  await expect(depth(page, 'Packages')).toHaveAttribute('aria-pressed', 'true');
  await expect(row(page, 'domain')).toHaveCount(1);
});

const VIEWER = ['#viewSel', '#open', '#levels', '#showMenu > summary', '#find'], EDIT = ['#viewSel', '#viewMenu > summary', '#levels', '#showMenu > summary', '#find', '#addGroup'];
async function oneRow(page, controls) {
  for (const width of [1200, 1400, 1900]) {
    await page.setViewportSize({ width, height: 900 });
    const mid = await page.evaluate(l => l.map(s => { const r = document.querySelector(s).getBoundingClientRect(); return [r.left, r.top + r.height / 2]; }), controls);
    for (const [i, [x, y]] of mid.entries()) {
      expect(Math.abs(y - mid[0][1]), `${width}: control ${i} in the row`).toBeLessThan(3);
      if (i) expect(x, `${width}: order of control ${i}`).toBeGreaterThan(mid[i - 1][0]);
    }
    const tree = await page.locator('#tree').boundingBox(), aside = await page.locator('aside').boundingBox();
    expect(aside.x).toBeGreaterThanOrEqual(tree.x + tree.width);
  }
}
async function nothingCut(page, width, menus) {
  await page.setViewportSize({ width, height: 800 });
  await expect.poll(() => page.evaluate(() => [document.documentElement, document.querySelector('header'), document.querySelector('#view')].map(e => e.scrollWidth - e.clientWidth)), `${width}`).toEqual([0, 0, 0]);
  const tree = await page.locator('#tree').boundingBox(), aside = await page.locator('aside').boundingBox();
  expect(aside.y).toBeGreaterThanOrEqual(tree.y + tree.height);
  for (const l of await page.locator('#caps span, header button:visible, header summary:visible, header select').all())
    expect(inside(await l.boundingBox(), width, 800), `${width}: ${await l.textContent()}`).toBe(true);
  for (const menu of menus) {
    await page.locator(menu + ' > summary').click();
    await expect.poll(async () => inside(await page.locator(menu + ' .menu-list').boundingBox(), width, 800), menu).toBe(true);
  }
}
const NARROW = [700, 860, 1024, 1199, 390, 320];

test('FR-134: on a desktop the header is one row', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await oneRow(page, VIEWER);
});

for (const width of NARROW) {
  test(`FR-134: at ${width} pixels nothing is cut off and the details stand under the tree`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.goto(page_('fixture.html'));
    await nothingCut(page, width, ['#showMenu']);
  });
}

test('FR-134: the header of edit mode is one row on a desktop, and nothing of it is cut off when narrow', async ({ page }, info) => {
  await open(page, info, { rules: VIEWS });
  await oneRow(page, EDIT);
  await expect(page.locator('#addGroup')).toHaveText('New group', { useInnerText: true });
  const add = page.getByRole('banner').getByRole('button', { name: 'New group' });
  for (const width of NARROW) {
    await nothingCut(page, width, ['#showMenu', '#viewMenu']);
    expect((await add.innerText()).trim()).toBe('+');   // the button keeps its name
    await expect(page.locator('#showMenu')).not.toHaveAttribute('open', '');   // one menu at a time
    await page.keyboard.press('Escape');
  }
});

test('FR-134: Esc closes the menu Show and leads back to its button', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await row(page, 'Main.java').locator('.nm').click();
  await showMenu(page).focus();
  await page.keyboard.press('Enter');
  await expect(page.locator('#optTests')).toBeVisible();
  await page.locator('#optTests').focus();
  await page.keyboard.press('Escape');
  await expect(page.locator('#showMenu')).not.toHaveAttribute('open', '');
  await expect(showMenu(page)).toBeFocused();
  await expect(page.locator('#pbody h2')).toHaveText('Main.java'); // the selection stays
  await showMenu(page).click();
  await page.locator('#caps').click();
  await expect(page.locator('#optTests')).toBeHidden();
});

test('FR-134: the menu Show holds the orders and toggles, and the lines between levels stay', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=1');
  expect(await page.locator('#rows .row.sep').count()).toBeGreaterThan(0);
  await showMenu(page).click();
  const menu = page.locator('#showMenu .menu-list');
  await expect(menu.locator('#sort button:visible')).toHaveText(['Levelize', 'A–Z', 'Lines', 'Elements']);
  for (const name of ['Tests', 'External', 'Parent deps', 'Only groups']) await expect(menu.getByRole('checkbox', { name })).toHaveCount(1);
  await menu.getByRole('button', { name: 'A–Z' }).click();
  await expect(menu.getByRole('button', { name: 'A–Z' })).toHaveAttribute('aria-pressed', 'true');
  await expect(page.locator('#rows .row.sep')).toHaveCount(0);
  const names = (await tree(page)).filter(r => r.endsWith('@2'));
  expect(names).toEqual([...names].sort());
});

test('FR-134: New group is quiet and stands out only while the guide shows', async ({ page }, info) => {
  await open(page, info, emptyViews(info));
  const colour = () => page.locator('#addGroup').evaluate(e => getComputedStyle(e).backgroundColor);
  const accent = await page.locator('#levels button[aria-pressed=true]').evaluate(e => getComputedStyle(e).backgroundColor);
  expect(await colour()).toBe(accent);
  await page.getByRole('button', { name: 'Close the guide' }).click();
  expect(await colour()).not.toBe(accent);
});

test('FR-134: the overview has the numbers of the scan', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await expect(page.locator('#pbody')).toContainText('10 files · 15 types · 45 members · 132 deps');
  await expect(page.locator('#pbody')).toContainText('cycles: 1 group');
});
