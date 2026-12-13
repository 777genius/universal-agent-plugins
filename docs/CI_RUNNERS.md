# Linux CI runners

Trusted Linux CI jobs use the repository variable `CI_LINUX_RUNNER`, configured
as `nscloud-ubuntu-24.04-amd64-4x8` (Ubuntu 24.04, x86-64, 4 vCPU, 8 GB RAM).
Namespace GitHub Actions is already enabled for the account repositories.
The workspace shares 32 Linux vCPU / 64 GB RAM, allowing eight such jobs at once.

Matrix OS names remain unchanged: only Linux execution is routed. Native macOS
and Windows jobs keep their existing runners. Pull requests from forks keep
GitHub-hosted runners rather than running untrusted code on the managed pool.
Unset variables fall back to the original GitHub Ubuntu labels.

Where required, `CI_LINUX_ARM_RUNNER` selects
`nscloud-ubuntu-24.04-arm64-4x8`, and `CI_LINUX_2204_RUNNER` selects
`nscloud-ubuntu-22.04-amd64-4x8`. Do not route an ARM matrix leg to x86-64.
Native research using the explicit `RUNNER_ENVIRONMENT=github-hosted` admission
contract stays on GitHub-hosted runners; the migration does not spoof or weaken
that physical-host guarantee. Public qualification cells also retain the exact
runner IDs admitted by their provisioning manifest, including ARM64; generic
CI routing must not override those identities. Dedicated private-network runners and deployment
procedures are outside this
migration. OIDC/attestation signing jobs retain their original GitHub-hosted
runners. Existing release workflows that already use `CI_LINUX_RUNNER`
continue following that repository setting. Frozen VS Code workflows are unchanged.

To verify execution, inspect the job's labels and runner name in GitHub Actions
and the corresponding job in Namespace. A queued job alone is not proof of a
working runner. Validate an actual CI job to completion before declaring rollout
complete. Existing queued jobs retain their old routing; rerun only the current
required work after the workflow change reaches its branch. Preserve completed
checks and avoid duplicating active runs.

## Route only Core fast test-core

The `test-core` job in `core-fast.yml` accepts `CI_CORE_TEST_RUNNER` before
`CI_LINUX_RUNNER`. This dedicated repository variable changes only that job;
all other jobs retain their current routing. Fork pull requests and the
`ci:github-hosted` label still select `ubuntu-latest` before either variable.
Node 22.21.1 is provisioned explicitly for the existing core tests.

Leave `CI_CORE_TEST_RUNNER` unset until the dedicated runner target is ready.
For a scoped rollout, set it to the qualified `hci-uap-core-linux` label and
verify a fresh `test-core` job's actual runner allocation and completed tests.
The workflow change alone does not activate that target. To roll back, unset
`CI_CORE_TEST_RUNNER`; the job immediately returns to `CI_LINUX_RUNNER`, or
`ubuntu-latest` when both variables are unset. Existing queued jobs keep their
original allocation, so changing the variable does not move those jobs.

## Opt in one pull request to GitHub-hosted Linux

Maintainers can apply the `ci:github-hosted` label to a pull request before a
fresh synchronization push. The covered ordinary Linux amd64 checks then use
their original GitHub-hosted Ubuntu labels instead of `CI_LINUX_RUNNER`.
Jobs originally pinned to `ubuntu-24.04` keep that label; other covered jobs use
their original `ubuntu-latest` fallback. Job steps, check names, matrix values,
tool versions, permissions and required gates are unchanged. Inspect the actual
job allocation's runner labels and runner name to confirm where it executed;
a matrix value preserved for check-name compatibility is not provider evidence.

This opt-in does not change repository variables or route another pull request.
Fork behavior is unchanged. ARM and architecture-specific overrides, native
research physical-host requirements, public qualification runner identities,
frozen VS Code workflows and signing jobs keep their existing routing. The
`Coverage` job also keeps `CI_LINUX_RUNNER` for same-host reproducibility of
strict Linux root-owned system-executable tests: on GitHub-hosted Ubuntu these
inert namespace tests can fail their OS-owned binary admission even though the
same code passed on the qualified Namespace runner. Coverage is **not skipped**
and its checks/thresholds remain unchanged; a fork still uses GitHub-hosted.

