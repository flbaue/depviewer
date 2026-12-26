// FR-150: depviewer edit in the browser. Each scenario scans a copy of the fixture and serves it.
// test/checks/edit.py checks the server itself (QR-015).
const { test, expect } = require('@playwright/test');
const { spawn } = require('child_process');
const axe = require('axe-core');
const fs = require('fs');
const http = require('http');
const path = require('path');
const { page_, row, tree, arcList } = require('./helpers');

const root = path.resolve(__dirname, '../..');
const build = process.env.DEPVIEWER_BUILD || path.join(root, 'build');
const running = [];
test.describe.configure({ mode: 'parallel' });   // most of the time is the scans

// Runs edit on a copy of the fixture. rules: its architecture.json, folder: its name.
// Resolves to { url, dir, end() }, end() is Ctrl+C.
async function edit(info, { rules, folder = 'fixture' } = {}) {
  const dir = info.outputPath(folder);
  fs.cpSync(path.join(root, 'test/fixture'), dir, { recursive: true });
  if (rules) fs.copyFileSync(path.join(root, rules), path.join(dir, 'architecture.json'));
  const p = spawn(path.join(build, 'depviewer-go'), ['edit', '--no-browser', dir], { env: { DEPVIEWER_KOTLIN: path.join(build, 'tools/kotlinc-2.4.0/kotlinc'), ...process.env,
    DEPVIEWER_HOME: root, DEPVIEWER_JVM_EXTRACTOR: path.join(build, 'classes') } });
  running.push(p);
  const ended = new Promise(done => p.on('exit', done));
  let log = '';
  p.stderr.on('data', d => { log += d; });
  const url = await new Promise((done, failed) => {
    let out = '';
    p.stdout.on('data', d => { out += d; const m = /http:\/\/\S+/.exec(out); if (m) done(m[0]); });
    p.on('exit', code => failed(new Error(`edit exited ${code}: ${log}`)));
  });
  return { url, dir, end: () => { p.kill('SIGINT'); return ended; } };
}
test.afterEach(() => { for (const p of running.splice(0)) p.kill('SIGKILL'); });

const files = dir => fs.readdirSync(dir, { recursive: true }).sort();
const start = page => page.locator('#start');
const shown = async page => ({ rows: await tree(page), arcs: (await arcList(page)).map(({ i, ...a }) => a) });

test('FR-150: edit mode shows the tree and arcs of the viewer of a scan', async ({ page }, info) => {
  const e = await edit(info);
  for (const level of [1, 2, 4]) {
    await page.goto(page_('fixture-bare.html') + '?level=' + level);
    const scan = await shown(page);
    expect(scan.rows.length).toBeGreaterThan(3);
    await page.goto(e.url + '&level=' + level);
    expect(await shown(page)).toEqual(scan);
  }
});

test('FR-150: with an architecture file it opens in its view, with its violations, and offers no start', async ({ page }, info) => {
  await page.goto(page_('fixture-arch.html'));
  const scan = await shown(page), broken = await page.locator('#pbody li[data-place]').allTextContents();
  expect(broken.length).toBeGreaterThan(0);
  const e = await edit(info, { rules: 'test/fixture-architecture.json' });
  await page.goto(e.url);
  expect(await shown(page)).toEqual(scan);
  expect(await page.locator('#pbody li[data-place]').allTextContents()).toEqual(broken);
  await expect(start(page)).toHaveCount(0);
});

for (const [how, button] of [['the draft', 'Start with a draft'], ['an empty view', 'Start with an empty view']]) {
  test(`FR-150: without an architecture file ${how} is a start that writes no file`, async ({ page }, info) => {
    const e = await edit(info), before = files(e.dir);
    await page.goto(e.url);
    await expect(start(page)).toContainText(path.join(e.dir, 'architecture.json'));
    await expect(page.getByRole('heading', { name: 'First steps' })).toHaveCount(0);
    await page.getByRole('button', { name: button }).focus();
    await page.keyboard.press('Enter');
    for (const again of [false, true]) {
      if (again) await page.reload();
      await expect(start(page)).toHaveCount(0);
      await expect(page.locator('#viewSel option:checked')).toHaveText('Architecture');
      await expect(row(page, 'notify').and(page.locator('.grp'))).toHaveCount(how === 'the draft' ? 1 : 0);
    }
    expect(files(e.dir)).toEqual(before);
    expect(await e.end()).toBe(0);
  });
}

