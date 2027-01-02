// FR-151: what the details of edit mode say after a step, a new group, and a pattern with a wrong word.
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const { row, tree } = require('./helpers');
const { endAll } = require('./editing');
const { RULES, NOTIFY, IN_NOTIFY, VIEWS, open, button, text, problem, field, select, groupOf, exported } = require('./drafts');

test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);

const pbody = page => page.locator('#pbody');
const effect = page => page.locator('#pbody .effect');
const choice = page => page.locator('#pbody select[data-assign]');
const free = page => page.locator('#pbody .freecode li');
const add = (page, name) => pbody(page).getByRole('button', { name: `Add ${name}`, exact: true });
const names = async page => (await tree(page)).map(x => x.replace(/@\d+$/, ''));
async function newGroup(page, name) {
  await page.click('#addGroup');
  await page.keyboard.type(name);
  await page.keyboard.press('Enter');
}
const shot = async (page, name) => { if (process.env.SHOTS) await page.screenshot({ path: path.join(process.env.SHOTS, name + '.png') }); };

const WAYS = {
  'a choice in the details': page => choice(page).selectOption({ label: 'Core › Domain' }),
  'a drag': page => row(page, NOTIFY).dragTo(row(page, 'Domain')),
};
for (const [how, move] of Object.entries(WAYS)) test(`FR-151: after ${how} the details show the violations it added, their rules and Undo`, async ({ page }, info) => {
  await open(page, info);
  await select(page, NOTIFY);
  await expect(effect(page)).toHaveCount(0);
  await move(page);
  await expect(effect(page)).toContainText('This step added 17 violations');
  await expect(effect(page)).toContainText('domain-pure');
  await expect(effect(page)).toContainText('Domain may only depend on Domain, ext:java.**');
  await expect(pbody(page).locator('h2')).toHaveText(IN_NOTIFY);
  const places = effect(page).locator('li');
  expect(await places.count()).toBeGreaterThan(1);
  await expect(places.first()).toContainText(/\.kt:\d+/);
  // The package was open and stays open.
  expect(await names(page)).toEqual(expect.arrayContaining(['Channel.kt', 'Notifications.kt']));
  await shot(page, `effect-${how.replace(/ /g, '-')}`);
  await effect(page).getByRole('button', { name: 'Undo' }).click();
  await expect.poll(() => groupOf(page, NOTIFY)).toBe('Not in a group');
  await expect(text(page)).toHaveText('No changes in your draft. The last step removed 17 violations.');
  await expect(effect(page)).toHaveCount(0);
  expect(await names(page)).toEqual(expect.arrayContaining(['Channel.kt', 'Notifications.kt']));
});

test('FR-151: the effect goes with another selection, and with the next step', async ({ page }, info) => {
  await open(page, info);
  await select(page, NOTIFY);
  await choice(page).selectOption({ label: 'Core › Domain' });
  await expect(effect(page)).toBeVisible();
  await select(page, 'Main.java');
  await expect(effect(page)).toHaveCount(0);
  await select(page, IN_NOTIFY);
  await expect(effect(page)).toHaveCount(0);
  await choice(page).selectOption({ label: 'Application' });
  await expect(effect(page)).toContainText('removed 17 violations');
  await expect(effect(page)).toContainText('domain-pure');
  await choice(page).selectOption({ label: 'Core › Domain' });
  await expect(effect(page)).toContainText('added 17 violations');
  await page.keyboard.press('Control+z');
  await expect(effect(page)).toHaveCount(0);
  await choice(page).selectOption({ label: 'Core › Service' });   // it changes no violation of Not in a group
  await expect(text(page)).toContainText('Not saved.');
  await expect(text(page)).toContainText('The last step');
});

