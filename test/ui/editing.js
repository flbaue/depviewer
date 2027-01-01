// Runs depviewer edit for the scenarios of edit mode.
const { spawn } = require('child_process');
const fs = require('fs');
const path = require('path');

const root = path.resolve(__dirname, '../..');
const build = process.env.DEPVIEWER_BUILD || path.join(root, 'build');
const running = [];

// Runs edit on a copy of the fixture. rules: its architecture.json, folder: its name, args: more options, cwd: where it starts,
// dir: the folder itself, before: what happens in the folder first.
// Resolves to { url, dir, end() }, end() is Ctrl+C.
async function edit(info, { rules, folder = 'fixture', args = [], cwd, before, dir = info.outputPath(folder) } = {}) {
  fs.cpSync(path.join(root, 'test/fixture'), dir, { recursive: true });
  if (rules) fs.copyFileSync(path.resolve(root, rules), path.join(dir, 'architecture.json'));
  if (before) before();
  const p = spawn(path.join(build, 'depviewer-go'), ['edit', '--no-browser', ...args, dir], { cwd, env: { DEPVIEWER_KOTLIN: path.join(build, 'tools/kotlinc-2.4.0/kotlinc'), ...process.env,
    DEPVIEWER_HOME: root, DEPVIEWER_JVM_EXTRACTOR: path.join(build, 'classes') } });
  running.push(p);
  const ended = new Promise(done => p.on('exit', done));
  let log = '';
  p.stderr.on('data', d => { log += d; });
  const url = await new Promise((done, failed) => {
    let out = '';
    p.stdout.on('data', d => { out += d; const m = /http:\/\/\S+/.exec(out); if (m) done(m[0]); });
    p.on('exit', code => failed(new Error(`edit exited ${code}: ${log}`)));
  });
  return { url, dir, end: () => { p.kill('SIGINT'); return ended; } };
}
// For test.afterEach: ends what a scenario left running.
const endAll = () => { for (const p of running.splice(0)) p.kill('SIGKILL'); };

module.exports = { edit, endAll, root, build };
