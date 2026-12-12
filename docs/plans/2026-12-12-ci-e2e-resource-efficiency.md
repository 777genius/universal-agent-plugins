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

Before qualification of the optimization, exact-source comparison identified two
existing main failures in suites this PR selects: the Pi saved-scope oracle and
Windows Kimi custody. Carry their bounded harness/test fixes from #1195 into this
branch without importing its installer UX changes. Also retain the existing
Windows Terminal outer-envelope correction described below. This avoids another
deliberate qualification cycle on the already-diagnosed harness defects.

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
| Native preparation | Bring the six already-qualified SDK harness files into this branch, give cold preparation 180 seconds, and preserve both qualification and cleanup failures | 560–600 | 4 / 9 / 9 |
| Shared qualification repairs | Bring the existing Pi scope oracle, Windows Kimi custody proof and Windows Terminal outer envelope from #1195 | 1,140–1,200, mostly tests | 5 / 9 / 8, pending genuine Windows Kimi execution |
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
test also set the formerly unused Linux `live_kimi` selection flag. Shared startup
and custody helpers retain every Linux, Remaining and cross-platform consumer,
as detailed in the final-review correction below. A no-relevant-client result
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
cancelled dependencies on active Ready PR workflows. Workflow cancellation itself
must stop an obsolete aggregate rather than retain its concurrency group.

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
helper, their existing tests and the native README. At the initial transfer four
files remained byte-identical to that hosted-qualified source; only the
preparation constant/records and README duration changed. The final-review
correction below additionally preserves double-failure diagnostics in the helper
and its tests. No shipped SDK payload, package/lockfile or installer UX code is
included in these changes.

The existing source's hosted evidence is [SDK run 48994219012](https://github.com/777genius/universal-agent-plugins/actions/runs/48994219012),
with nine native scenarios and four fences passing for each current host version.
This establishes the transplant's provenance, not a pass for the new commit.
The new candidate must complete its own applicable checks. When #1195 is later
integrated, retain 180 seconds rather than restoring its former 120-second value.

### 5. Repair the selected suites' existing main defects

Main `d46ddae4` and optimization `11ebecdc` still contain the following diagnosed
qualification defects. The selector/workflow changes correctly select these
suites. Removing them from the matrix would conceal the defect; carrying their
existing narrow repairs allows the optimization to qualify independently.

