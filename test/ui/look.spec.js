// The look of edit mode and of the viewer as the design has it (RDM-020): what a control looks like and where it stands.
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const { page_, row } = require('./helpers');
const { endAll } = require('./editing');
const { open, button, text } = require('./drafts');
const { project, endProjects, changes, panel, act, entry } = require('./changes');

test.describe.configure({ mode: 'parallel' });
test.afterEach(() => { endAll(); endProjects(); });

const css = (locator, name) => locator.evaluate((e, n) => getComputedStyle(e)[n], name);
const red = page => page.evaluate(() => { const e = document.body.appendChild(document.createElement('i')); e.className = 'red'; const c = getComputedStyle(e).color; e.remove(); return c; });

test('FR-151: a button that does nothing now has a dashed border, and a line parts the draft from the scan', async ({ page }, info) => {
  await open(page, info);
  await expect(text(page)).toHaveText('No changes in your draft.');
  for (const name of ['Undo', 'Redo', 'Discard changes']) expect(await css(button(page, name), 'borderTopStyle'), name).toBe('dashed');
  for (const name of ['Save', 'Rescan']) expect(await css(button(page, name), 'borderTopStyle'), name).toBe('solid');
  const line = page.locator('#draft .line'), at = async l => (await l.boundingBox()).x;
  await expect(line).toBeVisible();
  expect(await at(button(page, 'Discard changes'))).toBeLessThan(await at(line));
  expect(await at(line)).toBeLessThan(await at(button(page, 'Rescan')));
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(line).toBeHidden();
});

test('FR-155: in the result of a scan what is missing and what appeared is red', async ({ page }, info) => {
  const e = await open(page, info);
  fs.writeFileSync(path.join(e.dir, 'src/main/java/com/example/domain/Extra.java'), 'package com.example.domain;\nclass Extra { com.example.service.PriceCalculator p; }\n');
  fs.mkdirSync(path.join(e.dir, 'tool'));
  fs.writeFileSync(path.join(e.dir, 'tool/go.mod'), 'module example.com/<b>tool</b>\n');   // no module path that Go takes
  fs.writeFileSync(path.join(e.dir, 'tool/main.go'), 'package main\n\nfunc main() {}\n');
  await button(page, 'Rescan').click();
  const result = page.getByRole('region', { name: 'Result of the scan' });
  await expect(result).toContainText('appeared', { timeout: 30000 });
  expect(await css(result.locator('b', { hasText: 'appeared' }), 'color')).toBe(await red(page));
  expect(await css(result.getByText('The scan skipped code', { exact: true }), 'color')).toBe(await red(page));
});

test('FR-156: Open… stands at the end of the header', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  const x = async s => (await page.locator(s).boundingBox()).x;
  expect(await x('#open')).toBeGreaterThan(await x('#find'));
});

test('FR-138: text on a phone is larger than in a wide window', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  expect(await css(page.locator('body'), 'fontSize')).toBe('13px');
  await page.setViewportSize({ width: 390, height: 844 });
  await expect(page.locator('body')).toHaveCSS('font-size', '15px');
  await expect(row(page, 'Application')).toHaveCSS('height', '44px');   // the rows are drawn anew
  for (const name of ['Application', 'Infrastructure']) {   // with two notes after the name it depends on the font
    const nm = row(page, name).locator('.nm');
    await expect(nm).toHaveCSS('font-size', '15px');
    await expect(nm).toHaveText(name);   // not cut, and nothing of it is hidden
    await expect.poll(() => nm.evaluate(e => e.clientWidth > 0 && e.scrollWidth <= e.clientWidth)).toBe(true);
  }
  expect(await css(page.locator('#pbody ul').first(), 'fontSize')).toBe('15px');
  const label = page.locator('#labels .lab').first();
  await expect(label).toHaveText('Breaks 3 rules');
  await expect.poll(() => label.evaluate(e => e.clientWidth > 0 && e.scrollWidth <= e.clientWidth)).toBe(true);
  await page.setViewportSize({ width: 320, height: 700 });
  const tops = await page.locator('#levels button').evaluateAll(l => l.map(b => b.getBoundingClientRect().top));
  expect(new Set(tops).size).toBe(1);   // the depths stand in one row
});

test('FR-142: a cycle and the rules it breaks are two words in the details', async ({ page }) => {
  await page.goto(page_('fixture-arch.html'));
  await row(page, 'Domain').locator('.nm').click();
  await expect(page.locator('#pbody')).toContainText(/cycle Breaks \d rules/);
});

test('FR-158: a new group shows neither its name nor its colour a second time, and Previous and Next stand at the right', async ({ page }, info) => {
  await project(page, info, (a, v) => { v.groups.push({ id: 'ev', name: 'Events', color: '#c0507a', match: ['package:com.example.notify'] }, { id: 'no', name: 'Nothing' }); });
  await changes(page).click();
  await entry(page, 'Group Events').click();
  const parts = panel(page).locator('.box .help:first-child');
  await expect(panel(page)).toContainText('package:com.example.notify');
  await expect(panel(page)).not.toContainText('Colour');
  await expect(panel(page).locator('.box')).not.toContainText(['Events']);
  await expect(parts.first()).toHaveText('Patterns');
  const next = await act(page, 'Next').boundingBox(), all = await act(page, 'All changes').boundingBox(), part = await panel(page).locator('.part').first().boundingBox();
  expect(Math.abs(next.y - all.y)).toBeLessThan(2);
  expect(part.x + part.width - next.x - next.width).toBeLessThan(2);
  await act(page, 'Next').click();
  await expect(panel(page).locator('h2')).toHaveText('Nothing');
  await expect(panel(page).getByRole('heading', { name: 'What changed' })).toHaveCount(0);   // the line below the name says it
});

test('QR-008: a long list of changes scrolls in its panel on a phone, and the page does not', async ({ page }, info) => {
  await page.setViewportSize({ width: 390, height: 640 });
  await project(page, info, (a, v) => { for (let i = 0; i < 20; i++) v.groups.push({ id: 'g' + i, name: 'Group ' + i }); });
  await changes(page).click();
  await expect(panel(page).locator('.chg')).toHaveCount(20);
  expect(await page.evaluate(() => { window.scrollTo(0, 1e5); document.body.scrollTo(0, 1e5); return scrollY + document.body.scrollTop; })).toBe(0);
});
