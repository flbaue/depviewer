// FR-133: a plain tree with captioned arcs. build/fixture.html: test/fixture with the "Layers" view.
// build/fixture-long.html: a copy with a file name of 77 characters and a method signature of 90
// (test/gen_long_names.py). build/fixture-flutter.html: a project with two modules.
const { test, expect } = require('@playwright/test');
const { page_, row, openPhysical, arcList, tree, iconText } = require('./helpers');

const names = async page => (await tree(page)).map(n => n.split('@')[0]);
const pins = page => page.locator('#pins .pin .nm').allTextContents();
// Scrolls the tree so that the row `name` is `above` rows below the upper edge.
const scrollTo = (page, name, above = 0) => row(page, name).evaluate((e, above) => {
  document.querySelector('#view').scrollTop = (e.dataset.r - above) * 24;
}, above);

test('FR-133: no group contains the row of the only module, and code without a group stands under a row', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  const all = await tree(page);
  const start = all.indexOf('Not in a group@0');
  expect(start).toBeGreaterThan(0);
  expect(all.slice(0, start).map(n => n.split('@')[0])).not.toContain('fixture');
  expect(all.filter(n => n.startsWith('fixture@'))).toEqual(['fixture@1']);
  expect(all[start + 1]).toBe('fixture@1');
  expect(all[start + 2]).toBe('com.example.notify@2');
  expect(all.filter(n => n.endsWith('@0')).map(n => n.split('@')[0]).slice(-2)).toEqual(['Not in a group', 'External']);

  await page.click('#showMenu > summary');
  await page.check('#optOnly');
  expect(await names(page)).not.toContain('Not in a group');
  await page.uncheck('#optOnly');
  await page.selectOption('#viewSel', '');
  expect(await names(page)).not.toContain('Not in a group');
  expect((await tree(page))[0]).toBe('fixture@0');
});

test('FR-133: assigning the only module moves all its code into the group', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await row(page, 'fixture').locator('.nm').click();
  await page.locator('#pbody select[data-assign]').selectOption({ label: 'Infrastructure' });
  expect(await names(page)).not.toContain('Not in a group');
  expect(await names(page)).not.toContain('fixture');
  await expect(page.locator('#pbody h2')).toHaveText('Infrastructure'); // it stands for the selected module
  await expect(page.locator('#pbody .item', { hasText: 'fixture' })).toHaveCount(1);
  await page.locator('#pbody .item .ref', { hasText: 'fixture' }).click(); // its row is the group's
  await expect(page.locator('#pbody h2')).toHaveText('Infrastructure');
  // Also when a file taken out of the group brings the module's row back under "Not in a group".
  await page.click('#levels button[data-v="2"]');
  await row(page, 'Channel.kt').locator('.nm').click();
  await page.locator('#pbody select[data-assign]').selectOption('');
  await expect(row(page, 'fixture')).toHaveCount(1);
  await row(page, 'Infrastructure').locator('.nm').click();
  await page.locator('#pbody .item .ref', { hasText: 'fixture' }).click();
  await expect(page.locator('#pbody h2')).toHaveText('Infrastructure');
  await page.locator('#pbody .item', { hasText: 'fixture' }).locator('.x').click();
  expect(await names(page)).toContain('Not in a group');
});

test('FR-133: modules without a group form no cycle through the row "Not in a group"', async ({ page }) => {
  // left → grouped → right: no cycle, although left and right stand under the same row.
  const model = { title: 'three', nodes: ['left', 'mid', 'right'].flatMap((m, i) => [
    { n: m, k: 'module' }, { n: m, k: 'package', p: i * 3, q: m }, { n: m + '.go', k: 'file', p: i * 3 + 1, path: m + '.go' }]),
  edgeKinds: ['uses'], edges: [[2, 5, 0, 1, [1]], [5, 8, 0, 1, [1]]] };
  const views = { views: [{ id: 'v', name: 'V', groups: [{ id: 'g', name: 'Grouped', color: '#3366cc' }], assign: { 'R:mid': 'g' } }] };
  const json = (name, data) => ({ name, mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(data)) });
  await page.goto(page_('fixture-bare.html'));
  await page.setInputFiles('#file', json('m.json', model));
  await page.setInputFiles('#viewFile', json('v.json', views));
  await expect(page.locator('#viewSel')).toHaveValue('v');
  await expect(row(page, 'Not in a group')).toHaveCount(1);
  await expect(page.locator('#stats')).toContainText('no cycles');
  await row(page, 'Not in a group').locator('.tog').click();
  expect((await arcList(page)).map(a => a.cls).sort()).toEqual(['down', 'up']);
  await expect(page.locator('#rows .row.cyc')).toHaveCount(0);
  // With several modules a group keeps their rows.
  expect(await names(page)).toContain('mid');
});

