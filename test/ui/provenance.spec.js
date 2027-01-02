// Provenance in the viewer (spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md).
// build/fixture.html: test/fixture (Java and Kotlin); build/fixture-ts.html: test/fixture-ts;
// build/fixture-dart-{bare,got}.html: test/fixture-dart before and after dart pub get.
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const { byName } = require('./helpers');
const { edit, endAll } = require('./editing');

test.afterEach(endAll);

const build = process.env.DEPVIEWER_BUILD || path.resolve(__dirname, '../../build');
const page_ = name => 'file://' + path.join(build, name);
const row = (page, name) => page.locator('.row', { has: page.locator('.nm', { hasText: new RegExp('^' + name.replace(/\./g, '\\.') + '$') }) });

test('FR-011: the header lists each language and marks name-based ones as approximate', async ({ page }, info) => {
  await page.goto(byName('fixture.html', info));
  const langs = page.locator('#langs');
  await expect(langs).toHaveText(/^Java \(incomplete: \d+ errors\) · Kotlin \(approximate\)$/);
  await expect(langs.locator('.approx')).toHaveText('Kotlin (approximate)');
  await expect(langs).toHaveAttribute('title', /Kotlin is resolved by name/);
  await page.locator('#viewSel').selectOption('');
  await row(page, 'fixture').click();
  await expect(page.locator('#pbody .kv')).toContainText(/Kotlin\s*depviewer-kotlin 1\.1\.0 · pinned · extractor depviewer-jvm-extractor \d[\w.]* · by name/);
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
  await expect(langs).toHaveAttribute('title', new RegExp(`Java reported ${errors.one} errors.*org\\.junit\\.jupiter\\.api.*--cp.*Kotlin reported`));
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

// A copy of the fixture's page whose Kotlin code has no errors and was read with the given declared versions.
function declaring(info, declared) {
  const entry = /("language":"kotlin",[^{]*?)"version":"[^"]*","source":"\w+","exact":true,"errors":\d+,"causes":\[.*?\],"declared":\[.*?\],"extractor"/;
  const html = fs.readFileSync(path.join(build, 'fixture.html'), 'utf8'), file = info.outputPath('declaring.html');
  expect(html).toMatch(entry);
  const own = +/"language":"kotlin",[^{]*?"errors":(\d+)/.exec(html)[1];   // the sum loses them too
  fs.writeFileSync(file, html.replace(/"errors":(\d+),"skipped"/, (_, n) => `"errors":${n - own},"skipped"`).replace(entry, (_, start) => `${start}"version":"2.4.0","source":"path","exact":true,"declared":${JSON.stringify(declared)},"extractor"`));
  return 'file://' + file;
}

test('FR-164: the tooltip of Kotlin names the declared and the used version, without a mark', async ({ page }, info) => {
  const message = 'The project declares Kotlin 2.2.21, but its code was read with Kotlin 2.4.0 from the PATH.';
  await page.goto(declaring(info, [{ version: '2.4.0', modules: ['app'] }, { version: '2.2.21', modules: ['fixture', 'legacy'], message, fix: 'Build it.' }]));
  const langs = page.locator('#langs');
  await expect(langs).toHaveText(/^Java \(incomplete: \d+ errors\) · Kotlin$/);
  await expect(langs).toHaveAttribute('title', new RegExp(`fixture, legacy \\(Kotlin\\): ${message.replace(/\./g, '\\.')} Build it\\.$`));
  await page.goto(declaring(info, [{ version: '2.4.0', modules: ['fixture'] }]));
  await expect(langs).toHaveText(/· Kotlin$/);
  expect(await langs.getAttribute('title')).not.toContain('declares');
});

test('FR-164: the section Scan names the versions as text', async ({ page }, info) => {
  const message = 'The project declares Kotlin 2.2.21, but its code was read with Kotlin 2.4.0 from the PATH.';
  await page.goto(declaring(info, [{ version: '2.4.0', modules: ['app'] }, { version: '2.2.21', modules: ['fixture', '<b>x</b>'], message, fix: 'Build it.' }]));
  const scan = page.locator('#pbody .scan');
  await expect(page.locator('#pbody .scan .versions h3')).toHaveText('Kotlin version');
  await expect(gaps(page)).toBeVisible();
  await expect(gaps(page)).not.toContainText('declares');
  await expect(page.locator('#pbody .scan .versions').getByText(`fixture, <b>x</b> (Kotlin): ${message} Build it.`, { exact: true })).toBeVisible();
  await expect(page.locator('#pbody .scan .versions b')).toHaveCount(0);
  await expect(scan.locator('li', { hasText: 'Kotlin: complete' })).toBeVisible();
  await page.goto(declaring(info, [{ version: '2.4.0', modules: ['fixture'] }]));
  await expect(scan.locator('li', { hasText: 'Kotlin: complete' })).toBeVisible();
  await expect(scan).not.toContainText('declares');
});

// A copy of the fixture's page with other fields of its model: skipped modules, analysed languages or the format.
// The model's number of errors is the sum of its languages, unless a scenario gives another one.
function scanned(info, { skipped, analysis, errors = analysis.reduce((n, a) => n + (a.errors || 0), 0), format = '"format":1,' }) {
  const start = /"format":1,("title":.*?"errors":\d+,"skipped":)\[\](,"analysis":)(\[.*?\])(,"edgeKinds")/;
  const html = fs.readFileSync(path.join(build, 'fixture.html'), 'utf8'), file = info.outputPath('scanned.html');
  expect(html).toMatch(start);
  fs.writeFileSync(file, html.replace(start, (_, a, b, langs, c) => format + a.replace(/"errors":\d+/, `"errors":${errors}`) + JSON.stringify(skipped || []) + b + (analysis ? JSON.stringify(analysis) : langs) + c));
  return 'file://' + file;
}
const complete = { language: 'java', modules: ['fixture'], tool: 'javac', version: '21', source: 'path', exact: true };
const noSdk = { module: 'app', language: 'dart', reason: 'no supported Dart SDK found',
  causes: [{ code: 'toolchain-missing', module: 'app', message: 'The module is not scanned.', fix: 'Install Dart <b>3.11</b>.' }] };

const gaps = page => page.locator('#pbody .scan .gaps'), line = page => page.locator('#incomplete');

test('FR-148: the overview lists a cause once, with both languages and what to try', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  const java = (await errorsOf(page, 'java')).one, kotlin = (await errorsOf(page, 'kotlin')).one;
  await expect(gaps(page).locator('li')).toHaveCount(1);
  await expect(gaps(page).locator('li b')).toContainText('org.junit.jupiter.api');
  await expect(gaps(page).getByText(`Java ${java} errors, Kotlin ${kotlin} errors, in fixture`, { exact: true })).toBeVisible();
  await expect(gaps(page).getByText(/^Try: .*--cp/)).toBeVisible();
  await expect(page.locator('#pbody .scan .read li')).toHaveCount(0);
});

test('FR-148: a line in the header leads to the causes, also with the keyboard and from the details', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await expect(line(page)).toHaveText('Scan incomplete: 1 cause');
  await expect(page.locator('#langs .incomplete')).toHaveCount(2);
  await row(page, 'External').click();
  await expect(gaps(page)).toHaveCount(0);
  await line(page).focus();
  await page.keyboard.press('Enter');
  await expect(gaps(page).locator('h3')).toBeFocused();
  await expect(gaps(page).locator('h3')).toBeInViewport();
});

test('FR-148: entries with the same text are one cause whatever their code, and others are not', async ({ page }, info) => {
  const cause = (code, module, fix = 'Pass it.') => ({ code, module, message: 'A library is missing: <b>x</b>.', fix });
  await page.goto(scanned(info, { skipped: [noSdk, { ...noSdk, module: 'web' }, { ...noSdk, module: 'tool', reason: 'It broke off', causes: [{ ...noSdk.causes[0], code: 'extractor-failed' }] }], analysis: [
    { ...complete, errors: 2, causes: [cause('java-library-missing', 'one'), cause('java-library-missing', 'two')] },
    { ...complete, language: 'kotlin', errors: 1, causes: [cause('kotlin-library-missing', 'one'), cause('kotlin-library-missing', 'one', 'Build it.')] }] }));
  await expect(line(page)).toHaveText('Scan incomplete: 4 causes');
  await expect(gaps(page).locator('li')).toContainText(['Java 2 errors, Kotlin 1 error, in one, two', 'Kotlin 1 error, in one', 'Skipped: app (Dart), web (Dart)', 'Skipped: tool (Dart)']);
  await expect(gaps(page).locator('b b')).toHaveCount(0);
  await page.goto(scanned(info, { analysis: [{ ...complete, errors: 2, causes: [cause('toolchain-missing', 'one')] }, { ...complete, language: 'kotlin', errors: 1, causes: [cause('other-errors', 'two')] }] }));
  await expect(line(page)).toHaveText('Scan incomplete: 1 cause');
  const tried = (...fixes) => ({ ...noSdk, causes: fixes.map(fix => ({ ...noSdk.causes[0], fix })) });   // a comma in the text of another program
  await page.goto(scanned(info, { skipped: [tried('Install it,build it.'), tried('Install it', 'build it.')], analysis: [] }));
  await expect(line(page)).toHaveText('Scan incomplete: 2 causes');
});

test('FR-148: without a Kotlin compiler the skipped code and the Java errors that follow are one cause', async ({ page }, info) => {
  const none = 'No supported Kotlin compiler was found: Kotlin 2.2 to 2.5 is needed.', fix = 'Build the project once.';
  const cause = means => ({ code: 'toolchain-missing', module: 'app', message: `${none} ${means}`, fix });
  const skipped = [{ module: 'app', language: 'kotlin', reason: 'no supported Kotlin compiler found (Kotlin 2.2 to 2.5 is needed)', causes: [cause('The module’s Kotlin code is not scanned.')] }, noSdk];
  await page.goto(scanned(info, { skipped, analysis: [{ ...complete, errors: 3, causes: [cause('References to the project’s Kotlin code are unresolved.')] }] }));
  await expect(line(page)).toHaveText('Scan incomplete: 2 causes');   // the other tool is a cause of its own
  const card = gaps(page).locator('li').first();
  await expect(card.locator('b')).toHaveText(none);
  await expect(card.locator('p')).toHaveText(['Java 3 errors, in app', 'Skipped: app (Kotlin)', 'References to the project’s Kotlin code are unresolved.', 'The module’s Kotlin code is not scanned.', `Try: ${fix}`]);
});

test('FR-148: the section Scan lists each skipped module, also of a language that was not scanned', async ({ page }, info) => {
  const scan = page.locator('#pbody .scan');
  await page.goto(scanned(info, { skipped: [noSdk, { ...noSdk, module: '', language: 'java' }], analysis: [complete] }));
  const app = gaps(page).locator('li', { hasText: 'No supported Dart SDK found' });
  await expect(app.getByText('Skipped: app (Dart), (no name) (Java)', { exact: true })).toBeVisible();
  await expect(app.getByText('The module is not scanned.', { exact: true })).toBeVisible();
  await expect(app.getByText('Try: Install Dart <b>3.11</b>.', { exact: true })).toBeVisible();
  await expect(line(page)).toHaveText('Scan incomplete: 1 cause');   // no language has errors
  await expect(page.locator('#langs .incomplete')).toHaveCount(0);
  await expect(scan.locator('li', { hasText: /^Java: complete except for skipped modules$/ })).toBeVisible();
  await expect(scan.locator('p b, b b')).toHaveCount(0);
  await page.goto(scanned(info, { skipped: [noSdk], analysis: [] }));
  await expect(app).toBeVisible();
});

test('FR-148: the section Scan of a complete scan names no cause and no skipped module', async ({ page }, info) => {
  const scan = page.locator('#pbody .scan');
  await page.goto(scanned(info, { analysis: [complete] }));
  await expect(scan.locator('li')).toHaveText(['Java: complete']);
  await expect(scan).not.toContainText(/skipped|incomplete/);
  await expect(line(page)).toBeHidden();
});

test('FR-148: the section Scan says when an older model does not tell what was skipped', async ({ page }, info) => {
  await page.goto(scanned(info, { analysis: [complete], format: '' }));
  await expect(page.locator('#pbody .scan')).toContainText('This model does not say whether modules were skipped.');
});

test('FR-148: the section Scan reads a model that depviewer did not write', async ({ page }, info) => {
  const scan = page.locator('#pbody .scan'), unknown = 'This model does not say whether modules were skipped.';
  const broken = { ...noSdk, causes: [null, {}, ...noSdk.causes] };
  await page.goto(scanned(info, { skipped: [null, {}, broken], analysis: [{ ...complete, causes: [null, ...noSdk.causes] }] }));
  await expect(scan.locator('li')).toHaveText([/^No supported Dart SDK found\s*Skipped: app \(Dart\)\s*The module is not scanned\.\s*Try: Install Dart <b>3\.11<\/b>\.$/, 'Java: complete']);
  await expect(scan).toContainText(unknown);
  await page.goto(scanned(info, { skipped: [noSdk], analysis: [], errors: 7 }));
  await expect(scan).toContainText('The scan reported 7 compile errors.');
  await page.goto(scanned(info, { analysis: [complete], errors: 7 }));   // only their sum
  await expect(scan).toContainText('The scan reported 7 compile errors and does not say in which language.');
  await expect(scan).not.toContainText('Java: complete');
  await expect(line(page)).toHaveText('Scan incomplete: 1 cause');
  // Fields of another type count as missing, as in the core.
  await page.goto(scanned(info, { skipped: [{ module: 'a', language: 'dart', reason: 5, causes: [{ message: 7, fix: {} }, { message: 'M.', fix: 3, module: {} }] }], analysis: [{ ...complete, errors: 1, causes: [{ message: {} }] }] }));
  await expect(gaps(page).locator('li')).toHaveText([/^The tool of the language reported errors/, /^A module was skipped\.\s*Skipped: a \(Dart\)\s*M\.$/]);
  await expect(row(page, 'Main.java')).toHaveCount(1);
});

test('FR-148: the section Scan explains Java errors next to Kotlin read by name', async ({ page }, info) => {
  const kotlin = { ...complete, language: 'kotlin', tool: 'depviewer-kotlin', exact: false };
  await page.goto(scanned(info, { analysis: [{ ...complete, errors: 3 }, kotlin], format: '' }));
  const expected = 'Java errors for references to Kotlin are expected: javac does not see Kotlin, and depviewer matches those references by name.';
  await expect(page.locator('#pbody .scan').getByText(expected, { exact: true })).toBeVisible();
  await expect(page.locator('#langs')).toHaveAttribute('title', new RegExp(expected.replace(/\./g, '\\.')));
});

test('FR-148: in edit mode the line leads to the causes from a start, a form and after a rescan', async ({ page }, info) => {
  test.slow();   // two scans
  const press = name => page.locator('#pbody').getByRole('button', { name, exact: true }).click();
  const leads = async () => { await line(page).click(); await expect(gaps(page).locator('h3')).toBeFocused(); };
  await page.goto((await edit(info)).url);
  await leads();
  await press('Start with a draft');
  await leads();
  await press('Edit layers');
  await expect(gaps(page)).toHaveCount(0);
  await leads();
  await page.locator('#draft').getByRole('button', { name: 'Rescan' }).click();
  await expect(page.locator('.rescanned')).toBeVisible({ timeout: 30000 });
  await expect(line(page)).toHaveText('Scan incomplete: 1 cause');
  await leads();
});

test('FR-148: on a phone the line covers no control, also beside a short text', async ({ page }, info) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(scanned(info, { skipped: [noSdk], analysis: [] }));
  const box = await line(page).boundingBox(), below = await page.locator('#viewSel, #open').evaluateAll(l => l.map(e => e.getBoundingClientRect().top));
  expect(box.height).toBeGreaterThanOrEqual(44);
  for (const top of below) expect(top).toBeGreaterThanOrEqual(box.y + box.height);
});
