// Groups in the details of edit mode (spec/wiki/functional-requirements/FR-137-assign-code-to-a-group-from-the-details.md).
const { test, expect } = require('@playwright/test');
const { page_, row, tree } = require('./helpers');
const { endAll } = require('./editing');
const { VIEWS, open } = require('./drafts');

test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);

const choice = page => page.locator('#pbody select[data-assign]');
const pick = (page, name) => row(page, name).first().locator('.nm').click();
const press = async (page, ...keys) => { for (const k of keys) await page.keyboard.press(k); };
const until = async (page, key, done, what) => { for (let i = 0; i < 80; i++) { if (await done()) return; await page.keyboard.press(key); } throw new Error('not reached: ' + what); };
const under = async (page, name) => { // the group a row is in
  const t = await tree(page), i = t.findIndex(r => r.startsWith(name + '@')), d = +t[i].split('@')[1];
  for (let j = i, at = d; j >= 0; j--) { const [n, x] = t[j].split('@'); if (+x < at) { at = +x; if (await row(page, n).first().evaluate(e => e.classList.contains('grp') || e.classList.contains('free'))) return n; } }
  return null;
};

test('FR-137: with the keyboard alone a package goes to a new group and then to Service', async ({ page }, info) => {
  await open(page, info, { rules: VIEWS });
  await until(page, 'Tab', () => page.evaluate(() => document.activeElement.id === 'rows'), 'the tree');
  await until(page, 'ArrowDown', async () => await page.locator('#rows .row.act .nm').textContent() === 'com.example.notify', 'com.example.notify');
  await press(page, 'Enter');
  const toChoice = () => until(page, 'Tab', () => page.evaluate(() => document.activeElement.matches('#pbody select[data-assign]')), 'the choice');
  await toChoice();
  await press(page, 'n'); // the next choice with this letter, also in a closed list
  await expect(page.locator('#pbody .ask')).toHaveText('Press Enter to create it');
  await press(page, 'Enter');
  await expect(page.locator('.gname')).toBeFocused();
  await page.keyboard.type('Messaging');
  await press(page, 'Enter');
  await expect(page.locator('#rows')).toBeFocused();
  await expect(page.locator('#rows .row.act .nm')).toHaveText('Messaging');
  expect(await under(page, 'com.example.notify')).toBe('Messaging');
  // The package is still selected, with its choice.
  await toChoice();
  await expect(choice(page).locator('option:checked')).toHaveText('Messaging');
  await until(page, 'ArrowUp', async () => await choice(page).locator('option:checked').textContent() === 'Core › Service', 'Service');
  expect(await under(page, 'notify')).toBe('Service');
  await expect(choice(page)).toBeFocused();
});

test('FR-137: modules, packages and files offer every group, none and a new one, members nothing', async ({ page }, info) => {
  await open(page, info, { rules: VIEWS }, '&level=4');
  const all = ['Not in a group', 'Application', 'Core', 'Core › Domain', 'Core › Service', 'Infrastructure', 'New group…'];
  for (const [name, at] of [['fixture', 'Not in a group'], ['com.example.notify', 'Not in a group'], ['Order.java', 'Core › Domain']]) {
    await pick(page, name);
    await expect(choice(page).locator('option')).toHaveText(all);
    await expect(choice(page).locator('option:checked')).toHaveText(at);
  }
  await pick(page, 'total()');
  await expect(choice(page)).toHaveCount(0);
  await expect(page.locator('#pbody .kv')).toContainText('Core › Domain');
  await expect(row(page, 'total()')).not.toHaveAttribute('draggable', 'true');
  // "Not in a group" takes it out.
  await pick(page, 'Order.java');
  await choice(page).selectOption({ label: 'Not in a group' });
  expect(await under(page, 'Order.java')).toBe('Not in a group');
});

test('FR-137: without a view, the choice New group creates a view with the group and the element in it', async ({ page }, info) => {
  await open(page, info, {});
  await pick(page, 'domain');
  await expect(choice(page).locator('option')).toHaveText(['Not in a group', 'New group…']);
  await choice(page).selectOption({ label: 'New group…' });
  await page.keyboard.type('Domain');
  await press(page, 'Enter');
  await expect(page.locator('#viewSel option:checked')).toHaveText('View 1');
  expect((await tree(page)).slice(0, 2)).toEqual(['Domain@0', 'com.example.domain@1']);
  await expect(page.locator('#pbody h2').first()).toHaveText('com.example.domain');
});