test('FR-133: icons differ by shape, files show their language and members have none', async ({ page }) => {
  await page.goto(page_('fixture.html') + '?level=4');
  expect(await iconText(page, 'Order.java')).toBe('J');
  expect(await iconText(page, 'Channel.kt')).toBe('K');
  const kinds = await page.evaluate(() => [...document.querySelectorAll('#rows .row')].map(r => {
    const i = r.querySelector('.ic'), css = i && getComputedStyle(i);
    return { kind: r.querySelector('.sr').textContent.split(', ')[1], icon: !!i, round: !!i && css.borderRadius === '50%', shape: i && css.clipPath };
  }));
  const of = k => kinds.filter(x => x.kind === k);
  for (const k of ['Method', 'Field', 'Constructor', 'Enum constant']) {
    expect(of(k).length, k).toBeGreaterThan(0);
    expect(of(k).filter(x => x.icon), k).toEqual([]);
  }
  expect(of('Class').every(x => x.round)).toBe(true);
  expect(of('Source file').some(x => x.round) || of('Package').some(x => x.round)).toBe(false);
  expect(of('Package')[0].shape).toContain('polygon');
  expect(of('Source file')[0].shape).toContain('polygon');
  expect(of('Source file')[0].shape).not.toBe(of('Package')[0].shape);
  await row(page, 'total()').locator('.nm').click();
  await expect(page.locator('#pbody h2 .ic')).toHaveCount(0);
});

test('FR-133: rails show the group and its nesting, only group rows are tinted and dotted lines lead to the anchors', async ({ page }) => {
  await page.goto(page_('fixture.html'));
  await expect(page.locator('#caps')).toBeVisible();
  const look = name => page.evaluate(name => {
    const e = [...document.querySelectorAll('#rows .row')].find(r => r.querySelector('.nm').textContent === name);
    return { bg: getComputedStyle(e).backgroundColor,
      rails: [...e.querySelectorAll('.rail')].map(r => [r.getBoundingClientRect().left - e.getBoundingClientRect().left, getComputedStyle(r).backgroundColor]) };
  }, name);
  const core = 'rgb(87, 117, 144)', domain = 'rgb(142, 92, 217)', none = 'rgba(0, 0, 0, 0)';
  const order = await look('Order.java'), coreRow = await look('Core'), domainRow = await look('Domain');
  expect(order.rails.map(r => r[1])).toEqual([core, domain]);
  expect(order.rails[1][0]).toBeGreaterThan(order.rails[0][0]);
  expect(order.bg).toBe(none);
  expect(coreRow.rails.map(r => r[1])).toEqual([core]);
  expect(coreRow.bg).not.toBe(none);
  expect(domainRow.bg).not.toBe(coreRow.bg);
  const free = await look('Channel.kt');
  expect(free).toEqual({ bg: none, rails: [] });
  // The dotted line ends at the anchor column.
  const gap = await page.evaluate(() => {
    const r = [...document.querySelectorAll('#rows .row')].find(x => x.querySelector('.nm').textContent === 'Order.java');
    const l = r.querySelector('.lead'), b = l.getBoundingClientRect(), c = document.querySelector(`#arcs .anc[data-r="${r.dataset.r}"]`).getBoundingClientRect();
    return { style: getComputedStyle(l).borderBottomStyle, start: b.left - r.querySelector('.nm').getBoundingClientRect().right, end: c.left - b.right };
  });
  expect(gap.style).toBe('dotted');
  expect(gap.start).toBeGreaterThanOrEqual(0);
  expect(gap.start).toBeLessThan(12);
  expect(Math.abs(gap.end)).toBeLessThan(6);
});