Apply the label **before** the push that starts the desired checks. Adding a
label does not reroute an existing queued job, and these workflows deliberately
have no `labeled` pull-request trigger. In particular, the packed/native
workflow keeps its unfiltered PR and dispatch triggers and its always-running
aggregate; only its lanes are gated (see below). A new
head must complete its actual checks; earlier successful results remain history.

Changing the shared lint workflow also triggers Core fast under its existing
path policy. Keep those additional checks and their dependent jobs; the same
per-PR opt-in covers their ordinary Linux amd64 execution.

## Pull request path policy

Pull requests skip lanes whose inputs did not change, so documentation and
landing work no longer queues Govulncheck, Polyglot Smoke, Terminal UI,
Coverage, Skills picker, lint, the Management SDK matrix or the authoring
native, packed and Milestone A lanes. Release-required workflows keep unfiltered `main` push triggers, so every
merge commit still produces their release evidence. `Coverage` is not a release
gate and skips documentation/web-only `main` pushes (matching its PR filter).
Schedules and manual dispatches retain their existing triggers. Terminal UI
and both authoring workflows have no push trigger; Milestone A release
evidence comes from a manual dispatch. `repotests/ci_path_policy_test.go`
guards these rules.

The documentation and web surface is root Markdown, `docs/`, `website/`,
`landing/` and `assets/`. Every filter below that skips documentation names
exactly this list.

- `pr-changes.yml` is the shared pull request classifier. Each caller reads the
  complete PR file list, including previous rename paths, and reports the
  `lint`, `management_sdk`, `authoring` and native-client selections. Callers
  skip a Boolean-gated job only on an explicit `false`. Before and after the
  file listing, PR metadata must match the triggering event's head SHA, base
  SHA and changed-file count. Stale or racing metadata, unavailable or incomplete
  file responses, a 3,000+ file diff and unsafe paths select all work; a failed
  classifier also runs the gated jobs. Gated jobs wait for it. On `CI_LINUX_RUNNER`
  it would join the scarce queue twice, before and together with the lanes it
  gates, so it runs on `ubuntu-latest`, where a few seconds of API work
  usually start at once. When many `ci:github-hosted` pull requests fill the
  GitHub-hosted queue instead, set the `CI_LIGHTWEIGHT_RUNNER` variable (for
  example to the `CI_LINUX_RUNNER` label); the classifier never checks out
  pull request code, so any pool is safe. Unset it to return to
  `ubuntu-latest`. A documentation-only `Authoring / required native and
  packed` aggregate also runs on `ubuntu-24.04`.
- `Required / test` runs on every ready pull request: repotests read
  `README.md`, `docs/`, `website/`, `landing/` and workflow files. `lint`
  skips without a Go, module, `Makefile`, lint workflow/configuration or lint
  baseline change, and
  `management-sdk` without a `sdks/typescript/`, `contracts/management/`,
  generated DTO or root module change.
- Authoring native offline keeps its unfiltered pull request trigger and its
  always-running `Authoring / required native and packed` aggregate. Its
  native and packed lanes skip only when the classifier reports a
  documentation-only diff (`authoring=false`), and the aggregate then requires
  both lanes to be skipped and says so in a notice and the job summary;
  otherwise it requires both to succeed, as `scripts/check-packed-workflow.py`
  enforces. A green aggregate is native and packed evidence only when the lanes
  ran. A path that a Windows checkout
  rejects still runs the lanes, because they hold the remaining Windows pull
  request checkout for such a diff.
- Authoring Milestone A E2E ignores the documentation surface at workflow
  level. A job-level gate would add jobs to its dispatch runs, and Milestone A
  release admission binds a dispatch run with exactly its four jobs.
- Govulncheck runs only for Go sources, `go.mod`, `go.sum` and `go.work*`.
  CodeQL ignores Markdown and `docs/`. Docs ignores `landing/`.
