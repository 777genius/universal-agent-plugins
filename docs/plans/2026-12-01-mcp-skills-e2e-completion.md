# MCP and Skills: finish the existing installation E2E

Status: #1161 merged; #1162 and final qualification pending. Execution evidence
and remaining blockers are recorded in sections 14 and 15. Full completion is not claimed.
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

## 14. Execution record — 2 December 2026 (Europe/Kyiv), integration in progress

This record extends the corrected plan at main `3fbb701`; it is not a full E2E
completion or release claim. [#1161](https://github.com/777genius/universal-agent-plugins/pull/1161)
was normally squash-merged from reviewed head
`5f64afad1cf393df859c99bfa8d74ab87ea1f415` to main commit
`736add3a3fd1897de2d251e5fcb752ef5647b3f2`, parent
`3fbb7012dd5536e302d424886fca83465fd06097`. The merge contains exactly five
reviewed files (+120/-27). The resulting tree differs from reviewed head only
by this completion-plan document; production and test code are identical.
[#1162](https://github.com/777genius/universal-agent-plugins/pull/1162) remains
open and unmerged at `ecceeb3877674acd789ae4022685fb11cd491b53`.

The new implementation correction is [commit `5f64afad`](https://github.com/777genius/universal-agent-plugins/commit/5f64afad1cf393df859c99bfa8d74ab87ea1f415):
53 insertions and 15 deletions in `.github/workflows/authoring-native.yml`
and `cli/internal/authoring/commands/testdata/windows_arm64_volume.ps1`.
It addresses the observed ReFS prerequisite failure, preserving fixed
NTFS, source/architecture checks, mandatory inventories, timeouts and owned-image
cleanup. Existing Pi and native-root changes are not counted again as new code.
No Go product source, installer architecture or public contract was added.

### Native-root audit and Kimi (#1162)

Two independent static reviews found no actionable issue in the two-file root
audit change. Eight focused regression tests passed without skips. The full
existing `python3 -B -m unittest -v scripts.test_live_install_audit_env` ran once:
464 tests, 450 passed, 14 Windows-only skips, no failures/errors (137.695 s).
The eight focused regressions are included in those 450 passes, not additional
unique tests.
`PYTHONPATH=scripts python3 -B -m unittest -v test_kimi_repeat_log_audit` passed
20/20 without skips (5.467 s); five existing stable-project policy tests also
passed. Refusal tests, Windows eligibility and the 1 MiB scan bound remain intact.

[Kimi 46737792411](https://github.com/777genius/universal-agent-plugins/actions/runs/46737792411),
attempt 1, job 142966302071, binds the source build/report to exact head
`ecceeb38`; the PR event's `github_sha` is synthetic merge
`ddbb69b284db9f37758249eefca1026d5b92e04f`. Genuine Kimi 2.5.2 on Linux x86_64
passed all 30 positive Project Skills: public Ready at add/repeat, immutable lock
pins, bounded owned log-append proof, repeat/removal and sentinel preservation,
and empty native residuals. The source-built CLI reported policy version
`agentplugins 0.1.102`; this is not npm/published-binary qualification. Fixture
SHA-256: `e22cb3b5b23e74a9e03b55e24a684ab93038f89cf18e28fd5d9755175754c0d9`.
Artifact 15542455449: 18,012 bytes, SHA-256
`17bc903038cc7862d08c68722cc5f09cf5d42c69d52daa936734f2ef0de21ad7`.

[Remotion Windows/Codex 46742540315](https://github.com/777genius/universal-agent-plugins/actions/runs/46742540315)
binds both reports to `ecceeb38`, Remotion source
`c7cb2fdcacd134fb2ccb9b7a44f9ffa44e467271`, and Codex 0.153.4. Both runner-temp
and default-windows-temp profiles passed: selected Skill absent/present/present/
absent across native checkpoints, foreign Skill preserved, Ready/repeat/lock/
source/bytes/removal/sentinels verified, and no residuals. Existing runtime-only
proof qualifies the observed native mutation. Fixtures were retained for evidence;
fixture deletion is not claimed. Artifact 15543205057: 18,567 bytes, SHA-256
`4f388c91ea965e862ee05db23fee04c068711cec5ac6e30e1799fe27e1bd724d`.
Both original archives passed size/digest/ZIP CRC verification.

Historical Kimi Windows artifact 15494798160 remains unqualified for three separate
observations: Prepared rather than Ready, repeat-log mutation, and oversized
unscanned cache members. The finite Linux lane does not resolve those findings
or authorize a Windows observation mechanism.

Static review also confirms that the existing production pure-Skill completion
path admits Windows `kimi.exe` 2.3.2. Its audit log-proof exclusion is an evidence
boundary, not a production OS exclusion. A newly demonstrated supported-path
defect must be diagnosed under section 5. Confirmed native completion can register
a workspace and request shutdown; it is not a wholly GET-only exchange.

### Affected Live/Remaining audits (#1162, partial execution)

[Live audit 46742540950](https://github.com/777genius/universal-agent-plugins/actions/runs/46742540950)
and [Remaining audit 46742541032](https://github.com/777genius/universal-agent-plugins/actions/runs/46742541032)
check out synthetic PR merge `ddbb69b284db9f37758249eefca1026d5b92e04f`,
with `ecceeb38` recorded as PR head. The source-built CLI reports policy version
0.1.115. These are PR integration results, not the later combined main source.

The Live Codex 0.153.4 Linux plugin pilot passed two selected cases. On macOS
ARM64, Gemini 0.66.0, Copilot 1.0.105 and Cline 3.0.74 each passed one selected
plugin and one Skill; Kimi 2.3.2 passed one Skill. Those five original archives
passed size/SHA-256/CRC inspection, with repeat/removal/sentinel assertions true.
Skill reports also bind exact source and bytes. Copilot plugin acceptance retains
an existing `settings.json` under its established proof; an empty residual list
is not claimed for that case. Kimi used the existing bounded same-inode log
proof (292 to 493 bytes). None of these small selections is a 30-case/full
source-selection qualification.

Qoder 1.1.81 macOS job 143008706099 also executed and passed its one-plugin
postchecker on that source. Artifact 15547108188 is listed as 3,218 bytes, but
two download attempts returned empty bodies; its original report was not
independently inspected. The five Windows cells and the Codex Skill Linux pilot
remain queued. Until both pilots pass, the full 18-cell Linux matrix is not
instantiated. No Windows Kimi result or full Live matrix pass is claimed.

Four Remaining originals passed size/SHA-256/CRC verification:

| Selection | Executed installation result | Native result | Original artifact |
| --- | --- | --- | --- |
| Cursor Skills, Linux, 2026.10.22-27dcf5f | 30/30 positive, pinned bytes, repeat/removal/sentinels | 30 incomplete-native-proof; zero native-qualified cases | 15547921849 |
| Cursor plugins, Linux, 3.30.14 | 30/30 Prepared lifecycle, repeat/removal/sentinels | Zero native-qualified cases | 15548441472 |
| Kiro Skills, macOS ARM64, 3.0.0 | 30/30 positive, pinned bytes, repeat/removal/sentinels | 30 incomplete-native-proof; zero native-qualified cases | 15547786656 |
| Kiro plugins, macOS ARM64, 3.0.0 | 29 positive and one documented unsupported marketing-kit; 30 sentinels, 29 repeat/removal checks | 23 incomplete-native-proof and six installation-lifecycle-observed; zero native-qualified cases | 15546492279 |

The remaining six selected cells (Windsurf plugins/Skills, ChatGPT plugins,
Grok plugins and cold/owner-pretrusted Grok Skills) are queued. Installation
acceptance and documented Prepared behavior are kept separate from native
discovery and MCP/model execution. No missing native proof is promoted to Ready.

### Pi and Package Manager (#1161)

[Pi native 46744578452](https://github.com/777genius/universal-agent-plugins/actions/runs/46744578452),
attempt 1, ran all six jobs successfully on exact source `5f64afad`. Nine original
archives passed API size/SHA-256 and ZIP CRC checks: six trust reports each passed
14 stages (Pi 1.4.0 and 1.5.0 on Linux amd64, Darwin arm64, Windows amd64), and
three Pi 1.4.0 component reports each passed nine stages. Component proof includes
actual stdio/HTTP initialize/list/call, Project/User raw-Skill Ready/repeat,
source/lock binding, update/repair/remove and foreign-state preservation.
Pi 1.5.0 remains trust-only; no 1.5 component/MCP or model/provider-auth claim.

Traceable original Pi component archives (SHA-256):

| Platform | Artifact | Digest |
| --- | --- | --- |
| Linux amd64 | 15545378047 | `5519edb42a045db2be8ba4116cf9df52df8aa679f91e0f7123fcadd15c27fac6` |
| Windows amd64 | 15545240729 | `2ca9d025a40bd32dcfb191745c464ca568eca6b5327d123fe656c1c3baad2374` |
| Darwin arm64 | 15543903598 | `fa23a93587de608fc2a49981bd1901464107bbef3e540c852d51716a71bc2dd0` |

Trust artifact IDs: Pi 1.4.0 Linux 15544093298, Windows 15544336066, Darwin
15545029451; Pi 1.5.0 Linux 15545194232, Windows 15543377112, Darwin 15544195499.
Earlier Pi run 46701118833 remains evidence for its recorded `6e379790` source.
The final `5f64afad` reports qualify Pi at the updated head; execution of the
separate Windows fixture is recorded below.

[Package Manager E2E 46744578248](https://github.com/777genius/universal-agent-plugins/actions/runs/46744578248)
produced four inspected full/pass reports, each with all 140 required inventory
entries started/passed and 23 successful phases, without excluded inventory:
107 catalog entries, 19 installation entries, six composition entries and eight
collection entries. The production executable exercised cold installation,
unchanged repeat, read-only inspection, repair and owned removal, preserving
foreign/source bytes. These package tests do not establish vendor-native
discovery, authentication, model calls or MCP protocol execution.
The reports bind clean synthetic PR merge `fbfbcb9056b780efd781e83d21d23030d9460be3`
(tree `7ef576891614fbe6b88519e4baadeb65f4318611`), with `5f64afad` as a parent.
This is PR integration evidence, not exact-head or later-main evidence.
Linux/Windows ARM64 are not selected by this PR matrix.

| Platform | Artifact | Archive SHA-256 |
| --- | --- | --- |
| Linux amd64 | 15543358574 | `2e988b472b54d8e32ffd19811a7e203318480674e128b6da22993cfa7eb474f4` |
| Windows amd64 | 15543166480 | `556365f7109d2f6ecfa21bac8863bed98752858e74499f7b974ddb5b21b2a303` |
| Darwin arm64 | 15543094508 | `ef83f2e62e6f94e2c345fb6beb4e883e82d24aa3add24c1cc1f1f79bc9b719d4` |
| Darwin amd64 | 15542553541 | `8a11278c9cd0df22d8612451728bce3351235701876ee0e0ea33ae58c2ce0539` |

### Corrected Authoring prerequisite

[Authoring native 46744578384](https://github.com/777genius/universal-agent-plugins/actions/runs/46744578384),
attempt 1, completed four native jobs plus packed Linux amd64 on exact source
`5f64afad`. All four inspected native originals are `proven`, with 15/15 packages
passed, zero errors, Go 1.26.10 matching host/target architecture, and clean
source-bound entrypoint binaries. Both Windows summaries have zero skips; each
Linux summary records one `optional-unproven` Unix-socket `special_file` subtest
skip (socket bind invalid argument at the long temporary path).

Both Windows primary roots resolve to fixed NTFS; their owned second fixed NTFS
volumes have distinct GUIDs from primary/system volumes. Both cleanup originals
record detach/removal of only the owned `fresh.vhdx`. Primary evidence remains
outside that image. Original native/volume archives passed size/digest/CRC checks.

| Original | Artifact | Archive SHA-256 |
| --- | --- | --- |
| Windows amd64 native | 15547462483 | `7d60901367ec5c6c802e0c07aa4843b634020a35147cae0d923f350f7d0eeb96` |
| Windows arm64 native | 15547127208 | `4a61d9b123db3e294e2aa30a4eddbcff78a0ddbae639cc431968f78ecbb72cf7` |
| Linux amd64 native | 15546964337 | `d21cd2d75958c476ac2c26cfcfa7140bf6a6dfd997944722c07cb135408028e8` |
| Linux arm64 native | 15547105962 | `86960d12d3a74fdec35bd61a0da1518ce21c4c61cdfd70302675070d21f3fe9f` |
| Windows amd64 volume | 15547462474 | `e55ca4fe3efc6b1a96cec44473815f5d795d9f9c9a7cd473372efa79a2286052` |
| Windows arm64 volume | 15546562317 | `4e3b0a4255f554f4ee3fdc662bb7e74d161825bf925652e208f4b778ac3e9230` |

Packed execution ran `run-packed-ci.py` and terminal `check-packed-ci.py`
successfully on the same source. Artifact 15547366866 is 693,468,865 bytes,
API digest `1dc29a7f2d3edaffc29bde29f03f25c7d62f18b3035a8dc322b7df236d6a55f3`.
Its original exceeds the connector's 536,870,912-byte download limit: report/ZIP
inspection was unavailable. Packed acceptance here rests on executed source-bound
job logs and the terminal checker; independent original-archive validation is
not claimed.

The final Authoring aggregate job 143048748231 also passed: workflow graph
validation, 28 focused negative-control tests and dependency-result validation
all executed successfully. It was not waived or treated as a status-only gate.

### Remaining integration and explicit limits

At this record, #1161 Required run 46744578500 is successful: core,
staged-hermetic and all three SDK jobs passed. SDK logs bind synthetic merge
`fbfbcb9056b780efd781e83d21d23030d9460be3`, with 50/50 tests and no failures/skips
on each platform; the generated DTO check executed on Linux only. Lint was
excluded by applicability. #1162 Required
46742540549 passed its applicable test/staged-hermetic jobs; lint and SDK were
excluded by the unchanged applicability classifier. Its broad Live/Remaining
native audit work remains pending. Pending/skipped work is not PASS. Re-read live
heads and required checks before merging #1162, then inspect applicable
resulting-main checks.

Automatic main-push runs on `736add3a` were created after #1161 merged:
[Pi 46765650354](https://github.com/777genius/universal-agent-plugins/actions/runs/46765650354),
[Package Manager 46765650657](https://github.com/777genius/universal-agent-plugins/actions/runs/46765650657)
(six-platform main matrix), and
[Required 46765650765](https://github.com/777genius/universal-agent-plugins/actions/runs/46765650765).
They were queued when first inspected; no postmerge pass is claimed yet.
Authoring has only `pull_request` and `workflow_dispatch` triggers, with no
automatic main-push invocation. Its postmerge execution requires the existing
manual workflow, with `windows_diagnostics=false`. The available GitHub connector
has no dispatch operation; the connected-browser runtime was unavailable, and
the cloud-browser renderer failed after its documented recovery attempt. No
workflow trigger or permission was changed to bypass that access limitation.

Other selected #1161 CI is not all green. Darwin Intel APFS run 46744578126,
job 142990628640, failed its read-only fixture prerequisite when `hdiutil detach`
remained busy through 12 bounded attempts; reader assertions and later journeys
did not execute. Hermes run 46744578434 has two Windows failures: legacy-call
247-test evidence suite (two failures, four errors, six skips, including census/
source identity), and custom-root observer at `public-add-a` with cleanup unproved.
OpenCode Windows native run 46744578708, job 143021705491, refused several public
adds during staged ownership capture (`apply_failed`, `mutated: false`,
`publication file replaced while hashing`); the pure Project Skill case failed
its preceding foreign-state snapshot. Intended lifecycle and subsequent SDK
proof were not reached. Verified original artifact 15548580354 is 55,469 bytes,
SHA-256 `ac453163753343de6a148606a6f5ee5c48cc1c41d05b11a360b642eef0e020ff`.
Its filesystem type and underlying identity failure are not established. This
job uses its own scratch fixture and does not invoke the changed Authoring helper.
Those workflow/harness/product paths are unchanged against baseline `20915316`;
broad path filters selected them. Source equality is not proof of an earlier
failure. They remain unqualified independent findings, with no claimed fix,
assertion waiver, scope expansion or rerun-until-green policy.

#1163 remains an independent unresolved legacy release-binary publication task,
explicitly outside this public MCP/Skills scope. No new release, signing, tag,
publication, model call or vendor authentication is authorized or qualified by
this execution record.


## 15. Current-source checkpoint and Pi Windows diagnosis — 2 December 2026

### Actual main results after section 14

At the owner's request, Chrome successfully dispatched
[Authoring 46872379001](https://github.com/777genius/universal-agent-plugins/actions/runs/46872379001)
on exact main `7925e52f80f4f425c46da0f3d9e908330a3f5dfb`, attempt 1, with
`windows_diagnostics=false`. All five execution lanes and aggregate job
143439977467 passed. The aggregate executed workflow-graph validation, 28
negative-control tests and dependency-result validation. The previous browser
access limitation is resolved.

Four verified original native reports each prove 15/15 packages, native Go
1.26.10 matching the selected architecture, and clean exact-source entrypoints.
Both Windows originals have zero errors/skips, measured fixed NTFS primary and
distinct owned NTFS VHD volumes, and verified detachment/removal of only the owned
image. Each Linux report retains one optional-unproven Unix-socket subtest skip
at a long temporary path. Native originals: 15600821618, 15600227646, 15598479623,
15600480547; volume originals: 15599019230, 15598774441. All six passed API
byte-size/SHA-256 comparison and full ZIP CRC checks before inspection.
Packed ran both its producer and terminal checker successfully. Original
15599186636 is 693,470,102 bytes, API SHA-256
`538dfc0246af62518bfdfd03d0ece98e87ecee764a64b8fb09635cb44550883d`;
it exceeds the 512 MiB connector limit. Independent packed ZIP/report inspection
remains unavailable and is not inferred from successful execution.

The previously queued postmerge checks on
`736add3a3fd1897de2d251e5fcb752ef5647b3f2` now have actual results:

- [Package Manager 46765650657](https://github.com/777genius/universal-agent-plugins/actions/runs/46765650657):
  six platforms passed; each verified original contains all 140 required entries
  and 23 passing phases. This is selected package-lifecycle proof, not arbitrary
  vendor-native, authentication or model execution.
- [Required 46765650765](https://github.com/777genius/universal-agent-plugins/actions/runs/46765650765):
  all nine execution jobs passed. Each SDK platform executed 50 tests with no
  failures/skips and its packed consumer. The main Node census is 1,237 tests,
  1,231 passed, six skipped, zero failures; generated DTO checking is Linux-only.
- [Pi 46765650354](https://github.com/777genius/universal-agent-plugins/actions/runs/46765650354):
  five lanes passed; Pi 1.5 Windows failed before its first trust stage. All nine
  originals were inspected. Pi 1.4 component reports retain actual Skills and
  MCP initialize/list/call proof; Pi 1.5 remains trust-only. Failed job
  143065501430, original 15553484292 (469 bytes, SHA-256
  `bd992fbe92546aeb5e86de14358605e683eec80229ecdad3f8643ea2a18780c0`),
  refused with `capture staged ownership: publication file replaced while hashing`.
  Actual logs establish Go **1.26.11/windows-amd64**, not Authoring's Go 1.26.10.
  The fixture filesystem and failed comparison operands were not retained.

### Separate ongoing native-root audit

[#1162](https://github.com/777genius/universal-agent-plugins/pull/1162) remains open.
On input `30d9c081`, Live 46827439600 completed 30 jobs successfully and two
unsuccessfully: Windows Kimi 2.3.2 retained Prepared/log/cache uncertainties;
Pi 1.5 Linux clean-native Skills failed strict repeat-frame equality in all
30 cases. Remaining 46827439579 passed 11 jobs; original reports distinguish
native positives, Prepared installation acceptance and documented negatives.
Exact-head Kimi Linux 46827439634 passed 30/30; Remotion Windows 46827439432
passed both TEMP profiles. Neither closes the two Live failures.

The previously published two-file diagnostic plan became
[af6c4e2c](https://github.com/777genius/universal-agent-plugins/commit/af6c4e2cffbe90ec34960bc73c98d8c83d454e67):
105 insertions, one deletion, 28 focused tests passing and two review rounds.
It preserves the original exact refusal and one snapshot, adding at most eight
redacted metadata deltas only on failure. Actual new-head Live 46877327048 and
other applicable checks are pending. No timestamp allowance or product fix is
inferred. Keep that existing PR separate from the following Pi Windows work.

### Next Pi Windows step: ordinary fixture identity evidence only

This follows section 6 and #943 after #1161 merged. Fresh open-PR inspection found
no overlapping Pi implementation. Use a separate scoped PR based on main
`7925e52`; #1163 and all HOLD boundaries remain excluded. Publish this plan before
implementation.

The failure is the public installer's existing legacy `publicationProof`
comparison before hashing. Modern Authoring `directoryidentity.Capture` requires
fixed NTFS; the failing legacy path has no equivalent filesystem-name gate.
A successful Authoring fixture, drive letter or green retry therefore cannot
establish this failure's cause or justify relocating Pi scratch.

Root inspected exact Go 1.26.11 primary sources:
[`os/types_windows.go`](https://github.com/golang/go/blob/go1.26.11/src/os/types_windows.go)
and [`os/dir_windows.go`](https://github.com/golang/go/blob/go1.26.11/src/os/dir_windows.go). `SameFile` can refuse on identity-query error or unequal identities;
directory enumeration can lack IDs when actual filesystem flags do not support
that lookup. These remain hypotheses until the actual fixture is observed.

1. Reuse `scripts/pi_project_native_e2e.py`, its existing
   `scripts/test_pi_project_components_native_e2e.py` contracts, and the disposable
   `clients/pi/testdata/project-driver` package. Add only cohesive private fixture
   identity helpers, including Windows/non-Windows build counterparts. A small
   ordinary ownership/cleanup test may run explicitly in the existing Pi workflow.
   Do not modify production installer, client, identity, source or trust policy.
2. One private test-driver operation accepts only the existing owned fixture root.
   Require the existing hosted E2E environment, a canonical ordinary non-link direct
   child of actual `RUNNER_TEMP`, and the existing `uap-pi-project-hosted-` prefix.
   Never delete the supplied root; cleanup covers only the exclusive probe child.
   Exclusively create an ordinary child and one inert regular file; register cleanup
   immediately and close every handle before deleting owned objects. Record cleanup
   separately from observation success. No caller-selected filename/access mode,
   arbitrary target, VHD, ACL change, link fixture, elevated setup or adversarial
   reproduction is introduced.
3. Observe directory-entry `Info` versus opened-file `Stat` identity and pathname
   `Lstat` versus opened-file identity, preserving the actual API results. Through
   the ordinary file handle observe filesystem category, object-ID/open-by-ID
   support flags, native query success, nonzero-identity/regular/single-link facts
   and actual `runtime.Version()`. Emit only fixed enums, booleans, bounded
   Go-version-shaped toolchain text and numeric error codes. No raw paths, volume/file IDs, bytes,
   arbitrary errors, environment, credentials or process streams are retained.
4. Use a closed JSON shape of at most 4 KiB. Unknown filesystem names become
   `other`; unavailable facts remain unknown. Reject unexpected/duplicate keys,
   invalid types/enums, nonfinite numbers, malformed/truncated and oversized output.
   Use fixed failure-stage and cleanup classifications, with no exception text.
5. Invoke once on Windows after driver build and before the unchanged first install.
   Use disposable file-backed output capture, check the 4 KiB limit before parsing,
   and remove capture files rather than publishing raw stdout/stderr. The separate
   metadata-child lifetime is at most 10 seconds. Preserve all existing native timeouts and vendor/source
   pins. Unexpected stderr, child failure or parse failure yields fixed unavailable
   evidence. Non-Windows native execution does not invoke this operation.
6. Diagnostic failure must still allow the original installation to run. Its
   failure, exit behavior and trust stages stay authoritative; the existing report
   `finally` path retains operation and diagnostic facts. No result grants Ready,
   changes admission or replaces a refusal. Keep failed/unknown cleanup visible.
   Do not move `RUNNER_TEMP`, skip a stage, alter trust or retry until green.
7. Test non-Windows non-invocation, strict schema/size rejection and redaction,
   ordinary probe ownership/handle cleanup, and original-operation/error preservation
   after unavailable diagnostics. Review the actual diff twice, run focused Python
   tests and applicable normal Go/native gates. This executor lacks the pinned Go
   compiler; hosted execution is required and no local Go PASS is claimed.
8. Inspect genuine Windows originals on the new source. The ordinary probe describes
   its own file on that volume; it does not capture the failed staged entry, establish
   supported-filesystem admission, qualify 14 trust stages or establish a product fix.
   Propose a correction only if evidence justifies it; otherwise retain the precise
   unresolved boundary. #943 remains open pending actual acceptance.

Independent plan review confirmed the private test-driver seam and requested
closed inputs/output, visible cleanup uncertainty and original-operation
continuation. Root review retained file-backed bounded capture, actual Go 1.26.11
provenance, separate PR ownership and the explicit ordinary-probe evidence limit.
No production implementation or identity allowance is authorized by this plan.
