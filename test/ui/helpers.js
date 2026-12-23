// Helpers shared by the UI scenarios.
const { expect } = require('@playwright/test');
const path = require('path');

const build = process.env.DEPVIEWER_BUILD || path.resolve(__dirname, '../../build');
const page_ = name => 'file://' + path.join(build, name);
const row = (page, name) => page.locator('.row', { has: page.locator('.nm', { hasText: new RegExp('^' + name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '$') }) });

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

module.exports = { page_, row, reach, openPhysical, arcList, clickArc, tree, iconText };
