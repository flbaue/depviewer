// Editing the patterns of a group (spec/wiki/functional-requirements/FR-087-edit-patterns-in-the-viewer.md).
// Each page is written by the scanner from test/fixture, always under the same address, so the browser keeps its views.
const { test, expect } = require('@playwright/test');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const { row, tree } = require('./helpers');

const root = path.resolve(__dirname, '../..');
const build = process.env.DEPVIEWER_BUILD || path.join(root, 'build');
const source = () => JSON.parse(fs.readFileSync(path.join(root, 'test/fixture-architecture.json'), 'utf8'));
const NOTIFY = 'package:com.example.notify';

// Scans with the architecture file and opens the page. Without a file the page has no embedded views.
async function open(page, info, file, name = 'a') {
  const at = f => info.outputPath(name + f), html = at('.html');
  const args = ['check', '--model', path.join(build, 'fixture.json'), '--rules', at('.json'), '--out', html, '--fail-on', 'never'];
  if (file) fs.writeFileSync(at('.json'), JSON.stringify(file)); else fs.copyFileSync(path.join(build, 'fixture-bare.html'), html);
  if (file) {
    const r = spawnSync(path.join(build, 'depviewer-go'), args, { cwd: root, env: { ...process.env, DEPVIEWER_HOME: root }, encoding: 'utf8' });
    expect(r.status, r.stderr).toBe(0);
  }
  await page.unrouteAll();
  await page.route('http://localhost/', route => route.fulfill({ path: html }));
  await page.goto('http://localhost/');
}
async function exported(page) {
  await page.locator('#viewMenu summary').click();
  const [download] = await Promise.all([page.waitForEvent('download'), page.locator('#viewMenu button[data-m="export"]').click()]);
  return JSON.parse(fs.readFileSync(await download.path(), 'utf8'));
}
const groupIn = (file, id) => file.views[0].groups.find(g => g.id === id);
const field = page => page.locator('#pbody textarea');
const note = page => page.locator('#patNote');
const select = (page, name) => row(page, name).locator('.nm').click();
const differs = page => page.locator('#pbody .differs');
const overview = page => page.locator('#pbody [data-nav=overview]').click();

test('FR-087: a pattern added in the viewer, exported and scanned places what it selects in the group', async ({ page }, info) => {
  await open(page, info, source());
  await select(page, 'Service');
  await expect(field(page)).toHaveValue('package:com.example.service.**');
  await field(page).fill('package:com.example.service.**\n\n  ' + NOTIFY + '  \n');
  await expect(note(page)).toContainText('Edited in this browser');
  const groupOf = async name => { let g; for (const l of await tree(page)) { const [n, d] = l.split('@'); if (['Service', 'Not in a group'].includes(n)) g = n; if (n === name) return g; } };
  expect(await groupOf('Channel.kt')).toBe('Not in a group');   // only the core resolves patterns
  const file = await exported(page), want = source();
  groupIn(want, 'svc').match.push(NOTIFY);
  expect(JSON.stringify(file)).toBe(JSON.stringify(want));
  await open(page, info, file, 'b');
  await expect(row(page, 'Channel.kt')).toBeVisible();
  expect(await groupOf('Channel.kt')).toBe('Service');
  await expect(differs(page)).toHaveCount(0);
  await select(page, 'Service');
  await expect(note(page)).toBeEmpty();
});

test('FR-087: an edited pattern stays when the file changed, and one button takes the file\'s', async ({ page }, info) => {
  await open(page, info, source());
  await select(page, 'Domain');
  await field(page).fill('package:com.example.mine');
  await page.reload();
  await select(page, 'Domain');
  await expect(field(page)).toHaveValue('package:com.example.mine');
  const file = source();
  groupIn(file, 'dom').match = ['package:com.example.<b>theirs</b>'];
  await open(page, info, file, 'b');
  await select(page, 'Domain');
  await expect(field(page)).toHaveValue('package:com.example.mine');
  await expect(note(page)).toContainText('The file changed too');
  await expect(note(page)).toContainText('package:com.example.<b>theirs</b>');
  await page.getByRole('button', { name: 'Take the file’s patterns' }).focus();
  await page.keyboard.press('Enter');
  await expect(field(page)).toHaveValue('package:com.example.<b>theirs</b>');
  await expect(field(page)).toBeFocused();
  await expect(note(page)).toBeEmpty();
  expect(await exported(page)).toEqual(file);
  await page.reload();
  await expect(differs(page)).toHaveCount(0);
});

test('FR-087: patterns nobody edited follow the file, and so does an emptied field', async ({ page }, info) => {
  await open(page, info, source());
  await select(page, 'Service');
  await field(page).fill('');
  await select(page, 'Domain');
  const file = source();
  groupIn(file, 'dom').match = ['package:new'];
  await open(page, info, file, 'b');
  await select(page, 'Domain');
  await expect(field(page)).toHaveValue('package:new');
  await select(page, 'Service');
  await expect(field(page)).toHaveValue('');   // emptied on purpose
  expect(groupIn(await exported(page), 'svc')).not.toHaveProperty('match');
});

