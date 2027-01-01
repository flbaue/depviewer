// Helpers shared by the UI scenarios.
const { expect } = require('@playwright/test');
const { spawnSync } = require('child_process');
const fs = require('fs');
const path = require('path');

const build = process.env.DEPVIEWER_BUILD || path.resolve(__dirname, '../../build');
const page_ = name => 'file://' + path.join(build, name);
const row = (page, name) => page.locator('.row', { has: page.locator('.nm', { hasText: new RegExp('^' + name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '$') }) });

// A copy of a page as v0.6 wrote it, with Kotlin resolved by name. No extractor does that any more, but older models
// and other extractors do. info: of the running test, whose folder gets the copy.
function byName(name, info) {
  const kotlin = /("language":"kotlin",[^{]*?)"tool":"kotlinc",[^{]*?"exact":true,"errors":\d+,"causes":\[.*?\],"extractor"/;
  const html = fs.readFileSync(path.join(build, name), 'utf8'), file = info.outputPath('by-name.html');
  expect(html).toMatch(kotlin);
  fs.writeFileSync(file, html.replace(kotlin, '$1"tool":"depviewer-kotlin","version":"1.1.0","source":"pinned","exact":false,"extractor"'));
  return 'file://' + file;
}

// Opens a viewer in the physical structure. build/fixture.html opens in its embedded "Layers" view.
async function openPhysical(page, name, query = '') {
  await page.goto(page_(name) + query);
  await page.selectOption('#viewSel', '');
}

// Every arc with a hit area in the DOM: { i, from, to, count, cls }, read from the tooltip a hover sets.
function arcList(page) {
  return page.evaluate(() => [...document.querySelectorAll('#arcs path.hit')].map(h => {
    h.dispatchEvent(new MouseEvent('mouseover', { bubbles: true }));
    const m = h.textContent.match(/^(.*) → (.*) \((\d+)\)$/);
    h.dispatchEvent(new MouseEvent('mouseout', { bubbles: true }));
    const arc = document.querySelector(`#arcs path.arc[data-a="${h.dataset.a}"]`);
    return { i: +h.dataset.a, from: m && m[1], to: m && m[2], count: m && +m[3], cls: arc.getAttribute('class').replace('arc ', '').split(' ')[0] };
  }));
}

// Clicks the arc from `from` to `to`. A selection hides other arcs, so it is cleared first.
async function clickArc(page, from, to) {
  if (await page.locator('#pbody [data-nav=overview]').count()) await page.locator('#pbody [data-nav=overview]').click();
  const a = (await arcList(page)).find(x => x.from === from && x.to === to);
  expect(a, `arc ${from} → ${to}`).toBeTruthy();
  await page.evaluate(i => document.querySelector(`#arcs path.hit[data-a="${i}"]`).dispatchEvent(new MouseEvent('click', { bubbles: true })), a.i);
}

// The rows in the DOM as "name@depth", in order.
const tree = page => page.evaluate(() => [...document.querySelectorAll('#rows .row')]
  .sort((a, b) => a.dataset.r - b.dataset.r)
  .map(r => r.querySelector('.nm').textContent + '@' + r.className.match(/\bd(\d)\b/)[1]));

// The letters of a row's icon, drawn by CSS.
// A drawing in between can replace the row. A replaced element has no style, so look again.
const iconText = async (page, name) => {
  for (;;) {
    const text = await row(page, name).locator('.ic').evaluate(e => e.isConnected ? getComputedStyle(e, '::before').content.replace(/"/g, '') : null);
    if (text !== null) return text;
  }
};

// Scrolls down until the row is in the page. Only the rows around the visible part are.
async function reach(page, name) {
  for (let i = 0; i < 100 && !await row(page, name).count(); i++) {
    await page.evaluate(() => { const v = document.querySelector('#view'); v.scrollTop += v.clientHeight; });
    await page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))));
  }
  return row(page, name);
}

// Opens a page the scanner writes from the fixture's model and architecture file, both changed by the scenario:
// { rules(view), model(model), baseline(violations) → the accepted ones, query, name }.
const root = path.resolve(__dirname, '../..');
async function openChecked(page, info, { rules, model, accept, query = '', name = 'checked' } = {}) {
  const at = f => info.outputPath(name + f), arch = JSON.parse(fs.readFileSync(path.join(root, 'test/fixture-architecture.json'), 'utf8'));
  const data = JSON.parse(fs.readFileSync(path.join(build, 'fixture.json'), 'utf8'));
  if (rules) rules(arch.views[0]);
  if (model) model(data);
  fs.writeFileSync(at('.json'), JSON.stringify(data));
  fs.writeFileSync(at('.rules.json'), JSON.stringify(arch));
  const check = (...more) => {
    const r = spawnSync(path.join(build, 'depviewer-go'), ['check', '--allow-incomplete', '--model', at('.json'), '--rules', at('.rules.json'), ...more],
      { cwd: root, env: { ...process.env, DEPVIEWER_HOME: root }, encoding: 'utf8', timeout: 20000 });
    expect([0, 1], r.stderr).toContain(r.status);
    return r.stdout;
  };
  const more = [];
  if (accept) {
    fs.writeFileSync(at('.baseline.json'), JSON.stringify(JSON.parse(check('--format', 'json')).violations.filter(accept).map(v => v.fingerprint)));
    more.push('--baseline', at('.baseline.json'));
  }
  check('--out', at('.html'), ...more);
  await page.route(`http://localhost/${name}.html*`, route => route.fulfill({ path: at('.html') }));
  await page.goto(`http://localhost/${name}.html${query}`);
}
// Opens a page the scanner writes from a model and an architecture file, both as data. The viewer file has no other way
// to get views (FR-156).
async function openModel(page, info, model, views, { query = '', name = 'model' } = {}) {
  const at = f => info.outputPath(name + f);
  fs.writeFileSync(at('.json'), JSON.stringify(model));
  fs.writeFileSync(at('.rules.json'), JSON.stringify(views));
  const r = spawnSync(path.join(build, 'depviewer-go'), ['check', '--allow-incomplete', '--model', at('.json'), '--rules', at('.rules.json'), '--out', at('.html')],
    { cwd: root, env: { ...process.env, DEPVIEWER_HOME: root }, encoding: 'utf8', timeout: 20000 });
  expect([0, 1], r.stderr).toContain(r.status);
  await page.route(`http://localhost/${name}.html*`, route => route.fulfill({ path: at('.html') }));
  await page.goto(`http://localhost/${name}.html${query}`);
}
// The fixture with the view of test/fixture-views.json, as build/fixture.html, changed by the scenario.
function openViews(page, info, change, query = '') {
  const views = JSON.parse(fs.readFileSync(path.join(root, 'test/fixture-views.json'), 'utf8'));
  change(views.views[0]);
  return openModel(page, info, JSON.parse(fs.readFileSync(path.join(build, 'fixture.json'), 'utf8')), views, { query, name: 'views' });
}
// The group the details name for the selected element.
const groupText = page => page.locator('#pbody .kv > span:text-is("Group") + span');
// Changes of the architecture file that several requirements name.
const noCycleRule = v => { v.rules = v.rules.filter(r => r.id !== 'no-pkg-cycles'); };
const strict = v => { noCycleRule(v); v.rules.find(r => r.id === 'layering').strict = true; };

module.exports = { byName, openChecked, openModel, openViews, groupText, noCycleRule, strict, page_, row, reach, openPhysical, arcList, clickArc, tree, iconText };
