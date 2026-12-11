# Installation UX consistency: selection, retry and final results

## Goal and authority

The owner requested a Markdown plan, three review-and-improvement passes,
implementation, end-to-end qualification and merge. This follows the completed
TUI work in #1193/#1194 and the subsequent audit of adjacent installation paths.
The inspected base is `0109856404274b2c99cea9fbc3f7fd61827b8cee` (tree
`63a90a0c6bae10ac60c2301eb00ce37f8572bb51`).

Deliver one focused PR covering the four reproduced defects below and consistent
saved-add plan cards when targets are explicit. Preserve the established consent
contracts: automatic interactive add defaults to Yes; explicit-target saved add
retains its current automatic confirmation through `mutationConfirmed`.
Presentation work must not introduce or remove another confirmation boundary.

Release publication is outside this request. Existing-installation continuation
belongs to the independently active #1192. Inspect its current changes and main
before integration; do not duplicate its ownership/continuation work.

## Reproduced baseline

| ID | Observed behavior on the base | Evidence boundary |
| --- | --- | --- |
| R1 | Active-failure retry advice reconstructs only source and target. Parsing it loses `--no-save`, project scope and project root. | Actual failure renderer and actual root flag parser; execution stopped before apply. |
| R2 | Skills advertises configuration-only Copilot as available and selected. Shared preflight rejects its absent required executable, blocking healthy Cursor. | Actual Skills availability/selection and shared SDK preflight with immutable cached bytes; fresh Cursor-only control succeeds. |
| R3 | Import with installation discards binding provenance, omits common attention/logging, prints an installation ID instead of the alias and exposes the provider error. Final output repeats a pre-transfer missing-manifest diagnostic. | Public import command, real installer commit and controlled committed-binding handoff refusal; agreement bytes remain saved; native outcome is conflict, not success. |
| R4 | After two Skills failures, retrying only Codex successfully prints an unqualified successful/verified final block while Claude remains unresolved. | Real loopback HTTPS acquisition, installer state and recovery loop; Codex exists, Claude does not, overall error remains nonzero. |
| R5 | Saved-add plan cards are restricted to automatic target selection. Explicit `--target` uses flat presentation and automatically confirms. | `runSavedEnvironment` calls `mutationConfirmed`; the existing explicit-target test asserts automatic confirmation. Presentation consistency must preserve this contract. |

The audit probes deliberately asserted the observed bad behavior. They are not
product acceptance tests. Convert them into desired-behavior regressions using
the maintained fixtures. A host Git-containment refusal prevented one earlier
probe from reaching Skills selection; that attempt is not product evidence and
does not authorize disabling the guard.

## Design and ownership

### R1: preserve the context of a manual retry

Keep retry eligibility and typed stop conditions with their current owners.
Use original-command prose for all eligible active failures: replace the original
target selection with the failed targets, preserving every other flag and the
working directory. Do not reconstruct executable commands from source and target,
add a second `--target`, or introduce an invocation-context serializer. Reuse the
existing excluded-target guidance and retain its eligibility checks. This avoids
inventing cross-shell quoting or exposing credential-bearing arguments.

The optional `retry_command` JSON member must never contain context-changing
advice. Keep the schema and its existing optionality, leave the member unset for
these failures, and assert actual JSON omission rather than an empty string.
Preserve healthy/excluded rows and avoid
retry suggestions for uncertain cleanup, persistence, foreign ownership or
nonretryable failures. Interactive retry execution must retain its current
package pin and selection authority.

### R2: use the installer executable policy in Skills availability

Reuse `Installer.RequiresClientExecutable` on the current scope-bound installer.
If no installer is available, preserve the actual context guards: User returns no
eligible targets; Project refuses through `checkProjectNamespacePaths` before
building target rows. Never infer availability when the policy owner is missing.
Keep support, detection and safe-inspection refusals ahead of executable/path
probing. A detected
configuration without a required executable is unavailable, has a useful reason,
and is not selected by default. File-only clients and supported project surfaces
remain eligible. Explicit selection still goes through authoritative SDK
admission; detection itself and native containment are unchanged.

Terminal and browser Skills selection already consume the same availability
projection. Fix that shared projection rather than adding client-ID exceptions
or a separate list of supported clients.

### R3: retain binding truth through import installation

