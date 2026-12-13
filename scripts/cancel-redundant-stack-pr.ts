import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { resolve } from 'node:path';

type Repository = { id: number; full_name: string };
type Side = { sha: string; ref: string; repo: Repository | null };
type Pull = {
  number: number; state: string; merged: boolean; closed_at: string;
  merged_at: string; merge_commit_sha: string; head: Side; base: Side;
};
type Commit = { sha: string; tree: { sha: string }; parents: { sha: string }[] };
type Run = {
  id: number; event: string; status: string; head_sha: string;
  head_branch: string; head_repository: Repository | null;
  repository: Repository; path: string;
  pull_requests?: { number: number }[];
};
export type Api = {
  get<T>(path: string): Promise<T>;
  post(path: string): Promise<void>;
};
export type CloseEvent = {
  action?: string; repository?: Repository;
  pull_request?: Pull;
};
type Options = {
  repository: string; selfRunId: number;
  wait?: (milliseconds: number) => Promise<void>;
  log?: (message: string) => void;
};
const sha = (value: unknown): value is string =>
  typeof value === 'string' && /^[0-9a-f]{40}$/.test(value);
const positive = (value: unknown): value is number =>
  typeof value === 'number' && Number.isSafeInteger(value) && value > 0;
const sameRepo = (value: Repository | null | undefined, repo: Repository): boolean =>
  value?.id === repo.id && value?.full_name === repo.full_name;
const mergedInternal = (pull: Pull, repo: Repository): boolean =>
  positive(pull?.number) && pull.state === 'closed' && pull.merged === true &&
  sameRepo(pull.head?.repo, repo) && sameRepo(pull.base?.repo, repo) &&
  sha(pull.head.sha) && sha(pull.merge_commit_sha) &&
  typeof pull.head.ref === 'string' && pull.head.ref.length > 0 &&
  Number.isFinite(Date.parse(pull.closed_at)) &&
  Number.isFinite(Date.parse(pull.merged_at));

async function pages<T>(api: Api, path: string, key?: string): Promise<T[]> {
  const result: T[] = [];
  for (let page = 1; page <= 10; page++) {
    const body = await api.get<unknown>(
      path + (path.includes('?') ? '&' : '?') + 'per_page=100&page=' + page);
    const items = key ? (body as Record<string, unknown>)?.[key] : body;
    if (!Array.isArray(items)) throw new Error('Malformed metadata page');
    result.push(...items as T[]);
    if (items.length < 100) return result;
  }
  throw new Error('Metadata pagination limit reached; no cleanup');
}

function sameSnapshot(pull: Pull, original: Pull, repo: Repository): boolean {
  return mergedInternal(pull, repo) && pull.number === original.number &&
    pull.head.sha === original.head.sha && pull.head.ref === original.head.ref &&
    pull.closed_at === original.closed_at &&
    pull.merge_commit_sha === original.merge_commit_sha;
}

function eligibleRun(run: Run, parent: Pull, repo: Repository, self: number): boolean {
  return positive(run?.id) && run.id !== self && run.event === 'pull_request' &&
    run.head_sha === parent.head.sha && run.head_branch === parent.head.ref &&
    sameRepo(run.head_repository, repo) && sameRepo(run.repository, repo) &&
    typeof run.path === 'string' && /^\.github\/workflows\/[^/]+\.ya?ml$/.test(run.path) &&
    // Publisher/deployment authority is never a cleanup target.
    !/(?:^|\/)(?:agentplugins-release|.*-publish|.*-pages)\.ya?ml$/.test(run.path) &&
    Array.isArray(run.pull_requests) &&
    run.pull_requests.every(pull => pull.number === parent.number);
}