test('FR-087: the overview names the groups that differ from the file, and taking its version leaves none', async ({ page }, info) => {
  await open(page, info, source());
  await expect(differs(page)).toHaveCount(0);
  await select(page, 'Application');
  await field(page).fill('package:com.example.app.**\nmodule:x');
  await select(page, 'com.example.notify');
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Infrastructure' });
  await overview(page);
  await expect(differs(page).locator('li')).toHaveText(['Applicationpatterns', 'Infrastructureassignments']);
  await differs(page).locator('li button').first().click();
  await expect(field(page)).toHaveValue('package:com.example.app.**\nmodule:x');
  await page.locator('#pbody [data-act=sub]').click();
  await page.keyboard.press('Enter');
  await select(page, 'Core');
  page.once('dialog', d => d.accept());
  await page.locator('#pbody [data-act=delete]').click();
  if (await page.locator('#pbody [data-nav=overview]').count()) await overview(page);
  await expect(differs(page)).toContainText('Subgroup 6only in this browser');
  await expect(differs(page)).toContainText('Coreonly in the file');
  page.once('dialog', d => d.dismiss());
  await page.getByRole('button', { name: 'Take the file’s version' }).click();
  await expect(differs(page)).toContainText('Application');
  page.once('dialog', d => d.accept());
  await page.getByRole('button', { name: 'Take the file’s version' }).click();
  await expect(differs(page)).toHaveCount(0);
  await expect(page.locator('#pbody > h2').first()).toBeFocused();
  expect(await exported(page)).toEqual(source());
  await page.reload();
  await expect(differs(page)).toHaveCount(0);
});

test('FR-087: a line that is no selector is named and not stored', async ({ page }, info) => {
  await open(page, info, source());
  await select(page, 'Service');
  for (const [line, says] of [['packages:com.example', 'module, package, path, type or ext'], ['com.example', 'module, package, path, type or ext'],
    ['type:', 'has no pattern'], ['type:A@thing', 'thing'], ['!!package:a', 'module, package, path, type or ext']]) {
    await field(page).fill('package:a\n' + line);
    await expect(field(page)).toHaveAttribute('aria-invalid', 'true');
    await expect(note(page)).toContainText('Line 2');
    await expect(note(page)).toContainText(says);
    expect(await exported(page)).toEqual(source());
  }
  expect(await page.evaluate(() => JSON.stringify(localStorage))).not.toContain('packages:');
  // The text is still there after a look at something else, and correcting it stores it.
  await select(page, 'Domain');
  await expect(field(page)).not.toHaveAttribute('aria-invalid', 'true');
  await select(page, 'Service');
  await expect(field(page)).toHaveValue('package:a\n!!package:a');
  await field(page).fill('package:a\n!type:**.A@class\npath:a@b\next:java.**');
  await expect(field(page)).not.toHaveAttribute('aria-invalid', 'true');
  expect(groupIn(await exported(page), 'svc').match).toEqual(['package:a', '!type:**.A@class', 'path:a@b', 'ext:java.**']);
});

test('FR-087: typing back the file\'s patterns leaves no difference', async ({ page }, info) => {
  await open(page, info, source());
  await select(page, 'Service');
  await field(page).fill('package:x');
  await expect(note(page)).not.toBeEmpty();
  await field(page).fill('package:com.example.service.**');
  await expect(note(page)).toBeEmpty();
  await overview(page);
  await expect(differs(page)).toHaveCount(0);
});

test('FR-087: imported patterns win over the embedded file like edited ones', async ({ page }, info) => {
  await open(page, info, source());
  const file = source(), at = info.outputPath('import.json');
  groupIn(file, 'svc').match = [NOTIFY];
  fs.writeFileSync(at, JSON.stringify(file));
  await page.locator('#viewFile').setInputFiles(at);
  await expect(differs(page)).toContainText('Servicepatterns');
  await page.reload();
  await expect(differs(page)).toContainText('Servicepatterns');
  expect(groupIn(await exported(page), 'svc').match).toEqual([NOTIFY]);
});

test('FR-087: a new group in a page without a file gets patterns, and the export has them', async ({ page }, info) => {
  await open(page, info, null);
  await page.locator('#addGroup').click();
  await page.keyboard.type('Mine');
  await page.keyboard.press('Enter');
  await select(page, 'Mine');
  await field(page).fill(NOTIFY);
  await expect(page.getByRole('button', { name: 'Take the file’s patterns' })).toBeHidden();
  await page.reload();
  await select(page, 'Mine');
  await expect(field(page)).toHaveValue(NOTIFY);
  const file = await exported(page);
  expect(file.views[0].groups[0]).toEqual({ id: expect.any(String), name: 'Mine', color: expect.any(String), match: [NOTIFY] });
  await overview(page);
  await expect(differs(page)).toHaveCount(0);
});

test('FR-087: writing in the field changes no layout above the list, and Esc leaves it', async ({ page }, info) => {
  await open(page, info, source());
  await select(page, 'Infrastructure');
  await expect(field(page)).toHaveAccessibleName('Patterns');
  await field(page).focus();
  await page.keyboard.press('End');
  await page.keyboard.type('x');
  await expect(field(page)).toBeFocused();
  // The first click after writing counts.
  await page.locator('#pbody .deps summary').first().click();
  await expect(page.locator('#pbody .deps details').first()).not.toHaveJSProperty('open', false);
  await field(page).focus();
  await page.keyboard.press('Escape');
  await expect(field(page)).toHaveCount(0);
});
