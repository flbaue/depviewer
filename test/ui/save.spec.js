// FR-153: saving the draft of edit mode, also when the architecture file changed or went away meanwhile.
const { test, expect } = require('@playwright/test');
const { spawnSync } = require('child_process');
const fs = require('fs');
const path = require('path');
const { row } = require('./helpers');
const { endAll, root, build } = require('./editing');
const { RULES, NOTIFY, IN_NOTIFY, open, button, text, problem, strip, field, select, groups, groupOf } = require('./drafts');
const { panel, heading, act, shows, entry, fits } = require('./changes');

test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);

const RULE = { id: 'no-infra', kind: 'forbid', from: 'dom', to: 'infra', severity: 'warning', description: '<b>Mine</b> & yours' };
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
  await expect(text(page)).toHaveText(`No changes in your draft. Saved to ${file}.`);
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
  await expect(text(page)).toHaveText('No changes in your draft.');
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
  await expect(heading(page)).toHaveText('The architecture file changed');
  await expect(heading(page)).toBeFocused();
  await expect(panel(page)).toContainText('Nothing was saved.');
  await shows(page, ['Group Apps, Name changed, violations: no effect, to decide', /^Rule no-infra, added: .+, violations: no effect, to decide$/, 'Field exclude, added, violations: needs a scan, to decide']);
  await act(page, 'Go through them').click();
  await expect(panel(page)).toContainText('Before: Application');
  await expect(panel(page)).toContainText('Now: Apps');
  await expect(panel(page)).toContainText('Only in the file so far, not in your draft.');
  await act(page, 'Leave out').click();
  await expect(heading(page)).toHaveText('no-infra');
  await expect(heading(page)).toBeFocused();
  await expect(panel(page)).toContainText('<b>Mine</b> & yours');
  await act(page, 'Take into my draft').click();
  await expect(heading(page)).toHaveText('exclude');
  await button(page, 'Save').click();   // one is still open
  await expect(text(page)).toContainText('Not saved.');
  await act(page, 'Take into my draft').click();
  await expect(panel(page)).toContainText('All changes are decided');
  await expect(text(page)).toContainText('The exclude list is not the one of the scan');
  expect(raw()).toBe(outside);
  await act(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  await expect(heading(page)).not.toHaveText('The architecture file changed');
  const saved = read();
  expect(saved.exclude).toEqual(['**/generated/**']);
  expect(saved.views[0].rules).toEqual([...fixture().views[0].rules, RULE]);
  expect(saved.views[0].groups.map(g => g.name)).toEqual(['Application', 'Core', 'Service', 'Domain', 'Infrastructure', 'Mine']);
});

test('FR-153: each answer is a step, so undo takes back only the latest', async ({ page }, info) => {
  const { write } = await project(page, info);
  write((a, v) => { v.groups[0].name = 'Apps'; v.groups[1].name = 'Centre'; });
  await button(page, 'Save').click();
  await act(page, 'Go through them').click();
  await act(page, 'Take into my draft').click();
  await expect(heading(page)).toHaveText('Centre');
  await act(page, 'Take into my draft').click();
  await expect.poll(() => groups(page)).toEqual(['Apps', 'Infrastructure', 'Centre', 'Service', 'Domain']);
  await button(page, 'Undo').click();
  await expect.poll(() => groups(page)).toEqual(['Apps', 'Infrastructure', 'Core', 'Service', 'Domain']);
  await shows(page, ['Group Centre, Name changed, violations: no effect, to decide']);
});

test('FR-153: the numbers say what taking an entry does to the draft', async ({ page }, info) => {
  const { write } = await project(page, info);
  await page.locator('#pbody').getByRole('button', { name: 'Edit layering' }).click();
  await panel(page).getByLabel('No dependency may skip a layer').check();
  await act(page, 'Put into the draft').click();
  await expect(text(page)).toContainText('added 7 violations');
  write((a, v) => { v.rules[0].severity = 'warning'; });
  await button(page, 'Save').click();
  await shows(page, ['Rule layering, If it is broken: Error → Warning. You changed it too, violations: −7, to decide']);
  await act(page, 'Go through them').click();
  await expect(panel(page)).toContainText('Removes 7 violations');
  await expect(panel(page)).toContainText('Take the file’s: what you changed in “No dependency may skip a layer”.');
  const places = panel(page).locator('section', { has: page.getByRole('heading', { name: 'Violations it removes' }) }).locator('li button');
  expect(await places.count()).toBeGreaterThan(1);
  await places.first().click();
  await expect(page.locator('#labels .lab')).toHaveText(['Removed violation']);
  await button(page, 'Undo').click();   // the draft is not strict any more
  await expect(panel(page)).toContainText('Changes no violation');
  await expect(page.locator('#labels .lab', { hasText: 'Removed' })).toHaveCount(0);
  await expect(page.locator('#arcs')).not.toHaveClass(/faded/);
  await button(page, 'Redo').click();
  await expect(panel(page)).toContainText('Removes 7 violations');
  await act(page, 'Take the file’s').click();
  await expect(panel(page)).toContainText('All changes are decided');
  await expect(panel(page).locator('.chg')).toContainText('−7');   // as it was when the user decided
});

