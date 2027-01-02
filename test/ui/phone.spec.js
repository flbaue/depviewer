// A phone (spec/wiki/functional-requirements/FR-138-read-the-viewer-on-a-phone.md).
const { test, expect } = require('@playwright/test');
const { page_, row, tree } = require('./helpers');
const { endAll } = require('./editing');
const { VIEWS, open } = require('./drafts');

test.afterEach(endAll);

test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });
const pressed = page => page.locator('#levels [aria-pressed=true]');
const low = (page, sel) => page.evaluate(sel => [...document.querySelectorAll(sel)].filter(e => e.checkVisibility() && e.getBoundingClientRect().height < 43.9)
  .map(e => `${e.id || e.className || e.tagName} ${e.textContent.slice(0, 20)} ${e.getBoundingClientRect().height}`), sel);

test('FR-138: at 390 pixels the view opens at Groups, and rows and controls are 44 pixels high', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await expect(pressed(page)).toHaveText('Groups');
  expect(await tree(page)).toContain('Domain@1');
  await expect(row(page, 'com.example.domain')).toHaveCount(0);
  const controls = 'header button, header select, header summary, header input[type=search], header .chk';
  expect(await low(page, '#rows .row')).toEqual([]);
  expect(await low(page, controls)).toEqual([]);
  for (const menu of ['#showMenu']) { await page.tap(menu + ' > summary'); expect(await low(page, controls)).toEqual([]); await page.keyboard.press('Escape'); }

  await page.locator('#levels button', { hasText: 'Packages' }).tap();
  await row(page, 'com.example.notify').locator('.nm').tap();
  expect(await low(page, 'aside button, aside select, aside summary')).toEqual([]);
});

test('FR-138: at 390 pixels a package gets a group in edit mode', async ({ page }, info) => {
  await open(page, info, { rules: VIEWS });
  await page.tap('#viewMenu > summary');
  expect(await low(page, 'header button, header select, header summary')).toEqual([]);
  await page.keyboard.press('Escape');
  await page.locator('#levels button', { hasText: 'Packages' }).tap();
  await row(page, 'com.example.notify').locator('.nm').tap();
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Core › Service' });
  await page.locator('#levels button', { hasText: 'Groups' }).tap();
  await expect(row(page, 'Not in a group')).toHaveCount(0);
  await expect(row(page, 'Service')).toHaveClass(/\bsel\b/); // it stands for the package now
  await expect(page.locator('#pbody')).toContainText('com.example.notify');
  // Its buttons are in the details only.
  await expect(row(page, 'Service').locator('.gact')).toBeHidden();
  await expect(page.locator('#pbody [data-act]')).toHaveCount(3);
  await expect(page.locator('#addGroup')).toBeInViewport();
  expect(await low(page, 'aside button, aside select, aside summary')).toEqual([]);
  await page.locator('#pbody [data-act=rename]').tap();
  await expect(page.locator('.gname')).toBeFocused();
  expect(await low(page, '.gname')).toEqual([]);
});

test('FR-138: without groups it opens at Packages, a view chosen later opens at Groups, and ?level wins', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  await expect(pressed(page)).toHaveText('Packages');
  await page.goto(page_('fixture.html'));
  await page.selectOption('#viewSel', '');
  await expect(pressed(page)).toHaveText('Packages');
  await page.selectOption('#viewSel', { label: 'Layers' });
  await expect(pressed(page)).toHaveText('Groups');
  await page.goto(page_('fixture.html') + '?level=3');
  await expect(pressed(page)).toHaveText('Types');
});

