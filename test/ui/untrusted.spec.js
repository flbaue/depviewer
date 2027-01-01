// Names of scanned code and of groups are data, never markup or script (QR-007, CC-004).
const { test, expect } = require('@playwright/test');
const fs = require('fs');
const path = require('path');
const { page_, row, clickArc, openModel } = require('./helpers');
const { edit, endAll } = require('./editing');

test.afterEach(endAll);

const evil = what => `<img src=x onerror="window.pwned='${what}'">`;

// A model whose module, package, file, types, members and external all carry markup in their names.
function model() {
  const file = p => evil('path') + '/' + p;
  return { title: evil('title'), generated: '2026-01-01 00:00', kinds: [], edgeKinds: ['uses', 'call'], errors: 1,
    analysis: [{ language: evil('language'), version: evil('version'), source: 'path', exact: false, errors: 1, modules: [evil('module')] }],
    nodes: [
      { n: evil('module'), k: 'module' },
      { n: evil('package'), k: 'package', p: 0, q: evil('package') },
      { n: evil('file1') + '.java', k: 'file', p: 1, path: file('1.java') },
      { n: evil('A'), k: 'class', p: 2, l: 1, loc: 5, q: evil('package') + '.' + evil('A') },
      { n: evil('run') + '()', k: 'method', p: 3, l: 2, loc: 1, q: evil('run') },
      { n: evil('file2') + '.java', k: 'file', p: 1, path: file('2.java') },
      { n: evil('B'), k: 'class', p: 5, l: 1, loc: 5, q: evil('package') + '.' + evil('B') },
      { n: evil('go') + '()', k: 'method', p: 6, l: 2, loc: 1, q: evil('go') },
      { n: evil('external'), k: 'ext-package', q: evil('external') },
      { n: evil('Ext'), k: 'ext-type', p: 8, q: evil('external') + '.' + evil('Ext') },
    ],
    edges: [[4, 7, 1, 1, [2]], [7, 4, 1, 1, [2]], [4, 9, 0, 1, [2]]] };
}

const views = { version: 1, current: 'v', views: [{ id: 'v', name: evil('view'),
  groups: [{ id: 'g', name: evil('group'), color: '"><script>window.pwned="color"</script>' }, { id: 'h', name: evil('subgroup'), color: '#3366cc', parent: 'g', match: ['path:' + evil('pattern')] }],
  rules: [{ id: evil('rule'), kind: 'forbid', from: 'h', to: 'ext:' + evil('target'), description: evil('why') }],
  assign: { ['F:' + evil('module') + ':' + evil('path') + '/1.java']: 'h', ['F:' + evil('module') + ':' + evil('path') + '/2.java']: 'g' } }] };

const file = (name, data) => ({ name, mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(data)) });

async function harmless(page, where) {
  await page.waitForTimeout(100); // onerror of an image comes after the markup is inserted
  expect(await page.evaluate(() => window.pwned), where).toBeUndefined();
  expect(await page.locator('img').count(), where + ': no markup').toBe(0);
}

for (const inView of [false, true]) {
  test(`QR-007: markup in names runs nothing and shows as text ${inView ? 'in a view with groups' : 'in the physical structure'}`, async ({ page }, info) => {
    page.on('dialog', d => d.accept());
    if (inView) {
      await openModel(page, info, model(), views);
      await expect(page.locator('#viewSel')).toHaveValue('v');
      await expect(row(page, evil('group'))).toHaveCount(1);
      await expect(page.locator('#pbody .rule')).toContainText(evil('why'));
    } else {
      await page.goto(page_('fixture.html'));
      await page.setInputFiles('#file', file(evil('upload') + '.json', model()));
      await page.selectOption('#viewSel', '');
    }
    await harmless(page, 'model');

    await page.evaluate(() => { const o = document.querySelector('#optExt'); if (!o.checked) o.click(); });
    await page.locator('#levels button').last().click();
    await expect(row(page, evil('run') + '()')).toHaveCount(1);
    await harmless(page, 'tree');

    // The details and references of every row, and its tooltip.
    const names = await page.locator('#rows .row .nm').allTextContents();
    expect(names.length).toBeGreaterThan(8);
    for (const [i, name] of names.entries()) { // a view repeats the module's name in each group
      await page.locator('#rows .row .nm').nth(i).hover();
      await page.locator('#rows .row .nm').nth(i).click();
      await expect(page.locator('#pbody')).toContainText('<img');
      await harmless(page, 'details of ' + name);
    }
    await clickArc(page, evil('run') + '()', evil('go') + '()');
    await expect(page.locator('#pbody')).toContainText(evil('go'));
    await harmless(page, 'references of an arc');
    await page.setViewportSize({ width: 1000, height: 420 });
    await page.locator('#pbody li[data-e] button').first().click();
    await expect(page.locator('#otherEnd')).toContainText('<img');
    await harmless(page, 'button to the other end');

    await page.fill('#find', 'onerror');
    await harmless(page, 'search');
  });
}