test('FR-153: a click on a violation that the draft lost meanwhile does nothing', async ({ page }, info) => {
  const errors = [];
  page.on('pageerror', e => errors.push(e.message));
  const { write } = await project(page, info);
  await addGroup(page, 'Mine');
  await page.getByRole('button', { name: 'Overview' }).click();
  await page.locator('#pbody').getByRole('button', { name: 'Edit layering' }).click();
  await panel(page).getByLabel('No dependency may skip a layer').check();
  await act(page, 'Put into the draft').click();
  await expect(text(page)).toContainText('added 7 violations');
  write((a, v) => { v.rules[0].severity = 'warning'; });
  await button(page, 'Save').click();
  await act(page, 'Go through them').click();
  const go = [], held = [0, 1].map(i => new Promise(done => { go[i] = done; }));
  let steps = 0;
  await page.route('**/undo?*', async r => { await held[steps++]; await r.continue(); });
  await page.keyboard.press('Control+z');
  await page.keyboard.press('Control+z');   // waits for the first
  go[0]();
  await expect.poll(() => steps).toBe(2);   // the draft has lost the violations, and the panel waits for the second step
  const place = panel(page).locator('section', { has: page.getByRole('heading', { name: 'Violations it removes' }) }).locator('li button').first();
  await place.click();
  await expect(place).not.toHaveAttribute('aria-current', 'true');
  go[1]();
  await expect(panel(page)).toContainText('Changes no violation');
  expect(errors).toEqual([]);
});

test('FR-153: what a view of the file would break shows before the draft has the view', async ({ page }, info) => {
  const errors = [];
  page.on('pageerror', e => errors.push(e.message));
  const { write } = await project(page, info);
  await addGroup(page, 'Mine');
  write(a => { a.views.push({ id: 'f', name: 'Features', groups: [{ id: 'o', name: 'Orders', match: ['package:com.example.domain.**'] }, { id: 's', name: 'Services', match: ['package:com.example.service.**'] }], rules: [{ id: 'alone', kind: 'forbid', from: 's', to: 'o' }, { id: 'all-in', kind: 'no-ungrouped' }] }); });
  await button(page, 'Save').click();
  await act(page, 'Go through them').click();
  await expect(heading(page)).toHaveText('Features');
  await page.locator('#viewSel').selectOption({ label: 'Physical structure' });   // also there
  await expect.poll(() => page.locator('#arcs path.arc.viol').count()).toBeGreaterThan(0);
  await panel(page).locator('section', { has: page.getByRole('heading', { name: 'Violations it adds' }) }).locator('li button', { hasText: '→' }).first().click();
  await expect(page.locator('#labels .lab')).toHaveText(['alone']);
  await panel(page).locator('li button', { hasText: 'is in no group' }).first().click();
  await expect(page.locator('.row.sel')).toHaveCount(1);
  expect(errors).toEqual([]);
});