test('FR-151: a step shows in the details of the selected group, and a place of it leads to its arc', async ({ page }, info) => {
  await open(page, info);
  await select(page, 'Domain');
  await field(page).fill(`package:com.example.domain.**\ntype:**Repository@interface\npackage:${NOTIFY}`);
  await pbody(page).locator('h2').click();
  await expect(effect(page)).toContainText('This step added 17 violations');
  await expect(pbody(page).locator('h2')).toContainText('Domain');
  await effect(page).locator('li button').first().click();
  await expect(pbody(page).locator('h2').first()).toContainText('Channel.kt');
  await expect(pbody(page)).toContainText(/arcs are hidden/);
  await expect(effect(page)).toHaveCount(0);
  await select(page, 'Infrastructure');
  await row(page, IN_NOTIFY).dragTo(row(page, 'Application'));   // another group than the selected one
  await expect(text(page)).toContainText('removed 17 violations');
  await expect(effect(page)).toHaveCount(0);
});

test('FR-151: of more than 20 violations the details show 20, and Show all leads to the next one', async ({ page }, info) => {
  const dir = info.outputPath('fixture'), errors = [];
  page.on('pageerror', x => errors.push(x.message));
  await open(page, info, { dir, rules: RULES, before: () => {
    fs.mkdirSync(path.join(dir, 'src/main/java/many'), { recursive: true });
    for (let i = 0; i < 24; i++) fs.writeFileSync(path.join(dir, `src/main/java/many/A${i}.java`), `package many;\nclass A${i} { com.example.service.OrderService s; }\n`);
  } });
  await select(page, 'many');
  await choice(page).selectOption({ label: 'Core › Domain' });
  const places = effect(page).locator('li button');
  await expect(places).toHaveCount(20);
  await effect(page).getByRole('button', { name: /^Show all \d+$/ }).click();
  expect(await places.count()).toBeGreaterThan(20);
  await expect(places.nth(20)).toBeFocused();
  expect(errors).toEqual([]);
});

test('FR-151: a closed package stays closed in its new group', async ({ page }, info) => {
  await open(page, info);
  await row(page, NOTIFY).locator('.tog').click();
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Service');
  await expect(text(page)).toContainText('The last step');
  expect(await names(page)).not.toContain('Channel.kt');
  for (const [step, group] of [['Undo', 'Not in a group'], ['Redo', 'Service']]) {
    await button(page, step).click();
    await expect.poll(() => groupOf(page, NOTIFY.slice(12))).toBe(group);
    expect(await names(page), step).not.toContain('Channel.kt');
  }
});

test('FR-151: the effect of a step goes at once with the next one, also when that gets no answer', async ({ page }, info) => {
  const e = await open(page, info);
  await select(page, NOTIFY);
  await choice(page).selectOption({ label: 'Core › Domain' });
  await expect(effect(page)).toBeVisible();
  let go;
  await page.route('**/draft?*', async r => { await new Promise(done => { go = done; }); await r.continue(); });
  await choice(page).selectOption({ label: 'Application' });
  await expect.poll(() => !!go).toBe(true);
  await expect(effect(page)).toHaveCount(0);
  go();
  await expect(effect(page)).toContainText('removed 17 violations');
  await page.unroute('**/draft?*');
  await e.end();
  await choice(page).selectOption({ label: 'Core › Domain' });
  await expect(problem(page)).toContainText('Your last step is only in this page.');
  await expect(effect(page)).toHaveCount(0);
});

test('FR-151: after a reference in the details, Add and Show more still work on the group', async ({ page }, info) => {
  const dir = info.outputPath('fixture'), errors = [];
  page.on('pageerror', x => errors.push(x.message));
  await open(page, info, { dir, before: () => {
    for (let i = 0; i < 24; i++) {
      fs.mkdirSync(path.join(dir, `src/main/java/many/p${i}`), { recursive: true });
      fs.writeFileSync(path.join(dir, `src/main/java/many/p${i}/A${i}.java`), `package many.p${i};\nclass A${i} {}\n`);
    }
  } });
  await page.getByRole('button', { name: 'Start with an empty view' }).click();
  await newGroup(page, 'Core');
  await add(page, 'com.example.domain').click();
  await expect(text(page)).toContainText('The last step');
  const reference = pbody(page).locator('li[data-e] button').last();
  const follow = () => expect(async () => {
    await pbody(page).locator('details').evaluateAll(l => l.forEach(d => { d.open = true; }));
    await reference.click({ timeout: 1000 });
  }).toPass();
  await follow();
  await pbody(page).getByRole('button', { name: /^Show \d+ more$/ }).click();
  await expect(free(page)).toHaveCount(28);
  await follow();
  await add(page, 'many.p0').click();
  await expect.poll(() => groupOf(page, 'many.p0')).toBe('Core');
  await expect(free(page)).toHaveCount(27);
  expect(errors).toEqual([]);
});

