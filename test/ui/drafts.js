// What the scenarios of the draft of edit mode share (draft.spec.js, draft-answers.spec.js).
const fs = require('fs');
const { row, tree } = require('./helpers');
const { edit } = require('./editing');

const RULES = 'test/fixture-architecture.json', VIEWS = 'test/fixture-views.json', NOTIFY = 'com.example.notify', IN_NOTIFY = 'notify';

async function open(page, info, options = { rules: RULES }, query = '') {
  const e = await edit(info, options);
  await page.goto(e.url + query);
  return e;
}
// An architecture file without views. Edit mode then shows the guide.
function emptyViews(info) {
  const file = info.outputPath('empty.json');
  fs.writeFileSync(file, '{"version": 1, "views": []}');
  return { rules: file };
}
const button = (page, name) => page.locator('#draft').getByRole('button', { name, exact: true });
const text = page => page.locator('#draftText');
const problem = page => page.locator('#draftProblem');
const strip = page => page.locator('#strip');
const field = page => page.locator('#pbody textarea');
const select = (page, name) => row(page, name).locator('.nm').click();
const groups = page => page.locator('.row.grp .nm').allTextContents();
const places = page => page.locator('#pbody li[data-place]').allTextContents();
const views = page => page.locator('#viewSel option').allTextContents();
// The group a row stands in, by the nearest group row above it that is less deep. A package can be named with or
// without the packages above it.
const groupOf = (page, name) => tree(page).then(async l => {
  const grps = new Set(await groups(page));
  let at = l.findIndex(x => ('.' + x.replace(/@\d+$/, '')).endsWith('.' + name));
  for (let depth = at < 0 ? 0 : +l[at].split('@')[1]; at >= 0; at--) {
    const [n, d] = [l[at].replace(/@\d+$/, ''), +l[at].split('@')[1]];
    if (d < depth) { depth = d; if (grps.has(n) || n === 'Not in a group') return n; }
  }
  return null;
});
async function menu(page, name) {
  await page.locator('#viewMenu summary').click();
  await page.getByRole('button', { name }).click();
}
async function exported(page) {
  const [download] = await Promise.all([page.waitForEvent('download'), menu(page, 'Export views…')]);
  return JSON.parse(fs.readFileSync(await download.path(), 'utf8'));
}
// Answers a prompt, a confirm or a message, and returns its text.
const answer = (page, value) => new Promise(done => page.once('dialog', async d => { const m = d.message(); await (value === false ? d.dismiss() : d.accept(value)); done(m); }));

module.exports = { RULES, VIEWS, emptyViews, NOTIFY, IN_NOTIFY, open, button, text, problem, strip, field, select, groups, places, views, groupOf, menu, exported, answer };
