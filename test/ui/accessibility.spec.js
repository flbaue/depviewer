// QR-008: WCAG 2.1 A and AA with axe-core, text spacing, control borders and forced colours.
// test/checks/viewer_contrast.py checks the arcs on row colours. While a row is hovered they come with FR-135.
const { test, expect } = require('@playwright/test');
const axe = require('axe-core');
const { page_, row, reach, openPhysical, clickArc, openChecked, strict } = require('./helpers');

async function violations(page, where) {
  if (!await page.evaluate(() => !!window.axe)) await page.evaluate(axe.source);
  const found = await page.evaluate(() => window.axe.run(document, { resultTypes: ['violations'], runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'] })
    .then(r => r.violations.map(v => v.id + ': ' + v.nodes.slice(0, 3).map(n => n.target.join(' ')).join(', '))));
  expect(found, where).toEqual([]);
}

for (const [name, use] of Object.entries({
  light: { colorScheme: 'light' }, dark: { colorScheme: 'dark' },
  'light at 320 pixels': { colorScheme: 'light', viewport: { width: 320, height: 640 } },
  'dark at 320 pixels': { colorScheme: 'dark', viewport: { width: 320, height: 640 } },
})) {
  test.describe(name, () => {
    test.use(use);
    test(`QR-008: axe-core finds nothing in ${name}`, async ({ page }) => {
      await page.goto(page_('fixture-bare.html') + '?level=2');
      await violations(page, 'guide');
      await page.goto(page_('fixture-arch.html') + '?level=4');
      await violations(page, 'overview of a view');
      await page.locator('#rows .row.grp .nm').first().click();
      await violations(page, 'details of a group');
      await page.click('#showMenu > summary');
      await violations(page, 'open menu Show');
      await page.click('#sort button[data-v="loc"]');
      await page.click('#addGroup');
      await violations(page, 'new group being named, sorted by lines');
      await openPhysical(page, 'fixture.html', '?level=2');
      await (await reach(page, 'Order.java')).locator('.nm').click();
      await page.evaluate(() => document.querySelectorAll('#pbody details').forEach(d => { d.open = true; }));
      await violations(page, 'details of a file');
      await clickArc(page, 'Order.java', 'PriceCalculator.java');
      await page.setViewportSize({ width: page.viewportSize().width, height: 480 });
      await page.locator('#pbody li[data-e] button').first().click();
      await violations(page, 'marked reference and the button to the other end');
      await page.locator('#view').evaluate(e => { e.scrollTop = 0; });
      await (await reach(page, 'com.example')).locator('.nm').click();
      await violations(page, 'details of a package');
      await page.click('#viewMenu summary');
      await violations(page, 'details of an arc, open menu');
      await page.goto(page_('viewer.html'));
      await violations(page, 'without data');
    });
    test(`QR-008: axe-core finds nothing in the lists of rules in ${name}`, async ({ page }, info) => {
      const old = v => !/Order\.java$/.test(v.from.path);
      await openChecked(page, info, { rules: strict, accept: old, query: '?level=2' });
      await expect(page.locator('#pbody .accepted')).toBeVisible();
      await violations(page, 'a new violation and accepted ones');
      await page.locator('#pbody .accepted li[data-place] button').first().click();
      await violations(page, 'an accepted place');
      await openChecked(page, info, { rules: strict, accept: () => true, name: 'accepted' });
      await violations(page, 'only accepted violations');
      await openChecked(page, info, { rules: strict, name: 'broken' });
      await violations(page, 'broken rules');
      await page.locator('#pbody li[data-place] button').first().click();
      await violations(page, 'a broken place with the buttons to the others');
      await page.keyboard.press('Escape');
      await page.locator('#view').evaluate(e => { e.scrollTop = 0; });
      await page.locator('#rows .row.grp .nm').first().click();
      await page.locator('#pbody textarea').fill('package:x');
      await violations(page, 'edited patterns');
      await page.locator('#pbody textarea').fill('packages:x');
      await violations(page, 'a line that is no selector');
      await page.locator('#pbody [data-nav=overview]').click();
      await page.locator('#pbody .differs').scrollIntoViewIfNeeded();
      await violations(page, 'groups that differ from the file');
    });
  });
}

test.describe('text spacing', () => {
  test.use({ viewport: { width: 320, height: 640 } });
  test('QR-008: with the text spacing of WCAG 1.4.12 nothing outside the tree scrolls sideways at 320 pixels', async ({ page }) => {
    await openPhysical(page, 'fixture.html', '?level=2');
    await (await reach(page, 'Order.java')).locator('.nm').click();
    await page.addStyleTag({ content: '* { line-height: 1.5 !important; letter-spacing: .12em !important; word-spacing: .16em !important; } p { margin-bottom: 2em !important; }' });
    const wide = await page.evaluate(() => [document.documentElement, ...document.querySelectorAll('header, main, aside, #pbody')]
      .filter(e => e.scrollWidth > e.clientWidth + 1).map(e => e.tagName + '#' + e.id));
    expect(wide).toEqual([]);
    const cut = await page.evaluate(() => [...document.querySelectorAll('header button, header .chk, header .lbl, header select')]
      .filter(e => e.getClientRects().length && e.getBoundingClientRect().right > innerWidth + 1).map(e => e.textContent));
    expect(cut, 'controls beyond the edge').toEqual([]);
  });
});

test.describe('forced colours', () => {
  test.use({ forcedColors: 'active' });
  test('QR-008: with forced colours the active depth, the selected row, rails, anchors and arcs stay visible', async ({ page }) => {
    await page.goto(page_('fixture.html') + '?level=2');
    const css = (selector, prop, pseudo) => page.locator(selector).first().evaluate((e, [p, ps]) => getComputedStyle(e, ps)[p], [prop, pseudo]);
    const canvas = await css('body', 'backgroundColor');
    expect(await page.evaluate(() => matchMedia('(forced-colors: active)').matches)).toBe(true);
    expect(await css('#levels button[aria-pressed=true]', 'backgroundColor')).not.toBe(await css('#levels button[aria-pressed=false]', 'backgroundColor'));
    await (await reach(page, 'Order.java')).locator('.nm').click();
    expect(await css('#rows .row.sel', 'backgroundColor')).not.toBe(canvas);
    expect(await css('#rows .row .rail', 'backgroundColor')).not.toBe(canvas);
    expect(await css('#arcs circle.anc', 'fill')).not.toBe(canvas);
    for (const kind of ['down', 'up', 'cyc']) expect(await css(`#arcs path.arc.${kind}`, 'stroke'), kind).not.toBe(canvas);
  });
});

test('QR-008: the keyboard focus is visible on every tab stop', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  await (await reach(page, 'Order.java')).locator('.nm').click();
  await page.evaluate(() => { document.activeElement.blur(); });
  const seen = new Set();
  for (let i = 0; i < 60; i++) {
    await page.keyboard.press('Tab');
    const s = await page.evaluate(() => {
      const a = document.activeElement;
      if (a === document.body) return null;
      const e = a.id === 'rows' ? a.querySelector('.act') : a, c = getComputedStyle(e);
      return { what: a.id || a.tagName + ' ' + a.textContent.slice(0, 30), visible: c.outlineStyle !== 'none' && parseFloat(c.outlineWidth) >= 2 };
    });
    if (!s) continue; // past the last one
    expect(s.visible, s.what).toBe(true);
    seen.add(s.what);
  }
  expect(seen).toContain('rows');
  expect(seen.size).toBeGreaterThan(15);
});