Carry `App` and `[]environment.BindingOutcome` through the transfer completion
boundary; convert outcomes to native results only when building the machine DTO.
Reuse `appliedAgentItems`, `finishInstall`, the binding-aware human projection,
the attention renderer and human apply-error classification. Preparation failures
without a native result and later unattempted agents must remain explainable.
Private detail stays in the existing sanitized log, including disabled or
unwritable-log guidance. For failures after publication but before coordinator
execution, use reviewed actions to explain unattempted bindings. Preserve strict
pre-publication preflight refusal; do not treat unapproved candidates as accepted
actions or manufacture native results for bindings without them.

Keep the transfer JSON schema, original native result facts and historical
destination diagnostic. The human final result must distinguish the destination
state before transfer from the agreement now saved. Publication failure must
not be presented as successful publication. An installation failure after
publication continues to retain the requested agreement.

After publication, visible recovery advice must direct the person to the per-agent
next actions, `deps recover` if required, and `agentplugins install --locked` to
converge the complete saved environment. Explicitly name the `--scope` and
`--project-root` options so copying the base command cannot silently select the
default User environment. Preserve the original scope/project root
as separately displayed facts; do not reconstruct a shell command, suggest
unsupported selective `--target`, or replay import publication. This guidance
must remain visible when the safe human error hides the raw wrapper. The public
CLI has export/import, not a copy command; exact-byte/self-copy fixtures test the
transfer implementation. Do not add another transaction/recovery owner.

### R4: distinguish a successful retry from overall completion

Use the recovery loop's existing outstanding-agent information as human rendering
context on every subsequent attempt, without changing native status or adding
synthetic native items. Human output
must name remaining unresolved agents and avoid an unqualified whole-operation
success/verification claim after only a subset succeeds. Keep the latest attempt's
native facts, machine output, original failures, retry limit and final exit status.
Do not automatically reselect an agent the person deliberately left out. Earlier
unresolved agents remain visible when the selected retry fails and the person
declines or cancels. Preserve the current success wording after all recover.

### R5: consistent cards with unchanged consent

Separate eligibility for rich saved-add presentation from confirmation authority.
Reuse the existing preflight display facts, renderer and shared prompter metadata
for explicit-target interactive add. Automatic add retains default Yes; explicit
target retains automatic confirmation from `mutationConfirmed`. Rich rendering
must not force another confirmation when `yes` is already true: check confirmation
authority before invoking a rich prompt. Distinguish that derived `yes` from an
explicit `opts.yes`; `--yes` keeps its presentation bypass. Do not change
`mutationConfirmed` or its explicit-enable exception. Preserve
plain/redirected/JSON/dry-run/`--yes`
contracts and the stale-input boundary between choosing targets and consenting.
No expansion of rich review to unrelated commands is required.

## Implementation boundaries

- CLI presentation/admission projection only. Do not introduce another installer,
  resolver, state ledger, renderer framework or client registry.
- Preserve source pins, ownership, process cleanup, locks, receipts, rollback,
  recovery, original public JSON facts and exit codes.
- Do not modify frozen VS Code implementation or dedicated fixtures.
- Avoid #1192-owned files where possible. Any overlapping call-site change must
  be minimal and rechecked against its actual final integration base.
- Preserve Go file/function limits and the shrink-only lint baseline.
- Use the repository's qualified process runners; this work needs no new JS/TS
  command launch or new runtime dependency.

## Acceptance matrix

| ID | Required checks |
| --- | --- |
| R1 | Actual active-failure human output under User and Project, explicit project root including spaces, `--no-save`, flags and working-directory preservation; replace rather than append target selection; JSON member omitted; healthy counts/native facts unchanged; excluded/nonretryable/persistence/cleanup cases; no state mutation from inspecting advice. |
| R2 | Configuration-only Copilot plus Cursor; Cursor-only control; no default selection of unavailable targets; useful reason; whitespace executable, nil installer and unreadable-config reason precedence; scope-specific executable policy; explicit target refusal; terminal/browser shared projection; no writes on refused preparation. |
| R3 | Public import installation failure, sparse/no native result, healthy peer and unattempted peer where applicable; correct aliases and labels; saved/disabled/unwritable logs; classified public error; original agreement bytes/pins and native JSON facts preserved; before-transfer diagnostic clearly labelled; post-publication cancellation/output failure; same-scope locked convergence without selector lookup. |
| R4 | Two initial failures followed by one successful or failed selected retry; earlier unresolved agent visible and exit nonzero, including decline/cancel; latest-attempt per-agent verification truthful; all-recovered success unchanged; no retry after unclosed process; machine output/native result unchanged. |
| R5 | Actual public terminal cards with explicit targets and no extra prompt; capture automatic default-Yes and actual Enter/No/Esc behavior; no mutation before required automatic-selection consent; stale queued Enter, cancellation, plain/JSON/nonterminal/yes/dry-run regressions. |

