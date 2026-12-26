// FR-151: grouping code on a draft in edit mode. The core resolves and checks each step, and no file is written.
const { test, expect } = require('@playwright/test');
const { spawnSync } = require('child_process');
const axe = require('axe-core');
const fs = require('fs');
const path = require('path');
const { row, tree } = require('./helpers');
const { edit, endAll, root, build } = require('./editing');

const RULES = 'test/fixture-architecture.json', NOTIFY = 'com.example.notify', IN_NOTIFY = 'notify';
test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);

async function open(page, info, options = { rules: RULES }) {
  const e = await edit(info, options);
  await page.goto(e.url);
  return e;
}
const button = (page, name) => page.locator('#draft').getByRole('button', { name, exact: true });
const text = page => page.locator('#draftText');
const problem = page => page.getByRole('alert');
const field = page => page.locator('#pbody textarea');
const select = (page, name) => row(page, name).locator('.nm').click();
const groups = page => page.locator('.row.grp .nm').allTextContents();
const places = page => page.locator('#pbody li[data-place]').allTextContents();
const views = page => page.locator('#viewSel option').allTextContents();
// The group a row stands in, by the nearest group row above it that is less deep. A package can be named with or
// without the packages above it.
const groupOf = (page, name) => tree(page).then(async l => {
  const grps = new Set(await groups(page));
  let at = l.findIndex(x => ('.' + x.replace(/@\d+$/, '')).endsWith('.' + name));
  for (let depth = at < 0 ? 0 : +l[at].split('@')[1]; at >= 0; at--) {
    const [n, d] = [l[at].replace(/@\d+$/, ''), +l[at].split('@')[1]];
    if (d < depth) { depth = d; if (grps.has(n) || n === 'Not in a group') return n; }
  }
  return null;
});
async function menu(page, name) {
  await page.locator('#viewMenu summary').click();
  await page.getByRole('button', { name }).click();
}
async function exported(page) {
  const [download] = await Promise.all([page.waitForEvent('download'), menu(page, 'Export views…')]);
  return JSON.parse(fs.readFileSync(await download.path(), 'utf8'));
}
// Answers a prompt, a confirm or a message, and returns its text.
const answer = (page, value) => new Promise(done => page.once('dialog', async d => { const m = d.message(); await (value === false ? d.dismiss() : d.accept(value)); done(m); }));

test('FR-151: dragging a package to a group shows the group and violations check reports, without a new scan', async ({ page }, info) => {
  const e = await open(page, info), file = path.join(e.dir, 'architecture.json'), before = fs.readFileSync(file), at = f => info.outputPath(f);
  fs.rmSync(path.join(e.dir, 'src'), { recursive: true });   // a scan would find nothing
  const check = (rules, ...more) => JSON.parse(spawnSync(path.join(build, 'depviewer-go'), ['check', '--allow-incomplete', '--format', 'json', '--model', path.join(build, 'fixture.json'), '--rules', rules, ...more],
    { cwd: root, env: { ...process.env, DEPVIEWER_HOME: root }, encoding: 'utf8' }).stdout).violations.map(v => v.fingerprint);
  const was = check(path.join(root, RULES)), other = await page.context().newPage();
  await expect(text(page)).toHaveText('No changes.');
  for (const [group, added] of [['Service', 0], ['Domain', 17]]) {
    await row(page, NOTIFY).dragTo(row(page, group));
    await expect(text(page)).toHaveText(`Not saved. The last step ${added ? `added ${added} violations` : 'changed no violation'}.`);
    expect(await groupOf(page, IN_NOTIFY)).toBe(group);
    await expect(page.locator('#pbody')).not.toContainText('Scan again');
    fs.writeFileSync(at('draft.json'), JSON.stringify(await exported(page)));
    const now = check(at('draft.json'), '--out', at('draft.html'));
    expect([now.filter(f => !was.includes(f)).length, was.filter(f => !now.includes(f)).length]).toEqual([added, 0]);
    await page.reload();   // opens the same rows as a new page
    await other.goto('file://' + at('draft.html'));
    expect({ tree: (await tree(page)).sort(), places: await places(page) }).toEqual({ tree: (await tree(other)).sort(), places: await places(other) });
    await button(page, 'Undo').click();
    await expect(text(page)).toHaveText(`No changes. The last step ${added ? `removed ${added} violations` : 'changed no violation'}.`);
  }
  expect(fs.readFileSync(file)).toEqual(before);
});

