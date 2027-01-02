// FR-154: accepting the current violations in edit mode writes the baseline, after its numbers and never by the way.
const { test, expect } = require('@playwright/test');
const { spawnSync } = require('child_process');
const axe = require('axe-core');
const fs = require('fs');
const path = require('path');
const { row } = require('./helpers');
const { edit, endAll, root, build } = require('./editing');
const { RULES, NOTIFY, button, text, problem } = require('./drafts');

test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);
const errors = [];
test.beforeEach(({ page }) => { errors.length = 0; page.on('pageerror', e => errors.push(e.message)); });
test.afterEach(() => expect(errors).toEqual([]));

const OLD = 'layers|app-not-infra|T:fixture:com.example.app.Main|T:fixture:com.example.infra.Old';
const base = page => page.locator('#pbody .base');
const start = page => base(page).getByRole('button', { name: 'Accept current violations…' });
const form = page => page.locator('#pbody .rform');
const inForm = (page, name) => form(page).getByRole('button', { name, exact: true });
const why = page => page.locator('#baseWhy');
const off = l => expect(l).toHaveAttribute('aria-disabled', 'true');
const on = l => expect(l).not.toHaveAttribute('aria-disabled');
// Opens the fixture with a baseline: { e, file, read() }. baseline: its entries, null for a file that does not exist.
async function project(page, info, baseline = [], skip = false) {
  const file = info.outputPath('baseline.json');
  if (baseline) fs.writeFileSync(file, JSON.stringify(baseline));
  let rules = RULES;
  if (skip) {   // a module without its toolchain
    rules = undefined;
    fs.mkdirSync(info.outputPath('fixture/tool'), { recursive: true });
    fs.writeFileSync(info.outputPath('fixture/tool/go.mod'), 'module example.com/<b>tool</b>\n');
    fs.writeFileSync(info.outputPath('fixture/tool/a.go'), 'package tool\n');
    fs.copyFileSync(path.join(root, RULES), info.outputPath('fixture/architecture.json'));
  }
  const e = await edit(info, { rules, args: ['--baseline', file] });
  await page.goto(e.url);
  return { e, file, read: () => fs.readFileSync(file, 'utf8') };
}
const check = (e, ...args) => spawnSync(path.join(build, 'depviewer-go'), ['check', ...args, e.dir],
  { env: { DEPVIEWER_KOTLIN: path.join(build, 'tools/kotlinc-2.4.0/kotlinc'), ...process.env, DEPVIEWER_HOME: root, DEPVIEWER_JVM_EXTRACTOR: path.join(build, 'classes') }, encoding: 'utf8' });

test('FR-154: after a save and accepting, the check passes and the file is the one of --update-baseline', async ({ page }, info) => {
  const { e, file, read } = await project(page, info, [OLD]), before = read();
  await row(page, NOTIFY).dragTo(row(page, 'Domain'));
  await expect(text(page)).toContainText('Not saved.');
  await off(start(page));
  await expect(why(page)).toHaveText('Save first. The baseline must fit the saved rules.');
  await start(page).click({ force: true });
  await expect(form(page)).toHaveCount(0);
  await button(page, 'Save').click();
  await on(start(page));
  await expect(base(page)).toContainText('baseline.json accepts 0 violations.');
  await expect(why(page)).toHaveText(/^\d+ new violations fail the check\.$/);
  const open = parseInt(await why(page).textContent(), 10);
  await start(page).click();
  await expect(form(page).getByRole('heading', { name: 'Accept the current violations?' })).toBeFocused();
  await expect(form(page)).toContainText(`Newly accepted (${open})`);
  await expect(form(page)).toContainText('Order.java → PriceCalculator.java');
  await expect(form(page)).toContainText('com.example.app.Main → com.example.infra.Old');
  await expect(form(page).getByRole('status')).toContainText(`${open} accepted, 1 dropped`);
  expect(read()).toBe(before);
  await inForm(page, 'Write baseline').click();
  await expect(text(page)).toHaveText(`No changes in your draft. Wrote baseline.json: ${open} newly accepted, 1 dropped.`);
  await expect(form(page)).toHaveCount(0);
  await expect(start(page)).toBeFocused();
  await off(start(page));
  await expect(why(page)).toHaveText('There is nothing new to accept.');
  await expect(base(page)).toContainText(`baseline.json accepts ${open} violations.`);
  await expect(page.locator('#pbody h2')).toHaveText('Nothing new breaks a rule');
  await expect(base(page).getByRole('heading', { name: /^Accepted in the baseline/ })).toBeVisible();   // the places it accepts
  await expect(page.locator('#arcs path.viol')).toHaveCount(0);
  expect(check(e, '--baseline', file).status).toBe(0);
  const other = info.outputPath('cli.json');
  fs.writeFileSync(other, before);
  expect(check(e, '--baseline', other, '--update-baseline').status).toBe(0);
  expect(read()).toBe(fs.readFileSync(other, 'utf8'));
});

