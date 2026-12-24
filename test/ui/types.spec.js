// Types in groups of their own (spec/wiki/functional-requirements/FR-132-group-types-independently-in-the-viewer.md).
// Each page is written by the scanner from a small model, and every group is compared with `check`'s.
const { test, expect } = require('@playwright/test');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const { row, tree, clickArc } = require('./helpers');

const root = path.resolve(__dirname, '../..');
const binary = path.join(process.env.DEPVIEWER_BUILD || path.join(root, 'build'), 'depviewer-go');
const orders = JSON.parse(fs.readFileSync(path.join(__dirname, 'orders.json'), 'utf8'));
orders.nodes.push({ k: 'method', n: 'save()', q: 'orders.Repository.save()', p: 4 });
// The module app with a type of the same name in two source sets.
const twice = (pkg, name, first, second) => ({ title: 'app', edgeKinds: ['uses'], edges: [], nodes: [
  { k: 'module', n: 'app' }, { k: 'package', n: pkg || '(default)', q: pkg, p: 0 },
  ...[first, second].flatMap(([kind, file], i) => [
    { k: 'file', n: path.basename(file), path: file, p: 1 },
    { k: kind, n: name, q: (pkg ? pkg + '.' : '') + name, p: 2 + i * 3 },
    { k: 'field', n: 'url' + i, q: name + '.url' + i, p: 3 + i * 3 }]),
] });
const config = twice('', 'Config', ['class', 'src/debug/java/Config.java'], ['class', 'src/release/java/Config.java']);
const platform = twice('a', 'Platform', ['class', 'src/commonMain/kotlin/a/Platform.kt'], ['typealias', 'src/jvmMain/kotlin/a/Platform.jvm.kt']);
const layers = (assign, more = {}) => ({ views: [{ id: 'layers', name: 'Layers', assign,
  groups: [{ id: 'app', name: 'Application', ...more.app }, { id: 'infra', name: 'Infrastructure', ...more.infra }] }], current: 'layers' });
const ORDERS = 'F:shop:orders/Orders.kt', REPO = 'T:shop:orders.Repository';

function run(...args) {
  const r = spawnSync(binary, args, { cwd: root, env: { ...process.env, DEPVIEWER_HOME: root }, encoding: 'utf8', timeout: 10000 });
  expect(r.status, args.join(' ') + '\n' + r.stderr).toBe(0);
  return r.stdout;
}
async function open(page, info, model, rules, name = 'a') {
  const at = f => info.outputPath(name + f), html = at('.html');
  fs.writeFileSync(at('.model.json'), JSON.stringify(model));
  fs.writeFileSync(at('.rules.json'), JSON.stringify(rules));
  run('check', '--allow-incomplete', '--model', at('.model.json'), '--rules', at('.rules.json'), '--out', html);
  await page.route('http://localhost/' + name + '.html*', route => route.fulfill({ path: html }));
  await page.goto('http://localhost/' + name + '.html?level=4');
}
// The group of every row: { name: [group, …] }.
async function groups(page) {
  const out = {};
  let group;
  for (const line of await tree(page)) {
    const [, name, depth] = /^(.*)@(\d+)$/.exec(line);
    if (depth === '0') group = name;
    (out[name] = out[name] || []).push(group);
  }
  return out;
}
const stored = page => page.evaluate(() => JSON.parse(Object.entries(localStorage).find(([k]) => k.startsWith('depviewer:views:'))[1]).views[0].assign);
const choice = page => page.locator('#pbody select[data-assign]');
// The files whose type `check` puts into Infrastructure: each copy uses `z.Target` in Storage, which that may not.
function inInfra(info, model, rules, name = 'a') {
  const at = f => info.outputPath(name + f), n = model.nodes.length, view = JSON.parse(JSON.stringify(rules.views[0]));
  view.groups.push({ id: 'store', name: 'Storage' });
  view.assign = { ...view.assign, 'F:app:z/Target.kt': 'store' };
  view.rules = [{ id: 'r', kind: 'forbid', from: 'infra', to: 'store' }];
  fs.writeFileSync(at('.q.json'), JSON.stringify({ views: [view] }));
  fs.writeFileSync(at('.qm.json'), JSON.stringify({ ...model, edges: [[3, n + 1, 0, 1, [1]], [6, n + 1, 0, 1, [1]]],
    nodes: [...model.nodes, { k: 'file', n: 'Target.kt', path: 'z/Target.kt', p: 1 }, { k: 'class', n: 'Target', q: 'z.Target', p: n }] }));
  const r = spawnSync(binary, ['check', '--allow-incomplete', '--model', at('.qm.json'), '--rules', at('.q.json'), '--format', 'json'], { cwd: root, env: { ...process.env, DEPVIEWER_HOME: root }, encoding: 'utf8' });
  return JSON.parse(r.stdout).violations.map(v => v.from.path);
}