| Suite | Evidence and bounded repair |
| --- | --- |
| Pi saved scopes | The original assertions and relevant production trust code are identical on `01098564`, main and `11ebecdc`. [Windows](https://github.com/777genius/universal-agent-plugins/actions/runs/48823942627/job/150119956750) and [Ubuntu](https://github.com/777genius/universal-agent-plugins/actions/runs/48823942627/job/150119957141) failed when a Project install wrote its disclosed User trust hook. Bring the two corrected callers and four test-only oracle/platform files from `a4988604`, plus their path filters in the two affected workflows. Preserve the new Draft/Ready policy. |
| Windows Kimi | Main, the [failed native run](https://github.com/777genius/universal-agent-plugins/actions/runs/48911561346/job/150597587816), and `11ebecdc` have identical audit/cache helper blobs and vendor pins. Genuine Kimi 2.3.2 completed add/repeat/remove, but the old audit excluded Windows log append custody and could not scan three exact embedded vendor assets over 1 MiB. Bring four exact audit/test files, only the Kimi eligibility test method, and the strict Windows custody workflow step from `a4988604`. |
| Windows Terminal envelope | Two retained attempts were stopped after 3,025/3,026 seconds although the broad CLI packages had passed; the third attempt passed identical source. Main uses the same workflow commands and inner limits. Bring the existing Windows-only outer budget change, 50 to 65 minutes, to accommodate serial package budgets and setup. This is an observed shared envelope risk, not a claim that `d46ddae4` itself reproduced the timeout. |
| Current-source Firebase build | Transferring the shared audit files selects this workflow through its existing paths. Its Go 1.26.11 pin conflicts with the checkout's Go 1.26.12 minimum while `GOTOOLCHAIN=local` prevents automatic upgrading. Bring the existing one-line 1.26.12 pin from `a4988604`; preserve the native lifecycle, source checks and all budgets. |

The Pi oracle checks the exact hook digest, saved owners, project/resource
identities, file bytes/modes/link counts, foreign trees, replay and revocation.
Its source-literal CRLF normalization models Go raw strings; installed hook bytes
remain pinned and CRLF corruption still fails. No production trust or installer
code changes.

The Kimi proof accepts only the three independently referenced, pinned vendor
assets. It reads full bounded bytes, verifies current executable and asset hashes,
checks selected identity/path absence and stable file metadata, and keeps raw
residual diagnostics. The generic 1 MiB residual scanner remains unchanged;
unknown, extra, changed, linked or unreadable content still fails. Cache evidence
cannot override failed cleanup, retained Skill/lock/registration or wrong source.
Log acceptance still requires held-file append custody and preserved protected
state. The strict tests remain an ordinary step before genuine Windows execution.

Do not transplant the new Skills executable fixture, saved-add PTY/UX changes,
or unrelated Go negative fixtures. They are not prerequisites for these diagnosed
baseline failures. Firebase was outside the initial 23-workflow candidate, but
the shared audit transfer activates it in the expanded qualification. Reviewing
that actual workflow registration exposed the remaining old compiler pin, so
its one-line current-build correction is now required. The historical/frozen
compiler pins remain separate evidence boundaries. Preserve all scenario,
request and cleanup deadlines; only the documented outer Terminal envelope and
owner-requested OpenCode preparation allowance change.

### 6. Close the final review findings before another qualification cycle

Code review of `d26107c3` identified one selector dependency gap and two Pi oracle
gaps. Fix them together rather than publishing intermediate review-only pushes.

- Five audit modules are shared despite client-specific filenames: Claude cache
  retirement, Codex runtime, published Codex baseline, Codex retention and
  OpenCode bootstrap. Their actual consumers include common startup, Copilot,
  Qoder, Pi and Windsurf custody. These five modules and their four companion
  contract files select full Linux Live, Remaining and cross-platform matrices.
  The Remaining workflow adds exactly five missing literal input paths; the Live
  outer source scope remains unchanged. Actual Bash tests exercise all nine
  inputs, mixed shared/client changes, renames and outer-filter reachability.
  The existing Python package-manager CI policy harness now supplies revision
  metadata and JSON file records, checks the fourth selector output, and retains
  Windows transport, empty selection, failure fallback and manual Cline coverage.
- The Pi saved-scope oracle now freezes authored Skill/MCP names from the existing
  package loader before planning or native writes, keyed by source tree and
  manifest digests. It compares saved ownership against those source names before
  computing expected trust bytes. A missing inventory cannot stand for an empty
  one; consistently omitting a Skill or MCP from both saved state and trust JSON
  must fail. The public archive lifecycle covers a populated source package and a
  valid extension-only package with empty Skill/MCP inventories. This remains
  test-only and does not introduce another resolver.
- The Pi hook fixture uses the package working directory guaranteed by `go test`,
  so `-trimpath` no longer turns its source lookup into an invalid import path.
  The fixed hook digest and rejection of installed CRLF corruption remain intact.

The same required qualification cycle also carries a narrow SDK diagnostic fix
already reviewed for #1183. A simultaneous qualification and cleanup failure now
preserves both original errors in an `AggregateError`; a single failure retains
its original identity, including a thrown `undefined`. Failure-receipt formatting
and bounded sink errors cannot replace either failure or prevent cleanup. Receipt
detail is limited to eight entries, depth two and 512 UTF-16 units per message,
with explicit truncation. Real process-group and provider cleanup assertions stay
in place. The preparation, readiness, request and process-cleanup budgets do not
change in this follow-up.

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

The original shared-fix transfer was checked against the exact source and destination
blobs. At `e78170d4`, all six Pi Go test files and four Kimi audit/test files matched
`a4988604` byte for byte; the two Pi workflows differed from `11ebecdc` only by their four additional
path-filter lines. Kimi workflow/eligibility changes are restricted to the stated
step/method. The integrated portable Kimi and cross-platform regression selection
passed **51 tests, zero failures/skips**, in 20.312 seconds. This is portable
contract evidence, not genuine Windows native qualification.

The integrated Pi selection passed **7 top-level tests and 28 subtests**, zero
failures/skips, on Go 1.26.12. It includes the actual public CLI HTTPS archive
add → locked replay → remove journey, plus the strict oracle's positive and
negative controls. JSONL SHA-256:
`2dad663dcb36510d1f1f18be1b39bf9a28dc0afd58aca443bdba02e67ffb3d78`.
The two original full signed TEST-only suites still need their complete hosted
OS/shard receipts on this candidate; this local archive test does not substitute
for those matrices or claim genuine Pi model/authentication execution.

The final integrated CI policy selection passed **553 tests/subtests**, zero
failures/skips, in 5.349 seconds. JSONL SHA-256:
`23afc32ef8a9faef085a98d1cee202a4e70d0ad91b98faf2dc7af9c9174046cf`.
Actionlint passed the four workflows touched by this shared repair; the remaining
optimization/SDK workflows were already checked before their unchanged transplant.
Independent review approved the exact Pi and Kimi transfers; root separately
verified the Core/Required ownership boundaries. Hosted qualification of the new
candidate remains required.

### Final review correction validation

The final correction of the three `d26107c3` review findings passed:

- **569 CI policy tests/subtests**, zero failures/skips, Go 1.26.12. The real
  classifier, outer path filters, Draft/Ready admission and duplicate-owner
  contracts are included. JSONL SHA-256:
  `423761ee626bb368640b9674d71c94d7b829d690b5e229cc951c6e45b51f77e9`.
- **30 Python package-manager CI policy tests**, zero failures/skips. The old
  harness failed because it lacked head/base metadata and expected the previous
  three-output API; its fixtures and assertions now exercise the current contract.
- **10 Pi root tests plus 35 subtests**, zero failures/skips, both ordinary and
  `-trimpath`. They include the real public archive add/replay/remove journeys,
  independent resource-name checks and existing foreign-state/refusal cases.
  Ordinary JSONL SHA-256:
  `7bac4bffbaad9ed3643718e3cf5125950939460a0a7c1fba6fe896446e4b705e`;
  trimmed JSONL SHA-256:
  `b1d0b9740a1928ff4cd8cd2c60410b3770a5403303247e0bdc2b86bb015ac561`.
- **173 SDK tests**, zero failures/skips, plus both public and native TypeScript
  checks on 7.0.2. This includes real process-group/provider cleanup and the new
  combined-error cases. The first local wrapper reached the passing tests but
  lacked a local `tsc`; the completed type checks reused the existing exact-lock
  dependency installation without changing any dependency files.
- Actionlint 1.7.12 passed **all 13 changed workflows**; gofmt and whitespace
  checks passed. Full hosted Required lint/Core and native matrices still gate
  merge; no local result is described as their replacement.

Separate reviewers approved the selector/shared inputs and SDK changes, then
independently approved the final Pi changes. Root reviewed the additional Python
policy-harness repair. These are technical source reviews, not GitHub APPROVED
votes. The incomplete zero-component Pi fixture failed locally before publication;
the corrected extension-only case tests empty Skill/MCP sets without changing
production installation behavior. The correction is published once as a complete
candidate; `#1195`'s running head remains untouched.

The complete classifier-reference scan after `436a8246` found one further existing
consumer in `test_marketing_kit_claude_discovery.py` that still emitted plain
filenames and omitted revision metadata. A seven-line fixture correction gives
it the same snapshot/JSON transport as the actual classifier, preserving its
Claude-only selection assertions. The full workflow Python selection passed
**88 tests, with one existing native-only skip** because the pinned Claude binary
is unavailable locally, and zero failures/errors. That skip is not native PASS;
the hosted Marketing Kit job retains its genuine native requirement. The other
direct classifier consumers were inspected and already use the current contract.
Root independently reviewed this test-only follow-up before publication.

### Shared Coverage launcher fixture repair

The current `8eae90dd` [Coverage job 150741691083](https://github.com/777genius/universal-agent-plugins/actions/runs/49008496664/job/150741691083)
failed while starting `TestShellLauncherPassthrough`'s newly written executable:
Linux returned `ETXTBSY` (`text file busy`) before any launcher output assertion.
The entire `cli/internal/validate` subtree and Coverage workflow are identical
on `8eae90dd`, main `d46ddae4` and `#1195`'s `a4988604`; the Pi coverage package
passed in that same run. This is a shared test/process-start failure, not a new
Pi-oracle or coverage-percentage failure.

Remove only this test's `t.Parallel()` to isolate fresh executable creation and
direct execution from the package's other process-launching tests. A concurrent
fork briefly retaining a writable descriptor is consistent with the error; the
retained log does not identify the competing process, so that mechanism is not
claimed as directly observed. Keep both direct launcher invocations, stdin,
stdout, stderr and exit-code assertions, plus the existing platform boundary.
No retry loop, coverage exclusion, timeout or production change is introduced.

On Go 1.26.12 with atomic coverage, the launcher passed **100 iterations** with
zero failures/skips. The complete affected package passed **85 tests/subtests**,
with two existing Windows-only skips and zero failures. JSONL SHA-256 values:
`faccf5b5e597f1ffd1da44912c75cbd73643c633d447302334899403c765b82d`
and `7658d7bce024419f6867835979e25a4862dd4324c0c9972b086053bbffc2a235`.
Root independently reviewed the minimal diff; gofmt and whitespace checks passed.
The failed original log is retained (SHA-256
`1068471e09e68ed70ac031cf1a36c59ffeebcc158f3512f0b89a07d4614aa1de`).
This follow-up requires a fresh successful hosted Coverage result; the old failure
is not relabeled as a pass.

### Cancel obsolete aggregate jobs with their workflow

At 18:58 UTC, three superseded `8eae90dd` runs had cancelled every upstream
matrix job but retained a queued job-level `always()` verifier:

| Old run | Cancelled upstream jobs | Queued verifier | Current successor |
| --- | ---: | --- | --- |
| [Pi upstream 49008496663](https://github.com/777genius/universal-agent-plugins/actions/runs/49008496663) | 3 | `150751379272` | `49011418733`, pending, no jobs |
| [Pi all-72 49008496502](https://github.com/777genius/universal-agent-plugins/actions/runs/49008496502) | 9 | `150751380738` | `49011418752`, pending, no jobs |
| [Kiro 49008496691](https://github.com/777genius/universal-agent-plugins/actions/runs/49008496691) | 4 | `150751379377` | `49011418780`, pending, no jobs |

Complete raw API responses contained 4, 10 and 5 jobs. Upstream jobs cancelled
at 18:40:39-40; the three queued verifiers were created at 18:40:40. The same
PR concurrency keys and pending successors match the documented behavior of
job-level `always()` during [workflow cancellation](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-cancellation).

Replace only that predicate with `!cancelled()` in those three jobs and the
directly related Pi full-modern aggregate covered by the same three-Pi policy.
The [status function contract](https://docs.github.com/en/actions/reference/workflows-and-actions/expressions#status-check-functions)
keeps verification eligible after ordinary dependency failures or skips. Existing
dependency-success checks and complete receipt assertions still reject those
results. Preserve tier conditions, concurrency keys, matrix cells, commands,
versions, timeouts and step-level `always()` diagnostic uploads.

The focused policy selection passed **479 tests/subtests**, zero failures/skips.
Its 200 aggregate cases distinguish workflow cancellation from each dependency's
success/failure/skipped/cancelled result across Ready, ordinary Draft, full Draft,
push and manual contexts; Kiro's two dependencies are varied independently.
Actionlint 1.7.12 passed all four changed workflows; gofmt and whitespace checks
passed. An independent technical reviewer and root approved the bounded diff.
Policy JSONL SHA-256:
`dd0bc18ce7382011b85a46daeee3b1fbb851016690d9c5a96b7782a166125ce0`.
Raw cancellation evidence SHA-256:
`0da1774868f764eca494f66b40b059d91b94da36d9db2d884dae054b72d5b4da`.

This correction applies to newly created runs. It cannot retroactively alter
the already-created old verifiers, which must finish or be cancelled through an
authorized cancellation capability. No old cancellation is claimed as a pass,
and the original `#1195` qualification remains untouched.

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
