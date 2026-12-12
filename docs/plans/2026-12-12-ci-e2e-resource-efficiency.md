# CI and E2E resource efficiency

Date: 2026-12-12. Owner request: optimize E2E while allowing the current
installation UX qualification in PR #1195 to finish without a replacement push.
Follow-up on the same day: merge this optimization into main and increase
OpenCode's preparation allowance in this branch. That follow-up supersedes the
earlier plan to wait for #1195 before opening this PR.

## Outcome and scope

Use the existing Draft / Ready workflow as the development boundary, remove
proven duplicate work, and select the relevant native clients. Keep the genuine
native, filesystem, terminal, failure and recovery oracles intact. This is a
bounded workflow change, not a new CI service or a change to the product.

Implementation starts from main `d46ddae4d0fc9dad04ead61781ba744d2f600b1c` on
`ci/efficient-e2e-20261212`. PR #1195 stays at
`a4988604755645f7d7e340a085a9ac22d852b9eb` while its existing runs finish. The
optimization must preserve its SDK provisioning and Windows Kimi custody fixes
when the branches are integrated. Never cancel that qualification to publish an
intermediate CI optimization.

No change to release authorization, branch protection, lint baselines, frozen
VS Code, PR #1163, scenario/request/cleanup deadlines, immutable vendor pins, supported platforms,
foreign-file sentinels or admission/refusal rules. Keep release-required main
push evidence on every merge commit. A skipped or queued native cell is not a
successful qualification.

## Evidence behind the change

The prior PR #1195 candidate `e069ea2391b8dfdb387b7cc1cea37e28d4e03521` had
37 workflows and 189 reported jobs at the 2026-12-12 15:22 UTC snapshot.
The 157 finished successful/failed jobs accounted for 766.9 runner-minutes;
unfinished work and queue time were excluded. This is execution duration, not
billed money or elapsed time. Representative completed workflows:

