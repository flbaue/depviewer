// FR-150: how edit mode leads a user from a project without an architecture file to the first save.
const { test, expect } = require('@playwright/test');
const axe = require('axe-core');
const { execFileSync } = require('child_process');
const fs = require('fs');
const path = require('path');
const { row } = require('./helpers');
const { endAll, root, build } = require('./editing');
const { open, button } = require('./drafts');

test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);

const pbody = page => page.locator('#pbody');
const press = (page, name) => pbody(page).getByRole('button', { name, exact: true }).click();
const heading = page => pbody(page).locator(':scope > h2, #start h2').first();
const PHONE = { width: 390, height: 844 };

test('FR-150: the choice says what the draft holds and breaks, as check does for the file of init', async ({ page }, info) => {
  test.slow();   // several scans
  const e = await open(page, info, {});
  const start = page.locator('#start');
  await expect(start).toContainText('One group for each package below com.example: app, infra, notify, domain and service.');
  await expect(start).toContainText('A rule keeps the order they have today, and one forbids cycles.');
  await expect(start).toContainText('1 violation today: com.example.domain and com.example.service depend on each other.');
  await expect(start.getByRole('button', { name: 'Start with a draft' })).toHaveClass(/\bpri\b/);
  await expect(start.getByRole('button', { name: 'Start with an empty view' })).not.toHaveClass(/\bpri\b/);
  // The same project with init and check.
  const env = { DEPVIEWER_KOTLIN: path.join(build, 'tools/kotlinc-2.4.0/kotlinc'), ...process.env, DEPVIEWER_HOME: root, DEPVIEWER_JVM_EXTRACTOR: path.join(build, 'classes') };
  const other = info.outputPath('init');
  fs.cpSync(path.join(root, 'test/fixture'), other, { recursive: true });
  const run = (...args) => { try { return execFileSync(path.join(build, 'depviewer-go'), args, { env, stdio: 'pipe' }).toString(); } catch (x) { return x.stdout.toString(); } };
  run('init', other);
  const found = JSON.parse(run('check', '--format', 'json', '--allow-incomplete', other)).violations;
  expect(found.map(v => v.rule)).toEqual(['no-cycles']);
  await press(page, 'Start with a draft');
  await expect(row(page, 'notify').and(page.locator('.grp'))).toHaveCount(1);
  expect(fs.existsSync(path.join(e.dir, 'architecture.json'))).toBe(false);
});

test('FR-150: after the draft three next steps lead to the names, the order and the save', async ({ page }, info) => {
  await open(page, info, {});
  await press(page, 'Start with a draft');
  await expect(heading(page)).toHaveText('Check the draft');
  await expect(heading(page)).toBeFocused();
  await expect(pbody(page).locator('.next li b')).toHaveText(['1. Name the groups', '2. Correct the order', '3. Save']);
  await expect(pbody(page)).toContainText('“domain, service” holds two packages that depend on each other, so they share a layer.');
  await expect(pbody(page)).toContainText('app › infra › notify › domain, service');

  await press(page, 'Rename domain, service');
  await expect(page.locator('.gname')).toHaveValue('domain, service');
  await page.keyboard.type('Core');
  await page.keyboard.press('Enter');
  await expect(pbody(page)).toContainText('“Core” holds two packages');
  await expect(pbody(page)).toContainText('notify › Core');

  await press(page, 'Edit layers');
  await expect(heading(page).or(pbody(page).locator('h2')).first()).toContainText('layers');
  await pbody(page).getByRole('button', { name: 'Cancel', exact: true }).click();
  await expect(heading(page)).toHaveText('Check the draft');
  await expect(pbody(page).getByRole('button', { name: 'Edit layers' })).toBeFocused();

  await press(page, 'Overview');
  await expect(pbody(page).locator('.rules h3')).toHaveText('Rules (2)');
  await press(page, 'Next steps');
  await expect(heading(page)).toHaveText('Check the draft');
  await page.reload();
  await expect(heading(page)).toHaveText('Check the draft');

  // A selection leads to its details, and Overview from there to the rules.
  await row(page, 'infra').locator('.nm').click();
  await expect(heading(page)).toHaveText('infra');
  await press(page, 'Overview');
  await expect(pbody(page).getByRole('button', { name: 'Next steps' })).toBeVisible();

  await button(page, 'Save').click();
  await expect(page.locator('#draftText')).toContainText('Saved to');
  await expect(pbody(page).getByRole('button', { name: 'Next steps' })).toHaveCount(0);
  await expect(pbody(page).locator('.rules h3')).toHaveText('Rules (2)');
});

