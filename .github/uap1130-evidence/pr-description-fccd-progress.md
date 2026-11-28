## Summary

Teams need consistent installation rules across imperative installation, standalone Skills, declared dependencies, management and the installer facade, with understandable configuration and safe removal after policy tightening.

## What changes

- One shared domain evaluator, narrow installation-policy port, strict file adapter and operation-scoped change detection.
- Machine, user, project and additive policy layers; a lower layer cannot weaken another layer's refusal.
- Source/repository/host, original requested pin, target/scope, component and MCP restrictions.
- Admission before acquisition where source facts are known, before host preparation, across the selected dependency closure and before publication/apply.
- `policy init/validate/status/check`, additive candidate inspection, safe human/JSON diagnostics and a deployment guide.
- Ownership-safe removal, rollback and ordinary read-only validation remain available after policy tightening.

[Plan and review record](https://github.com/777genius/universal-agent-plugins/blob/feat/enterprise-policy-20261127/docs/plans/2026-11-27-enterprise-install-policy.md) · [Policy guide](https://github.com/777genius/universal-agent-plugins/blob/feat/enterprise-policy-20261127/docs/ENTERPRISE_POLICY.md)

Research: [APM enterprise policy](https://microsoft.github.io/apm/enterprise/apm-policy/), [ToolHive registry policy](https://docs.stacklok.com/platform/enterprise-manager/policies/registry), and [non-registry policy](https://docs.stacklok.com/platform/enterprise-manager/policies/non-registry-servers). The implementation reuses UAP's existing source, integrity, ownership and transaction authorities.

## Validated E2E repairs and integration status

**Current review:** Gemini V3 has successful three-host package contracts, genuine Linux Skill30 and an original-archive PASS. Landing's isolated test-only candidate has 20 successful repetitions, a successful shard2 replay and 19 PNG custody checks. Claude's two-file CI candidate has **307 preflight PASS, a successful 16-stage signed Project/User lifecycle and a successful retained-archive audit**. None is landed or relabels an original failure.

The [combined review branch](https://github.com/777genius/universal-agent-plugins/tree/codex/uap1130-e2e-completion), commit [`a3b61ec7`](https://github.com/777genius/universal-agent-plugins/commit/a3b61ec721270101d62e87f55a517f169c1d4935), contains exactly the 11 reviewed file versions from these three candidates: six additions and five modifications. Root and independent comparison verify its entire tree against ee6d with no other changes. Runtime evidence remains bound to the individual candidates below; all three individual candidates have successful scoped runtime and retained-archive checks; no combined-runtime PASS is claimed.

The owner merged #1130 externally at **2026-11-28 13:59:53 UTC** before the remaining broad PR qualification completed. The original PR source, actual squash commit, isolated runtime workflow origins and repair candidates are different evidence identities. No merge, release, tag or package publication is requested or performed here.

| Repair | Candidate and verified scope |
| --- | --- |
| Gemini | [`f0536432`](https://github.com/777genius/universal-agent-plugins/commit/f05364321de7bcebe7bda1ebe4d9a0ebca0b9c4c), sole parent ee6d. [46177787096](https://github.com/777genius/universal-agent-plugins/actions/runs/46177787096): Linux 162/162 race-tested plus meaningful unchanged-source counterfactual; macOS 163/163; Windows 157 PASS/5 platform SKIPs/0 FAIL. Genuine Linux 30/30 native PASS, zero negatives, index 19 PASS. [Byte audit 46181799192](https://github.com/777genius/universal-agent-plugins/actions/runs/46181799192/job/141092802632) confirms unchanged strict observer and original source/report. |
| Landing | [`c02be358`](https://github.com/777genius/universal-agent-plugins/commit/c02be3588fefa74fe3b89cb6dd23a6c87fd899f0), sole parent ee6d, four added test lines. [46173163981](https://github.com/777genius/universal-agent-plugins/actions/runs/46173163981/job/141065899912): 20/20 without retries, then shard 2 = 245 PASS/1 declared SKIP. [Byte audit 46179247050](https://github.com/777genius/universal-agent-plugins/actions/runs/46179247050/job/141084846901): three ZIPs, two Playwright reports, 19 PNGs. Not a new full 542 run or pixel review. |
| Claude | [`17e41299`](https://github.com/777genius/universal-agent-plugins/commit/17e41299d8e9161d89073fc5f6ae3ef19f62af50), sole parent ee6d. Two-file workflow/contract correction preserves 307 unique IDs and one mandatory genuine fixture; removes 78 duplicate executions. [46181799042](https://github.com/777genius/universal-agent-plugins/actions/runs/46181799042) **successful**: 307 preflight PASS, zero test skips, 16 signed Project/User stages passed. [Retained ZIP audit 46188574398](https://github.com/777genius/universal-agent-plugins/actions/runs/46188574398) successful; no native-cause-fix claim. |

### What the repair evidence establishes

**Gemini.** Original final-PR Skill30 failed index 19 `workers-best-practices`: a new `.gemini/projects.json.lock` survived both repeat snapshots. Result: 29 native PASS/0 negatives/30 attempted remains a failure despite exit-zero commands, readiness, removal and sentinels. The original failed ZIP/report is independently verified. Pinned background initialization supplies a possible vendor mechanism, not exact producer attribution.

V3 permits one additional official `skills list --all` only after clean process-tree closure and an ordinary empty lease, within the original shared 20-second deadline. UAP never unlinks or ignores it: native must remove the original held directory and leave its name absent. Ancestor/identity/namespace/live-emptiness guards remain. Darwin witnesses vnode deletion while rejecting rename/revoke/errors; Windows checks delete-pending. Cold-profile authority and host-native test paths remain strict. Vendor 0.66.0, 30 fixtures and observer are unchanged.

The genuine V3 child has 30 ordered PASS rows, including 19, with repeat/removal/sentinels and no failed registration/residue or timeout; its source receipt/report/ZIP are byte-verified. Whole filesystem snapshots, binary bytes and complete streams are not retained, so no reconstruction or writer attribution is added. Earlier V1/V2 failures remain archived; V2 Linux native success did not qualify its failed portable jobs.

**Landing.** The original trace shows close/focus success followed by a missing tooltip, not a complete active-element timeline or proven race cause. The patch waits for detachment and restored summary focus, then checks badge focus before the unchanged tooltip assertion. No application code, sleep, retry or timeout change.

Validation uses the immutable exact-ee6d static build with tests from the separate candidate. `same_run_build_claimed=false`; workflow/test/build identities remain distinct, without SHA spoofing. The 19 required PNGs join successful producers and source-derived paths; headers/dimensions/custody are not pixel review. Original aggregate visual absence follows failed-shard upload suppression, not proof of another rendering defect.

**Claude.** Original ee6d replay failed genuine preflight on a zero-byte native temporary JSON before the signed lifecycle. Type/private `0600`/owner/link count passed; size failed. Five fresh unchanged diagnostic fixtures/95 probes passed, every sampled cleanup group was absent, and no empty file was reproduced. No causal attribution or process-drain patch is supported.

Original selection runs retirement 78 twice, once alongside discovery 11. The candidate changes only that selection and contract. Source validation proves the same 307 unique IDs/all 89 Claude IDs, unchanged other six commands and groups 78, 174, 5, 11, 12, 4, 21, 2. Actual runtime passed all 307 tests without a skip, including the genuine fixture, and then all 16 unchanged published `0.1.116` Project/User lifecycle stages. Twelve steps succeeded; the three Codex-only steps were inapplicable. The original log retains 25 native captures / 50 streams, four fresh removal checkpoints and three cache-custody proofs. The corrected retained-archive reader passed all nine steps: original ZIP size/SHA/CRC, all three retained files (264,408 expanded bytes), 18 source pins, the exact source-selection receipt and all 50 original native streams agree. Registration and Skill-discovery absence qualify; effective MCP absence, full physical removal and writer closure remain unqualified. No empty/orphan acceptance, deletion, EOF/cleanup change or timeout extension. This candidate is a separate source and does not complete the original exact-ee6d five-client union.

The [first retained-archive reader](https://github.com/777genius/universal-agent-plugins/actions/runs/46188025428) failed with an opaque error. Static inspection found its exact job-name predicate disagreed with GitHub's actual 100-character matrix name. A corrected reader pins the actual name and adds bounded own-reader line diagnostics; the core, manifest, source, original runtime and archive remain unchanged. Its corrected fresh read-only validation passed; the first reader's failure remains in the evidence history.

[Immutable repair/evidence index](https://github.com/777genius/universal-agent-plugins/blob/76d57b7586d41c40aa074ed8582ec7b6e1681de6/.github/uap1130-evidence/merged-ee6d-checkpoint.json) and the full archived body below retain exact candidate trees, original logs, source receipts, archive tuples, earlier failures and diagnostic links.

## Actual merged-source qualification — ee6d714f

Actual squash source is `ee6d714f9f684a5baf4b6740e4e8cb0481918be5`, tree `fa9f279164dc3060ebe300db608963060a9d4d19`, sole parent `aeb3c5e3580ed19db9c0f78b3ddd2ec7f8a086c8`. Exactly three #1142 native-removal paths differ from final PR source. Independent source review preserves ownership, attempts, order and changed-proof refusal; source review alone was not runtime PASS.

| Exact merged-source gate | Qualification |
| --- | --- |
| Automatic workflow inventory | All **24** automatic push workflows are terminal: 22 successful, one Landing failure and one zero-job Marketing cancellation. Their **73** jobs are 66 successful, five conditional skips and two Landing failures. These totals do not convert skips or failures to PASS. |
| Required, staged hermetic, lint and SDK | [46152361212](https://github.com/777genius/universal-agent-plugins/actions/runs/46152361212): nine successful jobs and one source-authorized PR-only classifier skip. Main: all 17 steps, 178 passing Go package invocations / 177 unique / zero cached or failed, 34 packages without tests; JavaScript 1,231 PASS / six conditional SKIP; strict conformance 133/133 and 89 rules, zero warnings. All four govulncheck modules report no vulnerabilities. Nonverbose Go summaries do not enumerate individual test outcomes. |
| Package manager — six hosts | [46152361142](https://github.com/777genius/universal-agent-plugins/actions/runs/46152361142): Linux AMD64/ARM64, macOS Intel/ARM64, Windows AMD64/ARM64 runtime and original ZIPs PASS. Each host checks 23 phases, 46 hashes, 140 mandatory roots, 17 agreement roots, six collection commands and its actual inventory. Windows AMD64 additionally verifies six held-reader roots / 24 RUN/PASS; that supplement is not applicable to Windows ARM. |
| Pi — three hosts | [46152361238](https://github.com/777genius/universal-agent-plugins/actions/runs/46152361238): Linux/Windows AMD64 and macOS ARM64 runtime plus both archives per host PASS. Each has 14 trust stages, nine component stages, 31 original streams and exact Project/User repeat/removal proof. Actual MCP calls use a scripted local provider; no vendor-authentication or real-model qualification. |
| Landing automatic run | [46152361244](https://github.com/777genius/universal-agent-plugins/actions/runs/46152361244): shard 1 has 295 PASS / one declared SKIP; shard 2 has 244 PASS / one SKIP / one FAIL. Combined: 542 attempted, 539 PASS, two SKIP and one FAIL. Aggregate remains failed. The separate successful repair above does not relabel it. |
| Published Marketing automatic run | [46152361079](https://github.com/777genius/universal-agent-plugins/actions/runs/46152361079): cancelled at 14:52:42 UTC before any job existed. It has no execution credit. The API does not expose the cancellation reason; concurrency/pending-run replacement remains an inference. |
| Exact-source Marketing replay | [46158755440](https://github.com/777genius/universal-agent-plugins/actions/runs/46158755440): all six jobs terminal, **five successful and Claude failed**. Exact `ee6d` checkout and separate replay-origin `acfc8bf` are authenticated. Codex, Copilot, Cursor, Gemini and OpenCode each have successful original ZIP audits; their five-client union has distinct jobs/artifacts, identical 18 source pins, policy sequence 49 and signed closure. No six-client PASS. |
| Other applicable push gates | Original-log qualification covers the remaining successful secondary jobs, including Kiro composed hosts/finite unauthenticated observations and acceptance aggregate, genuine Grok, Hermes User, Cline/Hermes Project/Antigravity hosts, CodeQL, Docs, Skills Picker, native SSH, Kimi, Polyglot, coverage and source-resolution envelopes. Each retains its own conditional skips and native/archive limits. |

PM/Pi byte audits form an exact nine-job/twelve-archive union without prior-PR PASS transfer. Preservation follows executed pinned assertions. Collection receipts do not qualify vendor-native runtime or unexecuted scanner behavior. Windows ARM's POSIX process-group Python skip is separate from the Windows-2025 held-reader supplement.

The five Marketing byte-qualified lanes use published npm UAP `0.1.116`, not source-built CLI. Every batch retains `six_client_matrix_qualified=false`. Copilot B trust is preauthorized; virgin trust/UI consent/product grants are unqualified and User cleanup is disabled-only. Cursor provisioning does not qualify GUI execution. The different Claude candidate cannot be inserted into this original-source union.

[Merged-source machine checkpoint](https://github.com/777genius/universal-agent-plugins/blob/76d57b7586d41c40aa074ed8582ec7b6e1681de6/.github/uap1130-evidence/merged-ee6d-checkpoint.json) retains the exact PM/Pi and five-client Marketing union records and all individual source/job/log/archive links.

## Final PR source record — fccd7219

Final PR head `fccd72199a1eedc12e3828cf2fdc2f10a2f418f7`/tree `41d82c5eb527f34d16ec2e458194496012bc1c22` used synthetic `8a1f7d8c87f467e98ca8bfb2ba57fc2a5a16a221`. Its results remain historical, not execution on the squash tree.

That source closes Required/Core, exact 20× prefetch (160 RUN/PASS, no fail/skip/race), Terminal, four PM/three Pi hosts, six native collection archives, six published Marketing archives, and full Windsurf/Codex Plugin/Skill cohorts. **Original Gemini Skill30 still failed.** Cohort-specific native/prepared/refusal counts cannot substitute for another gate.

Native collections retain A/B protocol and collection install/repeat/remove proof, not model/auth/whole filesystem. Full Codex uses PR-source CLI stamped `0.1.115` / native `0.153.4`, not published CLI. Windsurf has 21 prepared positives, four native positives and five authorized installation refusals—not 30 native PASS. Failed reader attempts and residue diagnosis remain archived.

Authoring Windows ARM has zero Go skips; Linux ARM retains optional-unproven Unix-socket coverage. Terminal/observer skips and unread metadata-only ZIPs remain explicit. Kimi/Qoder/Cline refusals, Pi foreign-prepared/clean-native distinctions, genuine transport limits and screenshot-presence-only boundaries remain in the full record.

Repetitive tables, per-job counts/hashes and earlier failures are preserved in the [complete 60,747-character immutable record at `76d57b75`](https://github.com/777genius/universal-agent-plugins/blob/76d57b7586d41c40aa074ed8582ec7b6e1681de6/.github/uap1130-evidence/pr-description-fccd-progress.md). Historical “current/pending” labels apply to their original checkpoints.

## Required acceptance and retained history

Final PR source is `fccd72199a1eedc12e3828cf2fdc2f10a2f418f7`, tree `41d82c5eb527f34d16ec2e458194496012bc1c22`; actual merged source is `ee6d714f9f684a5baf4b6740e4e8cb0481918be5`, tree `fa9f279164dc3060ebe300db608963060a9d4d19`. Every runtime outcome and retained archive remains bound to its verified source. Candidate validations are separate and cannot relabel historical failures or a cancelled automatic run.

All 42 final-PR workflows are terminal: 39 successful, two conditionally skipped and one failed. Their 175 jobs total 165 successful, nine conditionally skipped and one Gemini Skill failure. The full30 workflow has 21 successful jobs and that one failure. These metadata totals do not replace each cohort's literal native/prepared/refusal qualification.

Package-manager acceptance requires all 23 phases, 46 phase stream hashes, 140 mandatory Go roots, all six actual collection commands and complete per-host RUN/PASS inventory. Preserve exact policy refusals, repeat/remove behavior, source identity and foreign-file ownership. Collection receipts do not establish vendor-native runtime qualification or borrow discovery from a different lifecycle. Full Windsurf/Firebase and dependent full Codex cohorts are required; two-case pilots cannot substitute. Genuine Claude/Codex raw-Skill E2E also includes collection install/repeat/remove. Authentication, model-call, GUI and whole-filesystem claims remain limited to actual retained observations.

Actual merged-main Required, six-host PM, three-host Pi and every applicable push gate must be checked separately. Skips, queued work, cancelled jobs, auxiliary-reader failures and source-review approval carry no runtime PASS. The owner has already merged #1130; no merge, release, tag or npm publication is performed by this follow-up.

The complete preceding public description, including R38/R37/R36 checkpoints, expanded reviews, safeguards, all hashes, earlier failures and acceptance wording, is preserved unchanged in the [immutable public record at 20f7c25d](https://github.com/777genius/universal-agent-plugins/blob/20f7c25d2678bda00c3f539ea1ba888a623e50b9/.github/uap1130-evidence/pr-description-fccd-progress.md). It includes links to earlier immutable history. Current machine-readable [final-PR evidence](https://github.com/777genius/universal-agent-plugins/blob/codex/uap1130-r35-artifact-audit/.github/uap1130-evidence/r39-current-checkpoint.json) and [merged-source evidence](https://github.com/777genius/universal-agent-plugins/blob/codex/uap1130-r35-artifact-audit/.github/uap1130-evidence/merged-ee6d-checkpoint.json) retain source/job/log/archive identities and explicit limitations. Historical “current/pending” headings in the archived record apply only to their original checkpoints.

## Release Impact

- [ ] No public contract change — this feature deliberately adds policy commands and schema 2. Existing commands, JSON/exit behavior and schema-1 policy compatibility are preserved.
- [x] Documentation updated: configuration/deployment guide, architecture, README and reviewed implementation plan.
- [x] Release-sensitive paths reviewed: CLI composition, SDK facade and installation lifecycle boundaries. This PR does not publish a release or tag.

## Boundaries

Preserve schema-1, public JSON/exit behavior and explicit dependency `--policy` compatibility. No runtime sandbox/control plane, second resolver or installer, feature bypass flag, release/tag, frozen VS Code changes, held #1114/#832 changes, or overlap with #1129 batch-outcome work.
