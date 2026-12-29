// A crafted model or views file runs nothing in the viewer (QR-007, CC-010). untrusted.spec.js covers names, this file the other fields.
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const { page_ } = require('./helpers');

const MARKUP = '"><img src=x onerror="window.pwned=1">';
const HANDLER = 'class" onmouseover="window.pwned=1" x="';

const model = () => ({ format: 1, title: 't', generated: 'g', kinds: [], edgeKinds: ['uses', 'call'], errors: 1, skipped: [],
  analysis: [{ language: 'java', tool: 'javac', version: '1', source: 'path', exact: false, errors: 1, modules: ['m'], causes: [{ code: 'c', module: 'm', message: 'm', fix: 'f' }] }],
  nodes: [
    { n: 'm', k: 'module', key: 'R:m' },
    { n: 'p', k: 'package', p: 0, q: 'p', key: 'P:m:p' },
    { n: 'A.java', k: 'file', p: 1, path: 'p/A.java', key: 'F:m:p/A.java' },
    { n: 'A', k: 'class', p: 2, l: 1, loc: 5, q: 'p.A', key: 'T:m:p.A' },
    { n: 'run()', k: 'method', p: 3, l: 2, loc: 1, q: 'p.A.run()' },
    { n: 'B.java', k: 'file', p: 1, path: 'p/B.java', key: 'F:m:p/B.java' },
    { n: 'B', k: 'class', p: 5, l: 1, loc: 5, q: 'p.B', key: 'T:m:p.B' },
    { n: 'go()', k: 'method', p: 6, l: 2, loc: 1, q: 'p.B.go()' },
  ],
  edges: [[4, 7, 1, 1, [2]], [7, 4, 1, 1, [2]]] });
const views = () => ({ version: 1, current: 'v', views: [{ id: 'v', name: 'V', rules: [], assign: { 'P:m:p': 'g' },
  groups: [{ id: 'g', name: 'G', color: '#3366cc' }] }] });
