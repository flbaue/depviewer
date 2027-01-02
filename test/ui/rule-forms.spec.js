// FR-152: rules are listed, added, changed and deleted with forms in edit mode. The core counts what a rule breaks before it is in the draft.
const { test, expect } = require('@playwright/test');
const { spawnSync } = require('child_process');
const axe = require('axe-core');
const fs = require('fs');
const path = require('path');
const { row } = require('./helpers');
const { endAll, root, build } = require('./editing');
const { open, button, text, select, RULES, exported, groups } = require('./drafts');

test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);
const errors = [];
test.beforeEach(({ page }) => { errors.length = 0; page.on('pageerror', e => errors.push(e.message)); });
test.afterEach(() => expect(errors).toEqual([]));

const body = page => page.locator('#pbody');
const press = (page, name) => body(page).getByRole('button', { name, exact: true }).click();
const heading = page => body(page).locator('h2').first();
const count = page => page.locator('#ruleCount');
const put = page => press(page, 'Put into the draft');
const list = page => body(page).locator('.rules .rule');
const listed = (page, id) => list(page).filter({ has: page.locator('b', { hasText: new RegExp(`^${id}$`) }) });
const add = async (page, kind) => { await press(page, 'Add rule'); await body(page).locator('.kindOf', { hasText: kind }).click(); };
const pick = (page, label, option) => body(page).getByLabel(label, { exact: true }).selectOption({ label: option });
const rulesNow = async page => (await exported(page)).views[0].rules;
// The violations of one rule that depviewer check reports for the architecture file of the project.
const checked = (e, rule) => JSON.parse(spawnSync(path.join(build, 'depviewer-go'), ['check', '--allow-incomplete', '--format', 'json', '--model', path.join(build, 'fixture.json'), '--rules', path.join(e.dir, 'architecture.json')],
  { cwd: root, env: { ...process.env, DEPVIEWER_HOME: root }, encoding: 'utf8' }).stdout).violations.filter(v => v.rule === rule).length;

const FORMS = {
  layers: { id: 'layers', n: 13, fill: async page => { await press(page, 'Move Domain up'); await press(page, 'Remove Application'); } },
  forbid: { id: 'forbidden', n: 1, fill: async page => { await pick(page, 'Add to: Code in', 'Core › Domain'); await pick(page, 'Add to: may not depend on', 'Core › Service'); } },
  'allow-only': { id: 'allowed', n: 6, fill: async page => { await pick(page, 'Add to: Code in', 'Core › Domain'); await pick(page, 'Add to: may only depend on', 'Core › Domain'); } },
  independent: { id: 'independent-groups', n: 0, fill: async page => { await body(page).getByLabel('Application').check(); await body(page).getByLabel('Core').check(); } },
  'no-cycles': { id: 'no-cycles', n: 1, fill: async () => {} },
  'no-ungrouped': { id: 'all-in-groups', n: 1, fill: async () => {} },
};
for (const [kind, { id, fill }] of Object.entries(FORMS)) test(`FR-152: the form for ${kind} shows the number of violations that check gives after a save`, async ({ page }, info) => {
  const e = await open(page, info);
  await add(page, kind);
  await expect(heading(page)).toHaveText('New rule');
  await expect(heading(page)).toBeFocused();
  await fill(page);
  await expect(count(page)).toHaveText(/violation/);
  await page.waitForTimeout(300);   // the answer to the last change
  const shown = await count(page).textContent(), n = shown.startsWith('No ') ? 0 : parseInt(shown, 10);
  await put(page);
  await expect(listed(page, id)).toContainText(shown);
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  expect(n).toBe(checked(e, id));
  if (!['independent'].includes(kind)) expect(n).toBeGreaterThan(0);
});

test('FR-152: the panel lists the rules with severity and number of violations, and leads to the places', async ({ page }, info) => {
  await open(page, info);
  await expect(body(page).locator('.rules h3')).toHaveText('Rules (3)');
  await expect(listed(page, 'layering')).toContainText('error');
  await expect(listed(page, 'layering')).toContainText('Application › Infrastructure › Service › Domain');
  await expect(listed(page, 'layering')).toContainText('1 violation');
  await listed(page, 'layering').locator('summary').click();
  await listed(page, 'layering').locator('li[data-place] button').click();
  await expect(heading(page)).toHaveText('Order.java');
  await press(page, 'Overview');
  await expect(listed(page, 'layering').locator('li[data-place] button')).toBeFocused();
  await page.locator('#focus').getByRole('button', { name: 'Cycles' }).click();
  await expect(list(page)).toHaveCount(3);
});