test('FR-132: a type goes to its group with its members, and the file and its other types stay', async ({ page }, info) => {
  await open(page, info, orders, layers({ [ORDERS]: 'app' }));
  expect(await groups(page)).toMatchObject({ Repository: ['Application'] });
  await row(page, 'Repository').locator('.nm').click();
  await choice(page).selectOption({ label: 'Infrastructure' });
  const moved = { Repository: ['Infrastructure'], 'save()': ['Infrastructure'], OrderService: ['Application'], 'Orders.kt': ['Application'] };
  expect(await groups(page)).toMatchObject(moved);
  expect(await stored(page)).toEqual({ [ORDERS]: 'app', [REPO]: 'infra' });
  // The details still name its file, and references their line in it.
  await expect(page.locator('#pbody .kv')).toContainText('orders/Orders.kt');
  await expect(page.locator('#pbody .deps .where').first()).toHaveText('Orders.kt:7');
  // After a reload, and in a page of the scanner with the exported view.
  await page.reload();
  expect(await groups(page)).toMatchObject(moved);
  await page.click('#viewMenu > summary');
  const [file] = await Promise.all([page.waitForEvent('download'), page.click('#viewMenu [data-m="export"]')]);
  const text = fs.readFileSync(await file.path(), 'utf8');
  expect(text).not.toMatch(/"matched"|"excluded"/);
  await open(page, info, { ...orders, title: 'again' }, JSON.parse(text), 'b');
  expect(await groups(page)).toMatchObject(moved);
  // And by import into a page without views.
  await open(page, info, { ...orders, title: 'import' }, { views: [] }, 'c');
  await page.setInputFiles('#viewFile', { name: 'v.json', mimeType: 'application/json', buffer: Buffer.from(text) });
  await page.selectOption('#viewSel', { label: 'Layers' });
  expect(await groups(page)).toMatchObject(moved);
});

test('FR-132: a type follows its pattern, dragged to ungrouped it does not, and an excluded type inherits nothing', async ({ page }, info) => {
  await open(page, info, orders, layers({}, { app: { match: ['path:**/Orders.kt'] }, infra: { match: ['type:orders.Repository'] } }));
  expect(await groups(page)).toMatchObject({ Repository: ['Infrastructure'], 'save()': ['Infrastructure'], OrderService: ['Application'] });
  await row(page, 'Repository').locator('.nm').click();
  await expect(page.locator('#pbody .how')).toHaveText('by pattern');
  await row(page, 'Repository').dragTo(row(page, 'Database.kt'));
  expect(await groups(page)).toMatchObject({ Repository: ['Not in a group'], OrderService: ['Application'] });
  expect(await stored(page)).toEqual({ [REPO]: '' });
  await expect(page.locator('#pbody .how')).toHaveText('manual (overrides pattern)');
  await page.click('#pbody [data-unmanual]');
  expect(await groups(page)).toMatchObject({ Repository: ['Infrastructure'] });
  expect(await stored(page)).toEqual({});

  await open(page, info, { ...orders, title: 'ex' }, layers({}, { app: { match: ['path:**/Orders.kt', '!type:orders.Repository'] } }), 'b');
  expect(await groups(page)).toMatchObject({ Repository: ['Not in a group'], OrderService: ['Application'], 'Orders.kt': ['Application'] });
});

test('FR-132: a view without types keeps its groups and keys', async ({ page }, info) => {
  const assign = { [ORDERS]: 'app', 'P:shop:storage': 'infra' };
  await open(page, info, orders, layers(assign));
  expect(await groups(page)).toMatchObject({ Repository: ['Application'], OrderService: ['Application'], Database: ['Infrastructure'] });
  await row(page, 'Database').locator('.nm').click();
  await choice(page).selectOption({ label: 'Application' });
  await choice(page).selectOption({ label: 'Infrastructure' });
  expect(await stored(page)).toEqual(assign);
});

test('FR-132: the copies of a type in two source sets move together, and each file keeps its group', async ({ page }, info) => {
  await open(page, info, config, layers({ 'F:app:src/debug/java/Config.java': 'app' }));
  expect((await groups(page)).Config).toEqual(['Application', 'Not in a group']);
  await row(page, 'Config').last().locator('.nm').click();
  await choice(page).selectOption({ label: 'Infrastructure' });
  const all = await groups(page);
  expect(all).toMatchObject({ Config: ['Infrastructure', 'Infrastructure'], url0: ['Infrastructure'], url1: ['Infrastructure'] });
  expect(all['Config.java']).toEqual(['Application', 'Not in a group']);
  const assign = await stored(page);
  expect(assign).toEqual({ 'F:app:src/debug/java/Config.java': 'app', 'T:app:Config': 'infra' });
  expect(inInfra(info, config, layers(assign))).toEqual(['src/debug/java/Config.java', 'src/release/java/Config.java']);
  // A file takes along its types, but not one with a copy in another file.
  await row(page, 'Config.java').first().locator('.nm').click();
  await choice(page).selectOption({ label: 'Not in a group' });
  expect((await groups(page)).Config).toEqual(['Infrastructure', 'Infrastructure']);
});

