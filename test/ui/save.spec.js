// FR-153: saving the draft of edit mode, also when the architecture file changed or went away meanwhile.
const { test, expect } = require('@playwright/test');
const { spawnSync } = require('child_process');
const axe = require('axe-core');
const fs = require('fs');
const path = require('path');
const { row } = require('./helpers');
const { endAll, root, build } = require('./editing');
const { RULES, NOTIFY, IN_NOTIFY, open, button, text, problem, strip, field, select, groups, groupOf, answer } = require('./drafts');

test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);

const RULE = { id: 'no-infra', kind: 'forbid', from: 'dom', to: 'infra', severity: 'warning', description: '<b>Mine</b> & yours' };
const review = page => page.locator('#review');
const change = (page, name) => review(page).getByRole('group', { name });
const decided = page => review(page).getByRole('button', { name: 'Put into the draft' });
const fixture = () => JSON.parse(fs.readFileSync(path.join(root, RULES), 'utf8'));
// Opens the fixture: { e, file, read(), raw(), write(change) }. write is what an agent does to the file.
async function project(page, info, options) {
  const e = await open(page, info, options), file = path.join(e.dir, 'architecture.json');
  const read = () => JSON.parse(fs.readFileSync(file, 'utf8')), raw = () => fs.readFileSync(file, 'utf8');
  return { e, file, read, raw, write: f => { const a = read(); f(a, a.views[0]); fs.writeFileSync(file, JSON.stringify(a)); return raw(); } };
}
async function move(page, group) {
  await row(page, NOTIFY).dragTo(row(page, group));
  await expect(text(page)).toContainText('Not saved.');
}
async function addGroup(page, name) {
  await page.click('#addGroup');
  await page.keyboard.type(name);
  await page.keyboard.press('Enter');
  await expect(text(page)).toContainText('Not saved.');
}

test('FR-153: after a save, check reports the violations the app showed, and undo ends at the saved state', async ({ page }, info) => {
  const { e, file, raw } = await project(page, info), before = raw();
  await move(page, 'Domain');
  await expect(text(page)).toHaveText('Not saved. The last step added 17 violations.');
  expect(raw()).toBe(before);
  await button(page, 'Save').click();
  await expect(text(page)).toHaveText(`No changes. Saved to ${file}.`);
  await expect(button(page, 'Undo')).toHaveAttribute('aria-disabled', 'true');
  await expect(button(page, 'Discard changes')).toHaveAttribute('aria-disabled', 'true');
  expect(await groupOf(page, IN_NOTIFY)).toBe('Domain');
  const env = { ...process.env, DEPVIEWER_HOME: root, DEPVIEWER_JVM_EXTRACTOR: path.join(build, 'classes'), DEPVIEWER_KOTLIN: path.join(build, 'tools/kotlinc-2.4.0/kotlinc') };
  const out = info.outputPath('check.html');
  const r = spawnSync(path.join(build, 'depviewer-go'), ['check', '--allow-incomplete', '--format', 'json', '--out', out, e.dir], { env, encoding: 'utf8' });
  const found = JSON.parse(r.stdout).violations;
  const embedded = html => JSON.parse(/EMBEDDED_VIEWS = (.*);/.exec(html)[1]).views[0].violations;
  const app = embedded(await (await page.request.get(e.url)).text());
  expect(app).toEqual(embedded(fs.readFileSync(out, 'utf8')));
  expect(app.length).toBe(found.length);
  await page.reload();   // asks nothing
  await expect(text(page)).toHaveText('No changes.');
});

test('FR-153: exclude and fields depviewer does not know keep their values', async ({ page }, info) => {
  const rules = fixture(), v = rules.views[0], odd = { deep: [1.5, null, { '<a>': '&' }] };
  Object.assign(rules, { exclude: ['**/generated/**'], 'x-root': odd });
  v['x-view'] = odd; v.groups[1]['x-group'] = odd; v.rules[0]['x-rule'] = odd;
  fs.writeFileSync(info.outputPath('rules.json'), JSON.stringify(rules));
  const { file, read, raw } = await project(page, info, { rules: path.relative(root, info.outputPath('rules.json')) }), before = raw();
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to ' + file);
  expect(raw()).toBe(before);
  await move(page, 'Service');
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to ' + file);
  v.assign['P:fixture:' + NOTIFY] = 'svc';
  expect(read()).toEqual(rules);
});

