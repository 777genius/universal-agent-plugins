import test from 'node:test';
import assert from 'node:assert/strict';
import { cleanup } from './cancel-redundant-stack-pr.ts';
import type { Api, CloseEvent } from './cancel-redundant-stack-pr.ts';

const repository = '777genius/universal-agent-plugins';
const repo = { id: 7, full_name: repository };
const hash = (letter: string) => letter.repeat(40);
const parentHead = hash('a'), childHead = hash('b'), baseHead = hash('c'), tree = hash('d');
const parent = {
  number: 1078, state: 'closed', merged: true,
  closed_at: '2026-12-01T10:00:00Z', merged_at: '2026-12-01T10:00:00Z',
  merge_commit_sha: hash('e'),
  head: { sha: parentHead, ref: 'stack-parent', repo },
  base: { sha: baseHead, ref: 'main', repo },
};
const child = {
  ...parent, number: 1152, merged_at: '2026-12-01T09:00:00Z',
  closed_at: '2026-12-01T09:00:00Z', merge_commit_sha: parentHead,
  head: { sha: childHead, ref: 'stack-child', repo },
  base: { sha: baseHead, ref: parent.head.ref, repo },
};
const validRun = {
  id: 11, event: 'pull_request', status: 'queued', head_sha: parentHead,
  head_branch: parent.head.ref, head_repository: repo, repository: repo,
  path: '.github/workflows/ci.yml', pull_requests: [] as { number: number }[],
};
const prefix = 'repos/' + repository;
function fixture() {
  const event: CloseEvent = structuredClone({ action: 'closed', repository: repo, pull_request: parent });
  const state = {
    parent: structuredClone(parent), child: structuredClone(child),
    associated: [structuredClone(child)], open: [] as typeof parent[],
    parentCommit: { sha: parentHead, tree: { sha: tree }, parents: [{ sha: baseHead }, { sha: childHead }] },
    childCommit: { sha: childHead, tree: { sha: tree }, parents: [{ sha: baseHead }] },
    runs: [structuredClone(validRun)], posts: [] as string[], waits: [] as number[],
    holdAfterCancel: false, beforePost: (() => {}) as () => void,
    malformedRuns: false,
  };
  const api: Api = {
    async get<T>(path: string): Promise<T> {
      let response: unknown;
      if (path === prefix + '/pulls/1078') response = state.parent;
      else if (path === prefix + '/pulls/1152') response = state.child;
      else if (path.startsWith(prefix + '/commits/' + parentHead + '/pulls?')) response = state.associated;
      else if (path.startsWith(prefix + '/commits/' + childHead + '/pulls?')) response = [];
      else if (path.startsWith(prefix + '/pulls?state=open&')) response = state.open;
      else if (path === prefix + '/git/commits/' + parentHead) response = state.parentCommit;
      else if (path === prefix + '/git/commits/' + childHead) response = state.childCommit;
      else if (path.startsWith(prefix + '/actions/runs?')) response = state.malformedRuns ? {} : { workflow_runs: state.runs };
      else if (path.startsWith(prefix + '/actions/runs/')) {
        const id = Number(path.split('/').at(-1));
        response = state.runs.find(run => run.id === id);
      } else throw new Error('Unexpected fixture path');
      return structuredClone(response) as T;
    },
    async post(path: string) {
      state.beforePost();
      state.posts.push(path);
      const id = Number(path.split('/').at(-2));
      const run = state.runs.find(run => run.id === id);
      assert.ok(run);
      if (!state.holdAfterCancel || path.endsWith('/force-cancel')) run.status = 'completed';
    },
  };
  const execute = () => cleanup(event, api, {
    repository, selfRunId: 99,
    wait: async ms => { state.waits.push(ms); },
  });
  return { event, state, api, execute };
}

test('same-tree synthetic merged parent cancels only its ordinary PR runs', async () => {
  const f = fixture();
  const result = await f.execute();
  assert.deepEqual(result.cancelled, [11]);
  assert.deepEqual(f.state.posts, [prefix + '/actions/runs/11/cancel']);
  assert.deepEqual(f.state.waits, [10_000]);
});

test('ordinary merged child is preserved: its head is not its merge commit', async () => {
  const f = fixture();
  f.event.pull_request = structuredClone(child);
  f.state.parent = structuredClone(child);
  assert.deepEqual((await f.execute()).cancelled, []);
  assert.deepEqual(f.state.posts, []);
});

test('child merge commit must equal parent head, not merely have equal trees', async () => {
  const f = fixture();
  f.state.associated[0].merge_commit_sha = hash('f');
  assert.equal((await f.execute()).skipped, true);
});

test('parent and child source trees must match', async () => {
  const f = fixture();
  f.state.childCommit.tree.sha = hash('f');
  assert.equal((await f.execute()).skipped, true);
});