test('FR-133: downward arcs are grey on the left, upward ones blue on the right, and captions replace the legend', async ({ page }) => {
  await openPhysical(page, 'fixture.html', '?level=2');
  const caps = page.locator('#caps');
  await expect(caps).toContainText('Grey, left: downward');
  await expect(caps).toContainText('Blue, right: upward');
  await expect(caps).toContainText('Red, right: closes a cycle');
  await expect(caps).not.toContainText('breaks a rule');
  await expect(page.locator('.legend')).toHaveCount(0);
  const down = await page.locator('#arcs path.arc.down').first().evaluate(e => getComputedStyle(e).stroke.match(/\d+/g).map(Number));
  expect(Math.max(...down) - Math.min(...down), 'grey').toBeLessThan(40);
  const boxes = await page.evaluate(() => {
    const ax = document.querySelector('#arcs .anc').getBoundingClientRect(), of = c => document.querySelector(c).getBoundingClientRect();
    return { ax: ax.left + ax.width / 2, down: of('#caps .down').right, up: of('#caps .up').left, caps: of('#caps').bottom, view: of('#view').top };
  });
  expect(boxes.down).toBeLessThanOrEqual(boxes.ax);
  expect(boxes.up).toBeGreaterThanOrEqual(boxes.ax);
  expect(boxes.caps).toBeLessThanOrEqual(boxes.view + 1);
  await page.click('#showMenu > summary');
  await page.check('#optNest');
  await expect(caps).toContainText('Dashed: own parent');
  await page.goto(page_('fixture-forbid.html'));
  await page.selectOption('#viewSel', 'layers');
  await expect(caps).toContainText('Red: broken rule'); // since FR-140 red means a broken rule there
});

test('FR-133: the innermost group and the file of the topmost row stay visible while scrolling', async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 500 });
  await page.goto(page_('fixture.html') + '?level=4');
  expect(await pins(page)).toEqual([]);
  await scrollTo(page, 'total()', 2);
  await expect.poll(() => pins(page)).toEqual(['Domain', 'Order.java']);
  const at = await page.evaluate(() => {
    const top = document.querySelector('#view').getBoundingClientRect().top;
    const total = [...document.querySelectorAll('#rows .row')].find(r => r.querySelector('.nm').textContent === 'total()');
    return [...document.querySelectorAll('#pins .pin'), total].map(e => Math.round(e.getBoundingClientRect().top - top));
  });
  expect(at).toEqual([0, 24, 48]);
  // Skipped by a screen reader and the Tab key.
  await expect(page.locator('#pins')).toHaveAttribute('aria-hidden', 'true');
  await expect(page.locator('#pins').locator('button, a, input, [tabindex]')).toHaveCount(0);
  // A click scrolls to the row.
  await page.locator('#pins .pin', { hasText: 'Order.java' }).click();
  await expect(row(page, 'Order.java')).toBeInViewport({ ratio: 1 });
  await expect.poll(() => pins(page)).toEqual(['Domain']);
  await page.locator('#pins .pin', { hasText: 'Domain' }).click();
  await expect.poll(() => pins(page)).toEqual([]);
  await expect(row(page, 'Domain')).toBeInViewport({ ratio: 1 });
});

test('FR-133: the rows at the top never cover the row with the keyboard focus', async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 420 });
  await page.goto(page_('fixture.html') + '?level=4');
  await page.locator('#rows').focus();
  const total = +await page.evaluate(() => document.body.dataset.rows);
  const covered = () => page.evaluate(() => {
    const e = document.querySelector('#rows .row.act').getBoundingClientRect(), v = document.querySelector('#view').getBoundingClientRect();
    const low = Math.max(v.top, ...[...document.querySelectorAll('#pins .pin')].map(p => p.getBoundingClientRect().bottom));
    return e.top < low - 1 || e.bottom > v.bottom + 1;
  });
  await page.keyboard.press('End');
  let pinned = 0;
  for (let i = 0; i < total; i++) {
    expect(await covered(), await page.locator('#rows .row.act .nm').textContent()).toBe(false);
    pinned += (await pins(page)).length;
    await page.keyboard.press('ArrowUp');
  }
  expect(pinned).toBeGreaterThan(10);
  // Nor when the wheel scrolls the active row to the edge.
  await scrollTo(page, 'total()', 2);
  await page.locator('#rows .row', { has: page.locator('.nm', { hasText: /^total\(\)$/ }) }).locator('.nm').click();
  for (const by of [6, 12, 12, 12, 12]) {
    await page.evaluate(d => { document.querySelector('#view').scrollTop += d; }, by);
    await page.waitForTimeout(50);
    const over = await page.evaluate(() => {
      const a = document.querySelector('#rows .row.act').getBoundingClientRect(), top = document.querySelector('#view').getBoundingClientRect().top;
      return a.bottom > top + 1 && [...document.querySelectorAll('#pins .pin')].some(p => { const b = p.getBoundingClientRect(); return b.bottom > a.top + 1 && b.top < a.bottom - 1; });
    });
    expect(over).toBe(false);
  }
});