const file = data => ({ name: 'a.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(data)) });

// Opens the model and the views, then shows, hovers and selects every row and the first arc. Returns what the page said.
async function visit(page, data, v) {
  const said = [];
  page.on('dialog', x => { said.push(x.message()); return x.accept(); });
  await page.goto(page_('fixture-bare.html'));
  await page.setInputFiles('#file', file(data));
  await expect.poll(async () => said.length > 0 || await page.locator('#title').textContent() === 't').toBe(true);   // refused or shown
  if (v) {
    await page.setInputFiles('#viewFile', file(v));
    await expect(page.locator('#viewFile')).toHaveValue('');
  }
  await page.locator('#levels button').last().click();
  await page.evaluate(() => {
    const over = e => e.dispatchEvent(new MouseEvent('mouseover', { bubbles: true }));
    for (let i = 0; i < document.querySelectorAll('#rows .row').length; i++) {
      document.querySelectorAll('#rows .row')[i].querySelectorAll('*').forEach(over);
      document.querySelectorAll('#rows .row .nm')[i].click();
      document.querySelectorAll('#pbody *').forEach(over);
    }
    document.querySelector('#arcs path.hit')?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
  });
  await page.waitForTimeout(100);   // onerror of an image comes after the markup is inserted
  return said.join();
}

async function harmless(page) {
  expect(await page.evaluate(() => window.pwned)).toBeUndefined();
  await expect(page.locator('img, [onmouseover]')).toHaveCount(0);
}

// The fields load() checks. The file is refused, with the field named, and the shown model stays.
for (const [field, spoil, message] of [
  ['the kind of a member', d => { d.nodes[4].k = HANDLER; }, 'unknown kind'],
  ['the kind of a type', d => { d.nodes[3].k = MARKUP; }, 'unknown kind'],
  ['a kind that every object has', d => { d.nodes[3].k = 'constructor'; }, 'unknown kind'],
  ['the line of a node', d => { d.nodes[3].l = MARKUP; }, 'whole number'],
  ['the lines of code of a node', d => { d.nodes[3].loc = MARKUP; }, 'whole number'],
  ['the count of an edge', d => { d.edges[0][3] = MARKUP; }, 'whole number'],
]) test(`QR-007: a model with markup in ${field} is refused`, async ({ page }) => {
  const d = model();
  spoil(d);
  const said = await visit(page, d);
  await harmless(page);
  expect(said).toContain(message);
  await expect(page.locator('#title')).toHaveText('fixture');
});

test('QR-007: markup in any other field of a model runs nothing', async ({ page }) => {
  const d = model(), a = d.analysis[0];
  Object.assign(d, { generated: MARKUP, errors: MARKUP, edgeKinds: [MARKUP, MARKUP],
    skipped: [{ module: MARKUP, language: MARKUP, reason: MARKUP, code: MARKUP, message: MARKUP, fix: MARKUP, causes: [{ code: MARKUP, message: MARKUP, fix: MARKUP }] }] });
  Object.assign(a, { language: MARKUP, tool: MARKUP, version: MARKUP, source: MARKUP, errors: MARKUP });
  Object.assign(a.causes[0], { code: MARKUP, module: MARKUP, message: MARKUP, fix: MARKUP, count: MARKUP });
  for (const n of d.nodes) Object.assign(n, { v: MARKUP, sep: MARKUP, lang: MARKUP });
  d.edges[0][4] = [MARKUP];
  await visit(page, d);
  await expect(page.locator('#title')).toHaveText('t');   // the model is shown
  await harmless(page);
});

test('QR-007: markup in the ids, rules and violations of a view runs nothing', async ({ page }) => {
  const v = views(), [w] = v.views;
  v.current = w.id = w.groups[0].id = w.assign['P:m:p'] = MARKUP;
  w.rules = [{ id: MARKUP, kind: 'forbid', severity: MARKUP, description: MARKUP, from: MARKUP, to: MARKUP, layers: [MARKUP] }];
  // One found and one accepted by the baseline, each on an arc and on an element without a group.
  const x = { rule: MARKUP, kind: MARKUP, severity: MARKUP, from: MARKUP, to: MARKUP, message: MARKUP, count: MARKUP };
  w.violations = [false, true].flatMap(baselined => [{ ...x, baselined, edges: [[4, 7]] }, { ...x, baselined, keys: ['F:m:p/B.java', MARKUP] }]);
  w.matched = { 'F:m:p/B.java': MARKUP, [MARKUP]: MARKUP };
  w.excluded = { [MARKUP]: [MARKUP] };
  w.groups.push({ id: 'child', name: 'Child', color: 'teal', parent: MARKUP });
  await visit(page, model(), v);
  await expect(page.locator('#viewSel')).toHaveValue(MARKUP);
  await harmless(page);
  await page.locator('#pbody [data-nav=overview]').click();
  await expect(page.locator('#pbody')).toContainText('<img');   // the panel shows the rule
  await harmless(page);
});

test('QR-007: a page whose own model is refused says why', async ({ page }, info) => {
  const said = [], html = fs.readFileSync(path.join(process.env.DEPVIEWER_BUILD || path.resolve(__dirname, '../../build'), 'fixture-bare.html'), 'utf8');
  expect(html).toContain('"k":"interface"');
  fs.writeFileSync(info.outputPath('page.html'), html.replace('"k":"interface"', '"k":"struct"'));
  page.on('dialog', x => { said.push(x.message()); return x.accept(); });
  await page.goto('file://' + info.outputPath('page.html'));
  expect(said.join()).toContain('unknown kind "struct"');
  await expect(page.locator('#empty')).toBeVisible();
});

const colorOf = page => page.locator('#rows .k-group').first().evaluate(e => getComputedStyle(e).backgroundColor);

for (const color of ['red;background-image:url(https://evil.example/x)', 'var(--none, url(https://evil.example/x))',
  'url(https://evil.example/x)', 'red;position:fixed;inset:0;z-index:9'])
  test(`QR-007: the group colour ${color} loads and covers nothing`, async ({ page }) => {
    const asked = [];
    await page.route(/evil\.example/, r => { asked.push(r.request().url()); return r.abort(); });
    const v = views();
    v.views[0].groups[0].color = color;
    await visit(page, model(), v);
    expect(await colorOf(page)).toBe('rgba(0, 0, 0, 0)');
    expect(asked).toEqual([]);
    expect(await page.evaluate(() => [...document.querySelectorAll('#rows *')].filter(e => getComputedStyle(e).position === 'fixed').length)).toBe(0);
  });

for (const [color, want] of [['teal', 'rgb(0, 128, 128)'], ['#abc', 'rgb(170, 187, 204)'], ['#3366CC', 'rgb(51, 102, 204)'],
  ['rgb(10, 20, 30)', 'rgb(10, 20, 30)'], ['hsl(120 100% 50%)', 'rgb(0, 255, 0)']])
  test(`QR-007: the group colour ${color} shows`, async ({ page }) => {
    const v = views();
    v.views[0].groups[0].color = color;
    await visit(page, model(), v);
    expect(await colorOf(page)).toBe(want);
  });

test('FR-026: importing a second file keeps the views of the first, also after a reload', async ({ page }) => {
  const view = id => ({ version: 1, current: 'gone', views: [{ id, name: id, groups: [], assign: {} }] });
  const ids = () => page.locator('#viewSel option').evaluateAll(l => l.map(o => o.value));
  await page.goto(page_('fixture-bare.html'));
  for (const id of ['mine', 'other']) {
    await page.setInputFiles('#viewFile', file(view(id)));
    await expect(page.locator('#viewSel')).toHaveValue(id);
  }
  expect(await ids()).toEqual(['', 'mine', 'other']);
  await page.reload();
  expect(await ids()).toEqual(['', 'mine', 'other']);
});
