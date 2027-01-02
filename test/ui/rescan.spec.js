// FR-155: scanning again in edit mode while the draft stays.
const { test, expect } = require('@playwright/test');
const axe = require('axe-core');
const fs = require('fs');
const path = require('path');
const { row } = require('./helpers');
const { endAll } = require('./editing');
const { RULES, NOTIFY, IN_NOTIFY, open, button, text, strip, select, groups, groupOf } = require('./drafts');

test.describe.configure({ mode: 'parallel' });
test.setTimeout(60000);
test.afterEach(endAll);

const result = page => page.getByRole('region', { name: 'Result of the scan' });
const RULES_FILE = path.resolve(__dirname, '../..', RULES);
const SRC = 'src/main/java/com/example';
// What an agent does: PriceCalculator, which Order uses, moves from the service to the infrastructure. A new class
// of the domain uses it too.
function movePrices({ dir }) {
  const file = name => path.join(dir, SRC, name), change = (from, to, old, text) => fs.writeFileSync(file(to), fs.readFileSync(file(from), 'utf8').replaceAll(old, text));
  change('service/PriceCalculator.java', 'infra/PriceCalculator.java', 'package com.example.service;', 'package com.example.infra;');
  fs.rmSync(file('service/PriceCalculator.java'));
  change('domain/Order.java', 'domain/Order.java', 'com.example.service.PriceCalculator', 'com.example.infra.PriceCalculator');
  fs.writeFileSync(file('domain/Extra.java'), 'package com.example.domain;\nclass Extra { com.example.infra.PriceCalculator p; }\n');
}
async function addGroup(page, name) {
  await page.click('#addGroup');
  await page.keyboard.type(name);
  await page.keyboard.press('Enter');
  await expect(text(page)).toContainText('Not saved.');
}
async function rescan(page) {
  await button(page, 'Rescan').click();
  await expect(text(page)).toContainText('Scan:', { timeout: 30000 });
}

test('FR-155: a file that moved shows in its new package, and the draft, its steps, the open rows and the selection stay', async ({ page }, info) => {
  const e = await open(page, info);
  await addGroup(page, 'Mine');
  await page.click('#levels button[data-v="3"]');
  await select(page, 'OrderService');
  const expanded = await page.locator('.row').count();
  fs.mkdirSync(path.join(e.dir, SRC, 'extra'));
  fs.writeFileSync(path.join(e.dir, SRC, 'extra/Added.java'), 'package com.example.extra;\npublic class Added { com.example.service.OrderService s; }\n');
  await button(page, 'Rescan').click();
  await expect(text(page)).toContainText('Scanning. You can go on working.');
  await expect(button(page, 'Rescan')).toHaveAttribute('aria-disabled', 'true');
  await expect(text(page)).toContainText('Scan:', { timeout: 30000 });
  expect(await groups(page)).toContain('Mine');
  await expect(row(page, 'OrderService')).toHaveClass(/sel/);
  await expect(row(page, 'Added')).toBeVisible();   // open as far as the depth shows it
  expect(await page.locator('.row').count()).toBeGreaterThan(expanded);
  await button(page, 'Show the result').click();
  await expect(result(page)).toContainText('Rescanned');
  await expect(button(page, 'Undo')).not.toHaveAttribute('aria-disabled', 'true');
  await button(page, 'Undo').click();
  await expect.poll(() => groups(page)).not.toContain('Mine');
  expect(fs.readFileSync(path.join(e.dir, 'architecture.json'), 'utf8')).toBe(fs.readFileSync(RULES_FILE, 'utf8'));
});