test('FR-151: the list goes into a type with a grouped one inside, and says what cannot be added alone', async ({ page }, info) => {
  const rules = info.outputPath('nested.json'), dir = info.outputPath('fixture');
  fs.writeFileSync(rules, JSON.stringify({ version: 1, current: 'v', views: [{ id: 'v', name: 'V', groups: [{ id: 'a', name: 'A', match: ['package:com.example.**'] }, { id: 'b', name: 'B' }],
    assign: { 'T:fixture:zz.Out.In': 'a' } }] }));
  await open(page, info, { dir, rules, before: () => {
    fs.mkdirSync(path.join(dir, 'src/main/java/zz'), { recursive: true });
    fs.writeFileSync(path.join(dir, 'src/main/java/zz/Out.java'), 'package zz;\nclass Out { static class In {} static class Two {} }\n');
  } });
  await select(page, 'B');
  await expect(add(page, 'zz.Out.Two').or(add(page, 'Two'))).toBeVisible();
  await expect(free(page).filter({ hasText: 'Out.java' })).toHaveCount(0);
  for (const left = free(page); await left.count();) { const n = await left.count(); await left.first().getByRole('button').click(); await expect(left).toHaveCount(n - 1); }
  await expect(pbody(page).locator('.freecode')).toContainText('The other code in no group shares a file or a type with code of another group.');
});

test('FR-151: a new group shows its details and the code in no group, and Add puts it in', async ({ page }, info) => {
  await open(page, info);
  await newGroup(page, 'Messages');
  await expect(pbody(page).locator('h2')).toHaveText('Messages');
  await expect(pbody(page)).toContainText('This group is empty.');
  await expect(free(page)).toHaveCount(1);
  await expect(free(page)).toContainText('2 files');
  await shot(page, 'new-group');
  await add(page, NOTIFY).click();
  await expect.poll(() => groupOf(page, NOTIFY)).toBe('Messages');
  await expect(pbody(page).locator('h2')).toHaveText('Messages');
  await expect(free(page)).toHaveCount(0);
  await expect(pbody(page).locator('.freecode')).toContainText('No other code is in no group.');
  await select(page, NOTIFY);
  await select(page, 'Messages');
  await expect(pbody(page).locator('.freecode')).toHaveCount(0);
});

test('FR-151: with the keyboard the list of code stays after Add, and the focus on its next entry', async ({ page }, info) => {
  await open(page, info, {});
  await page.getByRole('button', { name: 'Start with an empty view' }).click();
  await newGroup(page, 'Core');
  await expect(free(page)).toHaveCount(6);
  await expect(add(page, 'com.example.domain')).toBeVisible();
  await add(page, 'com.example.domain').focus();
  await page.keyboard.press('Enter');
  await expect(text(page)).toContainText('The last step');
  await expect(free(page)).toHaveCount(4);   // what is inside the package came along
  await expect(pbody(page).locator('button[data-add]:focus')).toHaveCount(1);
  await page.keyboard.press('Enter');
  await expect(free(page)).toHaveCount(3);
  const v = (await exported(page)).views[0];
  expect(Object.values(v.assign)).toEqual([v.groups[0].id, v.groups[0].id]);
});

