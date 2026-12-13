import assert from 'node:assert/strict';
import childProcess from 'node:child_process';
import { mkdir, mkdtemp, realpath, rm, symlink, writeFile } from 'node:fs/promises';
import { syncBuiltinESMExports } from 'node:module';
import { tmpdir } from 'node:os';
import { join, sep } from 'node:path';
import { test, type TestContext } from 'node:test';
import { promisify } from 'node:util';
import { inspectPackageNative } from '../examples/package-client-observation.ts';
import type { Options } from '../examples/native-client-observation.ts';

const plugin = 'uap-commands-fixture';
interface Inventory {
  entries: { name: string; status: string; version: string; source: string; path: string }[];
  inspect: {
    grokVersion: string; cwd: string;
    plugins: { name: string; enabled: boolean; scope: string; path: string }[];
    skills: { name: string; source: { type: string; plugin_name: string; path: string } }[];
  };
}
async function guide(base: string): Promise<string> {
  const path = join(base, 'skills', 'fixture-guide', 'SKILL.md');
  await mkdir(join(base, 'skills', 'fixture-guide'), { recursive: true });
  await writeFile(path, '---\nname: fixture-guide\n---\nOwned native observation fixture.\n');
  return path;
}
async function fixture(t: TestContext) {
  const temporary = await mkdtemp(join(tmpdir(), 'uap-package-observation-'));
  t.after(() => rm(temporary, { recursive: true, force: true }));
  const root = join(temporary, 'owned');
  const base = join(root, 'home', '.grok', 'plugins', plugin);
  const path = await guide(base);
  const project = join(root, 'project'); await mkdir(project);
  const inventory: Inventory = {
    entries: [{ name: plugin, status: 'installed', version: '1.0.0', source: base, path: base }],
    inspect: { grokVersion: '1.0.67', cwd: project,
      plugins: [{ name: plugin, enabled: true, scope: 'user', path: base }],
      skills: [{ name: 'fixture-guide', source: { type: 'plugin', plugin_name: plugin, path } }] },
  };
  const options: Options = { client: 'grok', executable: join(temporary, 'not-a-native-executable'),
    root, nativeRoot: join(root, 'home', '.grok'), project, env: {}, managedArtifact: base };
  return { temporary, root, base, path, inventory, options };
}
type Fixture = Awaited<ReturnType<typeof fixture>>;

// Only the transport is mocked. Admission and both realpath containment checks
// run against real files and links; this is never genuine native-client proof.
async function observe(f: Fixture) {
  const descriptor = Object.getOwnPropertyDescriptor(childProcess, 'execFile'); assert.ok(descriptor);
  const replacement = () => { throw new Error('Expected the observation promisify transport'); };
  Object.defineProperty(replacement, promisify.custom, { value: async (executable: string, args: string[]) => {
    assert.equal(executable, f.options.executable);
    if (args.join(' ') === 'plugin list --json') return { stdout: JSON.stringify(f.inventory.entries), stderr: '' };
    assert.deepEqual(args, ['inspect', '--json']);
    return { stdout: JSON.stringify(f.inventory.inspect), stderr: '' };
  } });
  Object.defineProperty(childProcess, 'execFile', { ...descriptor, value: replacement });
  syncBuiltinESMExports();
  try { return await inspectPackageNative(f.options); }
  finally { Object.defineProperty(childProcess, 'execFile', descriptor); syncBuiltinESMExports(); }
}