test('FR-154: a reload shows the new baseline, also after the file was reverted', async ({ page }, info) => {
  const { file } = await project(page, info, []), before = await why(page).textContent();
  await start(page).click();
  await inForm(page, 'Write baseline').click();
  await expect(text(page)).toContainText('Wrote baseline.json');
  await page.reload();
  await expect(why(page)).toHaveText('There is nothing new to accept.');
  fs.writeFileSync(file, '[]');   // as git checkout does
  await page.reload();
  await expect(why(page)).toHaveText(before);
  await on(start(page));
});

test('FR-154: a baseline that cannot be read any more is named, and the step opens once it is corrected', async ({ page }, info) => {
  const { file, read } = await project(page, info, []);
  await start(page).click();
  await inForm(page, 'Write baseline').click();
  await expect(why(page)).toHaveText('There is nothing new to accept.');
  const good = read();
  fs.writeFileSync(file, '[');
  await page.reload();
  await expect(base(page)).toContainText('The baseline cannot be used as it is now.');
  await expect(base(page)).toContainText('baseline.json: invalid JSON');
  await expect(why(page)).toHaveText('The numbers are those of the file before. Correct it, then choose this again.');
  await start(page).click();
  await expect(problem(page).first()).toContainText('The baseline cannot be used as it is now.');
  await expect(form(page)).toHaveCount(0);
  expect(read()).toBe('[');
  fs.writeFileSync(file, '[]');
  await start(page).click();
  await expect(form(page)).toContainText('Newly accepted');
  await inForm(page, 'Cancel').click();
  await expect(base(page)).not.toContainText('cannot be used');
  expect(good).not.toBe('[]');
});

test('FR-154: a broken file where none was is named as broken, not as missing', async ({ page }, info) => {
  const file = info.outputPath('none.json'), missing = 'does not exist yet';
  for (const rules of [RULES, undefined]) {   // with a view, and the start without an architecture file
    fs.rmSync(file, { force: true });
    await page.goto((await edit(info, { rules, folder: rules ? 'with' : 'without', cwd: info.outputPath(), args: ['--baseline', 'none.json'] })).url);
    const panel = page.locator('#pbody');
    await expect(panel).toContainText('none.json ' + missing);
    fs.writeFileSync(file, '[');
    await page.reload();
    await expect(panel).toContainText(`The baseline cannot be used as it is now. none.json: invalid JSON`);
    await expect(panel).not.toContainText('none.json ' + missing);
    await expect(panel).not.toContainText('of the file before');
  }
});

test('FR-154: Cancel writes nothing, and the focus goes back to the button', async ({ page }, info) => {
  const { read } = await project(page, info, []);
  await start(page).click();
  await inForm(page, 'Cancel').click();
  await expect(start(page)).toBeFocused();
  await expect(text(page)).toHaveText('No changes in your draft.');
  expect(read()).toBe('[]');
});