test('FR-132: a pattern selects one copy of a type', async ({ page }, info) => {
  const rules = layers({}, { infra: { match: ['type:a.Platform@class'] } });
  await open(page, info, platform, rules);
  expect(inInfra(info, platform, rules)).toEqual(['src/commonMain/kotlin/a/Platform.kt']);
  expect(await groups(page)).toMatchObject({ Platform: ['Infrastructure', 'Not in a group'], url0: ['Infrastructure'], url1: ['Not in a group'] });
  await row(page, 'Platform').last().locator('.nm').click();
  await expect(page.locator('#pbody .kv')).toContainText('Type alias');
  await expect(page.locator('#pbody .how')).toHaveCount(0);
});

test('FR-132: a selected arc of a moved type stays that arc at another depth', async ({ page }, info) => {
  // Alpha uses Beta, Beta uses Repo and Repo uses Alpha, all in one file.
  const model = { title: 'one', edgeKinds: ['uses'], nodes: [{ k: 'module', n: 'one' }, { k: 'file', n: 'O.kt', path: 'O.kt', p: 0 },
    ...['Alpha', 'Beta', 'Repo'].map(n => ({ k: 'class', n, q: n, p: 1 }))], edges: [[2, 3, 0, 1, [1]], [3, 4, 0, 1, [2]], [4, 2, 0, 1, [3]]] };
  await open(page, info, model, layers({ 'F:one:O.kt': 'app', 'T:one:Repo': 'infra' }));
  const at = async depth => { await page.locator(`#levels button[data-v="${depth}"]`).click(); return (await page.locator('#pbody h2').allTextContents()).join(' > '); };
  const shown = () => page.locator('#pbody h2').allTextContents();
  for (const [from, to, groups, types] of [['Repo', 'O.kt', 'Infrastructure > Application', 'Repo > Alpha'], ['O.kt', 'Repo', 'Application > Infrastructure', 'Beta > Repo']]) {
    await page.locator('#levels button[data-v="2"]').click();
    await clickArc(page, from, to);
    expect(await shown()).toEqual([from, to]);
    expect(await at(0)).toBe(groups);
    expect(await at(3)).toBe(types);
    await page.keyboard.press('Escape');
  }
});

test('FR-132: the lines of a moved type count once in the group around both', async ({ page }, info) => {
  const model = { title: 'one', edgeKinds: [], edges: [], nodes: [{ k: 'module', n: 'one' }, { k: 'file', n: 'O.kt', path: 'O.kt', loc: 100, p: 0 }, { k: 'class', n: 'Repo', q: 'Repo', loc: 40, p: 1 }] };
  await open(page, info, model, layers({ 'F:one:O.kt': 'app', 'T:one:Repo': 'infra' }, { infra: { parent: 'app' } }));
  for (const [name, lines] of [['Application', '100'], ['Infrastructure', '40']]) {
    await row(page, name).locator('.nm').click();
    await expect(page.locator('#pbody .kv')).toContainText('Lines' + lines);
  }
  // A nested type back in the group of the file, whose lines hold it already.
  model.nodes.push({ k: 'class', n: 'Inner', q: 'Repo.Inner', loc: 10, p: 2 });
  await open(page, info, model, layers({ 'F:one:O.kt': 'app', 'T:one:Repo': 'infra', 'T:one:Repo.Inner': 'app' }), 'nested');
  await row(page, 'Application').locator('.nm').click();
  await expect(page.locator('#pbody .kv')).toContainText('Lines100');
});

test('FR-132: a nested type of a test file stays test code in another group', async ({ page }, info) => {
  const model = { title: 'one', edgeKinds: [], edges: [], nodes: [{ k: 'module', n: 'one' }, { k: 'file', n: 'O.ts', path: 'O.ts', t: 1, p: 0 },
    { k: 'namespace', n: 'Outer', q: 'Outer', p: 1 }, { k: 'class', n: 'Inner', q: 'Outer.Inner', p: 2 },
    { k: 'file', n: 'P.ts', path: 'P.ts', p: 0 }, { k: 'class', n: 'Plain', q: 'Plain', p: 4 }] };
  await open(page, info, model, layers({ 'F:one:P.ts': 'app', 'T:one:Outer.Inner': 'infra' }));
  await expect(row(page, 'Plain')).toBeVisible();
  await expect(row(page, 'Inner')).toHaveCount(0);
  await page.click('#showMenu > summary');
  await page.check('#optTests');
  await expect(row(page, 'Inner')).toBeVisible();
});