test('FR-151: a pattern places the packages it selects right after it is entered', async ({ page }, info) => {
  await open(page, info, {});
  await page.getByRole('button', { name: 'Start with an empty view' }).click();
  await page.click('#addGroup');
  await page.keyboard.type('Mine');
  await page.keyboard.press('Enter');
  await select(page, 'Mine');
  await field(page).fill('package:com.example.domain.**');
  await page.keyboard.press('Tab');
  await expect(text(page)).toContainText('Not saved.');
  await expect.poll(() => groupOf(page, 'Order.java')).toBe('Mine');
  expect(await groupOf(page, IN_NOTIFY)).toBe('Not in a group');
  await expect(field(page)).toHaveValue('package:com.example.domain.**');
  await expect(page.locator('#patNote')).toBeEmpty();
});

test('FR-151: a line that is no selector is named, and the others are taken', async ({ page }, info) => {
  await open(page, info);
  await select(page, 'Service');
  const lines = `package:com.example.service.**\npackages:com.example\npackage:${NOTIFY}`;
  await field(page).fill(lines);
  await page.locator('#pbody h2').click();
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Service');
  await expect(page.locator('#patNote')).toContainText('Line 2 must start with module, package');
  await expect(field(page)).toHaveValue(lines);
  await expect(field(page)).toHaveAttribute('aria-invalid', 'true');
  expect((await exported(page)).views[0].groups.find(g => g.id === 'svc').match).toEqual(['package:com.example.service.**', 'package:' + NOTIFY]);
  await field(page).fill(lines.replace('packages:com.example\n', ''));
  await page.locator('#pbody h2').click();
  await expect(page.locator('#patNote')).toBeEmpty();
  await button(page, 'Undo').click();
  await expect(field(page)).toHaveValue('package:com.example.service.**');
});

test('FR-151: three changes and three undos give the opened state, and a redo brings the first change back', async ({ page }, info) => {
  const e = await open(page, info), opened = await tree(page), file = await exported(page);
  await expect(button(page, 'Undo')).toHaveAttribute('aria-disabled', 'true');
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Service');
  const first = await exported(page);
  await select(page, 'Domain');
  await page.locator('#pbody [data-act=rename]').click();
  await page.keyboard.type('Heart');
  await page.keyboard.press('Enter');
  await select(page, 'Infrastructure');
  await page.locator('#pbody [data-act=sub]').click();   // creating and naming a group is one step
  await page.keyboard.type('Files');
  await page.keyboard.press('Enter');
  await expect(row(page, 'Files')).toBeVisible();
  await button(page, 'Undo').click();
  await expect(row(page, 'Files')).toHaveCount(0);
  await page.keyboard.press('Control+z');
  await expect(row(page, 'Domain')).toBeVisible();
  await page.keyboard.press('Control+z');
  await expect(text(page)).toHaveText(/^No changes\./);
  await expect(button(page, 'Undo')).toBeFocused();
  expect(await exported(page)).toEqual(file);
  await page.reload();
  expect(await tree(page)).toEqual(opened);
  await page.keyboard.press('Control+Shift+Z');
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Service');
  expect(await exported(page)).toEqual(first);
  await button(page, 'Redo').click();
  await expect(row(page, 'Heart')).toBeVisible();
  await button(page, 'Discard changes').click();
  await expect(row(page, 'Domain')).toBeVisible();
  await expect(text(page)).toHaveText(/^No changes\./);
  await expect(button(page, 'Discard changes')).toHaveAttribute('aria-disabled', 'true');
  expect(await exported(page)).toEqual(file);
  expect(await e.end()).toBe(0);
});

test('FR-151: leaving with unsaved changes asks first, a reload shows the draft, and the file stays as it is', async ({ page }, info) => {
  const e = await open(page, info), file = path.join(e.dir, 'architecture.json'), before = fs.readFileSync(file), asked = [];
  page.on('dialog', d => { asked.push(d.type()); return d.accept(); });
  await page.click('#title');   // browsers ask only after the user did something in the page
  await page.reload();
  expect(asked).toEqual([]);
  await select(page, NOTIFY);
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Infrastructure' });
  await expect(text(page)).toContainText('Not saved.');
  await page.reload();
  expect(asked).toEqual(['beforeunload']);
  expect(await groupOf(page, IN_NOTIFY)).toBe('Infrastructure');
  await expect(text(page)).toHaveText('Not saved.');
  expect(fs.readFileSync(file)).toEqual(before);
  await button(page, 'Undo').click();
  await expect(text(page)).toHaveText(/^No changes\./);
  await page.reload();
  expect(asked).toEqual(['beforeunload']);
});