test('FR-154: a baseline that does not exist yet is written the first time', async ({ page }, info) => {
  const { e, file, read } = await project(page, info, null);
  await expect(base(page)).toContainText('baseline.json does not exist yet.');
  const all = JSON.parse(check(e, '--allow-incomplete', '--format', 'json').stdout).violations.length;
  expect(all).toBeGreaterThan(0);
  await expect(why(page)).toHaveText(`${all} violations fail the check.`);   // all count as new
  await expect(page.locator('#pbody .accepted')).toHaveCount(0);
  await start(page).click();
  await expect(form(page).getByRole('status')).toContainText(`${all} accepted`);
  expect(fs.existsSync(file)).toBe(false);
  await inForm(page, 'Write baseline').click();
  await expect(text(page)).toContainText('Wrote baseline.json');
  expect(JSON.parse(read()).length).toBe(all);
});

test('FR-154: without an architecture file the app says, too, that the baseline does not exist', async ({ page }, info) => {
  const e = await edit(info, { args: ['--baseline', info.outputPath('none.json')] });
  await page.goto(e.url);
  await expect(page.locator('#start')).toBeVisible();
  await expect(page.locator('#pbody')).toContainText('none.json does not exist yet.');
});

test('FR-155: after a scan that skipped code the bar says so beside the step to accept violations', async ({ page }, info) => {
  const { e } = await project(page, info, [OLD]), tool = path.join(e.dir, 'tool');
  await start(page).click();
  await expect(form(page)).toBeVisible();
  fs.mkdirSync(tool);
  fs.writeFileSync(path.join(tool, 'go.mod'), 'module example.com/<b>tool</b>\n');
  fs.writeFileSync(path.join(tool, 'a.go'), 'package tool\n');
  await page.getByRole('button', { name: 'Rescan' }).click();
  await expect(form(page).locator('.skipped')).toContainText('(Go): ', { timeout: 25000 });   // its numbers are new
  await expect(text(page)).toHaveText('No changes in your draft. The scan skipped code.');
});

test('FR-154: code the scan skipped is named and has to be confirmed', async ({ page }, info) => {
  const { e, file, read } = await project(page, info, [OLD], true);
  await start(page).click();
  await expect(form(page).locator('.skipped')).toContainText('<b>tool</b> (Go): ');
  await expect(form(page)).toContainText('Not found in this scan. Those in the skipped code may still occur.');
  await expect(form(page).locator('.skipped')).toContainText('and those violations are new again after the next full scan.');
  const write = inForm(page, 'Write baseline');
  await off(write);
  await write.click({ force: true });
  expect(JSON.parse(read())).toEqual([OLD]);
  const sure = form(page).getByLabel('Accept without the skipped code');
  await sure.check();
  await expect(sure).toBeFocused();
  await write.click();
  await expect(text(page)).toContainText('Wrote baseline.json');
  expect(check(e, '--baseline', file).status).toBe(2);
  expect(check(e, '--baseline', file, '--allow-incomplete').status).toBe(0);
});

test('FR-154: without --baseline the app names the option', async ({ page }, info) => {
  const e = await edit(info, { rules: RULES });
  await page.goto(e.url);
  await expect(base(page)).toContainText('depviewer edit --baseline baseline.json');
  await expect(start(page)).toHaveCount(0);
  await page.locator('#focus').getByRole('button', { name: 'Cycles' }).click();
  await expect(base(page)).toContainText('depviewer edit --baseline baseline.json');
});

test('FR-154: when the files changed meanwhile nothing is written, and the app says why', async ({ page }, info) => {
  const { e, file, read } = await project(page, info, []);
  await start(page).click();
  await expect(form(page)).toContainText('Newly accepted');   // the numbers of the file before
  fs.writeFileSync(file, JSON.stringify([OLD]));
  await inForm(page, 'Write baseline').click();
  await expect(form(page).getByRole('alert')).toContainText('nothing was written. These are the new numbers.');
  await expect(form(page)).toContainText('Dropped (1)');
  expect(JSON.parse(read())).toEqual([OLD]);
  const arch = path.join(e.dir, 'architecture.json'), a = JSON.parse(fs.readFileSync(arch, 'utf8'));
  a.views[0].rules.pop();
  fs.writeFileSync(arch, JSON.stringify(a));
  await inForm(page, 'Write baseline').click();
  await expect(form(page).getByRole('alert')).toContainText('The architecture file changed. Save first');
  expect(JSON.parse(read())).toEqual([OLD]);
  await inForm(page, 'Cancel').click();
  await start(page).click();
  await expect(problem(page)).toContainText('The architecture file changed. Save first');
  await expect(form(page)).toHaveCount(0);
});

