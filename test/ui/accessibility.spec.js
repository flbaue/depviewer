// QR-008: WCAG 2.1 A and AA with axe-core, text spacing, control borders and forced colours.
// test/checks/viewer_contrast.py checks the arcs on row colours. While a row is hovered they come with FR-135.
const { test, expect } = require('@playwright/test');
const axe = require('axe-core');
const fs = require('fs');
const { page_, row, reach, openPhysical, clickArc, openChecked, strict } = require('./helpers');
const { edit, endAll } = require('./editing');
const { RULES, open } = require('./drafts');

test.afterEach(endAll);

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
      await violations(page, 'sorted by lines');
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
      await expect(page.locator('#pbody .patterns')).toBeVisible();
      await violations(page, 'patterns and rules of a group as text');
    });
    test(`QR-008: axe-core finds nothing while groups are edited in ${name}`, async ({ page }, info) => {
      await open(page, info);
      await page.locator('#levels button', { hasText: 'Packages' }).click();   // a phone starts at Groups
      await page.locator('#rows .nm', { hasText: /app$/ }).click();   // and shortens the names
      await page.locator('#pbody select[data-assign]').selectOption({ label: 'Core › Domain' });
      await expect(page.locator('#pbody .effect')).toBeVisible();
      await violations(page, 'what the last step changed');
      await page.click('#addGroup');
      await violations(page, 'new group being named');
      await page.keyboard.press('Enter');
      await expect(page.locator('#pbody .freecode')).toBeVisible();
      await violations(page, 'the code in no group');
      await page.locator('#rows .row.grp .nm').first().click();
      await page.locator('#pbody textarea').fill('packages:x');
      await page.locator('#find').focus();
      await expect(page.locator('#patNote')).toContainText('Line 1');
      await violations(page, 'a line that is no selector');
      await page.click('#viewMenu summary');
      await violations(page, 'open menu');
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

// Accepting violations in edit mode (FR-154). Runs check in each of its states: the section, the numbers and a failed write.
async function accepting(page, info, check) {
  const file = info.outputPath('baseline.json');
  fs.writeFileSync(file, '["layers|app-not-infra|T:fixture:com.example.app.Main|T:fixture:com.example.infra.Old"]', { mode: 0o444 });
  await page.goto((await edit(info, { rules: RULES, args: ['--baseline', file] })).url);
  const accept = page.getByRole('button', { name: 'Accept current violations…' });
  await accept.scrollIntoViewIfNeeded();
  await check('the section Baseline');
  await accept.click();
  await expect(page.locator('#pbody .rform')).toBeVisible();
  await check('the numbers');
  await page.getByRole('button', { name: 'Write baseline' }).click();
  await expect(page.locator('#strip')).toBeVisible();
  await check('a failed write');
}

for (const colorScheme of ['light', 'dark']) for (const width of [1280, 320]) test(`QR-008: axe-core finds nothing while violations are accepted, ${colorScheme} at ${width} pixels`, async ({ page }, info) => {
  await page.setViewportSize({ width, height: 640 });
  await page.emulateMedia({ colorScheme });
  await accepting(page, info, where => violations(page, where));
});

test('QR-008: with the text spacing of WCAG 1.4.12 accepting violations does not scroll sideways at 320 pixels', async ({ page }, info) => {
  await page.setViewportSize({ width: 320, height: 640 });
  await accepting(page, info, async where => {
    await page.addStyleTag({ content: '* { line-height: 1.5 !important; letter-spacing: .12em !important; word-spacing: .16em !important; } p { margin-bottom: 2em !important; }' });
    expect(await page.evaluate(() => [document.documentElement, ...document.querySelectorAll('main, aside, #pbody, #strip')]
      .filter(e => e.scrollWidth > e.clientWidth + 1).map(e => e.tagName + '#' + e.id)), where).toEqual([]);
    expect(await page.evaluate(() => [...document.querySelectorAll('.base button, .rform button, #strip button')]
      .filter(e => e.getClientRects().length && e.getBoundingClientRect().right > innerWidth + 1).map(e => e.textContent)), where + ': controls beyond the edge').toEqual([]);
  });
});

test('QR-008: with forced colours the selected place and the borders of the buttons stay visible while violations are accepted', async ({ page }, info) => {
  await page.emulateMedia({ forcedColors: 'active' });
  await accepting(page, info, async where => {
    const plain = await page.locator('.base button, .rform .acts button, #strip button').evaluateAll(l => l.filter(e => getComputedStyle(e).borderTopStyle === 'none' || getComputedStyle(e).borderTopColor === getComputedStyle(document.body).backgroundColor).map(e => e.textContent));
    expect(plain, where).toEqual([]);
    if (where !== 'the numbers') return;
    const place = page.locator('.rform button.ref').first(), look = () => place.evaluate(e => { const c = getComputedStyle(e); return [c.backgroundColor, c.outlineStyle, c.fontWeight, c.textDecorationLine].join(); });
    const before = await look();
    await place.click();
    await page.locator('.rform h2').focus();
    await expect(place).toHaveAttribute('aria-current', 'true');
    expect(await look(), where).not.toBe(before);
  });
});

test('QR-008: the keyboard focus is visible on every tab stop while violations are accepted', async ({ page }, info) => {
  await accepting(page, info, async where => {
    const seen = new Set();
    await page.evaluate(() => { document.activeElement.blur(); });
    for (let i = 0; i < 60; i++) {
      await page.keyboard.press('Tab');
      const s = await page.evaluate(() => {
        const a = document.activeElement, c = getComputedStyle(a);
        return a.closest('.base, .rform, #strip') && { what: a.textContent.trim().slice(0, 30), visible: c.outlineStyle !== 'none' && parseFloat(c.outlineWidth) >= 2 };
      });
      if (!s) continue;
      expect(s.visible, `${where}: ${s.what}`).toBe(true);
      seen.add(s.what);
    }
    expect([...seen], where).toContain({ 'the section Baseline': 'Accept current violations…', 'the numbers': 'Write baseline', 'a failed write': 'Write it again' }[where]);
  });
});