test('fork event and fork child are refused', async () => {
  for (const side of ['parent', 'child'] as const) {
    const f = fixture();
    if (side === 'parent') f.event.pull_request!.head.repo = { id: 8, full_name: 'foreign/fork' };
    else f.state.associated[0].head.repo = { id: 8, full_name: 'foreign/fork' };
    assert.equal((await f.execute()).skipped, true);
    assert.deepEqual(f.state.posts, []);
  }
});

test('open sibling using parent branch OR SHA prevents cancellation', async () => {
  for (const share of ['branch', 'sha']) {
    const f = fixture();
    const sibling = structuredClone(parent);
    sibling.number = 2000;
    sibling.state = 'open';
    sibling.head.sha = share === 'sha' ? parentHead : hash('f');
    sibling.head.ref = share === 'branch' ? parent.head.ref : 'another-branch';
    f.state.open.push(sibling);
    assert.equal((await f.execute()).skipped, true);
    assert.deepEqual(f.state.posts, []);
  }
});

test('wrong head, branch, event, repository, PR association, self and publication are preserved', async () => {
  const f = fixture();
  f.state.runs = [
    { ...validRun, id: 1, head_sha: childHead },
    { ...validRun, id: 2, head_branch: 'other' },
    { ...validRun, id: 3, event: 'push' },
    { ...validRun, id: 4, event: 'workflow_dispatch' },
    { ...validRun, id: 5, event: 'release' },
    { ...validRun, id: 6, repository: { id: 8, full_name: 'foreign/fork' } },
    { ...validRun, id: 7, head_repository: { id: 8, full_name: 'foreign/fork' } },
    { ...validRun, id: 8, pull_requests: [{ number: 2000 }] },
    { ...validRun, id: 99 },
    { ...validRun, id: 9, path: '.github/workflows/agentplugins-release.yml' },
    { ...validRun, id: 10, path: '.github/workflows/docs-pages.yml' },
  ];
  await f.execute();
  assert.deepEqual(f.state.posts, []);
});

test('completed runs are idempotent and never cancelled', async () => {
  const f = fixture();
  f.state.runs[0].status = 'completed';
  await f.execute();
  await f.execute();
  assert.deepEqual(f.state.posts, []);
});

test('normal cancellation completing the run is idempotent on a repeated event', async () => {
  const f = fixture();
  await f.execute();
  await f.execute();
  assert.equal(f.state.posts.length, 1);
});

test('still-obsolete aggregate gets one bounded force cancellation after normal grace', async () => {
  const f = fixture();
  f.state.holdAfterCancel = true;
  const result = await f.execute();
  assert.deepEqual(result.forced, [11]);
  assert.deepEqual(f.state.posts, [
    prefix + '/actions/runs/11/cancel', prefix + '/actions/runs/11/force-cancel',
  ]);
});

test('branch reused during cancellation grace prevents force cancellation', async () => {
  const f = fixture();
  f.state.holdAfterCancel = true;
  const result = await cleanup(f.event, f.api, {
    repository, selfRunId: 99,
    wait: async () => { f.state.open.push(structuredClone(parent)); },
  });
  assert.deepEqual(result.forced, []);
  assert.equal(f.state.posts.length, 1);
});

test('stale close snapshot, ambiguous children and non-merge commits are refused', async () => {
  for (const scenario of ['snapshot', 'children', 'commit']) {
    const f = fixture();
    if (scenario === 'snapshot') f.state.parent.closed_at = '2026-12-01T11:00:00Z';
    if (scenario === 'children') f.state.associated.push({ ...child, number: 1154 });
    if (scenario === 'commit') f.state.parentCommit.parents = [{ sha: baseHead }];
    assert.equal((await f.execute()).skipped, true);
    assert.deepEqual(f.state.posts, []);
  }
});

test('malformed run pagination refuses before any effect', async () => {
  const f = fixture();
  f.state.malformedRuns = true;
  await assert.rejects(f.execute, /Malformed metadata/);
  assert.deepEqual(f.state.posts, []);
});

test('unmerged and non-closed events have no effects', async () => {
  for (const scenario of ['opened', 'unmerged']) {
    const f = fixture();
    if (scenario === 'opened') f.event.action = 'opened';
    else f.event.pull_request!.merged = false;
    await f.execute();
    assert.deepEqual(f.state.posts, []);
  }
});

test('association shortlist does not require the full-detail merged boolean', async () => {
  const f = fixture();
  delete (f.state.associated[0] as Partial<typeof child>).merged;
  assert.deepEqual((await f.execute()).cancelled, [11]);
});

test('cancel race completing the exact run needs no force request', async () => {
  const f = fixture();
  f.api.post = async () => {
    f.state.runs[0].status = 'completed';
    throw new Error('HTTP 409');
  };
  assert.deepEqual((await f.execute()).forced, []);
});

test('uncertain cancellation failure propagates and never force-replays', async () => {
  const f = fixture();
  f.api.post = async () => { throw new Error('HTTP 403'); };
  await assert.rejects(f.execute, /HTTP 403/);
  assert.deepEqual(f.state.posts, []);
});
