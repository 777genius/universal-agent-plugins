/** Linux native-qualification custody, not a general command runner.
 * The finite-command node-or-bun contract does not own this existing detached
 * server group, live output, or HTTP provider. Keep their one lifecycle here.
 */
import type { ChildProcess } from 'node:child_process';
import type { Server } from 'node:http';

export async function nativeDeadline<T>(work: Promise<T>, ms: number, label: string): Promise<T> {
 let timer: ReturnType<typeof setTimeout> | undefined;
 try {
  return await Promise.race([work, new Promise<never>((_, reject) => {
   timer = setTimeout(() => reject(new Error(`${label} timed out`)), Math.max(1, ms));
  })]);
 } finally { clearTimeout(timer); }
}

type NativeRequest = (path: string, timeoutMs: number) => Promise<Record<string, unknown>>;
export async function waitForNativeAPI(request: NativeRequest, path: string, deadline: number): Promise<Record<string, unknown>> {
 let cause: unknown;
 while (Date.now() < deadline) {
  const remaining = deadline - Date.now();
  try { return await nativeDeadline(request(path, Math.min(10000, remaining)), remaining, `native ${path}`); }
  catch (error) { cause = error; }
  await new Promise((ok) => setTimeout(ok, Math.min(100, Math.max(0, deadline - Date.now()))));
 }
 throw new Error(`native ${path} readiness timed out`, { cause });
}

export async function waitForNativeProject(request: NativeRequest, project: string, deadline: number, path = '/path') {
 const paths = await waitForNativeAPI(request, path, deadline);
 if (paths.directory !== project) throw new Error(`native ${path} returned another project`);
 return paths;
}

export async function prepareNativeProject(
 request: NativeRequest, project: string, deadline: number, path: string, generation: string,
 rows: () => Promise<Record<string, any>[]>,
) {
 const paths = await waitForNativeProject(request, project, deadline, path);
 while (Date.now() < deadline) {
  try {
   const evidence = await nativeDeadline(rows(), deadline - Date.now(), 'native plugin preparation');
   if (evidence.some((row) => row.phase === 'plugin-loaded' && row.generation === generation &&
    (generation === 'v1' ? row.directory : row.location?.directory) === project)) return paths;
  } catch (error) {
   if ((error as NodeJS.ErrnoException).code !== 'ENOENT') throw error;
  }
  await new Promise((ok) => setTimeout(ok, Math.min(100, Math.max(0, deadline - Date.now()))));
 }
 throw new Error('native project plugin preparation timed out');
}

// Observe immediately; keep the original rejected promise for cleanup admission.
export function retainNativeRequest(requests: Promise<void>[], request: Promise<void>) {
 requests.push(request);
 void request.catch(() => {});
}

export async function listenNativeProvider(provider: Server, port = 0) {
 await new Promise<void>((ok, reject) => {
  const failed = (error: Error) => reject(error);
  provider.once('error', failed);
  provider.listen(port, '127.0.0.1', () => { provider.removeListener('error', failed); ok(); });
 });
}

const groupExists = (pid: number) => {
 try { process.kill(-pid, 0); return true; }
 catch (error) { if ((error as NodeJS.ErrnoException).code === 'ESRCH') return false; throw error; }
};
const signalGroup = (pid: number, signal: NodeJS.Signals) => {
 try { process.kill(-pid, signal); }
 catch (error) { if ((error as NodeJS.ErrnoException).code !== 'ESRCH') throw error; }
};
async function waitForGroupExit(child: ChildProcess, closed: Promise<void>, ms: number) {
 const deadline = Date.now() + ms;
 await nativeDeadline(closed, ms, 'native child capture closure');
 while (child.pid && groupExists(child.pid)) {
  if (Date.now() >= deadline) throw new Error('native owned group remained alive');
  await new Promise((ok) => setTimeout(ok, Math.min(25, Math.max(1, deadline - Date.now()))));
 }
}

export async function closeNativeFixture(
 child: ChildProcess | undefined, provider: Server, requests: Promise<void>[], graceMs = 1000,
): Promise<void> {
 const errors: unknown[] = [];
 if (child) {
 const closed = new Promise<void>((ok) => {
  if (child.exitCode !== null || child.signalCode !== null) {
   // Exit is not capture closure: descendant-held pipes can outlive the leader.
   if (child.stdout?.destroyed !== false && child.stderr?.destroyed !== false) { ok(); return; }
  }
  child.once('close', () => ok());
 });
 try {
  if (child.pid) signalGroup(child.pid, 'SIGTERM');
  try { await waitForGroupExit(child, closed, graceMs); }
  catch {
   if (child.pid) signalGroup(child.pid, 'SIGKILL');
   await waitForGroupExit(child, closed, graceMs);
  }
 } catch (error) {
  errors.push(error);
  child.stdout?.destroy(); child.stderr?.destroy(); child.unref();
 }
 }
 // Stop accepting before destroying this fixture's own active HTTP connections.
 const providerClosed = provider.listening
  ? new Promise<void>((ok, reject) => provider.close((error) => error ? reject(error) : ok())) : Promise.resolve();
 provider.closeAllConnections();
 try { await nativeDeadline(providerClosed, graceMs, 'native provider close'); }
 catch (error) { errors.push(error); provider.unref(); }
 try { await nativeDeadline(Promise.all(requests), graceMs, 'native provider requests'); }
 catch (error) { errors.push(error); }
 if (errors.length) throw new AggregateError(errors, 'native fixture cleanup failed');
}

// Bound receipt details only; thrown failures retain the original error objects.
function cleanupFailureEvidence(error: unknown) {
 const errors: { depth: number; message: string }[] = [];
 let errorsTruncated = false;
 const visit = (value: unknown, depth: number) => {
  if (errors.length >= 8) { errorsTruncated = true; return; }
  const message = value instanceof Error ? value.message
   : typeof value === 'string' ? value : 'non-Error cleanup failure';
  errors.push({ depth, message: message.slice(0, 512) });
  errorsTruncated ||= message.length > 512;
  const nested = value instanceof AggregateError && Array.isArray(value.errors) ? value.errors : [];
  const cause = value instanceof Error ? value.cause : undefined;
  if (depth >= 2) { errorsTruncated ||= nested.length > 0 || cause !== undefined; return; }
  for (const child of nested) {
   if (errors.length >= 8) { errorsTruncated = true; break; }
   visit(child, depth + 1);
  }
  if (cause !== undefined) visit(cause, depth + 1);
 };
 visit(error, 0);
 return { errors, errorsTruncated };
}

export async function withNativeCleanup(
 qualification: () => Promise<void>, cleanup: () => Promise<void>, record: (row: unknown) => Promise<unknown>,
) {
 let primary: unknown;
 let failed = false;
 const evidenceErrors: unknown[] = [];
 const receipt = async (row: unknown) => nativeDeadline(record(row), 1000, 'native cleanup evidence');
 try { await qualification(); }
 catch (error) {
  failed = true; primary = error;
  try { await receipt({ phase: 'qualification-failed', error: error instanceof Error ? error.message : String(error) }); }
  catch (error) { evidenceErrors.push(error); }
 }
 try { await cleanup(); }
 catch (error) {
  try {
   const details = cleanupFailureEvidence(error);
   await receipt({ phase: 'cleanup-failed', error: details.errors[0].message, ...details });
  } catch (error) { evidenceErrors.push(error); }
  if (failed) throw new AggregateError([primary, error, ...evidenceErrors],
   'native qualification and cleanup failed', { cause: primary });
  throw error;
 }
 if (failed) throw primary;
}
