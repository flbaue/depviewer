// FR-139: the viewer works with the keyboard alone and tells a screen reader what it shows.
const { test, expect } = require('@playwright/test');
const { page_, row, openPhysical, arcList } = require('./helpers');

// The accessible name of the row the tree points to, or null.
const active = page => page.evaluate(() => {
  const e = document.getElementById(document.querySelector('#rows').getAttribute('aria-activedescendant'));
  return e && e.querySelector('.nm').textContent + e.querySelector('.sr').textContent;
});
const activeName = async page => ((await active(page)) || '').split(', ')[0];
const press = async (page, ...keys) => { for (const k of keys) await page.keyboard.press(k); };
const inside = (page, selector) => page.evaluate(s => !!document.activeElement.closest(s), selector);

// Presses a key until `done` holds, as a user would who watches the focus.
async function until(page, key, done, what) {
  for (let i = 0; i < 80; i++) { if (await done()) return; await page.keyboard.press(key); }
  throw new Error('not reached with ' + key + ': ' + what);
}
const tabToTree = page => until(page, 'Tab', () => inside(page, '#rows'), 'the tree');
// The text of the focused control, not of the tree, the panel or the page, which are focused as a whole.
const focusedText = page => page.evaluate(() => document.activeElement.matches('button, summary') ? document.activeElement.textContent : '');

test('FR-139: the reference Order.java:25 is reached with the keyboard alone', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await tabToTree(page);
  await until(page, 'ArrowDown', async () => await activeName(page) === 'Order.java', 'Order.java');
  await press(page, 'Enter');
  await expect(page.locator('#pbody h2')).toContainText('Order.java');
  // Every group of references in the details opens with Enter, and Tab goes through its references.
  await until(page, 'Tab', async () => (await focusedText(page)).includes('PriceCalculator'), 'the references to PriceCalculator');
  if (await page.evaluate(() => document.activeElement.tagName === 'SUMMARY')) await press(page, 'Enter');
  await until(page, 'Tab', async () => /gross\(double\).*Order\.java:25/.test(await focusedText(page)), 'Order.java:25');
  await press(page, 'Enter');
  // Both ends open in the tree. The list stays, with the focus on the reference (FR-135).
  await expect(row(page, 'total()')).toHaveCount(1);
  await expect(row(page, 'gross(double)')).toHaveCount(1);
  expect(await focusedText(page)).toMatch(/gross\(double\).*Order\.java:25/);
  await expect(page.locator('#pbody h2')).toHaveText('Order.java');
});

test('FR-139: the tree is one tab stop, and the arrow keys, Home and End move in it', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=1');
  await tabToTree(page);
  const names = await page.locator('#rows .row .nm').allTextContents();
  expect(await activeName(page)).toBe(names[0]);
  await press(page, 'ArrowUp');
  expect(await activeName(page)).toBe(names[0]);
  await press(page, 'ArrowDown', 'ArrowDown');
  expect(await activeName(page)).toBe(names[2]);
  await press(page, 'End');
  expect(await activeName(page)).toBe(names[names.length - 1]);
  await press(page, 'Home');
  expect(await activeName(page)).toBe(names[0]);
  await press(page, 'Tab');
  expect(await inside(page, '#rows')).toBe(false);
  await press(page, 'Shift+Tab');
  expect(await inside(page, '#rows')).toBe(true);
  expect(await activeName(page)).toBe(names[0]);
});

test('FR-139: Right and Left open and close a row and go to its first child and its parent', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=1');
  await tabToTree(page);
  await until(page, 'ArrowDown', async () => await activeName(page) === 'service', 'service');
  const service = row(page, 'service');
  await expect(service).toHaveAttribute('aria-expanded', 'false');
  await press(page, 'ArrowRight');
  await expect(service).toHaveAttribute('aria-expanded', 'true');
  expect(await activeName(page)).toBe('service');
  await press(page, 'ArrowRight');
  expect(await activeName(page)).toMatch(/\.java$/);
  await press(page, 'ArrowLeft', 'ArrowLeft'); // the file is closed: to its parent, which closes
  expect(await activeName(page)).toBe('service');
  await expect(service).toHaveAttribute('aria-expanded', 'false');
});

