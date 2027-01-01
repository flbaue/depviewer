// The patterns of a group in edit mode (spec/wiki/functional-requirements/FR-087-edit-patterns-in-the-viewer.md). That a pattern
// places code at once, and that a wrong line is named, is in draft.spec.js. viewer.spec.js checks the viewer file.
const { test, expect } = require('@playwright/test');
const fs = require('node:fs');
const path = require('node:path');
const { edit, endAll, root } = require('./editing');
const { RULES, NOTIFY, IN_NOTIFY, open, button, text, field, select, groupOf, exported } = require('./drafts');

test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);

const source = () => JSON.parse(fs.readFileSync(path.join(root, RULES), 'utf8'));
const groupIn = (file, id) => file.views[0].groups.find(g => g.id === id);
const leave = page => page.locator('#pbody h2').click();
// Opens edit mode with this architecture file.
function openFile(page, info, file) {
  fs.writeFileSync(info.outputPath('rules.json'), JSON.stringify(file));
  return open(page, info, { rules: info.outputPath('rules.json') });
}

test('FR-087: a pattern added and saved places what it selects in the group, also in the next scan', async ({ page }, info) => {
  const e = await open(page, info);
  await select(page, 'Service');
  await field(page).fill(`package:com.example.service.**\n\n  package:${NOTIFY}  \n`);
  await leave(page);
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Service');
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved');
  const want = source();
  groupIn(want, 'svc').match.push('package:' + NOTIFY);
  expect(JSON.parse(fs.readFileSync(path.join(e.dir, 'architecture.json'), 'utf8'))).toEqual(want);
  await e.end();
  const again = await edit(info, { dir: e.dir });
  await page.goto(again.url);
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Service');
});

test('FR-087: a new group without an architecture file gets patterns, and the export has them', async ({ page }, info) => {
  await open(page, info, {});
  await page.locator('#addGroup').click();
  await page.keyboard.type('Mine');
  await page.keyboard.press('Enter');
  await select(page, 'Mine');
  await field(page).fill('package:' + NOTIFY);
  await leave(page);
  await expect.poll(() => groupOf(page, NOTIFY)).toBe('Mine');
  const file = await exported(page);
  expect(file.views[0].groups[0]).toEqual({ id: expect.any(String), name: 'Mine', color: expect.any(String), match: ['package:' + NOTIFY] });
});

test('FR-087: the field has a name, the first click after writing counts, and Esc leaves it', async ({ page }, info) => {
  await open(page, info);
  await select(page, 'Infrastructure');
  await expect(field(page)).toHaveAccessibleName('Patterns');
  await field(page).focus();
  await page.keyboard.press('End');
  await page.keyboard.type('\npackage:' + NOTIFY);
  await expect(field(page)).toBeFocused();
  await page.locator('#pbody [data-nav=overview]').click();
  await expect(field(page)).toHaveCount(0);
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Infrastructure');
  await select(page, 'Infrastructure');
  await field(page).focus();
  await page.keyboard.press('Escape');
  await expect(field(page)).toHaveCount(0);
});

test('FR-087: a file with a line that is no selector is not imported', async ({ page }, info) => {
  await open(page, info);
  const file = source(), at = info.outputPath('import.json');
  for (const [match, why] of [[['package:a', 'packages:zz'], 'pattern 2 must start with module'], ['package:a', '"match" is no list'], [null, '"match" is no list'], [[['package:a']], 'pattern 1 is no text']]) {
    groupIn(file, 'svc').match = match;
    fs.writeFileSync(at, JSON.stringify(file));
    const says = page.waitForEvent('dialog', { timeout: 5000 });
    await page.locator('#viewFile').setInputFiles(at);
    const dialog = await says;
    expect(dialog.message()).toContain('group "Service": ' + why);
    await dialog.accept();
  }
  expect(await exported(page)).toEqual(source());
});

test('FR-087: markup in names and patterns shows as text', async ({ page }, info) => {
  const evil = what => `<img src=x onerror="window.pwned='${what}'">`, file = source();
  groupIn(file, 'svc').name = evil('group');
  groupIn(file, 'svc').match = ['package:' + evil('theirs')];
  await openFile(page, info, file);
  await select(page, evil('group'));
  await expect(field(page)).toHaveValue('package:' + evil('theirs'));
  const mine = 'package:</textarea>' + evil('mine');
  await field(page).fill(mine + '\ntype:A@' + evil('kind'));
  await leave(page);
  await expect(page.locator('#patNote')).toContainText('<img');
  await field(page).fill(mine);
  await leave(page);
  await expect(text(page)).toContainText('Not saved.');
  await page.reload();
  await select(page, evil('group'));
  await expect(field(page)).toHaveValue(mine);
  await page.waitForTimeout(100);
  expect(await page.evaluate(() => window.pwned)).toBeUndefined();
  expect(await page.locator('img').count()).toBe(0);
});