test('FR-152: the arc from Domain to Service opens a filled-in form, and the rule joins the draft as one step', async ({ page }, info) => {
  await open(page, info);
  await page.locator('#levels').getByRole('button', { name: 'Groups' }).click();
  await listed(page, 'layering').locator('summary').click();
  await listed(page, 'layering').locator('li[data-place] button').click();
  await expect(heading(page)).toHaveText('Order.java');
  await press(page, 'Forbid this dependency…');
  await expect(body(page).locator('[data-part=from] .nm')).toHaveText(['Domain']);
  await expect(body(page).locator('[data-part=to] .nm')).toHaveText(['Service']);
  await expect(body(page).getByLabel('Name')).toHaveValue('no-domain-to-service');
  await expect(count(page)).toHaveText(/^\d+ violations?/);
  await expect(page.locator('#ruleBreaks li')).toHaveCount(1);
  await put(page);
  await expect(listed(page, 'no-domain-to-service')).toContainText('Domain may not depend on Service');
  expect((await rulesNow(page))[3]).toEqual({ id: 'no-domain-to-service', kind: 'forbid', from: ['dom'], to: ['svc'] });
  await button(page, 'Undo').click();
  await expect(list(page)).toHaveCount(3);
  await expect(text(page)).toHaveText(/^No changes in your draft\./);
});

test('FR-152: cancelling a form leaves the draft and its steps unchanged', async ({ page }, info) => {
  await open(page, info);
  const before = await exported(page);
  await press(page, 'Edit layering');
  await press(page, 'Move Domain up');
  await body(page).getByLabel('Name').fill('other');
  await expect(text(page)).toContainText('It is not in the draft yet');
  await expect(page.locator('#arcs path.viol').first()).toBeAttached();
  await press(page, 'Cancel');
  await expect(body(page).getByRole('button', { name: 'Edit layering' })).toBeFocused();
  await expect(text(page)).toHaveText('No changes in your draft.');
  await expect(button(page, 'Undo')).toHaveAttribute('aria-disabled', 'true');
  await expect(listed(page, 'layering')).toContainText('1 violation');
  expect(await exported(page)).toEqual(before);
});

test('FR-152: the rule against cycles that init writes can be changed to files', async ({ page }, info) => {
  await open(page, info, {});
  await page.getByRole('button', { name: 'Start with a draft' }).click();
  await press(page, 'Overview');   // from the next steps to the rules (FR-150)
  await press(page, 'Edit no-cycles');
  await expect(body(page).getByRole('button', { name: 'Packages', exact: true })).toHaveAttribute('aria-pressed', 'true');
  await press(page, 'Files');
  await expect(body(page).getByRole('button', { name: 'Files', exact: true })).toBeFocused();
  await expect(count(page)).toHaveText(/violation/);
  await put(page);
  await expect(listed(page, 'no-cycles')).toContainText('No cycles between files');
  expect((await rulesNow(page)).find(r => r.id === 'no-cycles').level).toBe('file');
});

test('FR-152: deleting a group names the rules that name it and asks what happens to each', async ({ page }, info) => {
  await open(page, info);
  const before = await exported(page), remove = async () => { await select(page, 'Domain'); await body(page).locator('[data-act=delete]').click(); };
  await remove();
  await expect(heading(page)).toHaveText('Delete Domain?');
  await expect(body(page).locator('fieldset legend')).toHaveText(['layering', 'domain-pure']);
  await expect(body(page)).toContainText('Application › Infrastructure › Service');
  await expect(body(page)).toContainText('One side of the rule would be empty, so it is deleted too.');
  expect(await exported(page)).toEqual(before);
  await press(page, 'Cancel');
  await expect(row(page, 'Domain')).toBeVisible();
  await expect(text(page)).toHaveText('No changes in your draft.');
  await press(page, 'Overview');
  await remove();
  await press(page, 'Delete group and apply');
  await expect(row(page, 'Domain')).toHaveCount(0);
  expect((await rulesNow(page)).map(r => [r.id, r.order])).toEqual([['layering', ['app', 'infra', 'svc']], ['no-pkg-cycles', undefined]]);
  await button(page, 'Undo').click();   // one step
  await expect(row(page, 'Domain')).toBeVisible();
  expect(await exported(page)).toEqual(before);
});