test('FR-139: Enter shows the details of a row, Esc clears them and returns from the panel to the tree', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  await tabToTree(page);
  await until(page, 'ArrowDown', async () => await activeName(page) === 'Order.java', 'Order.java');
  await press(page, 'Enter');
  await expect(row(page, 'Order.java')).toHaveAttribute('aria-selected', 'true');
  await press(page, 'Enter'); // a second Enter does not take them away
  await expect(page.locator('#rows [aria-selected=true]')).toHaveCount(1);
  // From the panel itself, the first stop, and from a control in it.
  for (const stop of ['aside', '#pbody']) {
    await press(page, 'Enter');
    await until(page, 'Tab', () => inside(page, stop), stop);
    await press(page, 'Escape');
    await expect(page.locator('#rows [aria-selected=true]')).toHaveCount(0);
    await expect(page.locator('#rows')).toBeFocused();
    expect(await activeName(page)).toBe('Order.java');
  }
});

test('FR-139: rows say their kind, level, references, and whether they are in a cycle or a violation', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=1');
  await expect(page.locator('#rows')).toHaveAttribute('role', 'tree');
  const domain = row(page, 'domain');
  await expect(domain).toHaveAttribute('role', 'treeitem');
  await expect(domain).toHaveAttribute('aria-level', '3');
  await expect(domain).toHaveAttribute('aria-expanded', 'true');
  await expect(domain).toHaveAccessibleName(/^domain ?, Package, .*part of a cycle/);
  await expect(row(page, 'app')).not.toHaveAccessibleName(/cycle/);
  // The numbers are those of the details.
  await domain.locator('.nm').click();
  const sums = (await page.locator('#pbody h3').allTextContents()).map(t => t.match(/^(Depends on|Used by) \((\d+)\)/)).filter(Boolean).map(m => m[2]);
  expect(sums).toHaveLength(2);
  await expect(domain).toHaveAccessibleName(new RegExp(`depends on ${sums[0]}, used by ${sums[1]},`));
  // Position among the siblings, although not every row is in the page.
  const at = await domain.evaluate(e => [+e.ariaPosInSet, +e.ariaSetSize]);
  expect(at[0]).toBeGreaterThan(0);
  expect(at[1]).toBeGreaterThanOrEqual(at[0]);

  await page.evaluate(() => localStorage.clear()); // the physical structure chosen above
  await page.goto(page_('fixture-arch.html') + '?level=2');
  await expect(row(page, 'Order.java')).toHaveAccessibleName(/part of a rule violation/);
  await expect(row(page, 'Channel.kt')).not.toHaveAccessibleName(/violation/);
  await page.goto(page_('fixture-ungrouped.html') + '?level=2');
  await expect(page.locator('#rows .row .sr', { hasText: 'part of a rule violation' })).not.toHaveCount(0);
});

test('FR-139: a screen reader hears the search results and what the panel shows', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  const live = page.locator('#live');
  await expect(live).toHaveAttribute('role', 'status');
  await page.locator('#find').focus();
  await page.keyboard.type('Repository.java');
  await expect(live).toHaveText('2 matches');
  await press(page, 'Enter');
  await expect(live).toHaveText(/^Match 1 of 2: .*Repository\.java/);
  await press(page, 'Enter');
  await expect(live).toHaveText(/^Match 2 of 2: /);
  await page.fill('#find', 'nothing has this name');
  await expect(live).toHaveText('No matches');
  await press(page, 'Escape');
  await expect(live).toHaveText('Search cleared');
  await row(page, 'Order.java').locator('.nm').click();
  await expect(live).toHaveText(/^Details of Order\.java, Source file, depends on \d+, used by \d+/);
  await press(page, 'Escape');
  await expect(live).toHaveText('Selection cleared');
});

test('FR-139: with the keyboard a group is renamed, gets a subgroup and is deleted, and the focus is never lost', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await tabToTree(page);
  await until(page, 'ArrowDown', async () => await activeName(page) === 'Service', 'Service');
  await press(page, 'Enter');
  const button = name => until(page, 'Tab', async () => await focusedText(page) === name && await inside(page, '#pbody'), name);
  await button('Rename');
  await press(page, 'Enter');
  await expect(page.locator('.gname')).toBeFocused();
  await page.keyboard.type('Services');
  await press(page, 'Enter');
  await expect(page.locator('#rows')).toBeFocused();
  expect(await activeName(page)).toBe('Services');

  await press(page, 'Enter');
  await button('+ Sub');
  await press(page, 'Enter');
  await expect(page.locator('.gname')).toBeFocused();
  await page.keyboard.type('Inner');
  await press(page, 'Enter');
  expect(await activeName(page)).toBe('Inner');
  await expect(page.locator('#rows')).toBeFocused();

  await press(page, 'Enter');
  await button('Delete');
  await press(page, 'Enter');
  await expect(row(page, 'Inner')).toHaveCount(0);
  expect(await page.evaluate(() => document.activeElement !== document.body)).toBe(true);
});

