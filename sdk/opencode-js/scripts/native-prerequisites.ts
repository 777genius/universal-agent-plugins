/** Prepare V1's real dependency graph without mixing it into the V2 tools. */
import assert from 'node:assert/strict';
import { mkdtemp, readFile } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { isAbsolute, join, resolve } from 'node:path';

const suppliedRoot = process.argv[2];
assert(suppliedRoot && isAbsolute(suppliedRoot) && suppliedRoot.includes('TEST-'),
 'An explicit absolute TEST scratch directory is required');
const root = resolve(suppliedRoot);
const requireTools = createRequire(join(root, 'tools/package.json'));
// OpenCode V1 1.19.3 uses this resolver. Newer npm releases can skip optional
// peer metadata that the native host still resolves before loading a plugin.
assert.equal(requireTools('@npmcli/arborist/package.json').version, '9.4.0');
const { Arborist } = requireTools('@npmcli/arborist');
const prefix = await mkdtemp(join(root, 'v1-prerequisites-'));
const cache = join(root, 'cache/_cacache');
await new Arborist({
 path: prefix, cache, registry: 'https://registry.npmjs.org/',
 binLinks: true, progress: false, savePrefix: '', ignoreScripts: true,
 audit: false, fund: false, legacyPeerDeps: false,
}).reify({ add: ['@opencode-ai/plugin@1.19.3'], save: true, saveType: 'prod' });
const installed = JSON.parse(await readFile(
 join(prefix, 'node_modules/@opencode-ai/plugin/package.json'), 'utf8'));
assert.equal(installed.name, '@opencode-ai/plugin');
assert.equal(installed.version, '1.19.3');
console.log(JSON.stringify({
 phase: 'native-prerequisites-prepared', resolverVersion: '9.4.0',
 package: '@opencode-ai/plugin', version: installed.version, prefix, cache,
}));