Use real command/installer composition and maintained PTY/HTTPS fixtures for the
user journeys. Label controlled vendor/source seams. A fixture, compiled binary
or successful job header does not prove that a genuine native case executed.

## Verification and integration sequence

1. Complete and record three successive plan reviews, revising the plan after
   each substantive finding before implementation begins.
2. Implement the independent slices with disjoint file ownership; review the
   integrated diff and test their shared output/consent boundaries.
3. Run focused regression journeys and race checks with the pinned Go toolchain,
   then the relevant lint/core/full-CLI gates. Keep the repository clean outside
   the intended changes. Report unsupported local host prerequisites separately.
4. Inspect actual final-head Required/Core, Terminal UI on Linux/macOS/Windows,
   package-manager E2E on all four platforms and affected genuine native jobs.
   Close independent review findings and fix actual failures without weakening
   checks or retrying a queued/running job.
5. Merge the qualified exact head using an expected-head check. Verify the merged
   commit/tree and applicable post-merge checks. Record final evidence in the PR;
   parent-head passes and skipped/queued/canceled jobs are not final qualification.

## Estimate

| Slice | Production LOC | Test LOC | Complexity / 10 | Expected reliability / 10 | Design confidence / 10 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Retry context | 20–45 | 70–120 | 3 | 9 | 8 |
| Skills availability | 15–35 | 60–100 | 3 | 9 | 9 |
| Transfer results | 60–100 | 120–190 | 5 | 8 | 8 |
| Retry summary | 30–60 | 70–120 | 4 | 9 | 8 |
| Explicit-target cards | 10–25 | 70–120 | 4 | 9 | 8 |
| Total | 135–265 | 390–650 | 4 | 8 | 8 |

Estimates describe cohesive changes, not quotas. Reuse existing tests/owners where
they already prove a contract; add checks only for the demonstrated gaps.

## Plan review ledger

### Pass 1 — architecture and public contracts

Complete: independent architecture review by `retry_context` on the initial plan.
The revised design now chooses original-command retry prose and JSON omission;
defines the scope-bound installer/nil boundary; carries authoritative binding
outcomes through transfer completion; keeps outstanding Skills failures in human
context; and separates rich presentation from confirmation policy. Pass 2 below
corrects the initially mistaken explicit-target default-No premise.
Additional transfer preparation clarified post-publication recovery and removed
the nonexistent public copy command from acceptance. No additional registry,
serializer, native status or transaction owner is needed.

### Pass 2 — user journeys and failure boundaries

Complete: independent journey/failure review by `skills_consistency` after the
pass-1 revision. Added explicit nil-installer, whitespace-executable and reason
precedence checks; applied outstanding Skills context to every subsequent attempt
including failed retry followed by decline/cancel. During this pass, root traced
the actual public saved-add caller and existing consent test: explicit `--target`
automatically confirms through `mutationConfirmed`, rather than prompting with
default No. Corrected R5 to preserve that existing contract and improve cards
without introducing a new consent step. Automatic add keeps default Yes.

### Pass 3 — acceptance and implementation readiness

Complete: independent acceptance/readiness review by `transfer_consistency` after
the pass-2 revision. The reviewer verified the public R5 call chain and existing
consent test, and required separate treatment of derived confirmation versus
explicit `--yes`, with authority checked before a rich prompt. The existing
`mutationConfirmed` helper and explicit-enable exception remain untouched.
Transfer acceptance can reuse the committed-binding diagnostic fixture and the
public full-graph import/locked-convergence journey. All three sequential passes
and required corrections are recorded; implementation may begin.

### Implementation clarification

Tracing R2's Project entrypoint found an earlier namespace guard: a nil installer
returns a context error before availability projection. Preserve that refusal,
rather than assuming unavailable Project rows can be produced. This narrows the
test expectation and does not weaken the guard or change the approved design.

## Implementation and independent review

The five slices are implemented through the existing owners described above.
R1 removes the incomplete command reconstruction helpers; the public optional
field remains compatible and unset. R2 applies scoped executable policy only
after existing support/detection guards. R3 keeps binding provenance private to
the shared human projection, with unchanged native JSON. R4 forwards the existing
outstanding-agent labels only to human presentation. R5 extends detached plan
facts/cards without changing confirmation authority, and the existing public PTY
journey now also builds on Darwin.

