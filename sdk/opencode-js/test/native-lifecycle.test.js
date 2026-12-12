import test from 'node:test';
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { createServer } from 'node:http';
import { once } from 'node:events';
import {
 closeNativeFixture, listenNativeProvider, nativeDeadline, prepareNativeProject, retainNativeRequest, waitForNativeAPI, waitForNativeProject, withNativeCleanup,
} from '../scripts/native-lifecycle.ts';

const listeningProvider = async () => {
 const server = createServer();
 await listenNativeProvider(server);
 return server;
};

test('setup failure after the provider starts closes it before any native child exists', async () => {
 const provider = createServer();
 const original = new Error('plugin source could not be read');
 const evidence = [];
 await assert.rejects(withNativeCleanup(async () => {
  await listenNativeProvider(provider);
  assert.equal(provider.listening, true);
  throw original;
 }, () => closeNativeFixture(undefined, provider, []), async (row) => { evidence.push(row); }),
 (error) => error === original);
 assert.equal(provider.listening, false);
 assert.deepEqual(evidence, [{ phase: 'qualification-failed', error: original.message }]);
});

test('a real provider listen error is observed and its original setup cause survives cleanup', async () => {
 const occupied = await listeningProvider();
 const provider = createServer();
 try {
  await assert.rejects(withNativeCleanup(async () => {
   await listenNativeProvider(provider, occupied.address().port);
  }, () => closeNativeFixture(undefined, provider, []), async () => {}), { code: 'EADDRINUSE' });
  assert.equal(provider.listening, false);
  assert.equal(occupied.listening, true, 'cleanup must not touch the unrelated listener');
 } finally { occupied.closeAllConnections(); await new Promise((ok) => occupied.close(ok)); }
});

test('native cleanup kills its TERM-resistant owned server and closes the provider', { skip: process.platform === 'win32' }, async () => {
 const child = spawn(process.execPath, ['-e', `
  process.on('SIGTERM', () => {});
  console.log('ready'); setInterval(() => {}, 1000);
 `], { detached: true, stdio: ['ignore', 'pipe', 'pipe'] });
 const provider = await listeningProvider();
 try {
  await nativeDeadline(once(child.stdout, 'data'), 5000, 'test native server start');
  await closeNativeFixture(child, provider, [], 100);
  assert.equal(child.signalCode, 'SIGKILL');
  assert.equal(provider.listening, false);
  assert.throws(() => process.kill(-child.pid, 0), { code: 'ESRCH' });
 } finally {
  try { process.kill(-child.pid, 'SIGKILL'); } catch {}
  child.stdout.destroy(); child.stderr.destroy(); child.unref();
  provider.closeAllConnections(); provider.close();
 }
});

test('a stuck provider request cannot hide the original qualification failure', { skip: process.platform === 'win32' }, async () => {
 const child = spawn(process.execPath, ['-e', `console.log('ready'); setInterval(() => {}, 1000);`], {
  detached: true, stdio: ['ignore', 'pipe', 'pipe'],
 });
 const provider = await listeningProvider();
 const original = new Error('session request deadline');
 const evidence = [];
 try {
  await nativeDeadline(once(child.stdout, 'data'), 5000, 'test native server start');
  await assert.rejects(withNativeCleanup(
   async () => { throw original; },
   () => closeNativeFixture(child, provider, [new Promise(() => {})], 50),
   async (row) => { evidence.push(row); },
  ), (error) => {
   assert(error instanceof AggregateError);
   assert.equal(error.cause, original);
   assert.equal(error.errors.length, 2);
   assert.equal(error.errors[0], original);
   const cleanup = error.errors[1];
   assert(cleanup instanceof AggregateError);
   assert.equal(cleanup.errors.length, 1);
   assert.equal(cleanup.errors[0].message, 'native provider requests timed out');
   return true;
  });
  assert.deepEqual(evidence, [
   { phase: 'qualification-failed', error: original.message },
   { phase: 'cleanup-failed', error: 'native fixture cleanup failed', errors: [
    { depth: 0, message: 'native fixture cleanup failed' },
    { depth: 1, message: 'native provider requests timed out' },
   ], errorsTruncated: false },
  ]);
  assert.equal(provider.listening, false);
  assert.throws(() => process.kill(-child.pid, 0), { code: 'ESRCH' });
 } finally {
  try { process.kill(-child.pid, 'SIGKILL'); } catch {}
  child.stdout.destroy(); child.stderr.destroy(); child.unref();
  provider.closeAllConnections(); provider.close();
 }
});