test('FR-150: the next steps go with a save from their own page, and with undo back to the starts', async ({ page }, info) => {
  await open(page, info, {});
  await press(page, 'Start with a draft');
  await button(page, 'Undo').click();
  await expect(heading(page)).toHaveText('Start an architecture');
  await expect(pbody(page).getByRole('button', { name: 'Next steps' })).toHaveCount(0);
  await button(page, 'Redo').click();
  await expect(heading(page)).toHaveText('Check the draft');
  await button(page, 'Save').click();
  await expect(pbody(page).locator('.rules h3')).toHaveText('Rules (2)');
  await expect(pbody(page)).not.toContainText('Check the draft');
});

test('FR-150: another view has no next steps, and a deleted rule no button for its layers', async ({ page }, info) => {
  await open(page, info, {});
  await press(page, 'Start with a draft');
  await expect(heading(page)).toHaveText('Check the draft');
  await page.locator('#viewSel').selectOption({ label: 'Physical structure' });
  await expect(pbody(page)).not.toContainText('Check the draft');
  await page.locator('#viewSel').selectOption({ label: 'Architecture' });
  await press(page, 'Edit layers');
  page.once('dialog', d => d.accept());
  await pbody(page).getByRole('button', { name: /^Delete/ }).click();
  await expect(heading(page)).toHaveText('Check the draft');
  await expect(pbody(page)).toContainText('No rule keeps an order.');
  await expect(pbody(page).getByRole('button', { name: 'Edit layers' })).toHaveCount(0);
});

test('FR-150: the empty view leads to the first group, and rules come after it', async ({ page }, info) => {
  await open(page, info, {});
  await press(page, 'Start with an empty view');
  await expect(heading(page)).toHaveText('Make your first group');
  await expect(heading(page)).toBeFocused();
  await expect(pbody(page)).toContainText('They come after the groups.');
  await expect(pbody(page)).toContainText('Cycles (1)');
  await expect(pbody(page).getByRole('button', { name: 'Add rule' })).toHaveCount(0);
  await expect(pbody(page).getByRole('button', { name: 'Next steps' })).toHaveCount(0);
  await press(page, 'New group');
  await page.keyboard.type('Core');
  await page.keyboard.press('Enter');
  await expect(row(page, 'Core')).toHaveCount(1);
  await page.keyboard.press('Escape');
  await expect(pbody(page).getByRole('button', { name: 'Add rule' })).toBeVisible();
  await expect(pbody(page)).not.toContainText('Make your first group');
});

test('FR-150: a view with a rule and no group shows the rule with Edit, and no Add rule', async ({ page }, info) => {
  const rules = info.outputPath('rule.json');
  fs.writeFileSync(rules, '{"version": 1, "current": "v", "views": [{"id": "v", "name": "V", "groups": [], "assign": {}, "rules": [{"id": "flat", "kind": "no-cycles", "level": "package"}]}]}');
  await open(page, info, { rules });
  await expect(pbody(page).getByRole('button', { name: 'Edit flat' })).toBeVisible();
  await expect(pbody(page).getByRole('button', { name: 'Add rule' })).toHaveCount(0);
  await expect(pbody(page)).toContainText('To add a rule, make a group first.');
});