test('FR-137: moving through the closed list of groups creates none', async ({ page }, info) => {
  await open(page, info, { rules: VIEWS });
  await pick(page, 'Order.java');
  await choice(page).focus();
  for (let i = 0; i < 6; i++) await press(page, 'ArrowDown');
  await expect(page.locator('#pbody .ask')).toHaveCount(1);
  await expect(page.locator('#rows .row.grp')).toHaveCount(5);
  await press(page, 'ArrowUp');
  await expect(page.locator('#pbody .ask')).toHaveCount(0);
  await expect(choice(page).locator('option:checked')).toHaveText('Infrastructure');
  await press(page, 'ArrowDown', 'Tab'); // leaving it creates none, too
  await expect(page.locator('#pbody .ask')).toHaveCount(0);
  await expect(page.locator('#pbody summary').first()).toBeFocused();
  await press(page, 'Shift+Tab');
  await expect(choice(page)).toBeFocused();
  await expect(choice(page).locator('option:checked')).toHaveText('Infrastructure');
  await expect(page.locator('#rows .row.grp')).toHaveCount(5);
  // The next click counts.
  await choice(page).focus();
  await press(page, 'ArrowDown');
  await expect(page.locator('#pbody .ask')).toHaveCount(1);
  await page.locator('#pbody [data-nav]').click();
  await expect(page.locator('#pbody h2')).toHaveText('Overview');
});

test('FR-137: an answer of the core that comes late leaves the question for a new group', async ({ page }, info) => {
  await open(page, info, { rules: VIEWS });
  const late = [];
  await page.route('**/draft?*', async r => { await new Promise(go => late.push(go)); await r.continue(); });
  const answers = async () => { while (late.length) { const a = page.waitForResponse(/\/draft\?/); late.shift()(); await (await a).finished(); await expect(page.locator('#draft')).not.toHaveAttribute('aria-busy'); } };
  await pick(page, 'Order.java');
  await choice(page).focus();
  for (let i = 0; i < 6; i++) await press(page, 'ArrowDown');
  await expect(page.locator('#pbody .ask')).toHaveCount(1);
  await expect.poll(() => late.length).toBe(1);
  await answers();
  await expect(page.locator('#draftText')).toContainText('Not saved.');
  await expect(page.locator('#pbody .ask')).toHaveCount(1);
  await expect(choice(page).locator('option:checked')).toHaveText('New group…');
  await press(page, 'Enter');
  await page.keyboard.type('Orders');
  await press(page, 'Enter');
  await answers();
  await expect(row(page, 'Orders')).toHaveCount(1);
  expect(await under(page, 'Order.java')).toBe('Orders');
});

test.describe('with a touch screen', () => {
  test.use({ hasTouch: true });
  const heading = page => page.locator('#pbody h2');
  const ways = {
    'a click': async page => { await page.locator('#pbody [data-nav]').click(); await expect(heading(page)).toHaveText('Overview'); },
    'a tap': async page => { await page.locator('#pbody [data-nav]').tap(); await expect(heading(page)).toHaveText('Overview'); },
    'Tab': async page => { await press(page, 'Tab'); await expect(page.locator('#pbody summary').first()).toBeFocused(); },
  };
  for (const [name, leave] of Object.entries(ways)) test(`FR-137: leaving the question for a new group with ${name} shows the answer that waited`, async ({ page }, info) => {
    await open(page, info, { rules: VIEWS });
    let asked;
    const question = new Promise(done => { asked = done; });
    await page.route('**/draft?*', async r => {   // comes after the question, with a name that only the answer has
      await question;
      const response = await r.fetch();
      await r.fulfill({ response, body: (await response.text()).replaceAll('"Application"', '"Answered"') });
    });
    await pick(page, 'Order.java');
    await choice(page).focus();
    for (let i = 0; i < 6; i++) await press(page, 'ArrowDown');
    await expect(page.locator('#pbody .ask')).toHaveCount(1);
    asked();
    await expect(page.locator('#draftText')).toContainText('The last step');
    await expect(page.locator('#pbody .ask')).toHaveCount(1);
    await expect(row(page, 'Application')).toHaveCount(1);
    await leave(page);
    await expect(row(page, 'Answered')).toHaveCount(1);
  });
});

test('FR-137: a member says how its type got its group', async ({ page }) => {
  await page.goto(page_('fixture-arch.html') + '?level=4');
  await pick(page, 'save(Order)');
  await expect(page.locator('#pbody .kv')).toContainText('by pattern');
});