- Polyglot Smoke, Terminal UI, Coverage and Skills picker ignore the
  documentation surface.
- Dependency Review stays unfiltered: the release workflow needs its success
  on the merged pull request head.

GitHub evaluates workflow path filters on the first 3,000 changed files only,
so a larger pull request can skip a filtered workflow. Workflows with a push
trigger still run every lane on the merge commit; Terminal UI and Milestone A
then run again on the next pull request that touches their inputs, or by
manual dispatch.

No branch protection or ruleset requires these checks today. If one is added,
require only checks from unfiltered workflows: a check from a skipped workflow
stays pending.

Workflows that produce a check the release verifier requires (Required,
Docs, Polyglot Smoke, CodeQL, Govulncheck, Dependency Review and Skills
picker today) keep every push run on `main`. A newer push supersedes only
runs of the same pull request, and each push to `main` gets a concurrency
group of its own (`github.run_id`), so a later merge can neither cancel the
release checks of an earlier merge commit while they run nor replace them
while they are pending. A release candidate from a documentation-only pull
request, whose head has no Go checks, therefore still gets the release checks
on its own merge commit. `repotests/ci_main_push_evidence_test.go` derives
this set from the verifier's `require_check` list, so a workflow joins it as
soon as it produces a required check name. It also fails when a producing
job, or a job it needs, declares job-level concurrency or has a condition
that can skip it on a push to `main`.

Other workflows that run on pushes to `main` keep their per-ref groups. Some
cancel a running `main` push run when a newer merge arrives. Others only
queue it, but GitHub still replaces a pending run in the same group with the
newest one. None of them produces a release check, and keeping every one of
those runs would add heavy E2E time on each merge. Pages keeps its serialized
`github-pages` group.

## Avoid duplicate Linux checks

For PRs into main/master, Required owns the shared lint matrix. Core fast keeps
that matrix for stacked refactor/feature bases which Required does not cover.
Required/test also owns vet on ready main/master PRs; Core keeps vet for Drafts
and stacked bases because Required/test is not running there. These are delegated
checks: a skipped Core lint/vet job is not independent evidence of a pass.

Core retains its strict `make test-core`, project contracts, native Windows
checks and three cross-build targets. The identical Windows 386 compile-only
check runs once, in the Windows target leg. Coverage instrumentation belongs to
the dedicated Coverage workflow; Core no longer repeats the entire strict suite
for an advisory coverage report. Draft/stacked Core runs therefore no longer
produce that advisory report. Core still runs substantial strict tests on Drafts;
this policy reduces duplicate work without claiming all Draft CI is lightweight.

## Client-scoped native E2E

The reusable PR classifier now selects clients for Native Client Runtime,
Remaining live audit and Full Live audit. Isolated client-package changes
and client-scoped repotests narrow the native Codex/Claude/OpenCode matrix;
shared CLI, SDK, installer, probe, workflow and unknown inputs restore the
full 8 V1 + 3 OpenCode V2 cells. Existing platforms/check names stay intact.

In Remaining live audit, Codex sandbox and native acquisition changes
select only ChatGPT plugin; the bounded Devin acquisition helper and its tests
select Windsurf plugin and Skill. Shared audit inputs still run all nine cells.
Full Live audit narrows for named client diagnostic changes, while the real
Codex pilot and historical published smoke remain mandatory and shared inputs
retain all eighteen Linux cells. Its separate `live_cross_platform_clients`
output selects the applicable Gemini/Copilot/Cline/Qoder/Kimi clients on macOS
and Windows. Linux and cross-platform runners have different helper inputs, so
one output must not substitute for the other. Windows Kimi cache-evidence and
custody helpers explicitly select Kimi. Shared or unknown semantic inputs restore
all five clients; a missing/failed classification restores the full matrix.

Shared helper ownership follows its actual consumers. The Claude retirement
helper also supplies Copilot, Qoder and Pi custody; Codex retention supplies
Windsurf custody. These modules, the eagerly loaded Codex runtime, published
baseline and OpenCode bootstrap, and their contract tests select full live and
Remaining matrices. Both outer workflows include these exact input paths. Pi
Skill and catalog modules load only on their explicit Pi routes and keep their
separate Linux selection.

