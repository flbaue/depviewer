// Views from an architecture file in the viewer. Each test title names the requirement it checks.
// build/fixture-arch.html: test/fixture with --rules test/fixture-architecture.json.
// build/fixture-forbid.html: the same with a forbid rule from app to infra, a downward arc.
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');

const build = process.env.DEPVIEWER_BUILD || path.resolve(__dirname, '../../build');
const { groupText } = require('./helpers');
const { endAll } = require('./editing');
const { VIEWS, open } = require('./drafts');

test.afterEach(endAll);
const page_ = name => 'file://' + path.join(build, name);
// Selects a row afresh: clicking a selected row would deselect it.
const pick = async (page, name) => { await page.keyboard.press('Escape'); await row(page, name).click(); };
const row = (page, name) => page.locator('.row', { has: page.locator('.nm', { hasText: new RegExp('^' + name.replace(/\./g, '\\.') + '$') }) });

// Clicks the arc whose tooltip is `from → to (count)`.
async function clickArc(page, from, to) {
  const i = await page.evaluate(([from, to]) => {
    for (const h of document.querySelectorAll('#arcs path.hit')) {
      h.dispatchEvent(new MouseEvent('mouseover', { bubbles: true }));
      if (h.textContent.startsWith(`${from} → ${to} (`)) { h.dispatchEvent(new MouseEvent('click', { bubbles: true })); return +h.dataset.a; }
    }
    return -1;
  }, [from, to]);
  expect(i, `arc ${from} → ${to}`).toBeGreaterThanOrEqual(0);
  return page.locator('#arcs path.arc'); // the only one that a selected arc leaves (FR-135)
}

test('FR-041: a pattern assignment shows as by pattern, a drag overrides it, removing the override brings it back', async ({ page }, info) => {
  await open(page, info);
  const select = page.locator('#pbody select[data-assign]');
  await pick(page, 'OrderRepository.java');
  await expect(select).toHaveValue('dom');
  await expect(page.locator('#pbody .kv')).toContainText('by pattern');

  // Drag it onto an ungrouped row: a manual assignment to "no group".
  await row(page, 'OrderRepository.java').dragTo(page.locator('.row:not(.ing)').first());
  await pick(page, 'OrderRepository.java');
  await expect(select).toHaveValue('');
  await expect(page.locator('#pbody .kv')).toContainText('manual (overrides pattern)');

  // The draft keeps the override, and the patterns still apply after a reload.
  await page.reload();
  await pick(page, 'OrderRepository.java');
  await expect(page.locator('#pbody .kv')).toContainText('manual (overrides pattern)');

  await page.getByRole('button', { name: 'Remove the manual assignment' }).click();
  await pick(page, 'OrderRepository.java');
  await expect(select).toHaveValue('dom');
  await expect(page.locator('#pbody .kv')).toContainText('by pattern');
});

test('FR-042: the arc Order → PriceCalculator lists layering, error, exact', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  await clickArc(page, 'Order.java', 'PriceCalculator.java');
  const v = page.locator('#pbody .viol');
  await expect(v.filter({ hasText: 'layering' })).toContainText('error');
  await expect(v.filter({ hasText: 'layering' })).toContainText('exact');
});

test('FR-042: a downward arc with an error violation is drawn as a violation', async ({ page }) => {
  await page.goto(page_('fixture-forbid.html'));
  const arc = await clickArc(page, 'Main.java', 'InMemoryOrderRepository.java');
  await expect(arc).toHaveClass(/\bviol\b/);
  await expect(page.locator('#pbody .viol').filter({ hasText: 'no-app-infra' })).toContainText('error');
});

test('FR-041: an element excluded with "!" stays out of a group assigned by hand to its package, as in check', async ({ page }) => {
  // build/fixture-exclude.html: dom has only "!path:**/Status.java", and com.example.domain is assigned to dom by hand.
  await page.goto(page_('fixture-exclude.html'));
  await pick(page, 'Order.java');
  await expect(groupText(page)).toHaveText('Core › Domain');
  await pick(page, 'Status.java');
  await expect(groupText(page)).toHaveText('Not in a group');
});

test('FR-041: patterns and manual assignments at different levels place files as check does', async ({ page }) => {
  // build/fixture-levels.html: com.example.domain is assigned to svc by hand; dom selects it and its
  // subpackage event by pattern and excludes Status.java. check puts OrderPlaced.java in dom, Status.java in svc.
  await page.goto(page_('fixture-levels.html'));
  await pick(page, 'OrderPlaced.java');
  await expect(groupText(page)).toHaveText('Core › Domain by pattern');
  await pick(page, 'Status.java');
  await expect(groupText(page)).toContainText('Core › Service');
  await pick(page, 'Order.java');
  await expect(groupText(page)).toContainText('Core › Service');
});

test('FR-040: an element in no group shows its no-ungrouped violation', async ({ page }) => {
  await page.goto(page_('fixture-ungrouped.html'));
  await pick(page, 'com.example.notify');
  await expect(page.locator('#pbody .viol').filter({ hasText: 'all-grouped' })).toContainText('error');
});

test('FR-023: a merged package row stands for its innermost package', async ({ page }, info) => {
  // com.example.notify is one row for the chain com › example › notify; picking a group assigns notify only.
  await open(page, info, { rules: VIEWS });
  await pick(page, 'com.example.notify');
  await expect(page.locator('#pbody select[data-assign]')).toHaveAttribute('data-assign', 'P:fixture:com.example.notify');
});

// build/fixture-found.html: a scan without options of a copy of test/fixture with an architecture.json.
test('FR-157: a plain scan shows the groups and violations of the architecture.json it finds', async ({ page }) => {
  await page.goto(page_('fixture-found.html'));
  await expect(page.locator('#viewSel option:checked')).toHaveText('Layers');
  await pick(page, 'OrderRepository.java');
  await expect(page.locator('#pbody .kv')).toContainText('Core › Domain by pattern');
  await page.keyboard.press('Escape');   // a selection hides the arcs of other elements
  await clickArc(page, 'Order.java', 'PriceCalculator.java');
  await expect(page.locator('#pbody .viol').filter({ hasText: 'layering' })).toContainText('error');
});