test('QR-007: markup in names runs nothing and shows as text while violations are accepted', async ({ page }, info) => {
  const put = (name, text) => { const f = info.outputPath('fixture', name); fs.mkdirSync(path.dirname(f), { recursive: true }); fs.writeFileSync(f, text); };
  const from = 'src/main/java/com/example/domain/' + evil('from') + '.java', to = 'src/main/java/com/example/service/' + evil('to') + '.java';
  put(from, 'package com.example.domain;\nclass From { com.example.service.To to; }\n');
  put(to, 'package com.example.service;\npublic class To { }\n');
  const module = '<img/src=x/onerror=window.pwned=1>';   // a module's name has no spaces
  put('tool/go.mod', `module ${module}\n`);   // skipped
  put('tool/a.go', 'package tool\n');
  put('architecture.json', JSON.stringify({ version: 1, current: evil('view id'), views: [{ id: evil('view id'), name: evil('view'),
    groups: [{ id: 'd', name: evil('group') }, { id: 's', name: evil('other group') }],
    assign: { 'P:fixture:com.example.domain': 'd', 'P:fixture:com.example.service': 's' },
    rules: [{ id: evil('rule'), kind: 'forbid', from: 'd', to: 's' }, { id: evil('apart'), kind: 'no-ungrouped' }] }] }));
  const baseline = info.outputPath(evil('baseline') + '.json'), old = ['view id', 'rule', 'old from', 'old to'].map(evil).join('|');
  fs.writeFileSync(baseline, JSON.stringify([old]), { mode: 0o444 });
  const e = await edit(info, { args: ['--baseline', baseline] }), step = page.locator('#pbody .rform'), accept = page.getByRole('button', { name: 'Accept current violations…' });
  await page.goto(e.url);
  await expect(page.locator('.base')).toContainText(evil('baseline'));
  await harmless(page, 'the section Baseline');

  await accept.click();
  await expect(step).toContainText(module);
  for (const what of ['from', 'to', 'rule', 'apart', 'old from', 'old to', 'baseline']) await expect(step, what).toContainText(evil(what));
  await harmless(page, 'the numbers');
  await step.getByRole('button', { name: evil('from') }).first().click();
  await harmless(page, 'a selected place');

  await step.getByLabel('Accept without the skipped code').check();
  await step.getByRole('button', { name: 'Write baseline' }).click();
  await expect(page.locator('#strip')).toContainText(evil('baseline'));
  await harmless(page, 'a failed write');

  fs.chmodSync(baseline, 0o644);
  await page.locator('#strip').getByRole('button', { name: 'Write it again' }).click();
  await expect(page.locator('#draftText')).toContainText(`Wrote ${evil('baseline')}.json`);
  await expect(page.locator('.base .accepted')).toContainText(evil('rule'));
  await harmless(page, 'the accepted places');

  fs.writeFileSync(baseline, JSON.stringify([...JSON.parse(fs.readFileSync(baseline, 'utf8')), old]));
  await page.reload();
  await accept.click();
  await expect(step).toContainText('Still accepted');
  await expect(step).toContainText(evil('rule'));
  await harmless(page, 'what stays accepted');
  await step.getByRole('button', { name: 'Cancel' }).click();

  put('src/main/java/com/example/domain/' + evil('more') + '.java', 'package com.example.domain;\nclass More { com.example.service.Extra x; }\n');
  put('src/main/java/com/example/service/' + evil('extra') + '.java', 'package com.example.service;\npublic class Extra { }\n');
  const rules = JSON.parse(fs.readFileSync(info.outputPath('fixture', 'architecture.json'), 'utf8'));
  rules.views[0].name = evil('renamed');
  put('architecture.json', JSON.stringify(rules));
  await page.getByRole('button', { name: 'Rescan' }).click();
  for (const what of ['rule', 'more', 'extra']) await expect(page.locator('.rescanned'), what).toContainText(evil(what), { timeout: 30000 });
  await expect(page.locator('.rescanned')).toContainText(module);
  await expect(page.locator('#strip')).toContainText('The architecture file changed too');
  await harmless(page, 'the result of a scan');
  await page.locator('.rescanned').getByRole('button', { name: evil('more') }).first().click();
  await harmless(page, 'a place of the result');

  await page.locator('#strip').getByRole('button', { name: 'See the changes' }).click();
  await expect(step).toContainText(evil('renamed'));
  await harmless(page, 'the changes of the file');
  await step.getByRole('button', { name: 'Go through them' }).click();
  await harmless(page, 'a change of the file');
  await step.getByRole('button', { name: 'Leave out' }).click();
  const added = { groups: [{ id: evil('gid'), name: evil('group'), match: ['path:' + evil('pattern')] }], rules: [{ id: evil('added'), kind: 'forbid', from: evil('gid'), to: evil('gid'), description: evil('why') }] };
  put('architecture.json', JSON.stringify({ ...rules, [evil('field')]: evil('value'), views: [{ ...rules.views[0], groups: [...rules.views[0].groups, ...added.groups], rules: [...rules.views[0].rules, ...added.rules] }] }));
  await step.getByRole('button', { name: 'Save' }).click();
  for (const what of ['group', 'added', 'field']) await expect(step, what).toContainText(evil(what));
  await harmless(page, 'the list of changes');
  await step.locator('.chg').filter({ hasText: evil('added') }).click();
  await expect(step).toContainText(evil('why'));
  await harmless(page, 'an added rule');
  await step.getByRole('button', { name: 'Take into my draft' }).click();
  await expect(step.getByRole('alert')).toContainText(evil('group'));
  await harmless(page, 'what has to come along');
  await step.getByRole('button', { name: 'Take both' }).click();
  await expect(page.locator('#draftText')).toContainText(evil('added'));
  await harmless(page, 'a taken change');
});