The cross-platform workflow retains its existing outer source scope. This
selection does not add the 30-source Live audit to every installer edit:
dedicated current-source native workflows own those tests. Schedules and ordinary dispatches run their complete
matrices; the existing explicit `cline-windows` dispatch stays scoped to that
one Windows qualification. Missing/unsafe/large/racing PR diffs select full work.
An unselected cell is not evidence that its native test passed.

A shared source PR such as #931 still legitimately runs the full suite.
`TestCIPathPolicy_HeavyNativeMatrixSelection` locks the selectors and
their failure modes. Release-required checks are unchanged.

## Heavy pull request lanes wait for a ready pull request

Draft pull requests keep the fast lane. Lanes that start native clients or
wide GitHub-hosted matrices (Tier 1) skip a draft and run when the pull
request is ready, or on a draft that a maintainer labeled `ci:full`. Each
such job, or the root job its matrix needs, uses exactly this condition,
written once in `repotests/ci_pr_tiers_test.go`:

```yaml
if: ${{ github.event_name != 'pull_request' || (github.event.action != 'labeled' || (github.event.label.name == 'ci:full' && github.event.pull_request.draft == true)) && (github.event.pull_request.draft == false || contains(github.event.pull_request.labels.*.name, 'ci:full')) }}
```

The test accepts only explicitly registered condition forms: the gate alone,
`always() && (<gate>)` for aggregates, `!cancelled() && (<gate>)` for cancellable
aggregates, and the defined native selection, cancellation, manual-lane and
upstream-success conjunctions. The three signed Pi receipt aggregators and Kiro
no-auth acceptance use the cancellable form: failed or skipped dependencies still
reach their strict result checks, but a cancelled workflow releases its group
without starting another aggregate job. Step-level diagnostic uploads retain
their existing `always()` conditions. A job that only
needs a gated job and reads no status function
(`always()`, `success()`, `failure()`, `cancelled()`) skips with it. The test
also pins each workflow's exact triggers, its pull request types and its
concurrency group and cancel rule. Every Tier 1 workflow lists
`ready_for_review` in its pull request types, so marking a pull request ready
starts the full lane on the head that becomes mergeable, and each later push
to the ready pull request runs it again. GitHub does not merge a draft, so the
final head of a merged pull request has had a Tier 1 run whenever the lane's
paths matched. Nothing requires that run to succeed before merging; that
remains a review decision.

Keep an actively edited PR in Draft while iterating. Mark it Ready after the
implementation and local checks are complete, then wait for its applicable
current-head results and review before merging. A later source change on a Ready
PR reruns its affected heavy lanes. Returning future work to Draft reduces
subsequent runs; it does not retroactively cancel an existing qualification.