export async function cleanup(event: CloseEvent, api: Api, options: Options) {
  const log = options.log ?? (() => {});
  const wait = options.wait ?? (ms => new Promise(resolve => setTimeout(resolve, ms)));
  const repo = event.repository;
  const original = event.pull_request;
  const result = { cancelled: [] as number[], forced: [] as number[], skipped: true };
  if (event.action !== 'closed' || !repo || repo.full_name !== options.repository ||
      !positive(repo.id) || !original || !mergedInternal(original, repo)) return result;
  const trustedRepo: Repository = repo;
  const prefix = 'repos/' + repo.full_name;
  const parent = await api.get<Pull>(prefix + '/pulls/' + original.number);
  if (!sameSnapshot(parent, original, repo)) return result;
  const associated = await pages<Pull>(api, prefix + '/commits/' + parent.head.sha + '/pulls');
  const candidates = associated.filter(child =>
    positive(child?.number) && child.state === 'closed' &&
    sameRepo(child.head?.repo, repo) && sameRepo(child.base?.repo, repo) &&
    sha(child.head.sha) && child.number !== parent.number &&
    child.merge_commit_sha === parent.head.sha && child.head.sha !== parent.head.sha &&
    child.base.ref === parent.head.ref &&
    Date.parse(child.merged_at) <= Date.parse(parent.merged_at));
  if (candidates.length !== 1) return result;
  const child = await api.get<Pull>(prefix + '/pulls/' + candidates[0].number);
  if (!sameSnapshot(child, candidates[0], repo) ||
      child.base.ref !== parent.head.ref || child.merge_commit_sha !== parent.head.sha) return result;
  const parentCommit = await api.get<Commit>(prefix + '/git/commits/' + parent.head.sha);
  const childCommit = await api.get<Commit>(prefix + '/git/commits/' + child.head.sha);
  if (parentCommit.sha !== parent.head.sha || childCommit.sha !== child.head.sha ||
      !sha(parentCommit.tree?.sha) || parentCommit.tree.sha !== childCommit.tree?.sha ||
      !Array.isArray(parentCommit.parents) || parentCommit.parents.length < 2 ||
      !parentCommit.parents.some(commit => commit.sha === child.head.sha)) return result;

  // Recheck mutable PR state and branch reuse before every cancellation.
  async function stillRedundant(): Promise<boolean> {
    const live = await api.get<Pull>(prefix + '/pulls/' + parent.number);
    const liveChild = await api.get<Pull>(prefix + '/pulls/' + child.number);
    if (!sameSnapshot(live, parent, trustedRepo) || !sameSnapshot(liveChild, child, trustedRepo) ||
        liveChild.base.ref !== parent.head.ref) return false;
    const open = await pages<Pull>(api, prefix + '/pulls?state=open');
    return !open.some(pull => sameRepo(pull.head?.repo, trustedRepo) &&
      (pull.head.sha === parent.head.sha || pull.head.ref === parent.head.ref));
  }
  if (!await stillRedundant()) return result;
  // Read all pages before any effect; no broad status/name-based cancellation.
  const runs = await pages<Run>(api,
    prefix + '/actions/runs?event=pull_request&head_sha=' + parent.head.sha, 'workflow_runs');
  const selected = runs.filter(run => eligibleRun(run, parent, repo, options.selfRunId));
  result.skipped = false;
  for (const run of selected) {
    if (run.status === 'completed') continue;
    if (!await stillRedundant()) return result;
    const live = await api.get<Run>(prefix + '/actions/runs/' + run.id);
    if (!eligibleRun(live, parent, repo, options.selfRunId) || live.status === 'completed') continue;
    try {
      await api.post(prefix + '/actions/runs/' + run.id + '/cancel');
    } catch (error) {
      const after = await api.get<Run>(prefix + '/actions/runs/' + run.id);
      if (after.status !== 'completed') throw error;
      continue;
    }
    result.cancelled.push(run.id);
    log('Cancellation requested for run ' + run.id);
  }
  // Normal cancellation may leave always() aggregates alive. Escalate once,
  // only after a bounded grace period and fresh exact ownership/graph checks.
  if (result.cancelled.length) await wait(10_000);
  for (const id of result.cancelled) {
    const live = await api.get<Run>(prefix + '/actions/runs/' + id);
    if (live.status === 'completed') continue;
    if (!eligibleRun(live, parent, repo, options.selfRunId) || !await stillRedundant()) continue;
    try {
      await api.post(prefix + '/actions/runs/' + id + '/force-cancel');
      result.forced.push(id);
      log('Force cancellation requested for still-redundant run ' + id);
    } catch (error) {
      const after = await api.get<Run>(prefix + '/actions/runs/' + id);
      if (after.status !== 'completed') throw error;
    }
  }
  log('Requested cancellations: ' + result.cancelled.length + '; forced: ' + result.forced.length);
  return result;
}

export function githubApi(token: string): Api {
  async function request<T>(path: string, method: string): Promise<T> {
    if (!path.startsWith('repos/777genius/universal-agent-plugins/'))
      throw new Error('Unexpected API scope');
    const response = await fetch('https://api.github.com/' + path, {
      method, redirect: 'error', signal: AbortSignal.timeout(20_000),
      headers: { Authorization: 'Bearer ' + token, Accept: 'application/vnd.github+json',
        'X-GitHub-Api-Version': '2022-11-28' },
    });
    if (!response.ok) throw new Error('GitHub metadata request failed: HTTP ' + response.status);
    return (response.status === 204 ? undefined : await response.json()) as T;
  }
  return { get: path => request(path, 'GET'), post: path => request(path, 'POST') };
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    const repository = process.env.GITHUB_REPOSITORY;
    const token = process.env.GH_TOKEN;
    const eventPath = process.env.GITHUB_EVENT_PATH;
    const selfRunId = Number(process.env.GITHUB_RUN_ID);
    if (repository !== '777genius/universal-agent-plugins' || !token || !eventPath ||
        !positive(selfRunId)) throw new Error('Missing trusted workflow context');
    const event = JSON.parse(await readFile(eventPath, 'utf8')) as CloseEvent;
    await cleanup(event, githubApi(token), { repository, selfRunId, log: console.log });
  } catch {
    // Never log API bodies, tokens, branch names, titles or untrusted payloads.
    console.error('Redundant stacked PR cleanup refused or could not complete');
    process.exitCode = 1;
  }
}
