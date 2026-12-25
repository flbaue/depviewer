// Provenance in the viewer (spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md).
// build/fixture.html: test/fixture (Java and Kotlin); build/fixture-ts.html: test/fixture-ts;
// build/fixture-dart-{bare,got}.html: test/fixture-dart before and after dart pub get.
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');

const build = process.env.DEPVIEWER_BUILD || path.resolve(__dirname, '../../build');
const page_ = name => 'file://' + path.join(build, name);
const row = (page, name) => page.locator('.row', { has: page.locator('.nm', { hasText: new RegExp('^' + name.replace(/\./g, '\\.') + '$') }) });

// No extractor resolves by name since v0.7.0, but older models and other extractors do.
test('FR-011: the header lists each language and marks name-based ones as approximate', async ({ page }, info) => {
  const kotlin = /("language":"kotlin",.*?"exact":)true,"errors":\d+,"causes":\[.*?\],"extractor"/;
  const html = fs.readFileSync(path.join(build, 'fixture.html'), 'utf8'), file = info.outputPath('by-name.html');
  expect(html).toMatch(kotlin);
  fs.writeFileSync(file, html.replace(kotlin, '$1false,"extractor"'));
  await page.goto('file://' + file);
  const langs = page.locator('#langs');
  await expect(langs).toHaveText(/^Java \(incomplete: \d+ errors\) · Kotlin \(approximate\)$/);
  await expect(langs.locator('.approx')).toHaveText('Kotlin (approximate)');
  await expect(langs).toHaveAttribute('title', /Kotlin is resolved by name/);
  await page.locator('#viewSel').selectOption('');
  await row(page, 'fixture').click();
  await expect(page.locator('#pbody .kv')).toContainText(/Kotlin\s*kotlinc .* · extractor depviewer-jvm-extractor \d[\w.]* · by name/);
});

test('FR-011: a module row shows tool, version, source and extractor', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await page.locator('#viewSel').selectOption('');   // the physical structure: one row per module
  await row(page, 'fixture').click();
  const kv = page.locator('#pbody .kv');
  await expect(kv).toContainText(/Java\s*javac \d[\w.+-]* · from the PATH · extractor depviewer-jvm-extractor \d/);
  await expect(kv).toContainText(/Kotlin\s*kotlinc \d[\w.]* · (override|from the project|from the PATH) · extractor depviewer-jvm-extractor \d/);
  await expect(kv).not.toContainText('by name');
});

test('FR-011: a TypeScript module shows the chosen TypeScript', async ({ page }) => {
  await page.goto(page_('fixture-ts.html'));
  await expect(page.locator('#langs')).toHaveText('TypeScript/JavaScript');
  await row(page, 'shop-web').click();
  await expect(page.locator('#pbody .kv')).toContainText(/TypeScript\/JavaScript\s*typescript \d+\.\d+\.\d+ · (override|from the project|from the PATH|pinned) · extractor depviewer-typescript-extractor 1\.1\.0/);
});

// The errors of a page's model, for one language and in all.
const errorsOf = (page, lang) => page.evaluate(l => {
  const m = document.documentElement.innerHTML.match(/"errors":(\d+),"skipped":\[.*?\],"analysis":(\[.*?\]),"edgeKinds"/);
  return { all: +m[1], one: JSON.parse(m[2]).filter(a => a.language === l).reduce((n, a) => n + (a.errors || 0), 0) };
}, lang);

test('FR-119: a language with errors is marked as incomplete with their number', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  const langs = page.locator('#langs'), errors = await errorsOf(page, 'java'), kotlin = await errorsOf(page, 'kotlin');
  expect(errors.one).toBeGreaterThan(0);
  expect(kotlin.one).toBeGreaterThan(0);
  expect(errors.one + kotlin.one).toBe(errors.all);
  await expect(langs.locator('.incomplete')).toHaveText([`Java (incomplete: ${errors.one} errors)`, `Kotlin (incomplete: ${kotlin.one} errors)`]);
  await expect(langs).toHaveAttribute('title', new RegExp(`Java reported ${errors.one} errors.*org\\.junit\\.jupiter\\.api.*--cp`));
  await expect(langs).toHaveAttribute('title', new RegExp(`Kotlin reported ${kotlin.one} errors.*org\\.junit\\.jupiter\\.api.*--cp`));
});

test('FR-119, FR-148: Dart is incomplete before dart pub get and unmarked after it', async ({ page }) => {
  test.skip(!fs.existsSync(path.join(build, 'fixture-dart-bare.html')), 'no Dart SDK');
  await page.goto(page_('fixture-dart-bare.html'));
  const errors = await errorsOf(page, 'dart');
  expect(errors.one).toBeGreaterThan(0);
  await expect(page.locator('#langs')).toHaveText(`Dart (incomplete: ${errors.one} errors)`);
  await expect(page.locator('#langs')).toHaveAttribute('title', new RegExp(`^Analysed languages\\. Dart reported ${errors.one} errors, .* shop_app: The package has no package configuration\\..* Run dart pub get or flutter pub get in the package\\.$`));
  await page.goto(page_('fixture-dart-got.html'));
  await expect(page.locator('#langs')).toHaveText('Dart');
  await expect(page.locator('#langs')).toHaveAttribute('title', 'Analysed languages, all resolved exactly.');
});