test('FR-152: a rule for cycles in one group is deleted with it, unless the user lets it check the whole project', async ({ page }, info) => {
  await open(page, info);
  await press(page, 'Edit no-pkg-cycles');
  await pick(page, 'Where', 'Only in Core');
  await put(page);
  await select(page, 'Core');
  await body(page).locator('[data-act=delete]').click();
  await expect(body(page).getByLabel('Delete the rule')).toBeChecked();
  await expect(body(page)).toContainText('it then checks the whole project');
  await expect(body(page)).toContainText('1 rule deleted');
  await body(page).getByRole('radio', { name: /Change it/ }).check();
  await expect(body(page)).toContainText('1 rule changed');
  await press(page, 'Delete group and apply');
  await expect(row(page, 'Core')).toHaveCount(0);
  expect((await rulesNow(page))[2]).toEqual({ id: 'no-pkg-cycles', kind: 'no-cycles', level: 'package' });
});

test('FR-152: an invalid rule is refused with the message of check and stays out of the draft', async ({ page }, info) => {
  await open(page, info);
  const before = await exported(page), alert = page.locator('#ruleProblem');
  await add(page, 'independent');
  await expect(count(page)).toHaveText('Pick at least two groups');
  await expect(alert).toBeEmpty();
  await put(page);
  await expect(alert).toContainText('view "layers": rule "independent-groups": "groups" needs at least 2 entries');
  await body(page).getByLabel('Application').check();
  await body(page).getByLabel('Service').check();
  await expect(alert).toBeEmpty();
  await body(page).getByLabel('Name').fill('layering');
  await expect(alert).toContainText('rule "layering": the id is used twice in this view');
  await expect(body(page).getByLabel('Name')).toHaveAttribute('aria-invalid', 'true');
  await put(page);
  await expect(heading(page)).toHaveText('New rule');
  await press(page, 'Cancel');
  await add(page, 'no-ungrouped');
  await body(page).getByLabel('Only check (optional)').pressSequentially('packages:x');
  await expect(count(page)).toHaveText('Checking when you leave the field');
  await page.keyboard.press('Tab');
  await expect(alert).toContainText('unknown selector kind "packages"');
  await press(page, 'Cancel');
  expect(await exported(page)).toEqual(before);
});

test('FR-152: a group may only depend on what the user allows, external code included', async ({ page }, info) => {
  await open(page, info);
  await select(page, 'Domain');
  await press(page, 'May only depend on…');
  await expect(body(page).locator('[data-part=to] .nm')).toHaveText(['Domain']);
  await expect(count(page)).toHaveText(/^5 violations/);
  await press(page, 'Allow ext:java.**');
  await expect(count(page)).toHaveText(/^1 violation/);
  await pick(page, 'Add to: may only depend on', 'External code…');
  await expect(body(page).getByLabel('Selector for external code')).toBeFocused();
  await page.keyboard.type('kotlin');
  await page.keyboard.press('Enter');
  await expect(page.locator('#extHelp')).toContainText('is');
  await body(page).getByLabel('Selector for external code').fill('ext:kotlin.**');
  await put(page);   // takes the text that was not added yet
  await expect(listed(page, 'domain-only')).toContainText('Domain may only depend on Domain, ext:java.**, ext:kotlin.**');
  await page.keyboard.press('Control+z');
  await expect(listed(page, 'domain-only')).toHaveCount(0);
});

