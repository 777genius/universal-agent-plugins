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

## R6 — Pi saved-installation scope oracle

The current-source Pi 72-case signed TEST-only qualification failed on both
[Windows shard 1](https://github.com/777genius/universal-agent-plugins/actions/runs/48823942627/job/150119956750)
and [Ubuntu shard 1](https://github.com/777genius/universal-agent-plugins/actions/runs/48823942627/job/150119957141)
at `chrome-devtools-bridge@3/project` on `fb9f5dc0`. User scope passed first.
The assertion compares the complete foreign Project B and User native trees,
but reports no changed path; the complete-shard report is correctly absent
after the failed lifecycle.

Two independent source reviews traced an existing documented effect: a
confirmed Pi Project activation records exact managed resources through UAP's
User `extensions/agentplugins-project-trust` hook. The reviewed plan discloses
that User-profile write. Removing the last managed project installation revokes
its record and hook, while the native writer's lock files and empty hook
directory remain. The production implementation and the failing assertions are
unchanged from `01098564`; the unconditional whole-User equality does not model
this trust lifecycle. The same stale removal assertion also exists in the upstream
saved-installation fixture.

### Scope and estimate

Use one shared test-only oracle for these two saved-installation fixtures.
Initial estimate: **230–420 test LOC, 0 production LOC**. The reviewed implementation
is approximately **800 test LOC, 0 production LOC**: exact scope/digest ownership,
portable hardlink checks, negative controls, and an actual public archive journey
require more coverage than the initial helper-only estimate. Complexity **6/10**,
reliability **9/10**, confidence **9/10** after the two-platform failure and
independent causal reviews. Actual execution must confirm the precise observed
delta and all supported platform lifecycles before qualification.

### Acceptance

1. Keep complete byte/mode equality for Project B. User-scope installation must
   also preserve the entire other Project tree.
2. For Project scope, preserve every foreign User entry. Admit only the exact
   disclosed hook directory, hook, record, and the two known native writer lock
   files, with checked file types, modes and contents. Reject extra paths.
3. Pin the exact current hook bytes independently. Strictly validate the record's
   schema, sole selected canonical project, every active managed artifact and
   its exact owned resource names and digests against saved bindings and actual
   installed bytes. Reject duplicate/unknown/trailing JSON and additional owners
   or projects.
4. Locked replay must preserve the complete post-install User trust state and
   every foreign tree. Removal must revoke the selected project's hook/record
   and leave only the precisely validated empty-directory/lock footprint.
5. Add bounded diagnostics containing changed relative paths, modes and hashes.
   Add negative controls for foreign mutation, extra paths, altered hook,
   incorrect project/owner/resource digest, and incomplete revocation. Keep the
   existing signed-source pins and whole-shard completion requirements.
6. Review the implemented oracle independently, run its meaningful local
   positive/negative controls and affected Pi trust contracts, then qualify all
   nine existing Pi 72-case OS/shard cells on the new candidate. The original
   UX/PTY, lint, security and platform/native gates also remain part of final
   candidate verification. Earlier `fb9f5dc0` passes retain their original head.

`transfer_consistency` owns the test implementation; `retry_context` reviews
its isolation and false-PASS boundaries. Root owns integration and execution.
The design review requires an exact validated footprint and preserves the
complete foreign-state assertions throughout.

### Implementation review and local evidence

The oracle pins the exact hook digest, derives expected trust records independently
from saved bindings and fresh installed bytes, and validates the managed-package
receipt separately. Independent review found and corrected mode validation and
same-byte hardlink gaps; bounded stable reads and platform-specific link-count
checks now reject both. Locked replay compares the complete post-install tree;
last removal permits only the existing empty directory and zero-byte lock files.
Neither production trust code nor signed-source/report acceptance was changed.

Six existing Pi trust contracts passed locally with race checks. The final local
oracle run executed six roots and 24 subtests successfully, including actual
production saved add from an HTTPS archive, locked replay and removal. That run
also included the R7 Git-based fixture below, which was refused by this executor's
process-observation guard before reaching the changed assertion. The combined
command therefore exited 1 and is not a passing package gate. These are working
source checks; all source/platform cases still require the published candidate.

## R7 — executable authority in a positive Skills fixture

Hosted Coverage, Required and Darwin Terminal jobs exposed the same positive
Project Skills fixture: it marked Claude/Codex/Gemini detected but supplied no
executable path. R2 correctly refuses those CLI-only targets. The fixture now
supplies `os.Executable()` as actual executable authority; reading these choices
does not launch that executable. Unsafe paths, unsupported ChatGPT, namespace
guards, read-only assertions and separate missing-executable negative controls
remain intact. The equivalent remote fix in `b87f4059` is retained verbatim.

Change: **8 test LOC, 0 production LOC**. Complexity **1/10**, reliability **9/10**,
confidence **9/10**. The local Git acquisition guard refuses this fixture on the
restricted executor; a successful supported-host run is required. The five actual
Darwin public PTY cases passed before the unrelated fixture failure, but that
failed job is not qualification of the complete terminal gate.

## R8 — bounded OpenCode SDK qualification lifecycle

The OpenCode SDK native-contract job on `fb9f5dc0` was canceled at its 15-minute
budget. Its retained logs show the pinned native V1 server listening, followed
by an approximately 89-second cold project dependency bootstrap. The harness
used a 10-second first session request and then unbounded process/provider cleanup;
the artifact has no successful native qualification receipt. This establishes a
harness failure, not successful native execution or a production CLI regression.

Keep changes within the existing SDK qualification harness:

1. Supervise only the owned detached Linux process group. Bound TERM and KILL
   phases, confirm group/capture closure, and bound provider/request cleanup.
   Record cleanup evidence without searching for or terminating unrelated processes.
2. Record the original execution error before cleanup. Observe asynchronous
   provider errors immediately and retain them; cleanup/evidence errors must not
   replace the original cause or create a passing receipt.
3. Add an explicit 120-second installed-fixture preparation phase inside the
   unchanged 15-minute job. Each real V1/V2 project-context REST probe remains
   bounded by 10 seconds and the shared phase deadline. Require the exact selected
   directory and matching project/generation plugin-loaded evidence. Do not seed
   dependencies, fabricate events or change the inherited native fixture flags.
4. After preparation, keep the existing 30-second readiness/fact budgets and
   ordinary 10-second REST budget. Replace main's temporary 60-second first V1
   session exception with the explicit preparation phase. This qualifies a
   prepared installed SDK fixture; it does not claim a 30-second cold startup.
5. Exercise real child/process-group/provider cleanup and failure preservation,
   then run the existing packed SDK contracts and native V1/V2 qualification.
   A passing helper test cannot substitute for the native job.

Initial estimate: **220–380 harness LOC and 120–220 test LOC**. The final helper
is **138 LOC**, with approximately **60 changed caller LOC**, **181 test LOC** and
a short harness README addition; no production SDK/client changes. Complexity
**6/10**, reliability **8/10**, confidence **8/10**
pending actual native execution. The shared node-or-bun contract does not own
server supervision, streaming capture or detached descendant cleanup; this
narrow existing-harness exception is documented at the helper. No separate
framework or production runner is introduced.

Independent review corrected unobserved asynchronous provider rejections. Root's
integration review also found that setup before child creation could leave the
provider listening after an error. The same cleanup scope now begins before
listen, covers all later setup, and admits an absent child without inventing a
native-process closure. Real provider setup-failure and occupied-port cases
preserve the unrelated listener. The complete SDK Node suite passed **169/169**
tests without skips or cancellations; the log digest is
`7ebd6396c6439cbf553c5db3922ab9723324bf5327f03ce4a0390157b021a62a`.
Native V1/V2 execution and hosted TypeScript checking remain required.

## Integration checkpoint

Main advanced through #1192 and the native validation fixes in #1182. The normal
merge `1b7d4baa85befae843afb86f22bda5c5fff50b36` integrates
`53b848e882afd8f0b95b295fab1740c828e69e01`, preserving
existing-installation continuation, native ownership and detection advice. The
only textual conflict concerns old-compiler negative fixtures: retain current
1.26.12 acceptance and explicit rejection of both 1.26.11 and 1.26.10.

Independent overlap review found no conflicting owner for R1/R3/R5. The shared
saved dependency preparation and result paths still need actual integrated
tests. Previously successful `fb9f5dc0` checks remain predecessor evidence;
the merged source, R6/R7/R8 changes and final commit need their own results.

The integrated local Go attempt was terminated with `compile: signal: killed`;
the archive case in that same command was also killed. A sequential retry with
a lower compiler memory target was killed before tests. These attempts provide
no passing Go gate and do not change the required race/platform checks. The two
conflict-resolution compiler-version tests passed locally; supported-host CI
must execute the complete integrated CLI and native cases on the final commit.

## R9: review corrections at the final qualification boundary

Three review findings on the integrated implementation require small corrections
before merge. Keep the original scope and all existing acceptance gates.

1. When saved add already has consent through explicit targets, an unavailable
   optional rich-review factory must fall back to the ordinary plan. Suppress
   only `ErrPromptUnavailable` with established consent; preserve mandatory
   confirmation, native-enable consent, cancellation and all other errors.
   Validate the public command with the real prompt factory on redirected
   streams: accepted explicit targets persist the real disposable installation
   and saved intent; missing consent leaves both unchanged and input unread.
2. Join the PTY command and then drain its final output before asserting the
   preview in queued-input and explicit-target journeys. Reuse the existing
   capture helper. Preserve all five keyboard journeys, preview-before-consent,
   no-write-before-consent and terminal-restoration assertions.
3. Decode carriage returns in the Pi test fixture as Go raw-string literals do.
   Normalize only the extracted source literal and retain the fixed hook digest.
   Test LF, CRLF and raw carriage returns against that pin; an installed hook
   containing CRLF must still be rejected by the unchanged byte-exact oracle.

Expected change: **5 production LOC and about 170 test LOC**, with no new
production abstraction. Complexity **2/10**, reliability **9/10**, confidence
**9/10** pending serial race/PTTY tests, full lint and final hosted gates.
Cross-review the corrections independently, then publish them together.

The later `cdc348ac` source passed the complete unchanged lint gate, focused Go
race/PTTY suite (42 root tests plus 113 subtests), all 169 SDK Node tests and
native TypeScript checking. The `cacf568a` macOS Intel package-manager report
also passed all 23 phases, with no exclusions; it explicitly does not qualify
native agent runtime execution. These results remain predecessor evidence once
R9 is published. The new candidate still needs its own applicable qualification.

## R10 — finish current-source qualification without hiding flaky failures

On `b7c1fd3b`, 182 checks succeeded, seven conditional checks were skipped and
one Windows Kimi audit failed. The shared build/security repair #1197 is now in
main as `d46ddae4`; merging that base with the candidate produces the unchanged
candidate tree `1088c043`. No extra integration commit is needed for those bytes.

Review pass 1 inspected actual failed attempts and retained artifacts rather
than only the final badges. It found three bounded qualification defects:

1. Windows Kimi 2.3.2 completes add, repeat and removal, but its audit refuses
   the changed vendor log and three large vendor cache members. Admit the log
   only through the existing held-file append proof, including unchanged
   protected scope and post-list checks. Extend the existing pinned SEA asset
   evidence owner to scan only its three independently verified cache members
   with bounded held reads. Preserve the generic 1 MiB limit, exact source,
   Skill/lock bytes, foreign sentinels, ownership and removal assertions. Unknown
   or altered cache content must still fail; never exempt the cache directory.
2. Windows Terminal attempts 1 and 2 exhaust the 50-minute outer job after their
   focused/ConPTY tests and the two long CLI packages pass. Attempt 3 passes on
   identical source. Increase only the Windows job envelope to 65 minutes for
   serial package tests plus cold compilation; retain every inner deadline and
   command. Linux/macOS job budgets remain unchanged.
3. OpenCode SDK V1 first preparation exceeds 120 seconds; a second attempt takes
   104 seconds. The workflow prepares an isolated npm cache, but the native host
   environment drops its location. Give the host that same task-owned cache,
   preserving a fresh home, real vendor bootstrap, the environment allowlist,
   120-second preparation, 30-second readiness and 10-second request budgets.
   This fixes a demonstrated configuration mismatch; the old timeout log does
   not establish that it was the sole cause of the delay.

Review pass 2 checks the proposed changes against the existing owners and
negative controls: no blanket vendor-file exclusions, environment inheritance,
timeout suppression, new runner or fabricated readiness. Review pass 3 must
independently inspect the implemented diff and test results before publication.

Estimate: **150–250 audit/harness LOC and 150–250 regression-test LOC**, plus
the outer job budget and a strict Windows Kimi contract step. Complexity **5/10**, reliability **8/10**,
confidence **8/10**, pending genuine Windows Kimi and SDK qualification.
Run the existing Python audit suites and SDK tests, then publish one reviewed
candidate and verify its affected hosted gates. Failed predecessor attempts
remain failures; a report-only artifact is not successful native execution.

Pass 3 independently reviewed the complete implemented audit and workflow diff.
Root review caught a Windows fixture that used all-backslash paths while the
real snapshot uses `root.name + "/" + platform_relative_path`; the fixture now
matches the real contract. A second negative control changes the first asset
while reading the second and verifies that the final metadata check refuses it.
Six controlled `do_case` journeys use the real cache qualifier: only complete
cleanup passes; failed cleanup, retained Skill/lock/registration and wrong source
remain failures. The original content-identity predicate is preserved verbatim
in its shared helper, and the `0600` workspace-lock guard is unchanged.

Local checks on this working candidate: the complete three Python suites finish
with 506 PASS and 20 platform skips out of 526 tests, without failures or errors
(251.592 seconds). The exact Windows contract selection passes 18 tests on Linux
(not Windows qualification); SDK checks pass 169 tests,
native TypeScript checking and all four packed compatibility cells. A real
OpenCode V2 2.0.32 run passes all nine scenarios and closes its owned process.
The real V1 1.19.3 attempt remains FAIL: eight scenarios complete, but registry
`ECONNREFUSED` during native dependency bootstrap causes reload to miss its
unchanged deadline. Its failed result and successful cleanup are retained;
hosted V1 and Windows execution remain required on the published commit.

## R11 — provision the real V1 bootstrap dependency explicitly

The fresh `e069ea23` SDK run `48975206497` still fails before loading the
qualification plugin: the first V1 `/path` preparation exceeds 120 seconds.
Its log reaches the project configuration once, then records no further
bootstrap progress. Owned-host cleanup succeeds; V2 is not attempted. Keep
this failure distinct from the predecessor's successful retry and the local
registry error. The hosted artifact does not identify the stalled operation.

Review pass 1 follows the pinned OpenCode 1.19.3 implementation at upstream
commit `e3c4eb242585dcd77be1a867391b7c25fd47ce52`. Native configuration installs
`@opencode-ai/plugin@1.19.3` and plugin initialization waits for those native
dependencies. The existing fixture tools command explicitly provisions the V2
plugin package but omits this V1 counterpart. A cached tarball from `npm ci`
does not establish that the registry package metadata needed by this bootstrap
is present in the shared task cache.

The first local experiment added that package to the shared tools installation.
Its metadata/tarball integrity checks passed, and passive file observation
confirmed that the actual native host read the task cache. V1 still timed out
without reading the watched plugin tarball. Review also found that this addition
changed the shared `effect` resolution to V1's beta version despite the V2
client's exact 4.0.1 peer requirement. A passing V2 experiment does not justify
keeping that incompatible dependency graph.

The pinned Arborist resolver explains a further provisioning mismatch: native
installation resolves optional peer metadata, whereas the existing tools
command uses `--legacy-peer-deps`. The three `@opentui` peer package metadata
entries were absent even after adding the V1 plugin. Source review places audit
after ideal-tree resolution. Align the demonstrated peer-resolution difference
without changing the native audit configuration; the retained trace does not
prove every internal bootstrap phase.

An ordinary isolated npm install is also insufficient: local npm 11.21.3 uses
Arborist 9.9.4, which skips absent optional peers; native V1 pins Arborist 9.4.0,
which resolves their metadata. That precondition failure was detected before
starting another native process.

Use a small fixture-only prerequisite helper with the already pinned Arborist
9.4.0 in the tools graph, rejecting a version mismatch. It prepares the exact
V1 package in a fresh separate prefix with the vendor resolver's peer behavior.
Its cache option is `ROOT/cache/_cacache`, the content-cache path produced by
native npm configuration from `npm_config_cache=ROOT/cache`. Do not mistake an
independent cache layout for warming the cache the native host actually reads.
Keep the original tools installation and V2 dependency graph. Mirror the helper
invocation in the harness README. Fresh HOME/config
directories, native installation itself, all fixture flags and the
120/30/10-second budgets remain. Do not prepopulate native `node_modules`,
fabricate readiness or claim that the hosted timeout's sole cause is proven.

Review pass 2 checks version identity, package metadata/tarball integrity and
the difference between preparing a download cache and seeding native state.
Verify that the optional-peer metadata is acquired before running the revised
candidate with the unchanged V1 assertions. Retain acquisition and native
failures; a fresh attempt is justified by this changed prerequisite setup,
not by hoping the same timeout disappears. Verify V2 on the restored tools
graph. Review pass 3 independently inspects the complete diff and actual
results before publication; hosted current-source evidence remains the merge
gate.

Estimate: **25–35 fixture helper LOC plus workflow/documentation changes**, no
production code or new abstraction. Complexity **3/10**, reliability **8/10**, confidence
**8/10** in correcting prerequisite parity; confidence in eliminating every
bootstrap delay remains unestablished until actual native qualification.

The final helper is 31 lines. Independent review and root verification compare
the executed source copy with the candidate, its packed SDK digest and the raw
event streams. Native TypeScript checking passes. The exact resolver prepares
all four required full-metadata entries with valid cache content integrity;
the plugin's distribution integrity matches both source and prerequisite locks.
The tools tree retains V2's exact `effect@4.0.1` peer and contains no V1 plugin.

Actual final local V1 qualification passes all nine scenarios and six facts:
15.595 seconds of preparation within the unchanged 120-second budget, 21.912
seconds overall, two plugin loads including reload, real installation of
`@opencode-ai/plugin@1.19.3` in its fresh native HOME and owned-host closure.
The isolated observation records reads of the plugin and all three peer
metadata entries. V2 passes the same nine scenarios and six facts, preparing
in 0.776 seconds and finishing in 3.115 seconds with its owned host closed.
Both use packed SDK SHA256
`3022551cbaa4e87d474344946440e057b20be9f3220902b0763f892e8ea257b5`.

Local `models.dev` fetch errors remain recorded (two for V1 and one for V2);
the existing qualification uses a scripted loopback provider. Dependency
installation, reload and fencing pass without suppressing these diagnostics.
The local result file SHA256 is
`458b9d5aa02bb61adfbb2cc634a4d7bd4969180b0dc141229ea534fa4a296ba7`.
These results qualify the tested local candidate, not a future hosted commit;
publish the reviewed source once and retain the actual hosted gates.

## CI resource audit — proposed follow-up policy

The owner asked whether every intermediate PR push needs the full set of
workflows. At 2026-12-12 15:22:41 UTC, the `e069ea23` PR snapshot contains
37 workflows and 189 job records: 156 success, one failure, seven conditional
skips, 20 queued and five running. The 157 successful or failed jobs total 766.9 runner
minutes, excluding queue time and unfinished execution. This is measured
runtime, not elapsed user time or a billing estimate.

Source review confirms duplicate reusable lint and vet execution in Required
and Core, repeated informational coverage, and a Windows 386 compile-only step
repeated in each cross-build leg. Native runtime, PTY/ConPTY and portable package
manager suites have distinct assertions and cannot replace each other.

The proposed order is to remove exact duplicate execution, standardize the
existing Draft/Ready policy, then run expensive affected E2E for the final merge
candidate. Wide catalogue, upstream drift and historical published-package
checks belong in scheduled/release qualification, with affected checks still
required before merging changes to their installer, resolver or harness.
Every push retains fast feedback and the final gate must bind the actual head
and base. A new push invalidates earlier final qualification.

Before narrowing the live cross-platform matrix, cover its platform-specific
inputs explicitly: the current Linux-oriented selector does not select Kimi
for an isolated Windows cache-helper edit. The present unconditional Windows
matrix covers that input; connecting the selector without correcting its
mapping would introduce a gap. `ci:full` is currently a persistent Draft mode,
not a one-shot command, and Ready PR pushes repeat heavy lanes. A manual
dispatch alone is not a replacement for GitHub's required PR status checks.

This audit changes no trigger, matrix, required check, release admission or
current merge criterion. The existing hourly continuation inspects results
and fixes demonstrated failures; it does not rerun successful suites merely
because another hour elapsed.