To get Tier 1 evidence while a pull request is still a draft, add the
`ci:full` label. Only users with triage or write access can label, and there
is no comment trigger. The label lifts only these Tier 1 workflows. Every
other draft-gated lane, for example Required `test`, Coverage, CodeQL, Docs,
Govulncheck, Polyglot Smoke, Skills picker, Terminal UI and Native Client
Runtime, still skips on a draft. The repository label description ("Run the
full PR CI for a draft PR") is broader than what the label does.

- Adding the label to a draft starts the Tier 1 lanes for the current head.
  Only workflows whose path filters match the pull request's changes run,
  because GitHub applies path filters to label events too.
- Every later push to the labeled draft runs them again, including their
  macOS and Windows matrices. Remove the label when the evidence is no longer
  needed.
- Removing the label starts nothing (`unlabeled` is not a trigger) and does
  not stop a run that is already in progress. The next draft push skips the
  lanes again.
- Marking the pull request ready runs the lanes once more, on the same head
  if nothing was pushed since.
- A ready pull request already runs the lanes on every push, so `ci:full`
  there starts nothing.
- A label added with the workflow `GITHUB_TOKEN` does not trigger workflow
  runs. Labels added through a GitHub App or a personal access token follow
  that token's own rules.

The workflows list `labeled` only together with this handling. Only real runs
(pushes, open, reopen, `ready_for_review`, `ci:full` on a draft) share the
pull request's concurrency group and supersede each other. Every other label
event, including `ci:full` on a ready pull request, skips every job and gets
a group of its own (`github.run_id`). So a label can neither start a heavy run
nor cancel a running lane or replace a pending one. `edited` and `unlabeled`
are not triggers. Each such label event still creates a workflow run whose
jobs are skipped. Jobs without a matrix therefore appear once more as
"skipping" rows with the same names, for example Kiro no-auth acceptance,
Pinned Kiro no-auth observations, Runtime admission contracts and exact
selection, and resolve-release. GitHub lists those rows next to the real
results in the pull request checks; a failed result is not hidden by them.

Pushes to `main`, schedules, workflow runs and dispatches keep the group each
workflow had before and never read the draft flag or labels, so release and
post-publish evidence is unchanged. Dispatching the workflow on its branch
(`gh workflow run <file> --ref <branch>`) still works too. None of these
workflows produces a check that the release workflow requires.

Tier 1 today: Hermes no-auth tools call, Kiro no-auth installation, Kimi 2.5.2
no-auth call, Cline managed project session, Project Native Runtime, Published
Marketing Kit Project E2E, both live installer audits, and six Pi workflows:
all-signed 72, full-modern 72, modern closure, real marketplace, upstream signed
and native project runtime. The Pi matrices retain their 33 cells and three
aggregates when all inputs apply; ordinary Drafts skip them. For Pi native,
`ci:github-hosted` selects the runner only; use `ci:full` for Draft admission.
The published npm catalog and additional-client audits keep their existing
postpublish/weekly/manual policy. `repotests/ci_pr_tiers_test.go` keeps
this list, fails when a job of one of them could start on a draft without
`ci:full`, and evaluates every gated condition, cancel rule and group in these
workflows for open, reopen, push, label, removal and ready events on drafts
and ready pull requests, and for push, dispatch, schedule and npm publish
workflow runs.

The hourly UAP continuation reads current checks and handles genuine failures.
It does not dispatch the full matrix every hour, re-run green jobs, or create an
empty commit to obtain another set of checks. Optimization rollout and measured
limits are recorded in the [resource efficiency plan](plans/2026-12-12-ci-e2e-resource-efficiency.md).

## Run Pages on hosted runners at an exact source commit

The existing Pages workflow accepts a manual boolean `github_hosted` input,
defaulting to `false`, and an optional `expected_sha` string. Hosted manual runs
require a full lowercase 40-character `expected_sha`. Any supplied SHA must
match the workflow's immutable `GITHUB_SHA` before checkout or building; it is
checked again before deployment. A moved ref therefore fails closed instead of
silently publishing another source commit. Automatic pushes and ordinary manual
dispatches retain their existing runner selection and behavior.

The SHA comparison binds the selected source snapshot; it does not establish
merge status, replace successful CI, or bypass deployment-environment approval.

After merging, set `merge_sha` to the exact merged commit and dispatch from the
publication branch, for example:

```bash
gh workflow run docs-pages.yml --ref main \
  -F github_hosted=true -f expected_sha="$merge_sha"
```

Keep the existing `github-pages` concurrency group with
`cancel-in-progress: false`, the same build/artifact steps, permissions and
`github-pages` deployment environment. If a redundant automatic Pages run for
that **same merge commit** is queued ahead of the explicitly chosen hosted
dispatch, coordinate a handoff of only that queued run. Do not cancel active or
unrelated publication work, change repository-wide runner variables, or replace
the workflow's freshly built artifact with a local artifact.

To return Linux execution to GitHub-hosted runners, unset `CI_LINUX_RUNNER`
and the scoped `CI_CORE_TEST_RUNNER` override to restore the original
GitHub-hosted labels. Do not restore retired
Ubicloud labels. Restore any architecture
specific overrides separately. No source or test logic changes are needed.