test('QR-007: markup in names runs nothing and shows as text on the way to the first architecture', async ({ page }, info) => {
  const module = evil('module');
  const put = (name, text) => { const f = info.outputPath('fixture', name); fs.mkdirSync(path.dirname(f), { recursive: true }); fs.writeFileSync(f, text); };
  put(`${module}/pom.xml`, '<project/>');
  put(`${module}/src/main/java/other/Other.java`, 'package other;\npublic class Other { com.example.app.Back back; }\n');
  put('src/main/java/com/example/app/Back.java', 'package com.example.app;\npublic class Back { other.Other other; }\n');
  const e = await edit(info), start = page.locator('#start'), next = page.locator('#pbody .next');
  // No Java package can have such a name, so the page gets it in the violations past the scanner.
  const broken = '<img src=x onerror=window.pwned=1>';
  await page.route(e.url, async r => { const answer = await r.fetch(); await r.fulfill({ response: answer, body: (await answer.text()).replace('"what":["', () => `"what":["cycle ${broken.replace(/</g, '\\u003c')}, b","`) }); });
  await page.goto(e.url);
  await expect(start).toContainText(`violations today: ${broken} and b depend on each other`);
  await expect(start.locator('.boxed p').first()).toContainText(module);   // the groups
  await harmless(page, 'the choice');
  await start.getByRole('button', { name: 'Start with a draft' }).click();
  await expect(next.locator('li').first()).toContainText(module);
  await expect(next.locator('li').nth(1)).toContainText(module);
  await harmless(page, 'the next steps');
  await next.getByRole('button', { name: 'Rename' }).click();
  await page.keyboard.type(evil('renamed'));
  await page.keyboard.press('Enter');
  await expect(next.getByRole('button', { name: `Rename ${evil('renamed')}` })).toBeVisible();
  await harmless(page, 'a group with a new name');
});

test('QR-007: markup in names runs nothing and shows as text in what a step did, a new group and a wrong line', async ({ page }, info) => {
  const dir = info.outputPath('fixture'), from = `src/main/java/com/example/domain/${evil('from')}.java`, to = `src/main/java/com/example/service/${evil('to')}.java`;
  const put = (name, text) => { const f = path.join(dir, name); fs.mkdirSync(path.dirname(f), { recursive: true }); fs.writeFileSync(f, text); };
  put(from, 'package com.example.domain;\nclass From { com.example.service.To to; }\n');
  put(to, 'package com.example.service;\npublic class To { }\n');
  put('architecture.json', JSON.stringify({ version: 1, current: 'v', views: [{ id: 'v', name: evil('view'), groups: [{ id: 'd', name: evil('group') }, { id: 's', name: evil('other group') }],
    assign: { 'P:fixture:com.example.service': 's', 'F:fixture:src/main/java/com/example/domain/Order.java': 's' },
    rules: [{ id: evil('rule'), kind: 'forbid', from: 'd', to: 's' }] }] }));
  const e = await edit(info), body = page.locator('#pbody');
  await page.goto(e.url);
  await row(page, evil('group')).locator('.nm').click();
  await expect(body.locator('.freecode')).toContainText(from);
  await harmless(page, 'the code in no group');
  await body.getByRole('button', { name: `Add ${from}`, exact: true }).click();
  for (const what of ['rule', 'group', 'other group', 'from', 'to']) await expect(body.locator('.effect'), what).toContainText(evil(what));
  await harmless(page, 'what the step did');
  await body.locator('textarea').fill('pth:' + evil('pattern'));
  await body.locator('h2').click();
  await expect(page.locator('#patNote')).toContainText(`Did you mean path:${evil('pattern')}?`);
  await harmless(page, 'a wrong line');
  await page.locator('#draft').getByRole('button', { name: 'Save' }).click();
  await expect(page.locator('#draftProblem')).toContainText(`of ${evil('group')} (pth:${evil('pattern')})`);
  await harmless(page, 'what a save left out');
});