test('FR-154: a lost answer keeps the step open, and a change of the draft closes it', async ({ page }, info) => {
  const { read } = await project(page, info, []);
  await start(page).click();
  await page.route('**/accept/write?*', r => r.abort());
  await inForm(page, 'Write baseline').click();
  await expect(form(page).getByRole('alert')).toHaveText('No answer. Is depviewer edit still running?');
  await row(page, NOTIFY).dragTo(row(page, 'Domain'));
  await expect(form(page)).toHaveCount(0);
  await expect(text(page)).toContainText('Not saved.');
  await off(start(page));
  expect(read()).toBe('[]');
});

test('FR-154: when another form opens before the numbers arrive, the app says that the step did not open', async ({ page }, info) => {
  await project(page, info, []);
  let go;
  await page.route('**/accept?*', async r => { await new Promise(done => { go = done; }); await r.continue(); });
  await start(page).click();
  await expect.poll(() => !!go).toBe(true);
  await page.getByRole('button', { name: 'Add rule' }).click();
  go();
  await expect(page.locator('#draftProblem')).toHaveText('The step to accept violations did not open, because another form is open. Close it and choose the step again.');
  await expect(form(page).locator('h2')).toHaveText('What should the rule check?');
  await inForm(page, 'Cancel').click();
  await page.unroute('**/accept?*');
  await start(page).click();
  await expect(form(page).locator('h2')).toHaveText('Accept the current violations?');
  await expect(page.locator('#draftProblem')).toHaveText('');
});

test('FR-154: an entry in another form shows as it is, without a rule', async ({ page }, info) => {
  await project(page, info, ['layers|odd']);
  await start(page).click();
  await expect(form(page).locator('section').filter({ hasText: 'Dropped (1)' }).locator('li')).toHaveText('layers|odd');
});

test('FR-154: warnings alone do not fail the check', async ({ page }, info) => {
  const a = JSON.parse(fs.readFileSync(path.join(root, RULES), 'utf8')), v = a.views[0], file = info.outputPath('baseline.json');
  v.rules = [{ id: 'loners', kind: 'independent', groups: ['app', 'svc', 'dom', 'infra'], severity: 'warning' }];
  fs.writeFileSync(info.outputPath('rules.json'), JSON.stringify(a));
  const e = await edit(info, { rules: path.relative(root, info.outputPath('rules.json')), args: ['--baseline', file] });
  await page.goto(e.url);
  await expect(why(page)).toHaveText(/^\d+ violations are not accepted yet\.$/);
});

test('FR-154: a long list shows all entries on demand', async ({ page }, info) => {
  await project(page, info, Array.from({ length: 25 }, (_, i) => OLD + i));
  await start(page).click();
  const places = form(page).locator('section', { hasText: 'Dropped (25)' }).locator('li');
  await expect(places).toHaveCount(20);
  await inForm(page, 'Show all 25').click();
  await expect(places).toHaveCount(25);
});

test('FR-154: a place that would be accepted shows in the tree, with the mouse and the keyboard', async ({ page }, info) => {
  await project(page, info, []);
  await start(page).click();
  const places = form(page).getByRole('button', { name: /Order\.java → PriceCalculator\.java/ }), cycle = form(page).getByRole('button', { name: /^cycle / });
  await expect(places).toHaveCount(2);   // of two rules
  const arcs = page.locator('#arcs path.arc'), all = await arcs.count();
  expect(all).toBeGreaterThan(1);
  await places.first().click();
  await expect(places.first()).toHaveAttribute('aria-current', 'true');
  await expect(places.first()).toBeFocused();
  await expect(form(page).locator('[aria-current]')).toHaveCount(1);   // not the entries of other rules at the same place
  await expect(page.locator('#arcs path.arc.on')).toHaveCount(1);
  await expect(page.locator('#arcs')).toHaveClass(/faded/);
  expect(await arcs.count()).toBeGreaterThanOrEqual(all);   // the others fade, none is hidden
  await page.keyboard.press('Enter');   // a second time clears it
  await expect(page.locator('#arcs')).not.toHaveClass(/faded/);
  await cycle.focus();
  await page.keyboard.press('Enter');
  await expect(cycle).toHaveAttribute('aria-current', 'true');
  await form(page).locator('summary').first().click();
  await cycle.click();
  await expect(form(page).locator('details').first()).not.toHaveAttribute('open');   // what was closed stays closed
  await inForm(page, 'Write baseline').click();
  await expect(text(page)).toContainText('Wrote baseline.json');
});

