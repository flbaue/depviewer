// What the scenarios share that go through a list of changes (changes.spec.js, save.spec.js).
const { expect } = require('@playwright/test');
const axe = require('axe-core');
const { execFileSync } = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { edit, root } = require('./editing');
const { RULES } = require('./drafts');

const panel = page => page.locator('#pbody');
const heading = page => panel(page).locator('h2').first();
const act = (page, name) => panel(page).getByRole('button', { name, exact: true });
const shows = (page, list) => expect(panel(page).locator('.chg')).toHaveText(list, { useInnerText: false });
const entry = (page, name) => panel(page).locator('.chg').filter({ hasText: name });

const outside = [];   // folders that are in no repository
const endProjects = () => { for (const d of outside.splice(0)) fs.rmSync(d, { recursive: true, force: true }); };
const git = (dir, ...args) => execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.com', '-c', 'commit.gpgsign=false', ...args], { cwd: dir, stdio: 'pipe' }).toString().trim();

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

// The page fits and axe-core finds nothing, in light and dark, also on a phone. There the controls are large enough.
async function fits(page) {
  await page.evaluate(axe.source);
  for (const colorScheme of ['light', 'dark']) for (const width of [1400, 320]) {
    await page.emulateMedia({ colorScheme });
    await page.setViewportSize({ width, height: 800 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    if (width === 320) {
      for (const b of await page.locator('#pbody button:visible, #draft button:visible').all()) expect((await b.boundingBox()).height, await b.textContent()).toBeGreaterThanOrEqual(44);
      await expect(page.locator('#draft button:visible')).toHaveText(['Save', 'Undo']);
      await expect(page.locator('#tree')).toBeHidden();
    }
    const found = await page.evaluate(() => window.axe.run(document, { resultTypes: ['violations'], runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'] }).then(r => r.violations.map(v => v.id)));
    expect(found, `${colorScheme} at ${width}`).toEqual([]);
  }
  await page.setViewportSize({ width: 1400, height: 800 });
}

module.exports = { git, project, endProjects, changes, panel, heading, act, shows, entry, fits };