test('FR-155: the result names what appeared and went away, leads to it, and stays until it is closed', async ({ page }, info) => {
  const e = await open(page, info), cycles = page.locator('.rule', { hasText: 'layering' }).locator('.count');
  await expect(cycles).toHaveText('1 violation');
  movePrices(e);
  await rescan(page);
  await expect(result(page)).toContainText('appeared');
  await expect(result(page)).toContainText('Order.java → PriceCalculator.java');
  await expect(cycles).toHaveText('2 violations');
  await select(page, 'Infrastructure');
  await page.click('#levels button[data-v="2"]');
  await expect.poll(async () => (await page.locator('.row .nm').allTextContents()).join(' ')).toContain('PriceCalculator.java');
  expect(await groupOf(page, 'PriceCalculator.java')).toBe('Infrastructure');
  await button(page, 'Show the result').click();
  await result(page).getByRole('button', { name: /Order.java → PriceCalculator.java/ }).first().click();
  await expect(page.locator('#pbody h2').first()).toContainText('Order.java');
  await page.getByRole('button', { name: 'Overview' }).click();
  await result(page).getByRole('button', { name: 'Close the result' }).click();
  await expect(result(page)).toHaveCount(0);
  await expect(button(page, 'Show the result')).toBeHidden();
});

test('FR-155: an assignment whose code is gone stays in the draft and is listed until the user removes it', async ({ page }, info) => {
  const e = await open(page, info);
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect(text(page)).toContainText('Not saved.');
  fs.rmSync(path.join(e.dir, SRC, 'app/Main.java'));
  for (const set of ['main', 'test']) fs.rmSync(path.join(e.dir, `src/${set}/kotlin`), { recursive: true });
  await rescan(page);
  await expect(result(page)).toContainText('2 assignments have no code any more');
  await expect(result(page)).toContainText('was in Application');
  await result(page).getByRole('button', { name: 'Remove the assignment of com.example.notify' }).click();
  await expect(result(page)).toContainText('One assignment has no code any more');
  await button(page, 'Undo').click();
  await expect(result(page)).toContainText('2 assignments have no code any more');
});

test('FR-155: a scan that fails shows its message, and the tree and the draft stay', async ({ page }, info) => {
  const e = await open(page, info);
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect(text(page)).toContainText('Not saved.');
  const src = path.join(e.dir, 'src'), away = path.join(e.dir, '..', 'away');
  fs.renameSync(src, away);
  await button(page, 'Rescan').click();
  await expect(strip(page)).toContainText('The scan failed. You still see the scan of', { timeout: 30000 });
  await expect(strip(page).locator('code')).not.toBeEmpty();
  expect(await groupOf(page, IN_NOTIFY)).toBe('Service');
  await expect(button(page, 'Undo')).not.toHaveAttribute('aria-disabled', 'true');
  fs.renameSync(away, src);
  await strip(page).getByRole('button', { name: 'Rescan' }).click();
  await expect(strip(page)).toBeHidden();
  await expect(text(page)).toContainText('Scan: no violation appeared or went away.', { timeout: 30000 });
});

test('FR-155: a scan that skipped code says so first, and never that no violation appeared', async ({ page }, info) => {
  const e = await open(page, info), tool = path.join(e.dir, 'tool');
  fs.mkdirSync(tool);
  fs.writeFileSync(path.join(tool, 'go.mod'), 'module example.com/<b>tool</b>\n');   // no module path that Go takes
  fs.writeFileSync(path.join(tool, 'a.go'), 'package tool\n');
  await page.getByRole('button', { name: 'Edit layering' }).click();
  await button(page, 'Rescan').click();
  await expect(text(page)).toHaveText('You see what this rule breaks. It is not in the draft yet. The scan skipped code.', { timeout: 30000 });
  await expect(page.locator('#ruleCount')).toBeVisible();   // the form is still open
  await button(page, 'Show the result').click();
  await expect(result(page).locator('.skipped')).toContainText('<b>tool</b> (Go): ');
  await expect(result(page)).not.toContainText(/No violation/);
  movePrices(e);
  await button(page, 'Rescan').click();
  await expect(text(page)).toHaveText(/^No changes in your draft\. The scan skipped code\. \d+ violations? appeared(, \d+ went away)?\.$/, { timeout: 30000 });
  await expect(result(page)).toContainText('appeared');
  fs.rmSync(tool, { recursive: true });
  await rescan(page);
  await expect(text(page)).toContainText('Scan: no violation appeared or went away.');
  await expect(result(page)).toContainText('No violation appeared.');
});