test('FR-150: violations that the baseline accepts are not called none', async ({ page }, info) => {
  test.slow();   // three scans
  const first = await open(page, info, {});
  await press(page, 'Start with a draft');
  await button(page, 'Save').click();
  await expect(page.locator('#draftText')).toContainText('Saved to');
  await first.end();
  const env = { ...process.env, DEPVIEWER_HOME: root, DEPVIEWER_JVM_EXTRACTOR: path.join(build, 'classes'), DEPVIEWER_KOTLIN: path.join(build, 'tools/kotlinc-2.4.0/kotlinc') };
  const baseline = info.outputPath('baseline.json');
  execFileSync(path.join(build, 'depviewer-go'), ['check', '--allow-incomplete', '--baseline', baseline, '--update-baseline', first.dir], { env, stdio: 'pipe' });
  await open(page, info, { folder: 'again', args: ['--baseline', baseline] });
  await expect(page.locator('#start')).toContainText('The baseline accepts the 1 violation of today.');
});

test('FR-150: on a phone the choice comes first and in full, then the tree', async ({ page }, info) => {
  await page.setViewportSize(PHONE);
  const e = await open(page, info, {});
  const both = ['Start with a draft', 'Start with an empty view'].map(name => page.getByRole('button', { name }));
  for (const b of both) await expect(b).toBeInViewport({ ratio: 1 });
  await expect(page.locator('#tree')).toBeHidden();
  await expect(page.locator('header')).toBeHidden();
  await expect(page.locator('#draft')).toBeHidden();
  await both[0].click();
  await expect(page.locator('#tree')).toBeVisible();
  await expect(row(page, 'infra')).toBeVisible();
  await expect.poll(() => page.locator('#rows .row').count()).toBeGreaterThan(3);
  await button(page, 'Undo').click();
  await expect(page.locator('#tree')).toBeHidden();
  await expect(both[1]).toBeInViewport({ ratio: 1 });
  await button(page, 'Redo').click();   // still there, so that nothing is lost
  await expect(row(page, 'infra')).toBeVisible();
  // Also when a row is selected that stays after the undo.
  await page.locator('#viewSel').selectOption({ label: 'Physical structure' });
  await page.locator('#rows .row .nm').first().click();
  await expect(pbody(page).locator('.kv')).toBeVisible();
  await button(page, 'Undo').click();
  await expect(both[1]).toBeInViewport({ ratio: 1 });
  expect(await e.end()).toBe(0);
  await both[1].click();
  await expect(page.getByRole('alert')).toContainText('Is depviewer edit still running?');
});

for (const [name, size, colorScheme] of [['light', { width: 1400, height: 900 }, 'light'], ['dark', { width: 1400, height: 900 }, 'dark'], ['phone', PHONE, 'light'], ['dark phone', PHONE, 'dark']]) {
  test(`FR-150: the pages of both starts have no accessibility violation and fit, ${name}`, async ({ page }, info) => {
    await page.setViewportSize(size);
    await page.emulateMedia({ colorScheme });
    await open(page, info, {});
    const fine = async what => {
      await page.evaluate(axe.source);
      const found = await page.evaluate(() => window.axe.run(document, { resultTypes: ['violations'], runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'] }).then(r => r.violations.map(v => v.id)));
      expect(found, what).toEqual([]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), what).toBe(true);
      if (process.env.SHOTS) await page.screenshot({ path: path.join(process.env.SHOTS, `${name}-${what}.png`) });
    };
    await fine('start');
    await press(page, 'Start with a draft');
    await expect(heading(page)).toHaveText('Check the draft');
    await fine('draft');
    await press(page, 'Overview');
    await fine('rules');
    await button(page, 'Undo').click();
    await press(page, 'Start with an empty view');
    await expect(heading(page)).toHaveText('Make your first group');
    await fine('empty');
  });
}