| Suite | Runner-minutes | Recorded run |
| --- | ---: | --- |
| Terminal UI | 89.2 | [48975206488](https://github.com/777genius/universal-agent-plugins/actions/runs/48975206488) |
| Native Client Runtime | 68.4 | [48975206604](https://github.com/777genius/universal-agent-plugins/actions/runs/48975206604) |
| Core fast | 64.8 | [48975206270](https://github.com/777genius/universal-agent-plugins/actions/runs/48975206270) |
| Published Marketing Kit | 50.4 | [48975206596](https://github.com/777genius/universal-agent-plugins/actions/runs/48975206596) |
| Pi 72 saved scopes | 47.1 | [48975206253](https://github.com/777genius/universal-agent-plugins/actions/runs/48975206253) |
| Required | 44.2 | [48975206593](https://github.com/777genius/universal-agent-plugins/actions/runs/48975206593) |

These measurements locate repeated work; they do not establish a fixed percentage
saving for a future PR. The package manager, terminal and native vendor suites
exercise distinct contracts and are not duplicates merely because each installs
plugins.

## Implementation

| Workstream | Change | Estimated changed lines, including tests | Complexity / reliability / confidence (1–10) |
| --- | --- | ---: | --- |
| Duplicate ownership | Required owns main/master lint and Ready vet; retain Core owners for stacked bases and Draft vet | 180–220 | 3 / 9 / 9 |
| Core repetitions | Remove the advisory coverage rerun; keep strict Core and dedicated Coverage. Compile Windows 386 once in the existing Windows cross-build leg | 20–40 | 2 / 9 / 9 |
| Client selection | Add a five-client cross-platform selector with complete-diff and event identity checks; select full work on uncertain inputs | 250–450 | 5 / 9 / 8 |
| Heavy Draft policy | Apply the existing Tier 1 rule to six Pi workflows, including aggregates and unrelated-label isolation | 160–260 | 3 / 9 / 9 |
| Native preparation | Bring the six already-qualified SDK harness files into this branch and give cold preparation 180 seconds | 424–450 | 3 / 9 / 9 |
| Documentation | State how to develop, qualify and merge; record evidence and limitations | 150–220 | 2 / 9 / 9 |

### 1. Give each duplicate one owner

- Main/master PR lint remains in Required, including Draft PRs. Core retains
  lint for the stacked refactor/feature bases not covered by Required.
- Ready main/master vet remains in Required/test. Core retains vet on Drafts
  and on stacked bases because Required/test does not run there.
- Include `Makefile` and the Core workflow in lint classification: removing
  Core's duplicate must not remove the only lint invocation for those inputs.
- Keep `make test-core` strict. Remove only its later informational
  `continue-on-error` coverage rerun and its summary; the dedicated
  instrumented Coverage lane remains. Stack/Draft advisory coverage is no longer
  produced by Core. The removed advisory report was never a merge gate.
- Preserve all three cross-build targets and their checks. The Windows 386
  compile-only command has the same Linux host and target in each leg; execute
  it only in the Windows target leg.

### 2. Narrow the cross-platform audit safely

The existing Linux `live_clients` output has different inputs from the native
macOS/Windows runner. Add `live_cross_platform_clients` for Gemini, Copilot,
Cline, Qoder and Kimi rather than reusing an incomplete Linux list.

Known client-specific helpers select their applicable clients; shared or unknown
semantic inputs select the full five-client set. Include Windows-only Kimi cache
evidence and custody helper inputs before narrowing. The cache helper and its
test also set the formerly unused Linux `live_kimi` selection flag; other Linux
selection remains unchanged. A no-relevant-client result
may skip this matrix, but classifier errors and missing output run the complete
matrix. Manual full runs still select all clients, and the existing explicit
`cline-windows` dispatch remains narrowly scoped.

Use the complete current PR file list, including previous rename paths. Check
head SHA, base SHA and changed-file count against the event before and after
pagination, and validate the number of actual file records before expanding
rename paths. A rename contributes one file record and two relevant paths;
counting paths must not conceal a missing record. A stale/racing response,
malformed metadata, API failure, truncation or unsafe path selects all work.
Do not use just the most recent push diff.
Do not widen the Live audit's outer trigger to every CLI edit: the dedicated
current-source native workflows retain that responsibility.

### 3. Use the established development / qualification boundary

The six Pi lanes are all-signed 72, full-modern 72, modern closure, real
marketplace, upstream signed and native project runtime. They keep every test
step, platform, shard, artifact and expected refusal. Together their unchanged
full matrices have 33 cells plus three aggregates when all paths apply.

Ordinary Draft updates skip these expensive lanes. `ready_for_review` and later
Ready updates run the affected matrices. `ci:full` opts a Draft into the same
Tier 1 runs; it is persistent, not a single-use token. `ci:github-hosted` only
selects a runner and must not grant an unrelated Draft qualification opt-in.
Unrelated label events must neither start heavy jobs nor cancel or replace a
running/pending real qualification. Aggregates still inspect failed, skipped and
cancelled dependencies on Ready PRs.

Keep Published Marketing Kit's existing harness/landing paths and Tier 1 gate.
Its historical binary checks remain useful when their harness or advertised
installation path changes. Moving them to schedule-only would remove that
coverage without a justified resource benefit. Likewise, do not add a native
HOME cache, a generic receipt service or a new manual-only merge gate.

### 4. Give OpenCode cold preparation a measured allowance

The owner explicitly requested more preparation time after the current hosted
V1 run took 115,650 of its 120,000 milliseconds. Use one
`preparationBudgetMs = 180000` constant for the deadline and both evidence records.
Readiness and scenario waits stay at 30 seconds, individual requests at 10 seconds,
and provider/owned-process cleanup retains its existing bounds. The outer workflow
still has 15 minutes. This changes the allowed cold startup duration; it does not
claim to eliminate vendor bootstrap variability.

Main did not yet contain the separate preparation phase. Its old harness used
global health followed by a long first session request, so changing that request
alone would not implement the requested boundary. This branch therefore brings
the six self-contained SDK qualification files from `a4988604`: the native SDK
workflow, native qualifier, lifecycle/cleanup helper, exact-resolver prerequisite
helper, their existing tests and the native README. Four files remain byte-identical
to that hosted-qualified source; only the preparation constant/records and README
duration change. No shipped SDK payload, package/lockfile or installer UX code is
included in this transplant.

The existing source's hosted evidence is [SDK run 48994219012](https://github.com/777genius/universal-agent-plugins/actions/runs/48994219012),
with nine native scenarios and four fences passing for each current host version.
This establishes the transplant's provenance, not a pass for the new commit.
The new candidate must complete its own applicable checks. When #1195 is later
integrated, retain 180 seconds rather than restoring its former 120-second value.

## Verification and three review passes

1. **Ownership and scope review:** compare each removed execution with its
   retained owner, including Draft and stacked bases. Verify immutable pins,
   platform matrices and main release evidence are unchanged. The first review
   already identified the `Makefile` lint ownership gap and the Linux/cross-OS
   selector mismatch; both are implementation requirements above.
2. **Behavior review:** execute the real Bash classifier with controlled GitHub
   responses; cover narrow clients, shared inputs, Windows helpers, renames,
   missing/malformed/truncated API responses and head/base races. Evaluate actual
   workflow expressions for Draft, Ready, `ci:full`, unrelated labels, failures
   and cancellations. Run existing CI path, tier and main-push contracts too.
3. **Independent integration review:** have a reviewer other than the author of
   each workstream inspect the complete final diff and tests. Check that skipped
   classification cells are reported as unselected, not as native PASS. Resolve
   material findings before publishing the final Ready candidate.

### Completed local validation

- Go 1.26.12: `go test -p=1 -count=1 -timeout=5m ./repotests -run '^TestCI' -json`
  passed **553 tests/subtests, zero failures and zero skips** (reported test
  execution 5.984 seconds). This includes existing path, Tier 1, cancellation,
  runner and main release-evidence contracts plus the new ownership and selector
  cases. The final JSONL SHA-256 is
  `7f44b098c9916ad47bd5e1e602a8e37360416b4d47560a8cf6f06db5221f8cc7`.
- Actionlint 1.7.12 passed all nine changed workflows; the classifier was checked
  again after the record-validation correction. `git diff --check` passed.
- Semantic before/after comparisons retained the six Pi workflows' 33 cells,
  three aggregates, commands, immutable pins, timeouts, runners and artifact
  steps. Core's strict and native commands are unchanged.
- Three review passes completed: ownership/scope, executable behavior, and
  independent integration review. Findings fixed before publication: missing
  Makefile lint ownership; distinct Linux/cross-platform inputs; unused Linux
  Kimi selection; stale head/base responses; partial pagination masked by rename
  paths; and ambiguous documentation about delegated/skipped evidence.

The first concurrent local Go compilations were killed by the environment before
assertions ran. The completed suite used one compiler with bounded concurrency
and memory settings; those earlier attempts are not counted as test passes.
Local policy tests qualify selection and admission. Hosted native execution
remains necessary for the resulting applicable cells.

The preparation follow-up additionally passed all **169 SDK unit tests, zero
failures/skips**, and the native TypeScript check. Independent review confirmed
that the only differences from the already-qualified six-file SDK harness are
the named 180-second preparation allowance and its documentation. The existing
identity, deadline, cancellation and real-process cleanup tests are retained.

## Publication and merge

The owner now requested this branch's merge into main. Publish the preparation
follow-up, open its PR and qualify the Ready candidate without waiting for #1195.
Keep #1195's running head untouched. Merge each candidate once its applicable
current-source checks and independent review qualify; integrate any main movement
once, preserving both the SDK preparation changes and all installer/custody fixes.
Do not import the unmerged installer UX simply to deliver CI optimization.

Before each merge, compare the actual head and tested merge tree against current
main, review all applicable completed checks and findings, and use an
expected-head merge. Verify the resulting main and its release evidence. No
blank commits or repeated whole-suite restarts to chase a green badge.

The repository currently has no enforced branch-protection check set. Ready is
a trigger and review boundary, not a guarantee of success. This change does not
pretend to create such enforcement. A future protected aggregate must be in an
unfiltered eligible PR workflow and explicitly validate its dependencies;
manual workflow-dispatch results alone do not satisfy that contract.

References: [workflow triggers](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows),
[path filters and concurrency](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax),
[required check semantics](https://docs.github.com/en/pull-requests/how-tos/merge-and-close-pull-requests/troubleshooting-required-status-checks).