test('FR-153: where both changed an entry, the user sees both versions, and picks one or combines them', async ({ page }, info) => {
  test.slow();   // three scans
  for (const [label, want] of [['Take the file’s', ['package:theirs']], ['Keep mine', ['package:mine']]]) {
    const { read, write } = await project(page, info, { rules: RULES, folder: want[0].slice(8) });
    await select(page, 'Service');
    await field(page).fill('package:mine');
    await page.keyboard.press('Tab');
    await expect(text(page)).toContainText('Not saved.');
    write((a, v) => { v.groups[2].match = ['package:theirs']; });
    await button(page, 'Save').click();
    await act(page, 'Go through them').click();
    for (const s of ['You changed it too.', 'The file removed: package:com.example.service.**', 'The file added: package:theirs', 'You added: package:mine', 'Take the file’s: what you changed in patterns.']) await expect(panel(page)).toContainText(s);
    await act(page, label).click();
    await expect(panel(page)).toContainText('All changes are decided');
    await act(page, 'Save').click();
    await expect(text(page)).toContainText('Saved to');
    expect(read().views[0].groups[2].match).toEqual(want);
  }
  const { read, write } = await project(page, info, { rules: RULES, folder: 'both' });
  await page.getByRole('button', { name: 'Edit layering' }).click();
  await page.getByRole('button', { name: 'Warning', exact: true }).click();
  await act(page, 'Put into the draft').click();
  write((a, v) => { v.rules[0].strict = true; });
  await button(page, 'Save').click();
  await act(page, 'Go through them').click();
  await act(page, 'Combine…').click();
  await expect(panel(page)).toContainText('The file’s version');
  await page.getByLabel('No dependency may skip a layer').check();
  await act(page, 'Put into the draft').click();
  await expect(heading(page)).toHaveText('layering');   // back to the entry
  await expect(panel(page)).toContainText('In your draft: yes');
  await act(page, 'Keep mine').click();
  await act(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  expect(read().views[0].rules[0]).toMatchObject({ strict: true, severity: 'warning' });
});

test('FR-153: answers stay when the draft or the file changes, and what is new is asked', async ({ page }, info) => {
  const { read, write } = await project(page, info);
  write((a, v) => { v.rules.push(RULE); });
  await button(page, 'Save').click();
  await act(page, 'Go through them').click();
  await act(page, 'Take into my draft').click();
  await expect(panel(page)).toContainText('All changes are decided');
  await move(page, 'Service');
  await expect(panel(page)).toContainText('All changes are decided');
  write(a => { a.exclude = ['x/**']; });
  await act(page, 'Save').click();
  await expect(panel(page)).toContainText('1 of 2 to decide');
  await shows(page, ['Field exclude, added, violations: needs a scan, to decide']);
  await act(page, 'Go through them').click();
  write(a => { a.exclude = ['y/**']; });   // while the entry shows
  await act(page, 'Take into my draft').click();
  await expect(problem(page)).toContainText('This is the new list');
  await expect(panel(page)).toContainText('New: y/**');
  await act(page, 'Leave out').click();
  await act(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  expect(read().exclude).toBeUndefined();
  expect(read().views[0].rules).toContainEqual(RULE);
  expect(read().views[0].assign['P:fixture:' + NOTIFY]).toBe('svc');
});

test('FR-153: a field with a list of objects shows its values', async ({ page }, info) => {
  const { write } = await project(page, info);
  write(a => { a.metadata = [{ enabled: false }]; });
  await button(page, 'Save').click();
  await act(page, 'Go through them').click();
  await expect(panel(page)).toContainText('{"enabled":false}');
});

test('FR-153: a rule is taken with the group it names, which the app says first, and later is possible too', async ({ page }, info) => {
  const { raw, write } = await project(page, info);
  const outside = write((a, v) => { v.groups.push({ id: 'n', name: 'New' }); v.rules.push({ ...RULE, to: 'n' }); });
  await button(page, 'Save').click();
  await act(page, 'Overview').click();
  await expect(text(page)).toContainText('No changes in your draft.');
  await button(page, 'Save').click();
  await entry(page, 'Rule no-infra').click();
  await act(page, 'Take into my draft').click();
  await expect(panel(page).getByRole('alert')).toHaveText('It names the group New, so it must be taken too.');
  await expect(panel(page).getByRole('alert')).toBeFocused();
  expect(await groups(page)).not.toContain('New');
  await act(page, 'Take both').click();
  await expect.poll(() => groups(page)).toContain('New');
  await expect(panel(page)).toContainText('All changes are decided');
  await button(page, 'Undo').click();
  await expect.poll(() => groups(page)).not.toContain('New');
  await expect(panel(page)).toContainText('2 of 2 to decide');
  expect(raw()).toBe(outside);
});

test('FR-153: groups with the same name are decided one by one, and a second click takes nothing twice', async ({ page }, info) => {
  const rules = fixture(), v = rules.views[0], api = [['a1', 'svc'], ['a2', 'dom']].map(([id, parent]) => ({ id, name: 'api', color: '#111111', parent }));
  v.groups.push(...api);
  fs.writeFileSync(info.outputPath('rules.json'), JSON.stringify(rules));
  const { read, write } = await project(page, info, { rules: path.relative(root, info.outputPath('rules.json')) });
  write((a, w) => { for (const g of w.groups) if (g.name === 'api') g.color = '#ff0000'; });
  await button(page, 'Save').click();
  await entry(page, 'Group api (in Service, id a1)').click();
  let taken = 0;
  await page.route('**/take?*', async r => { taken++; await new Promise(done => setTimeout(done, 300)); await r.continue(); });
  await act(page, 'Take into my draft').dblclick();
  await expect(heading(page)).toHaveText('api (in Domain, id a2)');
  await expect(problem(page)).toBeEmpty();
  expect(taken).toBe(1);
  await act(page, 'Leave out').click();
  await act(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  expect(read().views[0].groups.filter(g => g.name === 'api').map(g => g.color)).toEqual(['#ff0000', '#111111']);
});

test('FR-153: a form the user changed stays open when a save finds changes', async ({ page }, info) => {
  const { raw, write } = await project(page, info);
  const outside = write((a, v) => { v.rules.push(RULE); });
  await page.getByRole('button', { name: 'Edit layering' }).click();
  await page.getByRole('button', { name: 'Warning', exact: true }).click();
  await button(page, 'Save').click();
  await expect(strip(page)).toContainText('The architecture file changed too.');
  await expect(heading(page)).toHaveText('Edit layering');
  expect(raw()).toBe(outside);
  await act(page, 'Put into the draft').click();
  await strip(page).getByRole('button', { name: 'See the changes' }).click();
  await expect(heading(page)).toHaveText('The architecture file changed');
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
  await expect(heading(page)).toBeFocused();
  await fits(page);
  await act(page, 'Go through them').focus();
  await page.keyboard.press('Enter');
  await expect(heading(page)).toHaveText('no-infra');
  await expect(heading(page)).toBeFocused();
  await fits(page);
  await act(page, 'Leave out').focus();
  await page.keyboard.press('Enter');
  await expect(heading(page)).toHaveText('exclude');
  await expect(heading(page)).toBeFocused();
  await fits(page);
});