test('FR-155: a changed architecture file is named, and only the user puts its changes into the draft', async ({ page }, info) => {
  const e = await open(page, info), file = path.join(e.dir, 'architecture.json'), a = JSON.parse(fs.readFileSync(file, 'utf8'));
  await addGroup(page, 'Mine');
  a.views[0].groups.push({ id: 'n', name: 'Theirs' });
  fs.writeFileSync(file, JSON.stringify(a));
  await rescan(page);
  await expect(strip(page)).toContainText('The architecture file changed too. Your draft is as it was.');
  await expect(strip(page).locator('code')).toHaveText('architecture.json: 1 change');
  expect(await groups(page)).toContain('Mine');
  expect(await groups(page)).not.toContain('Theirs');
  await strip(page).getByRole('button', { name: 'See the changes' }).click();
  await expect(page.getByText('Theirs').first()).toBeVisible();
  fs.rmSync(file);
  await rescan(page);
  await expect(strip(page)).toContainText('architecture.json is gone.');
  await strip(page).getByRole('button', { name: 'Write it anew' }).click();
  await expect(text(page)).toContainText('Saved to');
  expect(JSON.parse(fs.readFileSync(file, 'utf8')).views[0].groups.map(g => g.name)).toContain('Mine');
});

test('FR-155: the draft takes steps while the scan runs, an open form stays, and a reload waits for the scan', async ({ page }, info) => {
  const e = await open(page, info);
  let go;
  const held = new Promise(done => { go = done; });
  await page.route('**/rescan?*', async r => { const answer = await r.fetch(); await held; await r.fulfill({ response: answer }); });
  movePrices(e);
  await button(page, 'Rescan').click();
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect(text(page)).toContainText('Not saved.');
  await page.getByRole('button', { name: 'Edit layering' }).click();
  await expect(page.locator('#ruleCount')).toHaveText('1 violation');
  go();
  await expect(button(page, 'Show the result')).toBeVisible({ timeout: 30000 });
  await expect(page.locator('#ruleCount')).toHaveText('2 violations');
  expect(await groupOf(page, IN_NOTIFY)).toBe('Service');
  await button(page, 'Show the result').click();
  await expect(result(page)).toBeVisible();
  await page.unroute('**/rescan?*');
  page.on('dialog', d => d.accept());
  await button(page, 'Rescan').click();
  await page.reload();
  await expect(text(page)).toContainText('Scan:', { timeout: 30000 });
  expect(await groupOf(page, IN_NOTIFY)).toBe('Service');
});

test('QR-008: the result of a scan fits in light and dark and on a phone, and axe-core finds nothing', async ({ page }, info) => {
  const e = await open(page, info);
  movePrices(e);
  fs.rmSync(path.join(e.dir, SRC, 'app/Main.java'));
  await rescan(page);
  await page.evaluate(axe.source);
  for (const colorScheme of ['light', 'dark']) for (const width of [1400, 320]) {
    await page.emulateMedia({ colorScheme });
    await page.setViewportSize({ width, height: 800 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    if (width === 320) for (const name of ['Close the result', /Remove the assignment/]) expect((await result(page).getByRole('button', { name }).boundingBox()).height).toBeGreaterThanOrEqual(44);
    const found = await page.evaluate(() => window.axe.run(document, { resultTypes: ['violations'], runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'] }).then(r => r.violations.map(v => v.id)));
    expect(found, `${colorScheme} at ${width}`).toEqual([]);
    await page.screenshot({ path: info.outputPath(`${colorScheme}-${width}.png`) });
  }
});