test('FR-139: choosing a group in the details keeps the focus on the choice', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await row(page, 'Order.java').locator('.nm').click();
  const choice = page.locator('#pbody select[data-assign]');
  await choice.focus();
  await choice.selectOption({ label: 'Application' });
  await expect(choice).toBeFocused();
  await expect(choice.locator('option:checked')).toHaveText('Application');
});

test('FR-139: Esc closes the open menu before it clears the selection', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  await row(page, 'Order.java').locator('.nm').click();
  await page.locator('#viewMenu summary').focus();
  await press(page, 'Enter', 'Tab', 'Escape');
  await expect(page.locator('#viewMenu')).not.toHaveAttribute('open', '');
  await expect(page.locator('#viewMenu summary')).toBeFocused();
  await expect(row(page, 'Order.java')).toHaveClass(/\bsel\b/);
  await press(page, 'Escape');
  await expect(page.locator('#rows .row.sel')).toHaveCount(0);
});

test('FR-139: the header says which order and depth are on, and Open… is a button', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  const pressed = name => page.getByRole('button', { name, exact: true }).getAttribute('aria-pressed');
  expect([await pressed('Files'), await pressed('Types'), await page.locator('#sort button[data-v=levelize]').getAttribute('aria-pressed')]).toEqual(['true', 'false', 'true']);
  await page.getByRole('button', { name: 'Types', exact: true }).press('Enter');
  expect([await pressed('Files'), await pressed('Types')]).toEqual(['false', 'true']);
  await expect(page.getByRole('combobox', { name: 'View', exact: true })).toHaveCount(1);
  await expect(page.getByRole('searchbox', { name: 'Find', exact: true })).toHaveCount(1);
  const chooser = page.waitForEvent('filechooser');
  await page.locator('#viewMenu > summary').press('Enter');
  await page.getByRole('button', { name: 'Open…' }).press('Enter');
  await chooser;
});

test('FR-139: in a large tree the active row survives scrolling, End and redraws', async ({ page }) => {
  await page.goto(page_('large.html') + '?level=4');
  const total = +await page.evaluate(() => document.body.dataset.rows);
  await page.locator('#rows').focus();
  await press(page, 'Tab', 'Shift+Tab', 'End');
  const activeRow = () => page.evaluate(() => {
    const e = document.getElementById(document.querySelector('#rows').getAttribute('aria-activedescendant'));
    if (!e) return null;
    const r = e.getBoundingClientRect(), v = document.querySelector('#view').getBoundingClientRect();
    return { r: +e.dataset.r, seen: r.top >= v.top - 1 && r.bottom <= v.bottom + 1 };
  });
  expect(await activeRow()).toEqual({ r: total - 1, seen: true });
  await press(page, 'ArrowUp');
  expect(await activeRow()).toEqual({ r: total - 2, seen: true });
  // Scrolled far away the row leaves the page. The next key goes on from it.
  await page.evaluate(() => { document.querySelector('#view').scrollTop = 0; });
  await expect.poll(activeRow).toBe(null);
  await expect(page.locator('#rows')).toBeFocused();
  await press(page, 'ArrowUp');
  expect(await activeRow()).toEqual({ r: total - 3, seen: true });
  await press(page, 'Home');
  expect(await activeRow()).toEqual({ r: 0, seen: true });
});

test('FR-139: coming back to the window keeps the scroll position of the tree', async ({ page }) => {
  await page.goto(page_('large.html') + '?level=4');
  await page.locator('#rows .row .nm').nth(3).click();
  // Playwright keeps the page focused, so the events of leaving and coming back are made here.
  const top = await page.evaluate(() => {
    const v = document.querySelector('#view'), rows = document.querySelector('#rows');
    v.scrollTop = 5000;
    window.dispatchEvent(new Event('blur'));
    rows.dispatchEvent(new FocusEvent('focus'));
    return v.scrollTop;
  });
  expect(top).toBe(5000);
});

test('FR-139: closing a parent with the mouse moves the active row to it, and a click lands on its row', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  await row(page, 'Order.java').locator('.nm').click();
  await row(page, 'domain').locator('.tog').click();
  expect(await activeName(page)).toBe('domain');
  expect((await arcList(page)).length).toBeGreaterThan(0);
  await expect(page.locator('#rows [tabindex="0"]')).toHaveCount(0); // still one tab stop
});