test('FR-151: with the keyboard alone, a user assigns a package to a new group and undoes it', async ({ page }, info) => {
  await open(page, info);
  const focused = () => page.evaluate(() => { const e = document.activeElement; return e.dataset.assign || e.id || e.className; });
  const tabTo = async (what, key = 'Tab') => { for (let i = 0; i < 60; i++) { if (await focused() === what) return; await page.keyboard.press(key); } throw new Error('no way to ' + what); };
  await tabTo('rows');
  for (let i = 0; i < 40 && !await row(page, NOTIFY).and(page.locator('.act')).count(); i++) await page.keyboard.press('ArrowDown');
  await page.keyboard.press('Enter');
  await tabTo('P:fixture:' + NOTIFY);
  await page.keyboard.press('End');
  await page.keyboard.press('Enter');
  await page.keyboard.type('Messages');
  await page.keyboard.press('Enter');
  await expect(text(page)).toContainText('Not saved.');
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Messages');
  expect(await focused()).toBe('rows');
  await tabTo('undo', 'Shift+Tab');
  await page.keyboard.press('Enter');
  await expect(row(page, 'Messages')).toHaveCount(0);
  await expect(text(page)).toHaveText(/^No changes\./);
  expect(await groupOf(page, IN_NOTIFY)).toBe('Not in a group');
});

test('FR-151: a start is a step, and so is a first group without one', async ({ page }, info) => {
  await open(page, info, {});
  const start = page.locator('#start');
  await page.getByRole('button', { name: 'Start with a draft' }).click();
  await expect(start).toHaveCount(0);
  await expect(page.locator('#viewSel option:checked')).toHaveText('Architecture');
  await button(page, 'Undo').click();
  await expect(start).toBeVisible();
  await page.click('#addGroup');
  await page.keyboard.press('Enter');
  await expect(text(page)).toContainText('Not saved.');
  await expect(start).toHaveCount(0);
  await page.reload();
  await expect(row(page, 'Group 1')).toBeVisible();
  await button(page, 'Undo').click();
  await expect(start).toBeVisible();
  expect(await views(page)).toEqual(['Physical structure']);
});

test('FR-151: a view is created, renamed, duplicated, imported and deleted in one step each, and choosing one is none', async ({ page }, info) => {
  await open(page, info);
  const undone = async want => { await button(page, 'Undo').click(); await expect.poll(() => views(page)).toEqual(want); };
  await page.selectOption('#viewSel', '');
  await page.selectOption('#viewSel', 'layers');
  await expect(text(page)).toHaveText('No changes.');
  const name = answer(page, 'Contexts');
  await menu(page, 'New view'); await name;
  await expect(text(page)).toContainText('Not saved.');
  const again = answer(page, 'Areas');
  await menu(page, 'Rename view'); await again;
  await page.selectOption('#viewSel', 'layers');
  await menu(page, 'Duplicate view');
  const three = ['Physical structure', 'Layers', 'Areas', 'Layers (copy)'];
  await expect.poll(() => views(page)).toEqual(three);
  await expect(page.locator('#pbody h2').first()).not.toContainText('not checked');   // the core checked the copy too
  const sure = answer(page);
  await menu(page, 'Delete view'); await sure;
  await expect.poll(() => views(page)).toEqual(three.slice(0, 3));
  fs.writeFileSync(info.outputPath('more.json'), JSON.stringify({ views: [{ id: 'x', name: 'X', groups: [], assign: {} }, { id: 'y', name: 'Y', groups: [], assign: {} }] }));
  await page.locator('#viewFile').setInputFiles(info.outputPath('more.json'));
  await expect.poll(() => views(page)).toEqual([...three.slice(0, 3), 'X', 'Y']);
  await expect(page.locator('#viewSel option:checked')).toHaveText('X');
  await undone(three.slice(0, 3));
  await undone(three);
  await expect(page.locator('#viewSel option:checked')).toHaveText('Layers (copy)');   // an undo shows what it changed
  await undone(three.slice(0, 3));
  await undone(['Physical structure', 'Layers', 'Contexts']);
  await undone(['Physical structure', 'Layers']);
  await expect(text(page)).toHaveText(/^No changes\./);
});