test('Grok package observation accepts the exact native Skill path', async (t) => {
  const f = await fixture(t);
  assert.deepEqual([...(await observe(f)).skills], [['fixture-guide', f.path]]);
});
test('Grok package observation accepts redundant dot segments without rewriting native evidence', async (t) => {
  const f = await fixture(t);
  const reported = f.base + sep + '.' + sep + 'skills' + sep + 'fixture-guide' + sep + 'SKILL.md';
  f.inventory.inspect.skills[0]!.source.path = reported;
  const observed = await observe(f);
  assert.equal(observed.skills.get('fixture-guide'), reported);
  assert.equal(await realpath(reported), await realpath(f.path));
});
for (const delimiter of ['/', '\\']) {
  test('Grok package observation rejects raw parent traversal with separator ' + delimiter, async (t) => {
    const f = await fixture(t); await mkdir(join(f.base, 'skills', 'spare'));
    f.inventory.inspect.skills[0]!.source.path = f.base + delimiter + 'skills' + delimiter + 'spare' + delimiter + '..' + delimiter + 'fixture-guide' + delimiter + 'SKILL.md';
    await assert.rejects(observe(f), /Native Skill path contains parent traversal/);
  });
}
test('Grok package observation rejects a relative native Skill path', async (t) => {
  const f = await fixture(t); f.inventory.inspect.skills[0]!.source.path = 'skills/fixture-guide/SKILL.md';
  await assert.rejects(observe(f), /Native Skill path is not absolute/);
});
test('Grok package observation rejects another package under the same disposable root', async (t) => {
  const f = await fixture(t);
  f.inventory.inspect.skills[0]!.source.path = await guide(f.base + '-sibling');
  await assert.rejects(observe(f), /Unexpected native Skill path/);
});
test('Grok package observation rejects a native plugin outside the owned root', async (t) => {
  const f = await fixture(t); const foreign = join(f.temporary, 'foreign');
  const path = await guide(foreign);
  f.inventory.entries[0]!.path = foreign; f.inventory.inspect.plugins[0]!.path = foreign;
  f.inventory.inspect.skills[0]!.source.path = path;
  await assert.rejects(observe(f), /Native path escapes disposable root/);
});
test('Grok package observation rejects a Skill link into a sibling plugin', async (t) => {
  const f = await fixture(t); const sibling = join(f.root, 'sibling');
  await guide(sibling); await rm(join(f.base, 'skills', 'fixture-guide'), { recursive: true });
  await symlink(join(sibling, 'skills', 'fixture-guide'), join(f.base, 'skills', 'fixture-guide'), process.platform === 'win32' ? 'junction' : 'dir');
  await assert.rejects(observe(f), /Native path escapes disposable root/);
});
test('Grok package observation rejects a plugin link outside the owned root', async (t) => {
  const f = await fixture(t); const foreign = join(f.temporary, 'foreign');
  await guide(foreign); await rm(f.base, { recursive: true });
  await symlink(foreign, f.base, process.platform === 'win32' ? 'junction' : 'dir');
  await assert.rejects(observe(f), /Native path escapes disposable root/);
});
test('Grok package observation still rejects duplicate native Skills', async (t) => {
  const f = await fixture(t); f.inventory.inspect.skills.push(structuredClone(f.inventory.inspect.skills[0]!));
  await assert.rejects(observe(f), /Duplicate native package Skill/);
});
test('Grok package observation still rejects duplicate native plugins', async (t) => {
  const f = await fixture(t); f.inventory.entries.push(structuredClone(f.inventory.entries[0]!));
  await assert.rejects(observe(f), /Duplicate Grok fixture/);
});
test('Grok package observation still rejects a disabled native plugin', async (t) => {
  const f = await fixture(t); f.inventory.inspect.plugins[0]!.enabled = false;
  await assert.rejects(observe(f), { code: 'ERR_ASSERTION', actual: false, expected: true });
});
test('Grok package observation still rejects a noninstalled native plugin', async (t) => {
  const f = await fixture(t); f.inventory.entries[0]!.status = 'disabled';
  await assert.rejects(observe(f), { code: 'ERR_ASSERTION', actual: 'disabled', expected: 'installed' });
});
for (const version of ['1.0.70', '2.0.13']) {
  test('Grok package observation keeps native version 1.0.67 pinned against ' + version, async (t) => {
    const f = await fixture(t); f.inventory.inspect.grokVersion = version;
    await assert.rejects(observe(f), { code: 'ERR_ASSERTION', actual: version, expected: '1.0.67' });
  });
}
test('Grok package observation still rejects another plugin version', async (t) => {
  const f = await fixture(t); f.inventory.entries[0]!.version = '1.0.1';
  await assert.rejects(observe(f), { code: 'ERR_ASSERTION', actual: '1.0.1', expected: '1.0.0' });
});
test('Grok package observation still requires the native User scope', async (t) => {
  const f = await fixture(t); f.inventory.inspect.plugins[0]!.scope = 'project';
  await assert.rejects(observe(f), { code: 'ERR_ASSERTION', actual: 'project', expected: 'user' });
});
test('Grok package observation still rejects plugin and Skill inventory disagreement', async (t) => {
  const f = await fixture(t); f.inventory.inspect.skills = [];
  await assert.rejects(observe(f), { code: 'ERR_ASSERTION', actual: true, expected: false });
});
