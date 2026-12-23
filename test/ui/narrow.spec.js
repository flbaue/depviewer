// QR-008: the viewer reads well in light, dark and on a narrow screen. Each scenario runs in light
// and dark: at 320 CSS pixels the page needs no sideways scrolling outside the tree, and the text the
// browser draws reaches a contrast of 4.5:1 against its background (WCAG AA).
const { test, expect } = require('@playwright/test');
const { page_, row, reach, openPhysical } = require('./helpers');

// Every visible text element: its colour, the first opaque background behind it and the contrast.
const contrasts = page => page.evaluate(() => {
  // A mixed colour, as of a group's row, reads color(srgb 0.9 0.8 0.7).
  const rgb = s => (s.match(/[\d.]+/g) || []).map((v, i) => s.startsWith('color(') && i < 3 ? v * 255 : +v);
  const lum = ([r, g, b]) => [r, g, b].map(v => { v /= 255; return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4; })
    .reduce((s, v, i) => s + v * [0.2126, 0.7152, 0.0722][i], 0);
  const bg = el => {
    for (let e = el; e; e = e.parentElement) {
      const c = rgb(getComputedStyle(e).backgroundColor);
      if (c.length === 3 || (c.length === 4 && c[3] === 1)) return c.slice(0, 3);
    }
    return [255, 255, 255];
  };
  const out = [];
  for (const el of document.querySelectorAll('header *, #rows .nm, #rows .metric, #pbody *')) {
    const own = [...el.childNodes].some(n => n.nodeType === 3 && n.textContent.trim());
    if (!own || !el.getClientRects().length || getComputedStyle(el).visibility === 'hidden') continue;
    const fg = rgb(getComputedStyle(el).color).slice(0, 3), b = bg(el);
    const [hi, lo] = [lum(fg), lum(b)].sort((x, y) => y - x);
    out.push({ text: el.textContent.trim().slice(0, 30), ratio: +((hi + 0.05) / (lo + 0.05)).toFixed(2) });
  }
  return out;
});

// The parts outside the tree that scroll sideways, and how far the page does.
const overflows = page => page.evaluate(() => ({
  page: document.documentElement.scrollWidth - document.documentElement.clientWidth,
  parts: [...document.querySelectorAll('header, main, aside, #pbody')]
    .filter(e => e.scrollWidth > e.clientWidth + 1 && getComputedStyle(e).overflowX !== 'hidden').map(e => e.tagName + '#' + e.id),
}));

for (const colorScheme of ['light', 'dark']) {
  test.describe(`QR-008 in ${colorScheme}`, () => {
    test.use({ colorScheme, viewport: { width: 320, height: 640 } });

    test('QR-008: at 320 pixels the page needs no sideways scrolling outside the tree', async ({ page }) => {
      await openPhysical(page, 'fixture.html', '?level=2');
      await (await reach(page, 'Order.java')).click();
      const overflow = await overflows(page);
      expect(overflow.page, 'sideways scrolling of the page').toBeLessThanOrEqual(0);
      expect(overflow.parts, 'parts outside the tree that scroll sideways').toEqual([]);
    });

    test('QR-008: text reaches a contrast of 4.5:1', async ({ page }) => {
      await openPhysical(page, 'fixture.html', '?level=2');
      await (await reach(page, 'Order.java')).click();
      expect(await page.evaluate(() => matchMedia('(prefers-color-scheme: dark)').matches)).toBe(colorScheme === 'dark');
      const all = await contrasts(page);
      expect(all.length).toBeGreaterThan(20);
      expect(all.filter(c => c.ratio < 4.5)).toEqual([]);
    });

    test('QR-008: the guide for first-time users fits and has the contrast', async ({ page }) => {
      await page.goto(page_('fixture-bare.html') + '?level=2');
      await expect(page.locator('#pbody .guide')).toBeVisible();
      expect(await overflows(page)).toEqual({ page: 0, parts: [] });
      expect((await contrasts(page)).filter(c => c.ratio < 4.5)).toEqual([]);
    });
  });
}
