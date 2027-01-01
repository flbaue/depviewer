// The JSON Schemas in schema/ (spec/wiki/functional-requirements/FR-086-validate-the-architecture-file-with-a-json-schema.md),
// checked with ajv, pinned in test/ui/package.json.
//
// Usage: node test/checks/schema.mjs <depviewer> <model.json> <work folder>
//   <work folder>/{check,query,changes}/*.json   reports, each valid against its schema
//   <work folder>/arch/*.json                                architecture files, each valid
// It also runs the cases of schema_cases.json through the schema and through `depviewer check`.
import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { join, resolve } from 'node:path';

const root = resolve(import.meta.dirname, '../..');
const Ajv = createRequire(join(root, 'test/ui/package.json'))('ajv');
const [depviewer, model, work] = process.argv.slice(2);
const read = f => JSON.parse(readFileSync(f, 'utf8'));
const schema = n => read(join(root, 'schema', n + '.schema.json'));
const failures = [];
const check = (ok, msg) => { if (!ok) failures.push(msg); };

// strict: a misspelled keyword is an error, not ignored.
const compile = s => new Ajv({ strict: true, allowUnionTypes: true, allErrors: true }).compile(s);
const errors = v => (v.errors || []).slice(0, 5).map(e => `${e.instancePath} ${e.message}`).join('; ');

// A copy that allows no field the schema does not name. The published schemas allow them, so only this
// copy finds a field that a report has and its schema lacks.
function closed(x) {
  if (Array.isArray(x)) return x.map(closed);
  if (!x || typeof x !== 'object') return x;
  const c = Object.fromEntries(Object.entries(x).map(([k, v]) => [k, closed(v)]));
  if (c.type === 'object' && c.properties && !('additionalProperties' in c)) c.additionalProperties = false;
  return c;
}

const files = d => readdirSync(join(work, d)).filter(f => f.endsWith('.json')).map(f => join(work, d, f));

function reports(kind) {
  const open = compile(schema(kind + '-report')), strict = compile(closed(schema(kind + '-report')));
  const found = files(kind);
  check(found.length > 0, `no ${kind} reports in ${work}`);
  for (const f of found) {
    const r = read(f);
    check(open(r), `${f}: ${errors(open)}`);
    check(strict(r), `${f}: a field the schema does not name: ${errors(strict)}`);
    check(open({ ...r, future: 1 }), `${f}: the schema rejects an unknown field`);
    check(!open({ ...r, format: 2 }), `${f}: the schema accepts format 2`);
    // Without any one of its fields a report is not valid.
    for (const k of Object.keys(r)) {
      const { [k]: _, ...rest } = r;
      check(!open(rest), `${f}: the schema accepts a report without ${k}`);
    }
  }
  return found.length;
}

// checkAccepts: whether depviewer check reads the file (exit 2: it does not).
function checkAccepts(file) {
  try {
    execFileSync(depviewer, ['check', '--rules', file, '--model', model], { stdio: 'pipe' });
  } catch (e) {
    if (e.status !== 1 && e.status !== 2) throw e;
    return e.status !== 2;
  }
  return true;
}

const inView = c => ({ views: [{ id: 'v', groups: [{ id: 'a' }, { id: 'b' }, ...('group' in c ? [c.group] : [])], rules: 'rule' in c ? [c.rule] : [] }] });

function architecture() {
  const valid = compile(schema('architecture'));
  for (const f of ['test/fixture-architecture.json', 'test/fixture-views.json'].map(f => join(root, f)).concat(files('arch')))
    check(valid(read(f)), `${f}: ${errors(valid)}`);
  const broken = read(join(root, 'test/fixture-architecture.json'));
  broken.views[0].rules[0].kind = 'sideways';
  check(!valid(broken), 'the fixture with an unknown rule kind is valid');
  const { cases } = read(join(root, 'test/checks/schema_cases.json'));
  const dir = join(work, 'cases');
  if (!existsSync(dir)) mkdirSync(dir);
  cases.forEach((c, i) => {
    const file = 'file' in c ? c.file : inView(c), path = join(dir, i + '.json');
    writeFileSync(path, JSON.stringify(file));
    check(valid(file) === c.valid, `case "${c.name}": the schema says ${!c.valid}, expected ${c.valid} ${errors(valid)}`);
    check(checkAccepts(path) === (c.check ?? c.valid), `case "${c.name}" (${path}): depviewer check does not ${c.check ?? c.valid ? 'accept' : 'reject'} it`);
  });
  return cases.length;
}

const n = architecture(), c = reports('check'), q = reports('query'), d = reports('changes');
if (failures.length) {
  for (const f of failures) console.error('FAIL: ' + f);
  process.exit(1);
}
console.log(`ok (${n} architecture files as cases, ${c} reports of check, ${q} of query, ${d} of changes)`);