const long = /^Order(ReconciliationAndSettlement){2}ServiceImplX*\.java$/;
for (const width of [1440, 1200, 1024, 700, 390, 320]) {
  for (const level of [2, 4]) {
    test(`FR-133: with long names the tree does not scroll sideways at ${width} pixels and depth ${level}`, async ({ page }) => {
      await page.setViewportSize({ width, height: 3000 }); // every row is in the page
      await page.goto(page_('fixture-long.html') + '?level=' + level);
      for (const v of ['layers', '']) {
        await page.selectOption('#viewSel', v);
        await page.waitForTimeout(100);
        const m = await page.evaluate(() => {
          const v = document.querySelector('#view'), left = v.getBoundingClientRect().left;
          return { over: v.scrollWidth - v.clientWidth, width: v.clientWidth, labels: +document.body.dataset.labels,
            right: Math.max(...[...document.querySelectorAll('#rows .nm')].map(e => e.getBoundingClientRect().right - left)),
            narrowest: Math.min(...[...document.querySelectorAll('#rows .nm')].map(e => e.getBoundingClientRect().width)),
            cut: [...document.querySelectorAll('#rows .nm')].filter(e => e.scrollWidth > e.clientWidth + 1).map(e => e.textContent),
            anchor: document.querySelector('#arcs .anc').getBoundingClientRect().right - left };
        });
        expect(m.over).toBeLessThanOrEqual(0);
        expect(m.right).toBeLessThanOrEqual(m.labels);
        if (width >= 700) expect(m.right).toBeLessThanOrEqual(m.width * 0.45);
        expect(m.cut, 'names cut off instead of shortened').toEqual([]);
        expect(m.narrowest).toBeGreaterThan(10);
        expect(m.anchor).toBeLessThan(m.width);
      }
      const shown = await names(page);
      expect(shown.some(n => /^Order.*….*\.java$/.test(n)), 'the file name loses its middle').toBe(true);
      if (level === 4) expect(shown.some(n => /\(…\)$/.test(n)), 'the signature is shortened').toBe(true);
    });
  }
}

test('FR-133: the full name shows on hover, on keyboard focus, in the details and to a screen reader', async ({ page }) => {
  await page.setViewportSize({ width: 1640, height: 1000 }); // wide enough for name(…)
  await page.goto(page_('fixture-long.html') + '?level=4');
  const file = page.locator('#rows .row', { has: page.locator('.nm', { hasText: /^Order.*….*\.java$/ }) }), full = page.locator('#full');
  await expect(full).toBeHidden();
  await file.locator('.nm').hover();
  await expect(full).toBeVisible();
  await expect(full).toHaveText(long);
  expect((await full.textContent()).length).toBe(77);
  await row(page, 'Order.java').locator('.nm').hover();
  await expect(full).toBeHidden();
  await expect(file).toHaveAccessibleName(/^OrderReconciliationAndSettlementReconciliationAndSettlementServiceImplX*\.java ?, Source file/);

  await page.mouse.move(1, 1);
  await page.locator('#find').focus();
  await page.keyboard.press('Tab');
  await expect(page.locator('#rows')).not.toBeFocused(); // the header comes first
  await page.keyboard.press('Tab');
  await expect(page.locator('#rows')).toBeFocused();
  for (let i = 0; i < 80 && !await file.evaluate(e => e.classList.contains('act')); i++) await page.keyboard.press('ArrowDown');
  await expect(full).toBeVisible();
  await expect(full).toHaveText(long);
  // The signature: name(…) in the tree, all of it on focus and in the details.
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('ArrowDown');
  await expect(page.locator('#rows .row.act .nm')).toHaveText(/^reconcileOutstandingOrdersAndSettleY*\(…\)$/);
  await expect(full).toHaveText(/^reconcileOutstandingOrdersAndSettleY*\(Order, PriceCalculator, String\)$/);
  expect((await full.textContent()).length).toBe(90);
  await page.keyboard.press('Enter');
  await expect(page.locator('#pbody h2')).toContainText('(Order, PriceCalculator, String)');
});

