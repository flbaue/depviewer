// FR-158: going through the changes of the architecture file since the last commit, in edit mode.
const { test, expect } = require('@playwright/test');
const { execFileSync, spawnSync } = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { row } = require('./helpers');
const { edit, endAll, root, build } = require('./editing');
const { RULES, NOTIFY, IN_NOTIFY, button, text, problem, groups, groupOf, menu, answer, views } = require('./drafts');
const { panel, heading, act, shows, entry, fits } = require('./changes');

test.describe.configure({ mode: 'parallel' });
const outside = [];   // folders that are in no repository
test.afterEach(() => { endAll(); for (const d of outside.splice(0)) fs.rmSync(d, { recursive: true, force: true }); });

const git = (dir, ...args) => execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.com', '-c', 'commit.gpgsign=false', ...args], { cwd: dir, stdio: 'pipe' }).toString().trim();
const NO_SERVICE = { id: 'no-domain-to-service', kind: 'forbid', from: 'dom', to: 'svc', description: 'Domain <i>stays</i> alone.' };
// What the agent of the first criterion does.
const pattern = v => { v.groups.find(g => g.id === 'dom').match.push('package:' + NOTIFY); };
const agent = (a, v) => { pattern(v); v.rules.push(NO_SERVICE); };

// Opens the fixture in a repository whose architecture file is committed, and changed since.
async function project(page, info, change, { base, args = [], commit = true } = {}) {
  const was = JSON.parse(fs.readFileSync(path.join(root, RULES), 'utf8'));
  if (base) base(was, was.views[0]);
  const dir = commit ? info.outputPath('p') : path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'depviewer-')), 'p'), file = path.join(dir, 'architecture.json'), read = () => JSON.parse(fs.readFileSync(file, 'utf8'));
  const write = f => { const a = read(); f(a, a.views[0]); fs.writeFileSync(file, JSON.stringify(a, null, 2) + '\n'); };
  const e = await edit(info, { dir, args, before: () => {
    fs.writeFileSync(file, JSON.stringify(was, null, 2) + '\n');
    if (commit) { git(dir, 'init', '-q', '-b', 'main'); git(dir, 'add', '.'); git(dir, 'commit', '-qm', 'base'); }
    write(change);
  } });
  await page.goto(e.url);
  if (!commit) outside.push(path.dirname(dir));
  return { e, dir, file, read, write, was };
}
const changes = page => page.locator('#changes');