test('FR-152: options, severity and description are kept, and so is what depviewer does not know', async ({ page }, info) => {
  const file = info.outputPath('own.json'), own = JSON.parse(fs.readFileSync(path.join(root, RULES), 'utf8'));
  Object.assign(own.views[0].rules[1], { 'x-owner': { team: 'a' }, tests: false });
  fs.writeFileSync(file, JSON.stringify(own));
  await open(page, info, { rules: file });
  await press(page, 'Edit domain-pure');
  await press(page, 'Warning');
  await body(page).getByLabel('Why this rule exists (optional)').fill('Because <b>we</b> say so');
  await body(page).locator('[data-more] summary').click();
  await body(page).getByLabel('extends').uncheck();
  await expect(body(page).locator('[data-more]')).toHaveAttribute('open', '');
  await put(page);
  await expect(listed(page, 'domain-pure')).toContainText('warning');
  expect((await rulesNow(page))[1]).toEqual({ ...own.views[0].rules[1], severity: 'warning', description: 'Because <b>we</b> say so', edgeKinds: ['uses', 'implements', 'call', 'new', 'access'] });
  await press(page, 'Edit domain-pure');
  await press(page, 'Delete rule');
  await expect(list(page)).toHaveCount(2);
});

test('FR-152: a view without rules offers its order as layers', async ({ page }, info) => {
  await open(page, info);
  for (const id of ['layering', 'domain-pure', 'no-pkg-cycles']) { await press(page, `Edit ${id}`); await press(page, 'Delete rule'); await expect(listed(page, id)).toHaveCount(0); }
  await expect(body(page)).toContainText('This view has no rules yet');
  await expect(page.locator('#focus')).toBeHidden();
  const order = (await groups(page)).filter(g => g !== 'Core');
  await press(page, 'Use this order as layers');
  await expect(body(page).locator('[data-part=order] .nm')).toHaveText(order);
  await put(page);
  await expect(listed(page, 'layers')).toContainText(order.join(' › '));
  await expect(page.locator('#focus').getByRole('button', { name: 'Rules' })).toHaveAttribute('aria-pressed', 'true');
});

test('FR-152: the keyboard alone makes a rule, and an arrow key in a list adds no group in passing', async ({ page }, info) => {
  await open(page, info);
  await body(page).getByRole('button', { name: 'Add rule' }).focus();
  await page.keyboard.press('Enter');
  await expect(heading(page)).toBeFocused();
  await body(page).locator('.kindOf', { hasText: 'forbid' }).focus();
  await page.keyboard.press('Enter');
  await body(page).getByLabel('Add to: Code in').focus();
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('ArrowDown');
  await expect(body(page).locator('[data-part=from] .nm')).toHaveCount(0);
  await page.keyboard.press('Enter');
  await expect(body(page).locator('[data-part=from] .nm')).toHaveCount(1);
  await expect(body(page).getByLabel('Add to: Code in')).toBeFocused();
  await page.keyboard.press('Escape');
  await expect(heading(page)).toHaveText('New rule');
});

test('FR-152: an undo while a form is open checks its rule again, or closes the form of a rule that is gone', async ({ page }, info) => {
  await open(page, info);
  await select(page, 'Domain');
  await press(page, 'May only depend on…');
  await put(page);
  await press(page, 'Edit domain-only');
  await expect(count(page)).toHaveText(/^5 violations/);
  await button(page, 'Undo').click();
  await expect(list(page)).toHaveCount(3);
  await press(page, 'Edit layering');
  await expect(count(page)).toHaveText(/^1 violation/);
  await button(page, 'Redo').click();
  await expect(text(page)).toContainText('It is not in the draft yet');
  await expect(heading(page)).toHaveText('Edit layering');
});

test('FR-152: accepted violations are named beside the number, and a new name of the rule is said to make them count', async ({ page }, info) => {
  const file = info.outputPath('accepted.json');
  spawnSync(path.join(build, 'depviewer-go'), ['check', '--allow-incomplete', '--model', path.join(build, 'fixture.json'), '--rules', RULES, '--baseline', file, '--update-baseline'],
    { cwd: root, env: { ...process.env, DEPVIEWER_HOME: root } });
  await open(page, info, { rules: RULES, args: ['--baseline', file] });
  await expect(heading(page)).toHaveText('Nothing new breaks a rule');
  await expect(listed(page, 'layering')).toContainText('1 violation, 1 accepted');
  await expect(body(page).locator('.base .accepted h4')).toHaveText('Accepted in the baseline (1)');
  await press(page, 'Edit layering');
  await expect(count(page)).toHaveText('1 violation, 1 accepted');
  await expect(page.locator('#idHelp')).toBeEmpty();
  await body(page).getByLabel('Name').fill('order');
  await expect(page.locator('#idHelp')).toHaveText('Its accepted violation counts as new under another name.');
  await expect(count(page)).toHaveText('1 violation');
});