test('FR-153: a file that changed outside stays until every change is decided, then both sides are saved', async ({ page }, info) => {
  const { read, raw, write } = await project(page, info);
  await addGroup(page, 'Mine');
  const outside = write((a, v) => { v.rules.push(RULE); a.exclude = ['**/generated/**']; v.groups[0].name = 'Apps'; });
  await button(page, 'Save').click();
  await expect(review(page).getByRole('heading')).toBeFocused();
  await expect(change(page, 'exclude added')).toContainText('In the file now: **/generated/**');
  await expect(change(page, 'Group Apps changed in Layers')).toContainText('Before: Application');
  await expect(change(page, 'Rule no-infra added in Layers')).toContainText('In the file now: Infrastructure');
  await expect(review(page)).toContainText('<b>Mine</b> & yours');
  await expect(review(page).getByRole('group')).toHaveCount(3);
  await change(page, 'exclude').getByLabel('Take').check();
  await change(page, 'Group Apps').getByLabel('Reject').check();
  await expect(review(page).getByRole('status')).toHaveText('1 of 3 to decide');
  await expect(decided(page)).toHaveAttribute('aria-disabled', 'true');
  await decided(page).click({ force: true });
  await expect(review(page)).toBeVisible();
  await change(page, 'Rule no-infra').getByLabel('Take').check();
  expect(raw()).toBe(outside);
  await decided(page).click();
  await expect(review(page)).toBeHidden();
  await expect(button(page, 'Save')).toBeFocused();
  await expect(text(page)).toContainText('Not saved. The last step');
  await expect(text(page)).toContainText('The exclude list is not the one of the scan');
  expect(raw()).toBe(outside);
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  const saved = read();
  expect(saved.exclude).toEqual(['**/generated/**']);
  expect(saved.views[0].rules).toEqual([...fixture().views[0].rules, RULE]);
  expect(saved.views[0].groups.map(g => g.name)).toEqual(['Application', 'Core', 'Service', 'Domain', 'Infrastructure', 'Mine']);
});

test('FR-153: where both changed an entry, the user sees both versions and picks one', async ({ page }, info) => {
  for (const [label, want] of [['Take the file’s version', ['package:theirs']], ['Keep mine', ['package:mine']]]) {
    const { read, write } = await project(page, info, { rules: RULES, folder: want[0].slice(8) });
    await select(page, 'Service');
    await field(page).fill('package:mine');
    await page.keyboard.press('Tab');
    await expect(text(page)).toContainText('Not saved.');
    write((a, v) => { v.groups[2].match = ['package:theirs']; });
    await button(page, 'Save').click();
    const c = change(page, 'Group Service changed');
    await expect(c).toContainText('You changed it too.');
    for (const s of ['Before: package:com.example.service.**', 'In the file now: package:theirs', 'In your draft: package:mine']) await expect(c).toContainText(s);
    await c.getByLabel(label).check();
    await decided(page).click();
    await button(page, 'Save').click();
    await expect(text(page)).toContainText('Saved to');
    expect(read().views[0].groups[2].match).toEqual(want);
  }
});

test('FR-153: answers stay when the draft or the file changes, and what is new is asked', async ({ page }, info) => {
  const { read, write } = await project(page, info);
  write((a, v) => { v.rules.push(RULE); });
  await button(page, 'Save').click();
  await change(page, 'Rule no-infra').getByLabel('Take').check();
  await move(page, 'Service');
  await expect(change(page, 'Rule no-infra').getByLabel('Take')).toBeChecked();
  write(a => { a.exclude = ['x/**']; });
  await decided(page).click();
  await expect(problem(page)).toContainText('This is the new list');
  await expect(change(page, 'Rule no-infra').getByLabel('Take')).toBeChecked();
  await expect(review(page).getByRole('status')).toHaveText('1 of 2 to decide');
  await change(page, 'exclude').getByLabel('Reject').check();
  await decided(page).click();
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  expect(read().exclude).toBeUndefined();
  expect(read().views[0].rules).toContainEqual(RULE);
  expect(read().views[0].assign['P:fixture:' + NOTIFY]).toBe('svc');
});

