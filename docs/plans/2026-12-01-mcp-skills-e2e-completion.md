# MCP and Skills: finish the existing installation E2E

Status: implementation and qualification plan; not a completion claim.
Owner instruction: 1 December 2026 — implement end to end, write a detailed plan
first, and stay within the existing scope.

## 1. Result and boundaries

Finish the existing public `agentplugins` installation lifecycle and its
outstanding, source-bound qualification. Preserve the existing CLI, ownership,
scope, source identity, recovery and native-client contracts. Reuse the current
installer and test suites. Add code only for an observed defect or a concrete
missing acceptance assertion.

This work does not authorize a new feature or a new CLI release. In particular,
it excludes deferred Skill-resource diagnostics/MCP probe (#1114), frozen VS Code
(#530), Codex credential forwarding (#832), source-installed Hermes Project MCP
(#942), the preserved legacy generator transaction (#1154/#858), a root MCP
proxy, automatic arbitrary Skill runtime setup, enterprise-policy expansion,
stack upgrades, signing changes, tags and public publication.

The existing PRs retain their own scope. Do not combine unrelated work merely to
reduce PR count, create a duplicate implementation, or overwrite a moving branch.
Reviewers are not requested without a separate owner instruction. Perform code
review directly and use the repository's normal merge requirements.

## 2. Starting evidence, not assumed completion

The source baseline inspected is `209153163d93b3e5db9542079f86e79e7704ab18`.
Always re-read live refs, changes, reviews and checks before a write or merge.

| Item | Starting state | Remaining responsibility |
| --- | --- | --- |
| #1078, #1152, #1153 | Merged | Preserve their behavior; do not count their already-written diff as new work |
| #1162 | Draft, `ecceeb3877674acd789ae4022685fb11cd491b53` when inspected | Review and qualify unreadable/replaced native-root handling, ordinary regressions and affected native audit lanes |
| #1161 | Open, `6e37979069a4a32b5f45c8eb86e9b48d9572869b` | Finish Pi qualification and applicable CI; preserve the distinction between 1.4 component checks and 1.5 trust-only checks |
| #1163 | Active independent follow-up, `d2c3d119ef1b35cbfcd301853ab1cfdb32fe8964` when inspected | Track the unresolved Windows production guarantee; a test-only PR does not establish remediation |
| Kimi Windows historical audit | Three unresolved observations recorded in #1162 | Classify readiness, repeat-log mutation and oversized unscanned cache evidence separately; no unsupported success claim |

The baseline Package Manager run
[46677254074](https://github.com/777genius/universal-agent-plugins/actions/runs/46677254074)
has six successful platform jobs. Published Marketing run
[46677254170](https://github.com/777genius/universal-agent-plugins/actions/runs/46677254170)
has six successful client lifecycle jobs using npm 0.1.116. The latter is evidence
for published bytes, not certification of later source changes.

A workflow title or successful dispatcher is insufficient. For example, baseline
live-audit run 46677367392 selected current-source Cline/Windows and skipped its
full matrix. Exact-source run 46677254055 ran harness units while skipping the
public matrix. Neither establishes the omitted scenarios.

## 3. Invariants to preserve

- User and Project A/B scopes remain isolated, including foreign settings,
  unowned files, retained data and native profiles.
- Repeat installation performs no unexplained managed mutation. A permitted
  native log observation requires the existing exact client/version/platform
  proof; it is not a general mutable-cache allowance.
- Update selects the explicitly requested source. Repair uses the recorded
  immutable source and restores only owned state. It must not resolve a new
  version merely because the source moved.
- Removal checks actual state and foreign bytes as well as receipts. Missing,
  unreadable, replaced, partially enumerated and genuinely empty roots are
  distinct observations. Uncertainty cannot become a clean removal result.
- Failed or interrupted work retains truthful partial/recovery state. Do not
  invent global rollback across independently committed targets.
- Installer preparation, native discovery, activation, authentication and MCP
  protocol execution remain separate facts. `Prepared` is never relabelled
  `Ready` merely to satisfy a test.
- Preserve bounded reads, native identity checks, source pins, refusal rules,
  lock ordering, receipts and cleanup requirements. No wildcard cache exclusion,
  increased timeout, disabled assertion, synthetic login or expanded trust grant.

## 4. Workstream A — native-root removal evidence (#1162)

Code ownership remains in `scripts/live-install-audit.py`; focused coverage stays
in the existing audit test modules. No installer API or client adapter change is
needed solely to correct an audit result.

1. Review the final diff against current main and all callers of `snapshot` and
   `native_identity_residuals`. Check both ordinary and directory-aware snapshots.
   Residual qualification consumes ordinary native snapshots; directory-aware
   snapshots are comparison inputs and may contain a valid absent-root marker.
   Do not silently broaden the residual API to accept value-less comparison keys.
2. Preserve a root-kind negative observation when access later returns. Replacing
   an observed file/link with a directory does not retroactively enumerate it.
3. Recheck current root metadata conservatively: a metadata error or unexpected
   non-directory must not prove absence.
4. Verify ordinary acceptance cases: complete readable inventory detects owned
   residue; a genuinely absent root is clean; a complete empty directory is
   clean; an incomplete observation remains a refusal until a fresh complete
   observation establishes the result.
5. Use inert temporary files and mocked unavailable metadata for focused tests.
   Do not introduce a vulnerability demonstration or privileged test setup.
6. Run the focused regression cases first, then the existing affected audit suite
   and current-source native lanes. Do not expand the test inventory without a
   concrete untested behavior.
7. Address still-valid review findings and update the PR description with actual
   commands/results. Merge only the reviewed final head after applicable checks.

## 5. Workstream B — Kimi evidence and supported behavior

Relevant ownership: `install/integrationctl/agentplugins/clients/kimi/skill_completion.go`, the Kimi audit helpers in
`scripts/live-install-audit.py`, `test_kimi_repeat_log_audit.py`,
`test_kimi_stable_project_audit_policy.py`, and the existing
`kimi-stable-project-native-e2e.yml` workflow.

The current finite positive lane uses genuine pinned Kimi 2.5.2 on Linux for 30
Project Skills without model calls. Require its current-source report to prove
native observation, public Ready state, repeat integrity, removal and preserved
sentinels for the actual cases. A successful unit postchecker is not that report.

Treat the historical Windows observations individually:

| Observation | Required decision |
| --- | --- |
| Prepared instead of Ready | Identify exact component/client/version/scope. Pure-Skill completion and intentionally Prepared MCP are different contracts. Fix only a demonstrated supported-path defect. |
| Native log mutation on repeat | Windows is deliberately excluded from the existing log-proof eligibility function. Preserve that refusal; do not add Windows to an allowlist without independently supported native evidence and a reviewed contract. |
| Oversized unscanned cache members | Preserve the existing 1 MiB bound and negative evidence. Filename or size alone cannot establish harmless content or complete removal. |

A Linux pass does not close Windows findings. If current evidence cannot satisfy
the Windows gates, retain them explicitly as unresolved; do not report complete
cross-platform Kimi qualification or silently broaden this plan to implement a
new native observation mechanism.

## 6. Workstream C — Pi qualification (#1161)

1. Preserve the existing Pi 1.4.0 three-OS native/component cells and their pins.
2. Qualify the added Pi 1.5.0 three-OS project-trust cells using the same existing
   lifecycle. Do not claim 1.5 component/MCP coverage from trust-only results.
3. Inspect executed steps and actual reports. Pi 1.4 component evidence must show
   the promised Skill behavior and stdio/HTTP MCP initialize/list/call. A missing
   component report or a step prevented by an earlier failure is missing proof.
4. Classify unrelated same-head CI failures from actual logs. A runner filesystem
   requirement must not be waived or blamed on the Pi change without evidence.
5. Fix only a necessary scoped CI/fixture defect, then complete normal review,
   merge and applicable postmerge checks.

## 7. Workstream D — Windows production follow-up (#1163)

This branch is being changed independently. Do not concurrently edit its test or
workflow files. Re-read its head before consuming any result.

The acceptance question is the production filesystem guarantee and its normal
compatibility, not whether a diagnostic test compiles. Inspect the production
defense and refusal/cleanup semantics statically. Retain the unresolved status
until a concrete production correction, or a substantiated finding that the
existing defense already supplies the guarantee, and applicable verified results
support closure. A failed setup, arbitrary unrelated error, or test-only diff cannot
establish that guarantee. This completion plan does not add or improve exploit
reproduction, foreign-principal attack procedures or privileged environment setup.

Independent ordinary validation must preserve successful authorized publication,
precise failure reporting, original destination bytes on refusal, staging
cleanup, and the existing supported reader/recovery behavior. If the resolution
would change the public contract or threat model, stop that decision at a
concrete reviewable proposal rather than silently weakening the guarantee.

## 8. Verification matrix and evidence ownership

| Contract | Existing verification | Required proof |
| --- | --- | --- |
| Install/repeat/update/exact-pin repair/remove | Package Manager E2E | Complete cases, state/lock/source agreement and actual file results |
| Transfer and scope isolation | Existing lifecycle catalog | Cold restore, User/Project A/B isolation, foreign-byte and retained-data checks |
| Partial failure and recovery | Affected existing transaction/native tests | Truthful partial state and retry against the retained source; no invented all-target rollback |
| Native removal audit | #1162 focused tests and affected audit lanes | Incomplete roots remain inconclusive/refused, never clean absence; complete post-removal observations are clean |
| Kimi supported Skills | Existing current-source 2.5.2 Linux lane | All 30 positive cases plus required repeat/removal/source assertions |
| Pi | Existing 1.4 component cells and 1.5 trust cells | Genuine per-OS reports, exact version and executed phase |
| Integration | Applicable Required/Core/native/package checks | Final merged source SHA, not an earlier PR head |

For each accepted result record: repository/source SHA, harness SHA if different,
binary provenance, client version, OS/architecture, scope/component, run/attempt,
job, case inventory, skips and failures. Inspect original reports when the gate
depends on their contents. Never copy credentials or private profile contents into
public evidence; retain bounded classifications and existing redacted receipts.

The restricted-host package-manager archive subset remains explicitly partial.
Standard source PR and deep/main matrices select different platform sets; report
the actual set. Do not repeat already-qualified unrelated suites just for a larger
green count. Applicable successful checks on the actual merged SHA may be reused;
there is no blanket rerun of unrelated historical suites. Queued/running checks
require ordinary waiting, not blind reruns.

## 9. Execution and change control

1. Finish two review rounds of this plan and record substantive corrections.
2. Publish the plan before implementation. Documentation may go directly to main
   under the existing owner authorization; product changes stay in their scoped
   PRs. No new duplicate PR is needed for already implemented changes.
3. Work on isolated checkouts. Before every write, compare live branch heads,
   current code and overlapping changes. Reject stale updates; never force away
   another worker's commits.
4. Review/fix #1162 and qualify it with the existing tests. Diagnose Kimi and Pi
   independently while applicable CI runs. Keep #1163 as an explicit dependency.
5. Commit and push each cohesive verified change promptly. Continue independent
   work while CI runs, then inspect results before integration.
6. For relevant Go changes, use the pinned toolchain, `make lint` and
   `make test-core`, plus vet/generated checks when the applicable repository
   gates require them and affected native/rollback/platform gates. An unavailable local
   toolchain is not a local PASS; use the normal hosted lane without downgrading.
7. Review the final diff at least twice, resolve applicable findings, use normal
   merge rules, and inspect applicable postmerge results.

## 10. Completion and estimates

The completion report must distinguish implemented, executed/pass, intentional
unsupported/prepared behavior, and unresolved work. Every item above needs a
source-backed result or an explicit unresolved entry. A full-completion claim is
not allowed while an in-scope production guarantee or required scenario remains
unqualified. Source integration does not authorize or prove a new release.

The earlier 1,000–3,000-line estimate was a planning reserve, not an accepted
change budget or a quota. Workstream A currently requires no new installer
production code; its existing audit fix is already written. No new Kimi product
change is justified without a supported-path failure. Estimate each concrete
correction after diagnosis. The Windows production decision remains uncertain;
the earlier range does not authorize expanding its contract or implementation.

Complexity: 6/10. Confidence in ordinary lifecycle/audit plan: 8/10. Confidence in
the unresolved Windows production estimate: 5/10. Reliability is accepted through
the observable invariants and executed gates above, not a subjective score.

## 11. Plan review record

Round 1 — source and scope review: reused the existing lifecycle catalog;
separated composed fixtures from genuine native evidence; preserved Pi 1.4
components versus 1.5 trust-only qualification; excluded all owner-HOLD work.

Round 2 — independent review of this document: retained explicit version/phase
boundaries; clarified inconclusive-root wording and the ordinary-snapshot input
contract; made line estimates defect-driven rather than an implementation quota;
allowed a substantiated existing-defense conclusion instead of requiring
unnecessary production code; and kept verification scoped to applicable gates.