test('FR-154: a place shows in the tree also in the focus Cycles, and one of another view switches to it', async ({ page }, info) => {
  const a = JSON.parse(fs.readFileSync(path.join(root, RULES), 'utf8')), v = a.views.find(x => x.id === 'layers');
  a.views.push({ ...structuredClone(v), id: 'other', name: 'Other' }, { ...structuredClone(v), id: 'same', name: 'Other' });
  const rules = info.outputPath('two.json'), file = info.outputPath('baseline.json');
  fs.writeFileSync(rules, JSON.stringify(a));
  fs.writeFileSync(file, '[]');
  await page.goto((await edit(info, { rules, args: ['--baseline', file] })).url);
  const arcs = page.locator('#arcs path.arc.on'), current = form(page).locator('[aria-current]');
  await page.locator('#focus').getByRole('button', { name: 'Cycles' }).click();
  await start(page).click();
  const places = form(page).getByRole('button', { name: /Order\.java → PriceCalculator\.java/ });
  await expect(places).toHaveCount(6);   // of two rules in three views
  await expect(form(page).locator('details')).toHaveCount(9);   // also of views with the same name
  await places.first().click();
  await expect(current).toHaveCount(1);
  await expect(arcs).toHaveCount(1);
  await form(page).locator('summary').first().click();
  await places.last().click();
  await expect(page.locator('#viewSel')).toHaveValue('same');
  await expect(places.last()).toHaveAttribute('aria-current', 'true');
  await expect(places.last()).toBeFocused();
  await expect(current).toHaveCount(1);
  await expect(arcs).toHaveCount(1);
  await expect(form(page).locator('details').first()).not.toHaveAttribute('open');   // what was closed stays closed
  await expect(text(page)).toHaveText('No changes in your draft.');
  await inForm(page, 'Write baseline').click();
  await expect(text(page)).toContainText('Wrote baseline.json');
});

test('FR-154: when only old entries are left, the step says that it drops them', async ({ page }, info) => {
  const { e, file, read } = await project(page, info, []);
  const now = JSON.parse(check(e, '--allow-incomplete', '--format', 'json').stdout).violations.map(v => v.fingerprint);
  fs.writeFileSync(file, JSON.stringify([...now, OLD]));
  await page.reload();
  await expect(why(page)).toHaveText('Nothing new breaks a rule. 1 old entry no longer occurs, so it would be dropped.');
  await start(page).click();
  await expect(form(page).locator('h2')).toHaveText('Drop the old entry?');
  await expect(form(page)).toContainText('There is nothing new to accept. The file gets shorter.');
  await expect(form(page)).not.toContainText('Newly accepted');
  await expect(form(page).getByRole('status')).toContainText('1 dropped, nothing new accepted');
  await inForm(page, 'Write baseline').click();
  await expect(text(page)).toHaveText('No changes in your draft. Wrote baseline.json: 1 dropped.');
  expect(JSON.parse(read()).sort()).toEqual(now.sort());
});