test('FR-153: a field with a list of objects shows its values, and an answer does not count for other values', async ({ page }, info) => {
  const { write } = await project(page, info);
  write(a => { a.metadata = [{ enabled: false }]; });
  await button(page, 'Save').click();
  await expect(change(page, 'metadata')).toContainText('{"enabled":false}');
  await change(page, 'metadata').getByLabel('Take').check();
  write(a => { a.metadata = [{ enabled: true }]; });
  await decided(page).click();
  await expect(change(page, 'metadata')).toContainText('{"enabled":true}');
  await expect(change(page, 'metadata').getByLabel('Take')).not.toBeChecked();
});

test('FR-153: answers that make no valid file are refused and can be corrected, and later is possible too', async ({ page }, info) => {
  const { raw, write } = await project(page, info);
  const outside = write((a, v) => { v.groups.push({ id: 'n', name: 'New' }); v.rules.push({ ...RULE, to: 'n' }); });
  await button(page, 'Save').click();
  await change(page, 'Group New').getByLabel('Reject').check();
  await change(page, 'Rule no-infra').getByLabel('Take').check();
  await decided(page).click();
  await expect(problem(page)).toContainText('unknown group "n"');
  await expect(change(page, 'Group New').getByLabel('Reject')).toBeChecked();
  await review(page).getByRole('button', { name: 'Decide later' }).click();
  await expect(review(page)).toBeHidden();
  await expect(text(page)).toContainText('No changes.');
  await button(page, 'Save').click();
  for (const name of ['Group New', 'Rule no-infra']) await change(page, name).getByLabel('Take').check();
  await decided(page).click();
  await expect.poll(() => groups(page)).toContain('New');
  await button(page, 'Undo').click();
  await expect.poll(() => groups(page)).not.toContain('New');
  expect(raw()).toBe(outside);
});

test('FR-153: groups with the same name are decided one by one, and a second click takes nothing twice', async ({ page }, info) => {
  const rules = fixture(), v = rules.views[0], api = [['a1', 'svc'], ['a2', 'dom']].map(([id, parent]) => ({ id, name: 'api', color: '#111111', parent }));
  v.groups.push(...api);
  fs.writeFileSync(info.outputPath('rules.json'), JSON.stringify(rules));
  const { read, write } = await project(page, info, { rules: path.relative(root, info.outputPath('rules.json')) });
  write((a, w) => { for (const g of w.groups) if (g.name === 'api') g.color = '#ff0000'; });
  await button(page, 'Save').click();
  await change(page, 'api (in Service, id a1)').getByLabel('Take').check();
  await expect(review(page).getByRole('status')).toHaveText('1 of 2 to decide');
  await change(page, 'api (in Domain, id a2)').getByLabel('Reject').check();
  let taken = 0;
  await page.route('**/take?*', async r => { taken++; await new Promise(done => setTimeout(done, 300)); await r.continue(); });
  await decided(page).dblclick();
  await expect(review(page)).toBeHidden();
  await expect(problem(page)).toBeEmpty();
  expect(taken).toBe(1);
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  expect(read().views[0].groups.filter(g => g.name === 'api').map(g => g.color)).toEqual(['#ff0000', '#111111']);
});

test('FR-153: when the file cannot be written, the app says so and keeps the draft', async ({ page }, info) => {
  const { file, raw } = await project(page, info), before = raw();
  fs.chmodSync(file, 0o444);   // the app refuses a read-only file, also as root
  await move(page, 'Service');
  await button(page, 'Save').click();
  await expect(strip(page)).toContainText('Nothing was saved. Your changes stay in the draft.');
  await expect(strip(page)).toContainText('cannot write ' + file);
  await expect(text(page)).toHaveText('Not saved.');
  expect(await groupOf(page, IN_NOTIFY)).toBe('Service');
  expect(raw()).toBe(before);
  await page.route('**/save?*', r => r.abort());
  await button(page, 'Save').click();
  await expect(problem(page)).toHaveText('No answer. Is depviewer edit still running?');
  await page.unroute('**/save?*');
  fs.chmodSync(file, 0o644);
  await strip(page).getByRole('button', { name: 'Save again' }).click();
  await expect(text(page)).toContainText('Saved to');
  await expect(problem(page)).toBeEmpty();
  await expect(strip(page)).toBeHidden();
});