test('FR-151: a group that a rule names is not deleted, and the rules are named', async ({ page }, info) => {
  await open(page, info);
  await select(page, 'Domain');
  const said = answer(page);
  await page.locator('#pbody [data-act=delete]').click();
  expect(await said).toBe('The group "Domain" cannot be deleted, because rules name it: layering, domain-pure. Change them in the architecture file first.');
  await expect(row(page, 'Domain')).toBeVisible();
  await expect(text(page)).toHaveText('No changes.');
  await select(page, 'Core');   // no rule names it
  const sure = answer(page);
  await page.locator('#pbody [data-act=delete]').click(); await sure;
  await expect(row(page, 'Core')).toHaveCount(0);
  await expect(text(page)).toContainText('Not saved.');
});

test('FR-151: a file on the draft that check would reject is refused, and the page shows the draft as it was', async ({ page }, info) => {
  await open(page, info);
  const bad = JSON.parse(fs.readFileSync(path.join(root, RULES), 'utf8'));
  bad.views[0].rules[0].order.push('<img src=x onerror=window.pwned=1>');
  fs.writeFileSync(info.outputPath('bad.json'), JSON.stringify(bad));
  const before = await tree(page);
  await page.locator('#viewFile').setInputFiles(info.outputPath('bad.json'));
  await expect(problem(page)).toContainText('unknown group "<img src=x');
  expect(await page.evaluate(() => window.pwned)).toBe(undefined);
  await expect(text(page)).toHaveText('No changes.');
  expect(await tree(page)).toEqual(before);
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect(problem(page)).toBeEmpty();
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Service');
});

test('FR-151: a type is grouped on its own, as in the viewer', async ({ page }, info) => {
  await open(page, info);
  await page.click('#levels button[data-v="3"]');
  await row(page, 'OrderService').first().locator('.nm').click();
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Infrastructure' });
  await expect(text(page)).toContainText('Not saved.');
  const file = await exported(page);
  expect(Object.entries(file.views[0].assign).filter(([k]) => k.startsWith('T:'))).toEqual([[expect.stringContaining('OrderService'), 'infra']]);
  await page.reload();
  expect((await exported(page)).views).toEqual(file.views);
});

test('FR-151: another tab with an old state changes nothing and then shows the draft', async ({ page, context }, info) => {
  const e = await open(page, info), other = await context.newPage();
  await other.goto(e.url);
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect(text(page)).toContainText('Not saved.');
  await row(other, NOTIFY).dragTo(row(other, 'Infrastructure'));
  await expect(problem(other)).toContainText('The draft changed in another tab');
  await expect.poll(() => groupOf(other, IN_NOTIFY)).toBe('Service');
  await page.reload();
  expect(await groupOf(page, IN_NOTIFY)).toBe('Service');
});

test('FR-151: a change without an answer says so, and the next one takes it along', async ({ page }, info) => {
  await open(page, info);
  await page.route('**/draft?*', r => r.abort());
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect(problem(page)).toContainText('Is depviewer edit still running?');
  await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Service');
  await page.unroute('**/draft?*');
  await select(page, 'Domain');
  await page.locator('#pbody [data-act=rename]').click();
  await page.keyboard.type('Heart');
  await page.keyboard.press('Enter');
  await expect(problem(page)).toBeEmpty();
  await page.reload();
  expect(await groupOf(page, IN_NOTIFY)).toBe('Service');
  await expect(row(page, 'Heart')).toBeVisible();
});

test('FR-151: a late answer does not disturb what the user writes or changes meanwhile', async ({ page }, info) => {
  await open(page, info);
  await page.route('**/draft?*', async r => { await new Promise(done => setTimeout(done, 700)); await r.continue(); });
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await select(page, 'Domain');
  await page.locator('#pbody [data-act=rename]').click();
  await page.keyboard.type('Heart');
  await expect(text(page)).toContainText('Not saved.');   // the answer is there
  await expect(page.locator('.gname')).toHaveValue('Heart');
  await page.keyboard.press('Enter');
  await field(page).fill('package:com.example.dom');
  await page.waitForTimeout(1000);
  await expect(field(page)).toHaveValue('package:com.example.dom');
  await expect(field(page)).toBeFocused();
  await page.locator('#pbody h2').click();
  await select(page, 'Application');   // two changes in a row, each a step
  await page.locator('#pbody select[data-parent]').selectOption({ label: 'Core' });
  await expect(page.locator('#draft')).not.toHaveAttribute('aria-busy', 'true');
  const file = (await exported(page)).views[0], g = id => file.groups.find(x => x.id === id);
  expect([file.assign['P:fixture:' + NOTIFY], g('dom').name, g('dom').match, g('app').parent]).toEqual(['svc', 'Heart', ['package:com.example.dom'], 'core']);
  await button(page, 'Undo').click();
  await expect.poll(async () => (await exported(page)).views[0].groups.find(x => x.id === 'app').parent).toBe(undefined);
  await button(page, 'Undo').click();
  await select(page, 'Heart');
  await expect(field(page)).toHaveValue('package:com.example.domain.**\ntype:**Repository@interface');
});