test('FR-158: a pattern and a rule are two entries with their numbers, and a decision leads to the next', async ({ page }, info) => {
  const { dir, read, was } = await project(page, info, agent);
  await expect(changes(page)).toHaveText('Changes (2 to decide)');
  await changes(page).click();
  await expect(heading(page)).toHaveText('2 changes since the last commit');
  await expect(heading(page)).toBeFocused();
  await expect(panel(page)).toContainText(`compared with commit ${git(dir, 'rev-parse', '--short', 'HEAD')}`);
  await shows(page, ['Group Domain, Pattern added, violations: +17, to decide', 'Rule no-domain-to-service, added: Domain may not depend on Service, violations: +1, to decide']);
  await expect(panel(page)).toContainText('In your draft: 21 violations. At the commit: 3.');
  await expect(panel(page)).toContainText('do not add up to the total');
  await act(page, 'Go through them').click();
  await expect(panel(page)).toContainText('Adds 17 violations');
  await act(page, 'Keep change').click();
  await expect(text(page)).toHaveText('No changes. Kept Domain.');   // no step
  await expect(button(page, 'Undo')).toHaveAttribute('aria-disabled', 'true');
  await expect(heading(page)).toHaveText('no-domain-to-service');
  await expect(heading(page)).toBeFocused();
  await expect(panel(page)).toContainText('Reason given: Domain <i>stays</i> alone.');
  await act(page, 'Put back').click();
  await expect(text(page)).toHaveText('Not saved. Put back no-domain-to-service. The last step removed 1 violation.');
  await expect(changes(page)).toHaveText('Changes');
  await shows(page, ['Group Domain, Pattern added, violations: +17, kept', 'Rule no-domain-to-service, added: Domain may not depend on Service, violations: +1, put back, not saved']);
  await act(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  await expect(heading(page)).toHaveText('1 change since the last commit');
  pattern(was.views[0]);
  expect(read()).toEqual(was);
});

test('FR-158: a click on a violation marks its arc, and the draft can have fewer of them than the file', async ({ page }, info) => {
  await project(page, info, (a, v) => { pattern(v); v.rules.find(r => r.id === 'domain-pure').description = 'Changed.'; v.rules.push(NO_SERVICE); });
  await changes(page).click();
  await entry(page, 'Rule no-domain-to-service').click();
  const place = panel(page).getByRole('button', { name: /^Order\.java → PriceCalculator\.java/ });
  await place.click();
  await expect(place).toHaveAttribute('aria-current', 'true');
  await expect(page.locator('#labels')).toHaveText('no-domain-to-service');   // not the other rules it breaks
  await act(page, 'Keep change').click();
  await expect(text(page)).toContainText('Kept');   // its answer opens the next entry
  await page.keyboard.press('Escape');
  await row(page, IN_NOTIFY).dragTo(row(page, 'Service'));
  await changes(page).click();
  await entry(page, 'Group Domain').click();
  await expect(panel(page)).toContainText('In the file. Your other decisions leave 0 of them in the draft.');
});

const places = (page, title) => panel(page).locator('section', { has: page.getByRole('heading', { name: title }) }).locator('li button');
const arcs = page => page.locator('#arcs path.arc'), red = page => page.locator('#arcs path.arc.viol'), chosen = page => page.locator('#arcs path.arc.on');

test('FR-158: an entry shows the added pattern, and marks its places and its group alone', async ({ page }, info) => {
  await project(page, info, agent);
  await page.getByRole('button', { name: 'Files', exact: true }).click();
  await changes(page).click();
  const all = await red(page).count();
  await entry(page, 'Group Domain').click();
  const box = panel(page).locator('.box');
  await expect(box).toHaveCount(1);
  await expect(box).toContainText('Patterns');
  await expect(box.locator('.val')).toHaveText(['Added: package:com.example.notify']);
  await expect(places(page, 'Violations it adds')).toHaveText([/^Channel\.kt → kotlinChannel\.kt:3, .*domain-pure · \d+ violations$/, /^Channel\.kt → kotlin\.text/, /^Notifications\.kt → kotlinN/, /^Notifications\.kt → kotlin\.io/, /^Notifications\.kt → kotlin\.collections/]);
  await expect(red(page)).toHaveCount(5);
  expect(all).toBeGreaterThan(5);
  await expect(page.locator('#capsR')).toContainText('Red: broken by this change');
  await expect(page.locator('.row.about .nm')).toHaveText('Domain');
  const shown = await arcs(page).count(), place = places(page, 'Violations it adds').first();
  await place.click();
  await expect(place).toHaveAttribute('aria-current', 'true');
  await expect(chosen(page)).toHaveCount(1);
  await expect(page.locator('#arcs')).toHaveClass(/faded/);
  await expect(arcs(page)).toHaveCount(shown);
  await expect(page.locator('#labels .lab')).toHaveText(['domain-pure']);
  await page.locator('#arcs path.hit').last().dispatchEvent('click');   // any other selection hides the rest
  await expect(arcs(page)).toHaveCount(1);
  await act(page, 'All changes').click();
  await expect(page.locator('#capsR')).toContainText('Red: broken rule');
  await expect(page.locator('.row.about')).toHaveCount(0);
});

test('FR-158: an option shows with its default, and a removed violation shows its arc with a label', async ({ page }, info) => {
  const strict = on => (a, v) => { const r = v.rules.find(x => x.id === 'layering'); if (on) r.strict = true; else delete r.strict; };
  await project(page, info, strict(false), { base: strict(true) });
  await page.getByRole('button', { name: 'Files', exact: true }).click();
  await changes(page).click();
  await shows(page, ['Rule layering, No dependency may skip a layer: yes → no, violations: −7, to decide']);
  await entry(page, 'Rule layering').click();
  await expect(panel(page).locator('.box')).toHaveText('No dependency may skip a layer: yes → no');
  await expect(red(page)).toHaveCount(0);
  const shown = await arcs(page).count(), place = places(page, 'Violations it removes').first(), label = page.locator('#labels .lab');
  await place.click();
  await expect(place).toHaveAttribute('aria-current', 'true');
  await expect(label).toHaveText(['Removed violation']);
  await expect(chosen(page)).toHaveCount(1);
  await expect(arcs(page)).toHaveCount(shown);
  await place.click();
  await expect(label).toHaveCount(0);
  await expect(page.locator('#arcs')).not.toHaveClass(/faded/);
});

test('FR-158: a change that leaves the view without rules shows no cycle in red', async ({ page }, info) => {
  await project(page, info, (a, v) => { v.rules = []; });
  const marked = page.locator('#arcs path.arc.cyc, #arcs path.arc.viol');
  await expect(marked).not.toHaveCount(0);   // the view has the focus Cycles now
  await changes(page).click();
  await entry(page, 'Rule layering').click();
  await expect(panel(page)).toContainText('Removes');
  await expect(marked).toHaveCount(0);
  await expect(page.locator('#capsR')).toContainText('Red: broken by this change');
  await act(page, 'All changes').click();
  await expect(marked).not.toHaveCount(0);
});

test('FR-158: an option that the file sets shows the old and the new value', async ({ page }, info) => {
  await project(page, info, (a, v) => { v.rules.find(x => x.id === 'layering').strict = true; });
  await changes(page).click();
  await entry(page, 'Rule layering').click();
  await expect(panel(page).locator('.box')).toHaveText('No dependency may skip a layer: no → yes');
  await expect(panel(page)).toContainText('Adds 7 violations');
});

test('FR-158: a new view with groups and a rule is one entry', async ({ page }, info) => {
  await project(page, info, a => { a.views.push({ id: 'features', name: 'Features', groups: [{ id: 'o', name: 'Orders', match: ['package:com.example.domain'] }, { id: 'm', name: 'Messages', match: ['package:com.example.notify'] }],
    rules: [{ id: 'messages-alone', kind: 'forbid', from: 'm', to: 'o' }] }); });
  await changes(page).click();
  await shows(page, [/^View Features, added, with 2 groups and 1 rule, violations: \+\d+, to decide$/]);
  await entry(page, 'View Features').click();
  await expect(act(page, 'Edit')).toHaveCount(0);
  await expect.poll(() => red(page).count()).toBeGreaterThan(0);
});

test('FR-158: a change of the kind of a rule has no value where the old rule had none', async ({ page }, info) => {
  await project(page, info, (a, v) => { v.rules[1] = { id: 'domain-pure', kind: 'no-cycles', level: 'file' }; });
  await changes(page).click();
  await entry(page, 'Rule domain-pure').click();
  await expect(panel(page)).toContainText('No cycles betweenBefore: nothingNow: Files');
  await expect(panel(page)).not.toContainText('null');
});

test('FR-158: a deleted rule that the user brings back and edits shows no default for the file', async ({ page }, info) => {
  await project(page, info, (a, v) => { v.rules.splice(1, 1); });
  await changes(page).click();
  await entry(page, 'Rule domain-pure').click();
  await act(page, 'Put back').click();
  await entry(page, 'Rule domain-pure').click();
  await act(page, 'Edit').click();
  await page.getByRole('button', { name: 'Warning', exact: true }).click();
  await act(page, 'Put into the draft').click();
  await expect(panel(page)).toContainText('If it is brokenBefore: nothingNow: Warning');
});

test('FR-158: choosing code in no group fades the other arcs too', async ({ page }, info) => {
  await project(page, info, (a, v) => { v.rules.push({ id: 'all-in', kind: 'no-ungrouped' }); });
  await changes(page).click();
  await entry(page, 'Rule all-in').click();
  const shown = await arcs(page).count(), place = places(page, 'Violations it adds').first();
  await place.click();
  await expect(place).toHaveAttribute('aria-current', 'true');
  await expect(page.locator('#arcs')).toHaveClass(/faded/);
  expect(await arcs(page).count()).toBeGreaterThanOrEqual(shown);
});

test('FR-158: a scan while an entry is open gives the entry its new places', async ({ page }, info) => {
  const errors = [];
  page.on('pageerror', e => errors.push(e.message));
  // The cycle names elements by numbers that the smaller model after the scan does not have.
  const { dir } = await project(page, info, (a, v) => { v.rules.push({ id: 'pkg', kind: 'no-cycles', level: 'package' }); });
  await changes(page).click();
  await entry(page, 'Rule pkg').click();
  await places(page, 'Violations it adds').first().click();
  for (const f of fs.readdirSync(dir, { recursive: true }).filter(x => /\.(java|kt)$/.test(x) && !/Status\.java$/.test(x))) fs.rmSync(path.join(dir, f));
  await page.getByRole('button', { name: 'Rescan' }).click();
  await expect(text(page)).toContainText('Scan:', { timeout: 25000 });
  await expect(panel(page)).toContainText('Changes no violation');
  await expect(places(page, 'Violations it adds')).toHaveCount(0);
  await expect(red(page)).toHaveCount(0);
  expect(errors).toEqual([]);
});

test('FR-155: after a scan the chosen violation of an entry stays chosen while the entry has it', async ({ page }, info) => {
  test.setTimeout(90000);   // four scans
  const { dir } = await project(page, info, (a, v) => { v.rules.find(x => x.id === 'layering').strict = true; });
  await changes(page).click();
  await entry(page, 'Rule layering').click();
  const all = places(page, 'Violations it adds'), place = all.nth(1), name = await place.textContent(), current = all.and(page.locator('[aria-current]'));
  await place.click();
  const arc = await chosen(page).count();
  // Code that comes first gives every element another number.
  const scan = async change => { change(); await page.getByRole('button', { name: 'Rescan' }).click(); await expect(text(page)).toContainText('Scan:', { timeout: 25000 }); };
  const first = path.join(dir, 'src/main/java/com/example/aaa');
  await scan(() => { fs.mkdirSync(first); fs.writeFileSync(path.join(first, 'First.java'), 'package com.example.aaa;\npublic class First { int a, b, c; }\n'); });
  await expect(current).toHaveText([name]);
  await expect(chosen(page)).toHaveCount(arc);
  await expect(page.locator('#arcs')).toHaveClass(/faded/);
  await current.click();   // takes the choice back
  await expect(page.locator('#arcs')).not.toHaveClass(/faded/);
  await scan(() => fs.rmSync(first, { recursive: true }));
  await expect(current).toHaveCount(0);
  await place.click();
  await scan(() => { for (const f of fs.readdirSync(dir, { recursive: true }).filter(x => /\.(java|kt)$/.test(x) && !/Status\.java$/.test(x))) fs.rmSync(path.join(dir, f)); });
  await expect(all).toHaveCount(0);
  await expect(page.locator('#arcs')).not.toHaveClass(/faded/);
});

test('FR-155: after a scan a selected row stays selected beside an entry, also one that a rule form led away from', async ({ page }, info) => {
  test.setTimeout(60000);   // three scans
  await project(page, info, (a, v) => { v.rules.find(x => x.id === 'layering').strict = true; });
  const scan = async () => { await page.getByRole('button', { name: 'Rescan' }).click(); await expect(text(page)).toContainText('Scan:', { timeout: 25000 }); };
  await changes(page).click();
  await entry(page, 'Rule layering').click();
  await row(page, 'Domain').click();
  await scan();
  await expect(panel(page)).toContainText('Adds 7 violations');
  await expect(row(page, 'Domain')).toHaveClass(/sel/);
  await act(page, 'Edit').click();
  await scan();
  await act(page, 'Cancel').click();
  const place = places(page, 'Violations it adds').first();
  await expect(async () => { await place.click(); await expect(place).toHaveAttribute('aria-current', 'true', { timeout: 300 }); }).toPass({ timeout: 8000 });
});

test('FR-155: without an answer to a request for the new list the page asks once, and again with the next step', async ({ page }, info) => {
  await project(page, info, (a, v) => { v.rules.find(x => x.id === 'layering').strict = true; });
  await changes(page).click();
  await entry(page, 'Rule layering').click();
  await act(page, 'Edit').click();
  await page.getByRole('button', { name: 'Rescan' }).click();
  await expect(text(page)).toContainText('Scan:', { timeout: 25000 });
  let asked = 0;
  await page.route('**/review?*', r => { asked++; return r.abort(); });
  await act(page, 'Cancel').click();
  await expect(problem(page)).toContainText('No answer. Is depviewer edit still running?');
  await page.waitForTimeout(500);
  expect(asked).toBe(1);
  await page.unroute('**/review?*');
  await changes(page).click();
  await entry(page, 'Rule layering').click();
  await places(page, 'Violations it adds').first().click();
  await expect(places(page, 'Violations it adds').first()).toHaveAttribute('aria-current', 'true');
});

test('FR-158: a group goes back with the rule that names it, and the rule comes again with the group', async ({ page }, info) => {
  const { read, was } = await project(page, info, (a, v) => { v.groups.push({ id: 'ev', name: 'Events' }); v.rules.push({ id: 'ev-alone', kind: 'forbid', from: 'ev', to: 'svc' }); });
  await changes(page).click();
  await entry(page, 'Rule ev-alone').click();
  await act(page, 'Put back').click();
  await expect(heading(page)).toHaveText('Events');   // the group stays, and is next
  await button(page, 'Undo').click();
  await act(page, 'Put back').click();
  await expect(panel(page).getByRole('alert')).toHaveText('The rule ev-alone names this group, so it must be put back too.');
  await expect(text(page)).not.toContainText('Put back');
  await act(page, 'Cancel').click();
  await expect(act(page, 'Put back')).toBeFocused();
  await act(page, 'Put back').click();
  await act(page, 'Put both back').click();
  await expect.poll(() => groups(page)).not.toContain('Events');
  await entry(page, 'Rule ev-alone').click();
  await act(page, 'Keep change').click();
  await expect(panel(page).getByRole('alert')).toHaveText('It names the group Events, so it must be kept too.');
  await act(page, 'Keep both').click();
  await expect.poll(() => groups(page)).toContain('Events');
  await button(page, 'Undo').click();
  await expect.poll(() => groups(page)).not.toContain('Events');
  await button(page, 'Save').click();
  await expect(heading(page)).toHaveText('No changes left');
  expect(read()).toEqual(was);
});

test('FR-158: putting back a deleted rule brings its deleted group again', async ({ page }, info) => {
  const { read, was } = await project(page, info, (a, v) => { v.groups = v.groups.filter(g => g.id !== 'ev'); v.rules = v.rules.filter(r => r.id !== 'ev-alone'); },
    { base: (a, v) => { v.groups.push({ id: 'ev', name: 'Events' }); v.rules.push({ id: 'ev-alone', kind: 'forbid', from: 'ev', to: 'svc' }); } });
  await changes(page).click();
  await entry(page, 'Rule ev-alone, deleted').click();
  await expect(act(page, 'Edit')).toHaveCount(0);
  await act(page, 'Put back').click();
  await expect(panel(page).getByRole('alert')).toHaveText('It names the group Events, so it must be put back too.');
  await act(page, 'Put both back').click();
  await act(page, 'Save').click();
  await expect(heading(page)).toHaveText('No changes left');
  expect(read()).toEqual(was);
});

test('FR-158: a deleted group goes back with the group it was in', async ({ page }, info) => {
  const { read, was } = await project(page, info, (a, v) => { v.groups = v.groups.filter(g => g.id !== 'ev' && g.id !== 'big'); },
    { base: (a, v) => { v.groups.push({ id: 'big', name: 'Big' }, { id: 'ev', name: 'Events', parent: 'big' }); } });
  await changes(page).click();
  await entry(page, 'Group Events').click();
  await act(page, 'Put back').click();
  await expect(panel(page).getByRole('alert')).toHaveText('It needs the group Big, so it must be put back too.');
  await act(page, 'Put both back').click();
  await act(page, 'Save').click();
  await expect(heading(page)).toHaveText('No changes left');
  expect(read()).toEqual(was);
});

test('FR-158: a change in a view that the draft has no more brings the whole view back', async ({ page }, info) => {
  const { read, was } = await project(page, info, (a, v) => {
    a.views.push({ id: 'mine', name: 'Mine', groups: [] });
    v.groups.find(g => g.id === 'dom').name = 'Domain 2'; v.groups.find(g => g.id === 'svc').name = 'Service 2';
  });
  const sure = answer(page);
  await menu(page, 'Delete view'); await sure;
  await changes(page).click();
  await panel(page).getByRole('button', { name: /^All \(/ }).click();
  await entry(page, 'Group Domain 2').click();
  await expect(panel(page)).toContainText(/Your draft does not have the view .+ any more\. Keep change or Put back brings it back\./);
  await act(page, 'Put back').click();
  await expect(panel(page).getByRole('alert')).toHaveText(/^Your draft does not have the view .+ any more, so the group Service 2 must be put back too\.$/);
  await act(page, 'Put both back').click();
  await expect(text(page)).toContainText('Put back Domain 2 and Service 2.');
  const listed = page.waitForResponse(/\/review\?/);
  await button(page, 'Save').click();
  await (await listed).finished();
  await expect(heading(page)).toBeFocused();   // the list that follows the save shows
  await page.evaluate(() => new Promise(done => setTimeout(done, 200)));
  await expect(text(page)).toContainText('Saved to');   // and the bar still says it
  expect(read().views.find(v => v.id === was.views[0].id)).toEqual(was.views[0]);
});

test('FR-158: a changed name of a view that the draft has no more says that the view comes back', async ({ page }, info) => {
  await project(page, info, (a, v) => { v.name = 'Renamed'; v.groups.find(g => g.id === 'svc').name = 'Service 2'; a.views.push({ id: 'mine', name: 'Mine', groups: [] }); });
  const sure = answer(page);
  await menu(page, 'Delete view'); await sure;
  await changes(page).click();
  await panel(page).getByRole('button', { name: /^All \(/ }).click();
  await entry(page, 'View Renamed').click();
  await expect(panel(page)).toContainText('Your draft does not have the view Renamed any more. Keep change or Put back brings it back.');
  await act(page, 'Put back').click();
  await expect(panel(page).getByRole('alert')).toHaveText('Your draft does not have the view Renamed any more, so the group Service 2 must be put back too.');
  await act(page, 'Cancel').click();
  await act(page, 'All changes').click();
  await entry(page, 'View Mine').click();
  await act(page, 'Put back').click();
  await expect.poll(() => views(page)).not.toContain('Mine');
  await entry(page, 'View Mine').click();
  await expect(panel(page)).toContainText('You put it back.');   // an added view is no part of one that is gone
  await expect(panel(page)).not.toContainText('does not have the view');
});

test('FR-158: a committed file that cannot be read is named', async ({ page }, info) => {
  const { dir, file, read } = await project(page, info, agent), now = read();
  fs.writeFileSync(file, '{');
  git(dir, 'commit', '-qam', 'broken');
  fs.writeFileSync(file, JSON.stringify(now));
  await changes(page).click();
  await expect(heading(page)).toHaveText('Nothing changed');
  await expect(panel(page)).toContainText(/The last commit cannot be compared with: architecture\.json in the commit \w+: .*This is the file as you opened it\./);
});

test('FR-158: an entry opens in its usual form, and the command names what the developer changed', async ({ page }, info) => {
  const { dir, read } = await project(page, info, agent);
  await changes(page).click();
  await entry(page, 'Rule no-domain-to-service').click();
  await act(page, 'Edit').click();
  await expect(heading(page)).toHaveText('Edit no-domain-to-service');
  await page.getByRole('button', { name: 'Warning', exact: true }).click();
  await act(page, 'Put into the draft').click();
  await expect(heading(page)).toHaveText('no-domain-to-service');   // back to the entry
  await expect(panel(page)).toContainText('You edited it. Not saved yet.');
  const box = panel(page).locator('section', { has: page.getByRole('heading', { name: 'In your draft' }) }).locator('.box');
  await expect(box).toHaveText('If it is broken: Error → Warning');
  await act(page, 'All changes').click();
  await shows(page, ['Group Domain, Pattern added, violations: +17, to decide']);
  await entry(page, 'Group Domain').click();
  await act(page, 'Edit').click();
  await expect(panel(page).locator('textarea')).toHaveValue(/package:com\.example\.notify/);
  git(dir, 'commit', '-qam', 'the agent');
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  expect(read().views[0].rules.at(-1)).toEqual({ ...NO_SERVICE, severity: 'warning' });
  const env = { ...process.env, DEPVIEWER_HOME: root, DEPVIEWER_JVM_EXTRACTOR: path.join(build, 'classes'), DEPVIEWER_KOTLIN: path.join(build, 'tools/kotlinc-2.4.0/kotlinc') };
  const r = spawnSync(path.join(build, 'depviewer-go'), ['changes', '--format', 'json', dir], { env, encoding: 'utf8' }), found = JSON.parse(r.stdout).changes;
  expect(found.map(x => [x.what, x.kind, x.id, x.fields.map(f => f.name)])).toEqual([['changed', 'rule', 'no-domain-to-service', ['severity']]]);
  await changes(page).click();
  await shows(page, ['Rule no-domain-to-service, If it is broken: Error → Warning, violations: no effect, kept']);
});

test('FR-158: an entry of another view switches the tree to it, and a list shows 20 at a time', async ({ page }, info) => {
  const more = { id: 'other', name: 'Other <b>view</b>', groups: [{ id: 'a', name: 'Alpha' }], assign: {}, rules: [] };
  await project(page, info, (a, v) => {
    a.views[1].groups[0].name = 'Beta';
    for (let i = 0; i < 25; i++) v.groups.push({ id: 'g' + i, name: 'G' + i });
  }, { base: a => { a.views.push(more); } });
  await changes(page).click();
  await expect(panel(page).locator('.chg')).toHaveCount(20);
  await expect(panel(page).getByRole('heading', { name: 'In the view Layers' })).toBeVisible();
  await act(page, 'Show all 26').click();
  await expect(panel(page).locator('.chg')).toHaveCount(26);
  await expect(panel(page).getByRole('heading', { name: 'In the view Other <b>view</b>' })).toBeVisible();
  await entry(page, 'Group Beta').click();
  await expect(page.locator('#viewSel')).toHaveValue('other');
  await expect.poll(() => groups(page)).toEqual(['Beta']);
  await expect(heading(page)).toHaveText('Beta');
  await act(page, 'Keep change').click();
  await expect(page.locator('#viewSel')).toHaveValue('layers');   // the next one is there
  await act(page, 'All changes').click();
  await act(page, 'Keep the other 25').click();
  await expect(panel(page)).toContainText('All changes are decided');
  await expect(text(page)).toHaveText('No changes. Kept 25 changes.');
  await act(page, 'Overview').first().click();
  await expect(heading(page)).not.toContainText('changes');
});

test('FR-158: a field of the file has no number, and without Git the file as it was opened is the base', async ({ page }, info) => {
  const { read } = await project(page, info, () => {}, { commit: false });
  await changes(page).click();
  await expect(heading(page)).toHaveText('Nothing changed');
  await expect(panel(page)).toContainText('There is no Git commit to compare with');
  await act(page, 'Overview').click();
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await button(page, 'Save').click();
  await expect(text(page)).toContainText('Saved to');
  await changes(page).click();
  await expect(heading(page)).toHaveText('1 change since you opened the file');
  expect(read().views[0].assign['P:fixture:' + NOTIFY]).toBe('svc');
  await shows(page, ['Group Service, Assignment changed, violations: no effect, kept']);
  await entry(page, 'Group Service').click();
  await act(page, 'Put back').click();
  await act(page, 'Save').click();
  await expect(heading(page)).toHaveText('Nothing changed');
  expect(await groupOf(page, IN_NOTIFY)).not.toBe('Service');
});

test('FR-158: --since names another commit, and a commit made meanwhile settles the changes', async ({ page }, info) => {
  const { dir } = await project(page, info, a => { a.exclude = ['**/gen/**']; });
  await changes(page).click();
  await shows(page, ['Field exclude, added, violations: needs a scan, to decide']);
  await act(page, 'Go through them').click();
  await expect(panel(page)).toContainText('No number');
  git(dir, 'commit', '-qam', 'done');
  await act(page, 'All changes').click();
  await changes(page).click();
  await expect(heading(page)).toHaveText('No changes left');
  await expect(problem(page)).toBeEmpty();
});

test('QR-008: the list and an entry fit in light and dark and on a phone, and axe-core finds nothing', async ({ page }, info) => {
  await project(page, info, (a, v) => { agent(a, v); v.groups.push({ id: 'ev', name: 'Events' }); v.rules.push({ id: 'ev-' + 'long'.repeat(20), kind: 'forbid', from: 'ev', to: 'svc' }); });
  await changes(page).focus();
  await page.keyboard.press('Enter');
  await expect(heading(page)).toBeFocused();
  await fits(page);
  await act(page, 'Go through them').click();
  await fits(page);
  await act(page, 'Keep change').click();
  await act(page, 'Put back').click();
  await expect(panel(page).getByRole('alert')).toBeFocused();
  await fits(page);
});