test('FR-152: a layer is dragged to its place, and a rule that did not change is no step', async ({ page }, info) => {
  await open(page, info);
  await press(page, 'Edit layering');
  await put(page);
  await expect(heading(page)).toHaveText('One place breaks three rules');
  await expect(text(page)).toHaveText('No changes in your draft.');
  await press(page, 'Edit layering');
  const layers = body(page).locator('[data-layer]');
  await layers.nth(3).dragTo(layers.nth(0));
  await expect(layers.locator('.nm')).toHaveText(['Domain', 'Application', 'Infrastructure', 'Service']);
  await expect(page.locator('#ruleChange')).toHaveText(/more than in the draft now \(1\)/);
});

test('FR-152: a form in an old tab never replaces a rule that another tab changed, before the user has seen that', async ({ page, context }, info) => {
  const e = await open(page, info), other = await context.newPage();
  await other.goto(e.url);
  await press(page, 'Edit layering');
  await press(page, 'Warning');
  await expect(count(page)).toHaveText(/^1 violation/);
  await press(other, 'Edit layering');
  await press(other, 'Move Domain up');
  await put(other);
  await expect(text(other)).toContainText('Not saved.');
  await put(page);
  await expect(page.locator('#ruleProblem')).toContainText('This rule changed in the draft meanwhile');
  expect((await rulesNow(other))[0].order).toEqual(['app', 'infra', 'dom', 'svc']);
  await other.reload();
  expect((await rulesNow(other))[0]).not.toHaveProperty('severity');
  await put(page);   // now the user knows
  await expect(listed(page, 'layering')).toContainText('warning');
});

test('FR-152: a renamed rule that is changed again before the answer still gets the right number', async ({ page }, info) => {
  await open(page, info);
  await press(page, 'Edit layering');
  await expect(count(page)).toHaveText(/^1 violation/);
  await page.route('**/try?*', async r => { await new Promise(done => setTimeout(done, 600)); await r.continue(); });
  await body(page).getByLabel('Name').fill('order');
  await page.waitForTimeout(300);   // the question about the new name is on its way
  await press(page, 'Move Domain up');
  await expect(body(page).getByRole('button', { name: 'Move Domain up' })).toBeFocused();
  await expect(count(page)).toHaveText(/^7 violations/);
});

test('FR-152: the question about a group closes when a discard takes the group away', async ({ page }, info) => {
  await open(page, info);
  await page.click('#addGroup');
  await page.keyboard.type('Zed');
  await page.keyboard.press('Enter');
  await expect(text(page)).toContainText('Not saved.');
  await press(page, 'May only depend on…');   // a new group is selected
  await put(page);
  await expect(listed(page, 'zed-only')).toBeVisible();
  await select(page, 'Zed');
  await body(page).locator('[data-act=delete]').click();
  await expect(heading(page)).toHaveText('Delete Zed?');
  await button(page, 'Discard changes').click();
  await expect(text(page)).toHaveText(/^No changes in your draft\./);
  await expect(heading(page)).toHaveText('One place breaks three rules');
});

test('FR-152: a changed form is left only when the user agrees, and a save beside it is confirmed', async ({ page }, info) => {
  await open(page, info);
  await press(page, 'Edit layering');
  await press(page, 'Warning');
  for (const leave of [() => page.locator('#viewSel').selectOption(''), () => row(page, 'Domain').locator('[data-act=delete]').dispatchEvent('click')]) {
    let asked = '';
    page.once('dialog', d => { asked = d.message(); d.dismiss(); });
    await leave();
    expect(asked).toBe('Leave the form? What you changed in it is lost.');
    await expect(heading(page)).toHaveText('Edit layering');
    await expect(page.locator('#viewSel option:checked')).toHaveText('Layers');
  }
  await press(page, 'Cancel');
  await page.click('#addGroup');
  await page.keyboard.type('Zed');
  await page.keyboard.press('Enter');
  await expect(text(page)).toContainText('Not saved.');
  await press(page, 'Overview');   // from the details of the new group
  await press(page, 'Edit layering');
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  await press(page, 'Cancel');
  await press(page, 'Edit layering');   // a form opened after the save shows a preview again
  await expect(text(page)).toHaveText('You see what this rule breaks. It is not in the draft yet.');
  await press(page, 'Warning');
  const asked = [];
  page.on('dialog', d => { asked.push(d.message()); d.accept(); });
  await row(page, 'Core').locator('[data-act=delete]').dispatchEvent('click');   // no rule names it, so the form stays
  await expect(row(page, 'Core')).toHaveCount(0);
  expect(asked.filter(m => m.startsWith('Leave'))).toEqual([]);
  await expect(heading(page)).toHaveText('Edit layering');
  await expect(body(page).getByRole('button', { name: 'Warning' })).toHaveAttribute('aria-pressed', 'true');
});