for (const width of [1400, 390]) test(`FR-154: a baseline that cannot be written is named above the tree and can be tried again, ${width} pixels wide`, async ({ page }, info) => {
  await page.setViewportSize({ width, height: 844 });
  const { file, read } = await project(page, info, []);
  const strip = page.locator('#strip');
  fs.chmodSync(file, 0o444);
  await start(page).click();
  await inForm(page, 'Write baseline').click();
  await expect(strip).toContainText('The baseline was not written. The file is as it was. Your draft is not affected.');
  await expect(strip).toContainText('read-only');
  await expect(page.locator('#draftProblem')).toHaveText('');
  await page.evaluate(axe.source);
  expect(await page.evaluate(() => axe.run('#strip', { runOnly: ['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa'] }).then(r => r.violations.map(x => x.id)))).toEqual([]);
  const again = strip.getByRole('button', { name: 'Write it again' }), answer = page.waitForResponse(/\/accept\//);
  await again.focus();
  await page.keyboard.press('Enter');
  await answer;
  await expect(page.locator('#draft')).not.toHaveAttribute('aria-busy');
  await page.waitForTimeout(200);   // the answer is painted
  await expect(again).toBeFocused();   // it failed again
  await strip.getByRole('button', { name: 'Close' }).click();
  await expect(strip).toBeHidden();
  await expect(form(page).locator('h2')).toBeFocused();
  await inForm(page, 'Write baseline').click();
  await expect(strip).toBeVisible();
  expect(read()).toBe('[]');
  await inForm(page, 'Cancel').click();
  await expect(strip).toBeHidden();   // it belongs to the step
  await start(page).click();
  await inForm(page, 'Write baseline').click();
  await expect(strip).toBeVisible();
  fs.chmodSync(file, 0o644);
  await strip.getByRole('button', { name: 'Write it again' }).click();
  await expect(strip).toBeHidden();
  await expect(form(page)).toHaveCount(0);
  await expect(text(page)).toContainText('Wrote baseline.json');
  await expect(start(page)).toBeFocused();
});

test('FR-154: when the file has all violations already, the step says so', async ({ page }, info) => {
  const { e, file } = await project(page, info, []);
  await start(page).click();
  await expect(form(page)).toContainText('Newly accepted');
  check(e, '--allow-incomplete', '--baseline', file, '--update-baseline');
  const n = JSON.parse(fs.readFileSync(file, 'utf8')).length;
  expect(n).toBeGreaterThan(0);
  await inForm(page, 'Write baseline').click();
  await expect(form(page)).toContainText('The file accepts all current violations already.');
  await expect(form(page)).toContainText(`Still accepted (${n})`);
  await expect(form(page)).not.toContainText('starts empty');
});

test('FR-154: accepting works with the keyboard', async ({ page }, info) => {
  await project(page, info, [OLD], true);
  await start(page).focus();
  await page.keyboard.press('Enter');
  await expect(form(page).locator('h2')).toBeFocused();
  await page.keyboard.press('Tab');
  await page.keyboard.press('Space');
  await expect(form(page).getByLabel('Accept without the skipped code')).toBeChecked();
  await inForm(page, 'Write baseline').focus();
  await page.keyboard.press('Enter');
  await expect(text(page)).toContainText('Wrote baseline.json');
  await expect(start(page)).toBeFocused();
});

for (const [name, size, colorScheme] of [['light', { width: 1400, height: 900 }, 'light'], ['dark', { width: 1400, height: 900 }, 'dark'], ['phone', { width: 320, height: 844 }, 'light'], ['dark phone', { width: 390, height: 844 }, 'dark']])
  test(`FR-154: the section and the step have no accessibility violation and fit, ${name}`, async ({ page }, info) => {
    await page.setViewportSize(size);
    await page.emulateMedia({ colorScheme });
    await project(page, info, [OLD], true);
    const fine = async () => {
      await page.waitForTimeout(200);
      await page.evaluate(axe.source);
      const r = await page.evaluate(() => axe.run(document, { runOnly: ['wcag2a', 'wcag2aa', 'wcag21aa', 'wcag22aa'] }));
      expect(r.violations.map(v => `${v.id}: ${v.nodes.map(n => n.target).join(' ')}`)).toEqual([]);
      expect(await page.evaluate(() => { const a = document.querySelector('aside'); return a.scrollWidth <= a.clientWidth && document.body.scrollWidth <= innerWidth; })).toBe(true);
    };
    await fine();
    await start(page).click();
    await expect(form(page)).toBeVisible();
    await fine();
    if (size.width < 700) await expect(page.locator('#tree')).toBeHidden();
  });