test('FR-150: views in the browser storage neither show nor change', async ({ page }, info) => {
  const e = await edit(info, { rules: 'test/fixture-architecture.json' });
  await page.goto(e.url);
  const mine = JSON.stringify({ views: [{ id: 'old', name: 'Old', groups: [], assign: {} }], current: 'old' });
  await page.evaluate(v => localStorage.setItem('depviewer:views:fixture', v), mine);
  await page.reload();
  await expect(page.locator('#viewSel option')).toHaveText(['Physical structure', 'Layers']);
  await page.click('#addGroup');
  await page.keyboard.press('Enter');
  await expect(page.locator('.row.grp .nm', { hasText: /^Group \d+$/ })).toHaveCount(1);
  expect(await page.evaluate(() => localStorage.getItem('depviewer:views:fixture'))).toBe(mine);
  await expect(page.locator('#pbody')).not.toContainText('saved in this browser');
});

test('FR-150: a start asks before it drops groups that were made in the page', async ({ page }, info) => {
  const e = await edit(info), asked = [];
  let answer = false;
  page.on('dialog', d => { asked.push(d.message()); return answer ? d.accept() : d.dismiss(); });
  await page.goto(e.url);
  await page.click('#addGroup');
  await page.keyboard.press('Enter');
  await page.getByRole('button', { name: 'Start with an empty view' }).click();
  await expect(row(page, 'Group 1')).toBeVisible();
  expect(asked).toEqual([expect.stringContaining('Export views')]);
  answer = true;
  await page.getByRole('button', { name: 'Start with an empty view' }).click();
  await expect(start(page)).toHaveCount(0);
  await expect(row(page, 'Group 1')).toHaveCount(0);
  expect(asked.length).toBe(2);
});

test('FR-150: a start says so when depviewer has ended', async ({ page }, info) => {
  const e = await edit(info);
  await page.goto(e.url);
  expect(await e.end()).toBe(0);
  await page.getByRole('button', { name: 'Start with a draft' }).click();
  await expect(page.getByRole('alert')).toContainText('Is depviewer edit still running?');
  await expect(page.getByRole('button', { name: 'Start with a draft' })).toBeEnabled();
});

// The page of another server on this machine. Browsers keep a website's requests from 127.0.0.1 on their own.
test('QR-015: a page of another origin gets nothing, also with the key', async ({ page }, info) => {
  const e = await edit(info), start = e.url.replace('/?key=', '/start/empty?key='), key = new URL(e.url).searchParams.get('key');
  const other = http.createServer((_, r) => r.setHeader('Content-Type', 'text/html').end(`<iframe src="${e.url}"></iframe>`));
  await new Promise(done => other.listen(0, '127.0.0.1', done));
  await page.goto(`http://127.0.0.1:${other.address().port}/`);
  const got = await page.evaluate(async ([url, start, key]) => {
    const ask = (u, o) => fetch(u, o).then(r => r.text(), () => 'refused');
    return [await ask(url), await ask(start, { method: 'POST', headers: { 'X-Depviewer-Key': key } }), await ask(start, { method: 'POST', mode: 'no-cors' })];
  }, [e.url, start, key]);
  expect(got).toEqual(['refused', 'refused', '']);
  expect(await page.frames()[1].locator('#title').count()).toBe(0);
  await page.goto(e.url);
  other.close();
  await expect(page.locator('#start')).toBeVisible();   // nobody made the start
});

test('QR-007, QR-008: the start shows markup in a path as text, and axe-core finds nothing', async ({ page }, info) => {
  const e = await edit(info, { folder: '<img src=x onerror=window.pwned=1>' });
  for (const colorScheme of ['light', 'dark']) for (const width of [1400, 320]) {
    await page.emulateMedia({ colorScheme });
    await page.setViewportSize({ width, height: 800 });
    await page.goto(e.url);
    await expect(start(page)).toContainText('<img src=x');
    expect(await page.evaluate(() => [window.pwned, document.images.length, document.documentElement.scrollWidth <= innerWidth])).toEqual([undefined, 0, true]);
    // The page's own policy blocks a script tag, so axe-core comes in through the debugger.
    await page.evaluate(axe.source);
    const found = await page.evaluate(() => window.axe.run(document, { resultTypes: ['violations'], runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'] }).then(r => r.violations.map(v => v.id)));
    expect(found, `${colorScheme} at ${width}`).toEqual([]);
  }
});