test('FR-152: choosing Cycles beside an open form, or deleting the rule for layers, leaves a visible order', async ({ page }, info) => {
  await open(page, info);
  await press(page, 'Edit layering');
  await page.locator('#focus').getByRole('button', { name: 'Cycles' }).click();
  await press(page, 'Cancel');
  await expect(page.locator('#focus').getByRole('button', { name: 'Cycles' })).toHaveAttribute('aria-pressed', 'true');
  const order = page.locator('#sort button:not([hidden])[aria-pressed=true]');
  await expect(order).toHaveCount(1);
  await page.locator('#focus').getByRole('button', { name: 'Rules' }).click();
  await press(page, 'Edit layering');
  await press(page, 'Delete rule');
  await expect(list(page)).toHaveCount(2);
  await expect(order).toHaveCount(1);
});

test('FR-152: names in rules and groups are shown as text', async ({ page }, info) => {
  await open(page, info);
  await select(page, 'Domain');
  await body(page).locator('[data-act=rename]').click();
  await page.keyboard.type('<img src=x onerror=alert(1)>');
  await page.keyboard.press('Enter');
  await press(page, 'Overview');
  await press(page, 'Edit domain-pure');
  await body(page).getByLabel('Name').fill('"><img src=x>');
  await put(page);
  await expect(list(page).nth(1)).toContainText('"><img src=x>');
  await expect(page.locator('#pbody img')).toHaveCount(0);
});

for (const [name, size, scheme] of [['light', { width: 1400, height: 900 }, 'light'], ['dark', { width: 1400, height: 900 }, 'dark'], ['phone', { width: 390, height: 844 }, 'light']])
  test(`FR-152: list, kinds, form and deletion have no accessibility violation and fit, ${name}`, async ({ page }, info) => {
    await page.setViewportSize(size);
    await page.emulateMedia({ colorScheme: scheme });
    await open(page, info);
    const fine = async () => {
      await page.waitForTimeout(200);
      await page.evaluate(axe.source);
      const r = await page.evaluate(() => axe.run(document, { runOnly: ['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa'] }));
      expect(r.violations.map(v => `${v.id}: ${v.nodes.map(n => n.target).join(' ')}`)).toEqual([]);
      expect(await page.evaluate(() => { const a = document.querySelector('aside'); return a.scrollWidth <= a.clientWidth && document.body.scrollWidth <= innerWidth; })).toBe(true);
    };
    await fine();
    await press(page, 'Add rule');
    await fine();
    if (name === 'phone') await expect(page.locator('#tree')).toBeHidden();
    await press(page, 'Cancel');
    for (const id of ['layering', 'domain-pure', 'no-pkg-cycles']) {
      await press(page, `Edit ${id}`);
      await expect(count(page)).toHaveText(/iolation/);
      await body(page).locator('[data-more] summary').click();
      await page.locator('aside').evaluate(a => { a.scrollTop = a.scrollHeight; });   // the buttons at the bottom cover no field there
      await fine();
      if (name === 'phone') await expect(body(page).getByRole('button', { name: 'Put into the draft' })).toBeInViewport();
      await press(page, 'Cancel');
    }
    await expect(page.locator('#tree')).toBeVisible();
    await page.getByRole('treeitem', { name: /^Domain\b/ }).locator('.nm').click();   // a wide font shortens the visible name
    await body(page).locator('[data-act=delete]').click();
    await fine();
  });