test('FR-133: the keyboard focus shows the full name while the mouse rests on the tree, and Esc hides it', async ({ page }) => {
  await page.goto(page_('fixture-long.html'));
  const full = page.locator('#full'), act = page.locator('#rows .row.act .nm');
  await row(page, 'Main.java').locator('.nm').click();
  for (let i = 0; i < 40 && !/….*\.java$/.test(await act.textContent()); i++) await page.keyboard.press('ArrowDown');
  await expect(full).toHaveText(long);
  await page.keyboard.press('Escape');
  await expect(full).toBeHidden();
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('ArrowUp');
  await expect(full).toHaveText(long);
  await row(page, 'Order.java').locator('.nm').hover(); // the mouse moved last
  await expect(full).toBeHidden();
  await act.hover();
  await expect(full).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(full).toBeHidden();
});

test('FR-133: a file dropped on the group that stays visible at the top is assigned to it', async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 420 });
  await page.goto(page_('fixture.html') + '?level=4');
  await scrollTo(page, 'total()', 2);
  await expect.poll(() => pins(page)).toEqual(['Domain', 'Order.java']);
  const file = page.locator('#rows .row', { has: page.locator('.nm', { hasText: /^OrderService\.java$/ }) });
  await page.evaluate(() => {
    const at = n => [...document.querySelectorAll('#rows .row')].find(r => r.querySelector('.nm').textContent === n), dt = new DataTransfer();
    const fire = (e, type) => e.dispatchEvent(new DragEvent(type, { dataTransfer: dt, bubbles: true, cancelable: true }));
    const src = at('OrderService.java'), pin = document.querySelector('#pins .pin.group');
    fire(src, 'dragstart'); fire(at('Service'), 'dragover'); fire(pin, 'dragover');
    window.marked = [...document.querySelectorAll('.drop')].map(e => e.className);
    fire(pin, 'drop');
  });
  expect(await page.evaluate(() => window.marked)).toEqual(['pin group drop']);
  await file.locator('.nm').click();
  await expect(page.locator('#pbody select[data-assign] option:checked')).toHaveText(/Domain/);
});

test('FR-133: in a narrow window the captions stand in one row and still name sides and colours', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 640 });
  await page.goto(page_('fixture.html'));
  for (const text of ['Grey left: down', 'Blue right: up', 'Cycle']) await expect(page.locator('#caps')).toContainText(text);
  expect((await page.locator('#caps').boundingBox()).height).toBeLessThan(30);
});

test('FR-133: the help is folded, stays as the user left it, and the guide has a button New group', async ({ page }) => {
  await page.goto(page_('fixture-bare.html'));
  const help = page.locator('#pbody details.fold');
  await expect(help).not.toHaveAttribute('open', '');
  await expect(page.locator('#pbody .guide')).toContainText('Grey arcs on the left point down, blue ones on the right point up');
  await help.locator('summary').click();
  await expect(help.getByText('How to use')).toBeVisible();
  await row(page, 'domain').locator('.nm').click();
  await page.keyboard.press('Escape');
  await expect(help).toHaveAttribute('open', '');
  await page.locator('#pbody .guide').getByRole('button', { name: 'New group' }).click();
  await expect(page.locator('.gname')).toBeFocused();
  await page.keyboard.press('Enter');
  await expect(row(page, 'Group 1')).toHaveCount(1);
  await expect(page.locator('#pbody .guide')).toHaveCount(0);
  // The code to drag onto the group stays in sight, as the guide says. A row the user closed stays closed.
  await expect(row(page, 'Main.java')).toHaveCount(1);
  await row(page, 'Not in a group').locator('.tog').click();
  await page.click('#addGroup');
  await page.keyboard.press('Enter');
  await expect(row(page, 'Main.java')).toHaveCount(0);
});