test('FR-153: a file that is gone is written anew only after the user said so, and a start is saved at once', async ({ page }, info) => {
  const { file, read } = await project(page, info, {});
  await expect(button(page, 'Save')).toHaveAttribute('aria-disabled', 'true');
  await page.getByRole('button', { name: 'Start with an empty view' }).click();
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  expect(read().views[0].name).toBe('Architecture');
  fs.rmSync(file);
  await addGroup(page, 'Mine');
  await button(page, 'Save').click();
  await expect(strip(page)).toContainText('architecture.json is gone. It was there when you opened the project.');
  await strip(page).getByRole('button', { name: 'Not now' }).click();
  await expect(strip(page)).toBeHidden();
  await expect(text(page)).toHaveText('Not saved.');
  expect(fs.existsSync(file)).toBe(false);
  await button(page, 'Save').click();
  await strip(page).getByRole('button', { name: 'Write it anew' }).click();
  await expect(text(page)).toContainText('Saved to');
  expect(read().views[0].groups.map(g => g.name)).toEqual(['Mine']);
});

test('FR-153: a change and a wrong line made while a save runs are not lost', async ({ page }, info) => {
  const { read } = await project(page, info);
  await select(page, 'Service');
  await field(page).fill('package:com.example.service.**\nwrong');
  await page.locator('#pbody h2').click();
  await expect(page.locator('#patNote')).toContainText('Line 2');
  let go;
  const held = new Promise(done => { go = done; });
  await page.route('**/save?*', async r => { await held; await r.continue(); });
  await button(page, 'Save').click();
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  go();
  await expect(text(page)).toContainText('Not saved.');
  await expect(problem(page)).toBeEmpty();
  expect(await groupOf(page, IN_NOTIFY)).toBe('Service');
  expect(read().views[0].assign['P:fixture:' + NOTIFY]).toBeUndefined();
  await expect(field(page)).toHaveValue('package:com.example.service.**\nwrong');
});

test('QR-008: the changes work with the keyboard, fit in light and dark and on a narrow screen, and axe-core finds nothing', async ({ page }, info) => {
  const { write } = await project(page, info);
  await addGroup(page, 'Mine');
  write((a, v) => { v.rules.push(RULE); a.exclude = [`**/${'long'.repeat(40)}/**`]; });
  await button(page, 'Save').focus();
  await page.keyboard.press('Enter');
  await expect(review(page).getByRole('heading')).toBeFocused();
  await page.evaluate(axe.source);
  for (const colorScheme of ['light', 'dark']) for (const width of [1400, 320]) {
    await page.emulateMedia({ colorScheme });
    await page.setViewportSize({ width, height: 800 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    if (width === 320) expect((await decided(page).boundingBox()).height).toBeGreaterThanOrEqual(44);
    const found = await page.evaluate(() => window.axe.run(document, { resultTypes: ['violations'], runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'] }).then(r => r.violations.map(v => v.id)));
    expect(found, `${colorScheme} at ${width}`).toEqual([]);
  }
  await page.keyboard.press('Tab');
  await page.keyboard.press('Space');
  await page.keyboard.press('Tab');
  await page.keyboard.press('ArrowRight');
  await expect(change(page, 'Rule no-infra').getByLabel('Take')).not.toBeChecked();
  await page.keyboard.press('Tab');
  await page.keyboard.press('Enter');
  await expect(review(page)).toBeHidden();
  await expect(button(page, 'Save')).toBeFocused();
  await page.keyboard.press('Control+z');
  await expect(text(page)).toHaveText(/^Not saved\. The last step/);   // the group is still there
});
