// QR-014: compare the same saved model and rules across the CLI, MCP and rendered HTML.
const { test, expect } = require('@playwright/test');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const { tree, arcList, clickArc } = require('./helpers');

const root = path.resolve(__dirname, '../..');
const binary = path.join(process.env.DEPVIEWER_BUILD || path.join(root, 'build'), 'depviewer-go');
const model = path.join(__dirname, 'orders.json');
const rule = 'no-direct-storage';
const target = 'type:storage.Database';

function architecture(pattern) {
  const assign = { 'F:shop:orders/Orders.kt': 'app', 'F:shop:storage/Database.kt': 'store' };
  const infra = { id: 'infra', name: 'Infrastructure' };
  if (pattern) infra.match = ['type:orders.Repository'];
  else assign['T:shop:orders.Repository'] = 'infra';
  return { version: 1, current: 'layers', views: [{
    id: 'layers', name: 'Layers', assign,
    groups: [{ id: 'app', name: 'Application' }, infra, { id: 'store', name: 'Storage' }],
    rules: [{ id: rule, kind: 'forbid', from: 'app', to: 'store', severity: 'error' }],
  }] };
}

function run(args, status, input) {
  const result = spawnSync(binary, args, {
    cwd: root, env: { ...process.env, DEPVIEWER_HOME: root }, encoding: 'utf8', input, timeout: 10000,
  });
  if (result.error) throw result.error;
  expect(result.status, args.join(' ') + '\n' + result.stderr).toBe(status);
  return result.stdout;
}

function mcp(rules, sources) {
  const common = { rules, model };
  const calls = [
    { name: 'check', arguments: common },
    ...sources.map(from => ({ name: 'is_allowed', arguments: { ...common, from, to: target } })),
  ];
  const messages = [
    { id: 1, method: 'initialize', params: { protocolVersion: '2025-06-18', capabilities: {},
      clientInfo: { name: 'consistency', version: '1' } } },
    { method: 'notifications/initialized' },
    ...calls.map((params, i) => ({ id: i + 2, method: 'tools/call', params })),
  ];
  const input = messages.map(m => JSON.stringify({ jsonrpc: '2.0', ...m })).join('\n') + '\n';
  const replies = run(['mcp'], 0, input).trim().split('\n').map(line => JSON.parse(line));
  return calls.map((call, i) => {
    const reply = replies.find(r => r.id === i + 2);
    expect(reply, call.name).toHaveProperty('result.content');
    expect(reply.result.isError, JSON.stringify(reply)).toBeFalsy();
    return JSON.parse(reply.result.content[0].text);
  });
}

for (const pattern of [false, true]) {
  test.describe('QR-014: ' + (pattern ? 'type pattern' : 'manual type key'), () => {
    async function openView(page, info) {
      const rules = info.outputPath('architecture.json');
      const html = info.outputPath('orders.html');
      fs.writeFileSync(rules, JSON.stringify(architecture(pattern)));
      const options = ['--model', model, '--rules', rules, '--format', 'json'];
      const report = JSON.parse(run(['check', ...options, '--out', html], 1));
      expect(report.violations).toHaveLength(1);
      expect(report.violations[0]).toMatchObject({
        view: 'layers', rule, severity: 'error', exact: false,
        from: { q: 'orders.OrderService', group: 'app' }, to: { q: 'storage.Database', group: 'store' },
      });

      await page.route('http://localhost/orders.html?level=3', route => route.fulfill({ path: html }));
      await page.goto('http://localhost/orders.html?level=3');
      await expect(page.locator('#viewSel')).toHaveValue('layers');
      return { report, rules, options };
    }

    test('CI, MCP, permission queries and HTML violations agree', async ({ page }, info) => {
      const { report, rules, options } = await openView(page, info);
      const sources = ['type:orders.OrderService', 'type:orders.Repository'];
      const [check, ...answers] = mcp(rules, sources);
      expect(check.violations).toEqual(report.violations);
      for (const [i, from] of sources.entries()) {
        const answer = JSON.parse(run(['query', 'allowed', from, target, ...options], 0));
        expect(answer).toMatchObject(i === 0
          ? { allowed: false, rules: [{ view: 'layers', rule, groups: [{ from: 'app', to: 'store' }] }] }
          : { allowed: true, rules: [] });
        expect(answers[i]).toEqual(answer);
      }

      const arcs = await arcList(page);
      expect(arcs).toHaveLength(2);
      expect(arcs.filter(a => a.cls === 'viol')).toMatchObject([{ from: 'OrderService', to: 'Database' }]);
      await clickArc(page, 'Repository', 'Database');
      await expect(page.locator('#pbody .viol')).toHaveCount(0);
      await clickArc(page, 'OrderService', 'Database');
      await expect(page.locator('#pbody .viol')).toHaveText([rule + ' · error · by name']);
    });

    test('the viewer places each type in its resolved group', async ({ page }, info) => {
      await openView(page, info);
      // Read visible group headings in display order, independently of the embedded assignments.
      let group;
      const placements = {};
      for (const line of await tree(page)) {
        const [name, depth] = line.split('@');
        if (depth === '0') group = name;
        if (['Repository', 'OrderService', 'Database'].includes(name)) {
          expect(placements).not.toHaveProperty(name);
          placements[name] = group;
        }
      }
      expect(placements).toMatchObject({ OrderService: 'Application', Database: 'Storage' });
      // FR-132: remove this expected failure when the viewer supports independent type groups.
      // A missing row or any other unexpected group must still fail the suite.
      expect(['Application', 'Infrastructure']).toContain(placements.Repository);
      test.fail(true, 'FR-132: Repository currently inherits Application from Orders.kt');
      expect(placements.Repository).toBe('Infrastructure');
    });
  });
}
