// FR-151: the draft of edit mode when an answer is late, lost or a refusal, and with two tabs.
const { test, expect } = require('@playwright/test');
const { row } = require('./helpers');
const { endAll } = require('./editing');
const { NOTIFY, IN_NOTIFY, open, button, text, problem, field, select, groupOf, exported } = require('./drafts');

test.describe.configure({ mode: 'parallel' });
test.afterEach(endAll);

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

test('FR-151: a drop counts when the answer to an earlier change arrives during the drag', async ({ page }, info) => {
  await open(page, info);
  let go;
  await page.route('**/draft?*', async r => { await new Promise(done => { go = done; }); await r.continue(); }, { times: 1 });
  await row(page, NOTIFY).dragTo(row(page, 'Service'));
  await expect.poll(() => !!go).toBe(true);
  const answered = page.waitForResponse('**/draft?*');
  await row(page, 'Infrastructure').locator('.nm').hover();
  await page.mouse.down();
  await row(page, 'Core').hover();
  await expect(page.locator('body')).toHaveClass(/dragging/);
  go();
  await (await answered).finished();
  await expect(page.locator('#draft')).not.toHaveAttribute('aria-busy', 'true');
  await row(page, 'Core').hover();
  await page.mouse.up();
  const parent = async () => (await exported(page)).views[0].groups.find(g => g.id === 'infra').parent;
  await expect.poll(parent).toBe('core');
  const v = await serverDraft(page);
  expect([v.assign['P:fixture:' + NOTIFY], v.groups.find(g => g.id === 'infra').parent]).toEqual(['svc', 'core']);
});