test('FR-138: turning the phone keeps the depth and the topmost row, and the arcs meet the rows', async ({ page }) => {
  await page.goto(page_('fixture.html') + '?level=4');
  const top = () => page.evaluate(() => { const v = document.querySelector('#view'), r = document.querySelector('#rows .row').getBoundingClientRect().height; return Math.round(v.scrollTop / r); });
  await page.evaluate(() => { document.querySelector('#view').scrollTop = 20 * 44; });
  expect(await top()).toBe(20);
  await page.setViewportSize({ width: 844, height: 390 });
  await expect.poll(() => row(page, 'total()').evaluate(e => e.getBoundingClientRect().height)).toBe(24);
  expect(await top()).toBe(20);
  await expect(pressed(page)).toHaveText('Members');
  await page.setViewportSize({ width: 390, height: 844 });
  await expect.poll(() => page.locator('#rows .row').first().evaluate(e => e.getBoundingClientRect().height)).toBe(44);
  const off = await page.evaluate(() => [...document.querySelectorAll('#arcs circle.anc')].map(c => { const r = document.querySelector(`#rows .row[data-r="${c.dataset.r}"]`).getBoundingClientRect(), a = c.getBoundingClientRect(); return Math.abs(r.top + r.height / 2 - a.top - a.height / 2); }).filter(d => d > 1));
  expect(off).toEqual([]);
});

test('FR-138: the switch of a row has a target of 44 pixels in height', async ({ page }) => {
  await page.goto(page_('fixture.html') + '?level=1');
  let box; // loading and scrolling draw the rows again, and one that is replaced meanwhile cannot be scrolled to and has no box
  await expect(async () => {
    await row(page, 'com.example.notify').scrollIntoViewIfNeeded({ timeout: 1000 });
    box = await row(page, 'com.example.notify').locator('.tog').boundingBox({ timeout: 1000 });
    expect(box).not.toBeNull();
  }).toPass({ timeout: 5000 });
  await page.touchscreen.tap(box.x + box.width / 2, box.y + box.height / 2 + 18);
  await expect(row(page, 'Channel.kt')).toHaveCount(1);
});

test('FR-138: at 320 pixels the captions stand in one row of their own', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 640 });
  await page.goto(page_('fixture.html'));
  const [tops, caps, head, view] = await page.evaluate(() => {
    const box = s => document.querySelector(s).getBoundingClientRect();
    return [[...new Set([...document.querySelectorAll('#caps span')].map(e => Math.round(e.getBoundingClientRect().top)))], box('#caps'), box('header'), box('#view')].map(b => b.top === undefined ? b : { top: b.top, bottom: b.bottom });
  });
  expect(tops).toHaveLength(1);
  await expect(page.locator('#open')).toBeInViewport();
  expect(await page.evaluate(() => document.querySelector('#open').getBoundingClientRect().top - document.querySelector('#viewSel').getBoundingClientRect().top)).toBe(0);
  expect(caps.top).toBeGreaterThanOrEqual(head.bottom - 1);
  expect(view.top).toBeGreaterThanOrEqual(caps.bottom - 1);
});

test('FR-138: in a short window every option of a menu can be reached', async ({ page }, info) => {
  await page.setViewportSize({ width: 667, height: 375 });
  await open(page, info, { rules: VIEWS });
  for (const [menu, last] of [['#showMenu', '.menu-list .chk >> nth=-1'], ['#viewMenu', '.menu-list button >> nth=-1']]) {
    await page.locator(menu + ' > summary').click();
    const list = page.locator(menu + ' .menu-list');
    await expect.poll(() => list.evaluate(e => e.getBoundingClientRect().bottom), menu).toBeLessThanOrEqual(375);
    expect(await list.evaluate(e => e.clientHeight), menu).toBeGreaterThan(88);
    await list.evaluate(e => { e.scrollTop = e.scrollHeight; });
    const box = await page.locator(menu + ' ' + last).boundingBox();
    expect(box.y + box.height, menu).toBeLessThanOrEqual(375);
    await page.keyboard.press('Escape');
  }
  // The room is measured again after a turn.
  await page.setViewportSize({ width: 375, height: 667 });
  await page.locator('#showMenu > summary').click();
  await page.setViewportSize({ width: 667, height: 375 });
  await expect.poll(() => page.locator('#showMenu .menu-list').evaluate(e => e.getBoundingClientRect().bottom)).toBeLessThanOrEqual(375);
});