test('FR-151: the list leaves code alone that a package has in another group', async ({ page }, info) => {
  const rules = info.outputPath('part.json');
  fs.writeFileSync(rules, JSON.stringify({ version: 1, current: 'v', views: [{ id: 'v', name: 'V', groups: [{ id: 'a', name: 'A', color: '#577590' }, { id: 'b', name: 'B', color: '#2a9d8f' }],
    assign: { 'F:fixture:src/main/java/com/example/domain/Order.java': 'a' } }] }));
  await open(page, info, { rules });
  await select(page, 'B');
  await expect(add(page, 'com.example.domain')).toHaveCount(0);
  await add(page, 'src/main/java/com/example/domain/Status.java').click();
  await expect.poll(() => groupOf(page, 'Status.java')).toBe('B');
  expect(await groupOf(page, 'Order.java')).toBe('A');
  await select(page, 'A');
  await expect(pbody(page).locator('.freecode')).toHaveCount(0);
});

test('FR-151: the list shows 20 entries and offers the rest', async ({ page }, info) => {
  const dir = info.outputPath('fixture');
  await open(page, info, { dir, before: () => {
    for (let i = 0; i < 24; i++) {
      fs.mkdirSync(path.join(dir, `src/main/java/many/p${i}`), { recursive: true });
      fs.writeFileSync(path.join(dir, `src/main/java/many/p${i}/A${i}.java`), `package many.p${i};\nclass A${i} {}\n`);
    }
  } });
  await page.getByRole('button', { name: 'Start with an empty view' }).click();
  await newGroup(page, 'Core');
  await expect(free(page)).toHaveCount(20);
  await pbody(page).getByRole('button', { name: 'Show 10 more' }).click();
  await expect(free(page)).toHaveCount(30);
  await expect(pbody(page).getByRole('button', { name: /^Show \d+ more$/ })).toHaveCount(0);
});

test('FR-151: a wrong word before the colon gets a suggestion that one button takes', async ({ page }, info) => {
  await open(page, info);
  await select(page, 'Service');
  const use = pbody(page).getByRole('button', { name: /^Use it/ });
  for (const line of [NOTIFY, 'foo:' + NOTIFY, 'pkg:']) {
    await field(page).fill('package:com.example.service.**\n' + line);
    await pbody(page).locator('h2').click();
    await expect(page.locator('#patNote')).toContainText('Line 2 must start with module, package');
    await expect(use).toHaveCount(0);
  }
  await field(page).fill(`package:com.example.service.**\npkg:${NOTIFY}`);
  await pbody(page).locator('h2').click();
  await expect(page.locator('#patNote')).toContainText(`Did you mean package:${NOTIFY}?`);
  await shot(page, 'suggestion');
  await use.click();
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Service');
  await expect(field(page)).toHaveValue(`package:com.example.service.**\npackage:${NOTIFY}`);
  await expect(field(page)).toBeFocused();
  await expect(page.locator('#patNote')).toBeEmpty();
});

test('FR-151: abbreviations and typos lead to their word, markup stays text, and each line has its button', async ({ page }, info) => {
  await open(page, info);
  await select(page, 'Service');
  const right = { 'mod:a': 'module:a', 'Package:a': 'package:a', 'pacakge:a': 'package:a', '!pth:a/**': '!path:a/**', 'tpye:A': 'type:A', 'exts:<b>x</b>': 'ext:<b>x</b>' };
  await field(page).fill(Object.keys(right).join('\n'));
  await pbody(page).locator('h2').click();
  await expect(page.locator('#patNote code')).toHaveText(Object.values(right));
  await expect(page.locator('#patNote b b')).toHaveCount(0);
  await pbody(page).getByRole('button', { name: /^Use it/ }).nth(1).click();
  await expect(field(page)).toHaveValue(Object.keys(right).join('\n').replace('Package:a', 'package:a'));
  await expect(page.locator('#patNote code')).toHaveCount(5);
});

test('FR-151: Save names the group and the line that it left out', async ({ page }, info) => {
  const e = await open(page, info);
  await select(page, 'Service');
  await field(page).fill(`package:com.example.service.**\npkg:${NOTIFY}\npath:x/**`);
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to ');
  await expect(problem(page)).toHaveText(`Not in the file: line 2 in the patterns of Service (pkg:${NOTIFY}).`);
  const saved = fs.readFileSync(path.join(e.dir, 'architecture.json'), 'utf8');
  expect(saved).toContain('path:x/**');
  expect(saved).not.toContain('pkg:');
});