// What the server has: a new tab shows it.
async function serverDraft(page) {
  const tab = await page.context().newPage();
  await tab.goto(page.url().replace(/&view=[^&]*/, ''));
  const file = await exported(tab);
  await tab.close();
  return file.views[0];
}
const slow = (page, path) => page.route(path, async r => { await new Promise(done => setTimeout(done, 800)); await r.continue(); });
async function rename(page, name, to) {
  await select(page, name);
  await page.locator('#pbody [data-act=rename]').click();
  await page.keyboard.type(to);
}

for (const answered of [false, true]) {
  test(`FR-151: a change ${answered ? 'begun' : 'made'} before the answer to an undo does not bring the undone step back`, async ({ page }, info) => {
    await open(page, info);
    await row(page, NOTIFY).dragTo(row(page, 'Service'));
    await expect(text(page)).toContainText('Not saved.');
    await slow(page, '**/undo?*');
    const answer = page.waitForResponse('**/undo?*');
    await button(page, 'Undo').click();
    await rename(page, 'Domain', 'Heart');
    if (answered) await answer;
    await page.keyboard.press('Enter');
    await expect(problem(page)).toContainText('What you changed meanwhile is not in the draft');
    await expect(button(page, 'Undo')).toHaveAttribute('aria-disabled', 'true');
    await expect(row(page, 'Domain')).toBeVisible();
    const v = await serverDraft(page);
    expect([v.assign['P:fixture:' + NOTIFY], v.groups.find(g => g.id === 'dom').name]).toEqual([undefined, 'Domain']);
    await button(page, 'Redo').click();
    await expect.poll(() => groupOf(page, IN_NOTIFY)).toBe('Service');
    await expect(problem(page)).toBeEmpty();
  });
}

test('FR-151: a change in an old tab never overwrites the draft, also before the refusal shows', async ({ page }, info) => {
  await open(page, info);
  const other = await page.context().newPage();
  await other.goto(page.url());
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect(text(page)).toContainText('Not saved.');
  await slow(other, '**/draft?*');
  const refused = other.waitForResponse('**/draft?*');
  await row(other, NOTIFY).dragTo(row(other, 'Infrastructure'));
  await rename(other, 'Domain', 'Heart');
  await refused;
  await other.keyboard.press('Enter');
  await expect(problem(other)).toContainText('The draft changed in another tab');
  await expect(problem(other)).toContainText('What you changed meanwhile is not in the draft');
  const v = await serverDraft(page);
  expect([v.assign['P:fixture:' + NOTIFY], v.groups.find(g => g.id === 'dom').name]).toEqual(['svc', 'Domain']);
  expect(await groupOf(other, IN_NOTIFY)).toBe('Service');
});

test('FR-151: a start, an undo and a redo without an answer work when tried again', async ({ page }, info) => {
  await open(page, info, {});
  const again = async (url, press) => {
    await page.route(url, r => r.abort(), { times: 1 });
    await press();
    await expect(problem(page)).toContainText('Is depviewer edit still running?');
    await expect(problem(page)).not.toContainText('last step');
    await press();
    await expect(problem(page)).toBeEmpty();
  };
  await again('**/start/draft?*', () => page.getByRole('button', { name: 'Start with a draft' }).click());
  const started = await exported(page);
  expect(started.views[0].groups.length).toBeGreaterThan(0);
  await again('**/undo?*', () => button(page, 'Undo').click());
  await expect(page.getByRole('button', { name: 'Start with a draft' })).toBeVisible();
  await again('**/redo?*', () => button(page, 'Redo').click());
  expect(await exported(page)).toEqual(started);
  await expect(button(page, 'Redo')).toHaveAttribute('aria-disabled', 'true');
});

