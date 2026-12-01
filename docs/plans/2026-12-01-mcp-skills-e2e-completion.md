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
(#942), legacy release-binary publication (#1163), the preserved legacy generator transaction (#1154/#858), a root MCP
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
| #1163 | Active independent follow-up, `d2c3d119ef1b35cbfcd301853ab1cfdb32fe8964` when inspected | Separate legacy release-binary installer; preserve its unresolved status, without adding it to this implementation scope |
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

## 7. Independent work — legacy Windows binary publication (#1163)

The source call graph confines `plugininstall/adapters/fs/publish_windows.go`
to the preserved release-binary installer:

`cli/cmd/plugin-kit-ai/install.go` → `cli/internal/app.InstallRunner` →
`plugininstall.Install` → `plugininstall/usecase` →
`plugininstall/adapters/fs.OS.PublishFileAtomic`.

The public MCP/Skills route uses `cli/internal/agentpluginscli` and the distinct
`install/integrationctl/agentplugins` installer core. No production import of
`plugininstall` was found in that route or standard authoring. The concrete
facade invokes `app.Installer.Apply`. PR #1163 itself identifies its scope as
the A2 security-acceptance follow-up to #1153.

Therefore, this request does not include changing, qualifying or merging #1163.
Its unresolved status is retained; no fix is claimed. An actual repository
required-check failure may still block integration, but shared CI placement alone
does not make a separate product contract part of MCP/Skills implementation.
Do not add vulnerability demonstrations or privileged reproduction fixtures.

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
   independently while applicable CI runs. Leave #1163 with its independent owner;
   its legacy binary-publication contract is outside this implementation scope.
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
correction after diagnosis. The unrelated legacy Windows publication estimate
is excluded; the earlier range does not authorize expanding that contract or
implementation.

Complexity: 6/10. Confidence in the scoped lifecycle/audit plan: 8/10.
Reliability is accepted through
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

## 12. Scoped CI correction from observed Pi qualification failure

The six genuine Pi jobs in
[run 46701118833](https://github.com/777genius/universal-agent-plugins/actions/runs/46701118833)
passed on source `6e37979069a4a32b5f45c8eb86e9b48d9572869b`. The original
nine report archives were inspected: three Pi 1.4.0 component reports and six
version/OS trust reports. Their successful result does not excuse an unrelated
required same-head gate.

Authoring native run
[46701007100](https://github.com/777genius/universal-agent-plugins/actions/runs/46701007100),
Windows amd64 job 142856434697, placed its primary fixture on ReFS. The authoring
contract requires fixed NTFS and a distinct second fixed NTFS filesystem. Keep
that contract and its mandatory test inventory unchanged.

The bounded correction belongs to the existing workflow and its owned-volume
helper only:

1. Select a fresh disposable primary fixture under the runner's existing
   LocalApplicationData parent. Verify the parent and resolve its actual volume
   through an inert file in the owned fixture; require exactly one fixed NTFS
   volume with a usable GUID identity. Never substitute a lexical drive-letter
   guess if this fails.
2. Reuse the existing fresh 256 MiB VHD fixture on both hosted Windows
   architectures. Preserve the image ownership journal, exact image-to-disk
   mapping, RAW/size/system exclusions and repeated identity checks. Its NTFS
   volume must differ from both the system and primary fixture volumes.
3. Keep tests, profiles, temporary files, caches, binaries and primary evidence
   on the qualified root. Keep that evidence outside the VHD so always-run
   detachment and removal preserve both evidence groups.
4. Preserve source SHA, native Go architecture, offline execution, exact test
   inventory, timeout and structured-result gates. Setup shell process
   architecture is not a new product or native-Go requirement.
5. Require ordinary hosted execution and owned-image cleanup on both Windows
   architectures. Static YAML/Bash checks and independent review cannot prove
   native PowerShell/storage behavior. Do not describe prior Pi reports as
   execution of the new fixture commit.

Two independent static reviews confirmed the scope and requested explicit
singleton/GUID proof for the primary volume; one also identified the avoidable
shell-architecture constraint. These corrections are included before push.

## 13. Scope correction after production call-graph review

The initial plan incorrectly promoted #1163 from a related open issue to a
dependency of this request. Root review and an independent scope review checked
the actual production caller chain and corrected sections 1, 2, 7, 9 and 10.
The original user scope takes precedence over that generated-plan assumption.

Evidence: [legacy command](https://github.com/777genius/universal-agent-plugins/blob/209153163d93b3e5db9542079f86e79e7704ab18/cli/cmd/plugin-kit-ai/install.go),
[legacy composition](https://github.com/777genius/universal-agent-plugins/blob/209153163d93b3e5db9542079f86e79e7704ab18/plugininstall/install_build.go)
and [public installer facade](https://github.com/777genius/universal-agent-plugins/blob/209153163d93b3e5db9542079f86e79e7704ab18/cli/internal/agentpluginscli/installer_facade.go).
The separate static Windows assessment remains unresolved and does not justify
an automatic product restriction or architecture change under this task.

The historical Kimi Windows observations also remain unqualified, not silently
resolved. They do not alone demonstrate a defect in the finite positive lane
already selected by its existing workflow. Completion requires the specified
Linux 2.5.2 30-Skill evidence and truthful limits; it does not authorize a new
Windows observation mechanism or a broader cross-platform support claim.