test('a rejected real provider request is observed immediately and still fails cleanup admission', { skip: process.platform === 'win32' }, async () => {
 const requests = [], evidence = [];
 const providerError = new Error('provider rejected native request');
 const provider = createServer((req, res) => {
  const request = (async () => {
   for await (const _ of req) { /* Drain the real request before refusing it. */ }
   res.end('refused');
   throw providerError;
  })();
  retainNativeRequest(requests, request);
 });
 await new Promise((ok) => provider.listen(0, '127.0.0.1', ok));
 const child = spawn(process.execPath, ['-e', `console.log('ready'); setInterval(() => {}, 1000);`], {
  detached: true, stdio: ['ignore', 'pipe', 'pipe'],
 });
 const original = new Error('qualification response refused');
 try {
  await nativeDeadline(once(child.stdout, 'data'), 5000, 'test native server start');
  await assert.rejects(withNativeCleanup(async () => {
   const response = await fetch(`http://127.0.0.1:${provider.address().port}`, { method: 'POST', body: 'native request' });
   assert.equal(await response.text(), 'refused');
   await new Promise((ok) => setImmediate(ok));
   throw original;
  }, () => closeNativeFixture(child, provider, requests, 100), async (row) => { evidence.push(row); }),
  (error) => {
   assert(error instanceof AggregateError);
   assert.equal(error.cause, original);
   assert.equal(error.errors.length, 2);
   assert.equal(error.errors[0], original);
   const cleanup = error.errors[1];
   assert(cleanup instanceof AggregateError);
   assert.equal(cleanup.errors.length, 1);
   assert.equal(cleanup.errors[0], providerError);
   return true;
  });
  assert.equal(requests.length, 1);
  await assert.rejects(requests[0], (error) => error === providerError);
  assert.deepEqual(evidence, [
   { phase: 'qualification-failed', error: original.message },
   { phase: 'cleanup-failed', error: 'native fixture cleanup failed', errors: [
    { depth: 0, message: 'native fixture cleanup failed' },
    { depth: 1, message: providerError.message },
   ], errorsTruncated: false },
  ]);
 } finally {
  try { process.kill(-child.pid, 'SIGKILL'); } catch {}
  child.stdout.destroy(); child.stderr.destroy(); child.unref();
  provider.closeAllConnections(); provider.close();
 }
});

test('cleanup failure prevents a successful qualification from passing', async () => {
 const cleanup = new Error('owned cleanup failed');
 await assert.rejects(withNativeCleanup(async () => {}, async () => { throw cleanup; }, async () => {}),
  (error) => error === cleanup);
});

test('failed evidence writes cannot replace the initiating qualification error', async () => {
 const original = new Error('native readiness failed');
 let cleaned = false;
 await assert.rejects(withNativeCleanup(
  async () => { throw original; }, async () => { cleaned = true; }, async () => { throw new Error('disk full'); },
 ), (error) => error === original);
 assert.equal(cleaned, true);
});

test('project readiness requires the actual instance path rather than global health', async () => {
 const calls = [];
 const request = async (path) => { calls.push(path); return path === '/path' ? { directory: '/TEST-project' } : { healthy: true }; };
 assert.deepEqual(await waitForNativeProject(request, '/TEST-project', Date.now() + 1000), { directory: '/TEST-project' });
 assert.deepEqual(calls, ['/path']);
 await assert.rejects(waitForNativeProject(async () => ({ directory: '/other' }), '/TEST-project', Date.now() + 1000),
  /returned another project/);
 await assert.rejects(waitForNativeProject(async () => ({ healthy: true }), '/TEST-project', Date.now() + 1000),
  /returned another project/);
});

test('project readiness shares the existing startup deadline and bounds a stuck request', async () => {
 const deadline = Date.now() + 40;
 const health = await waitForNativeAPI(async () => ({ healthy: true }), '/global/health', deadline);
 assert.equal(health.healthy, true);
 let allowed;
 await assert.rejects(waitForNativeProject(async (_path, timeoutMs) => {
  allowed = timeoutMs; return new Promise(() => {});
 }, '/TEST-project', deadline), /readiness timed out/);
 assert(allowed > 0 && allowed <= 40, 'project probe receives only the remaining startup budget');
});

test('installed fixture preparation waits for the actual generation and project plugin receipt', async () => {
 let reads = 0;
 const path = '/api/location?location%5Bdirectory%5D=%2FTEST-project';
 const calls = [];
 const project = await prepareNativeProject(async (endpoint, timeoutMs) => {
  calls.push({ endpoint, timeoutMs }); return { directory: '/TEST-project' };
 }, '/TEST-project', Date.now() + 1000, path, 'v2', async () => ++reads === 1 ? [] : [
  { phase: 'plugin-loaded', generation: 'v2', location: { directory: '/TEST-project' } },
 ]);
 assert.equal(project.directory, '/TEST-project');
 assert.equal(reads, 2);
 assert.equal(calls[0].endpoint, path);
 assert(calls[0].timeoutMs > 0 && calls[0].timeoutMs <= 1000);
});

test('fixture preparation cannot substitute global health, another project, or another generation', async () => {
 for (const row of [
  { phase: 'server-ready', generation: 'v1', directory: '/TEST-project' },
  { phase: 'plugin-loaded', generation: 'v1', directory: '/other' },
  { phase: 'plugin-loaded', generation: 'v2', location: { directory: '/TEST-project' } },
 ]) {
  await assert.rejects(prepareNativeProject(async () => ({ directory: '/TEST-project' }), '/TEST-project',
   Date.now() + 20, '/path', 'v1', async () => [row]), /plugin preparation timed out/);
 }
});