Independent cross-review found no blocking production issues: `retry_context`
reviewed R3/R4; `transfer_consistency` reviewed R1/R5; `skills_consistency` reviewed
R1/R3. These are independent agent reviews, not a claim of a submitted GitHub
APPROVED review. Root owns integration, actual execution and final qualification.

Initial focused executions exposed test-fixture assumptions, corrected before
qualification: a missing explicit package subpath invoked Git discovery; a
pre-consent plan row was mistaken for a final native result; a Project test kept
its managed directory outside the project; and a failed-retry test declined the
changed-plan review before the intended failure. No production containment or
consent rule was relaxed to pass these tests. Final verification evidence belongs
in the PR, tied to the actual qualified head and merge tree.

## Qualification checkpoint — 2026-12-11

The complete focused race selection on implementation commit
`f609ed1536dc5a26cf153d603664348a39434904` passed: 26 top-level tests and 64
subtests, no failures, skips or races; package execution took 27.343 seconds.
The JSONL evidence digest is
`9630fc0b4d0a64628027c85cf766889b995637d1c44a3553e6f379abd4268d64`.
Commit `be6cfa934a1a8191e62c4cf2a9d7b7a5b7ad7277` subsequently clarified
the import recovery flags and its assertion; independent final diff review
approved that clarification. Final-head execution remains a separate gate.

The broad local core attempt is not qualification. This executor lacks the
procfs child-observation interface required by guarded Git acquisition and
denies Unix-domain socket creation. Temporary Project profiles also inherited
an unrelated ancestor repository when placed under the workspace; subsequent
local runs use a task-specific directory under `/tmp`. An existing OpenCode
wall-clock deadline check overran during observed host load 31 with only 1.5 GB
available memory. Parallel lint was stopped, and further local gates run
sequentially. None of these observations changes a product guard, assertion,
timeout or supported-host acceptance criterion.

Use the repository's documented `ci:github-hosted` PR route for final hosted
qualification, as for #1194. The existing
[package-manager E2E instructions](../testing/package-manager-e2e.md#ci-and-local-macos-execution)
explain that label selection is captured by the triggering event and that a
legitimate follow-up documentation/test commit applies it on synchronization.
This checkpoint records actual evidence and limits; it does not call queued,
skipped, canceled or unsupported-host cases a PASS. The PR retains the final
run URLs, actual case results, merge identity and post-merge verification.

## CI finding — patched Go toolchain

The first [hosted vulnerability job](https://github.com/777genius/universal-agent-plugins/actions/runs/48810430345/job/150072051304)
on `399aee27` failed with reachable standard
library findings `GO-2026-7049`, `GO-2026-7051` and `GO-2026-7052` under
Go 1.26.11. The [official Go 1.26.12 release](https://go.dev/doc/devel/release#go1.26.0)
fixes these findings. This is an
actual qualification failure; changing only the scanner's compiler would leave
production builds on the affected version.

Reuse the isolated version-only security change
`03c812819b4c5640ceaadf94c0906775d7005335` from the separately owned #1192, without
its installation-continuation implementation. Align the six module/workspace
toolchain selections, active build/release/CI compiler pins, and exact-version
validators. Review found additional current-source Firebase, Cline and Project
research/runtime compiler pins plus a Qoder caller; align those too. Correct
the existing Kiro/Windsurf admission fixtures with the new healthy version and
keep rejection of the old compiler. No timeout, containment or admission rule
changes are needed.

Frozen VS Code source and dedicated fixtures remain untouched. Historical
authoring baselines, the hash-bound original Devin Global distribution and its
old-branch-only workflow, and the separately pinned Kiro ACP research capture
retain their recorded compiler identities. They are separate evidence boundaries,
not new release artifacts or qualification of the patched current build.

Verify the exact-version Python contracts and the six-module vulnerability scan
with the officially checksum-verified Go 1.26.12 distribution. Publish the reviewed
patch, then qualify the actual new head with focused race/PTY journeys, relevant
lint, package-manager E2E and hosted platform/native gates. Earlier `399aee27`
passes remain predecessor evidence. Do not suppress vulnerability findings or
reuse queued/skipped predecessor jobs as final-head proof.

Independent review of the applied security diff found no blocking issue. The
shared Kimi probe compiler check is not called by the frozen VS Code builder.
All six local vulnerability scans and eight existing exact-version contract
tests passed on the prepared Go 1.26.12 source. These are pre-publication
checks; the new commit still requires its own final-head qualification.