test('FR-151: when the second of two undos gets no answer, the first one holds', async ({ page }, info) => {
  await open(page, info);
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await rename(page, 'Domain', 'Heart');
  await page.keyboard.press('Enter');
  await expect(button(page, 'Undo')).not.toHaveAttribute('aria-disabled', 'true');
  let undos = 0, go;
  await page.route('**/undo?*', async r => { const n = ++undos; await new Promise(done => { go = done; }); await (n === 1 ? r.continue() : r.abort()); });
  await select(page, 'Core');
  await button(page, 'Undo').click();
  await button(page, 'Undo').click();
  await expect.poll(() => undos).toBe(1);
  go();
  await expect.poll(() => undos).toBe(2);
  await page.locator('#pbody select[data-parent]').selectOption({ label: 'Application' });
  go();
  await expect(problem(page)).toContainText('Is depviewer edit still running?');
  await expect(problem(page)).toContainText('What you changed meanwhile is not in the draft');
  await expect(row(page, 'Domain')).toBeVisible();
  await rename(page, 'Infrastructure', 'Outside');
  await page.keyboard.press('Enter');
  await expect(problem(page)).toBeEmpty();
  const v = await serverDraft(page), g = id => v.groups.find(x => x.id === id);
  expect([v.assign['P:fixture:' + NOTIFY], g('dom').name, g('core').parent, g('infra').name]).toEqual(['svc', 'Domain', undefined, 'Outside']);
});

test('FR-151: without an architecture file, an imported file keeps the view it opens first', async ({ page }, info) => {
  await open(page, info, {});
  const view = id => ({ id, name: id, groups: [], assign: {} });
  await page.locator('#viewFile').setInputFiles({ name: 'a.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify({ version: 1, current: 'b', views: [view('a'), view('b')] })) });
  await expect(text(page)).toContainText('Not saved.');
  await expect(page.locator('#viewSel')).toHaveValue('a');
  expect((await exported(page)).current).toBe('b');
});

test('FR-151: another model opened in the page never changes the draft', async ({ page }, info) => {
  await open(page, info);
  const file = await exported(page), sent = [];
  page.on('request', r => { if (r.method() === 'POST') sent.push(r.url()); });
  const model = JSON.parse(fs.readFileSync(path.join(build, 'fixture.json'), 'utf8'));
  model.title = 'other';
  fs.writeFileSync(info.outputPath('other.json'), JSON.stringify(model));
  await page.locator('#file').setInputFiles(info.outputPath('other.json'));
  await expect(page.locator('#title')).toHaveText('other');
  await expect(page.locator('#draft')).toBeHidden();
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await page.keyboard.press('Control+z');
  expect(await groupOf(page, IN_NOTIFY)).toBe('Service');
  await select(page, 'Service');
  await expect(page.locator('#patHelp')).toContainText('at the next scan');
  await field(page).fill('foo');
  await expect(page.locator('#patNote')).toContainText('Line 1');
  await expect(page.locator('#patNote')).not.toContainText('draft');
  await page.reload();
  expect(sent).toEqual([]);
  expect(await exported(page)).toEqual(file);
});

test('FR-151: the viewer file has no draft', async ({ page }) => {
  await page.goto('file://' + path.join(build, 'fixture-arch.html'));
  await expect(page.locator('#draft')).toBeHidden();
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await page.keyboard.press('Control+z');
  expect(await groupOf(page, IN_NOTIFY)).toBe('Service');
  await expect(page.locator('#pbody .differs')).toHaveCount(1);
});

test('QR-008: the bar of the draft fits in light and dark and on a narrow screen, and axe-core finds nothing', async ({ page }, info) => {
  await open(page, info);
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect(text(page)).toContainText('The last step');
  await expect(page.locator('#pbody .differs')).toHaveCount(0);
  await page.evaluate(axe.source);
  for (const colorScheme of ['light', 'dark']) for (const width of [1400, 1000, 320]) {
    await page.emulateMedia({ colorScheme });
    await page.setViewportSize({ width, height: 800 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    if (width === 320) for (const name of ['Undo', 'Redo', 'Discard changes']) expect((await button(page, name).boundingBox()).height).toBeGreaterThanOrEqual(44);
    const found = await page.evaluate(() => window.axe.run(document, { resultTypes: ['violations'], runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'] }).then(r => r.violations.map(v => v.id)));
    expect(found, `${colorScheme} at ${width}`).toEqual([]);
  }
});
