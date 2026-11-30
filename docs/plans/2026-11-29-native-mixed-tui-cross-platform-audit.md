# Native mixed-state TUI, three-platform installation evidence and audit suite decomposition

Status: draft; owner-authorized 2026-11-29. Parent #1078 must qualify and merge independently. No release is included.

## Scope and execution order

1. Preserve #1078 unchanged; use this stacked draft to isolate new work. Reconcile against actual merged main before final qualification. Frozen VS Code implementation, dedicated fixtures and automatic qualification remain untouched.
2. Real mixed-state keyboard journeys: reuse the hosted Codex/Claude native PTY driver, native provisioning, explicit disposable profiles, signed/pinned sources and independent client inventories. Seed outside UAP, verify native readback before UAP, then test a same-identity existing binding, a fresh supported target, an intentionally absent client and an unrelated foreign package. Verify truthful conflict/unchanged/installed/Prepared outcomes, no implicit adoption or overwrite, no hidden install on an absent/unselected client, exact retained bytes and stable receipts. Cover decline, confirmed install, repeat and owned-only remove; preserve all original native and keyboard tests. Extend genuine keyboard/console proof to macOS/Windows using existing PTY/ConPTY owners and vendor pins; no synthetic responder is native proof.
3. Inventory the active client registry and three platform families. For each supported client/component/scope/OS record pinned vendor runtime, install, repeat, inspect, update/repair when applicable, remove, foreign protection and cold discovery outcome. A vendor-disallowed cell is an explicit unsupported/prepared/refusal result, never a native PASS or an invitation to bypass auth/trust. Reuse existing workflows and bounded jobs rather than multiply every 30-source cohort across every OS by default. Add missing representative genuine lanes and retain existing full cohorts. No real keys, vendor model calls or unreviewed installer downloads.
4. Split independent client contract groups from `scripts/test_live_install_audit_env.py`; keep original unittest discovery and import paths including `scripts.test_live_install_audit_env` and direct invocation. No changed test bodies, decorators, fixtures, assertions, skips or expectations. Keep shared load helper small, route split files through same path gates, validate exact class/method inventory, run the old full suite and affected standalone modules on three real OS. Later split the large mixed environment class by cohesive responsibility using existing fixtures (not a new framework). Review import and monkeypatch boundaries before further moves.

## First slice

Gemini and Copilot groups: 59 original named methods moved byte-for-byte (excluding boundary whitespace) into two explicit modules. Legacy re-exports and shared loader maintain historical entrypoints. Other classes including frozen VS Code remain in place. Structural comparison: 449 named methods before and after, 17,601 → 15,462 lines in the original file. This is static source verification, not a test execution or a claim of runtime equivalence.

## Second decomposition slice

Pi signed fallback/catalog and Qoder Prepared/diagnostic contracts: 20 additional original methods in five classes moved into two cohesive modules. The Pi receipt helper and its consumer remain together. Legacy imports are re-exported in both invocation modes, with explicit routing regression cases for both new paths. The static unique class/method inventory remains 449 across the legacy module and four extracted modules. The legacy file is now 14,723 lines (from 17,601 initially). Exact moved class source is preserved excluding boundary whitespace; runtime discovery, compilation and hosted qualification remain pending.

## Third decomposition slice

Independent source review corrected the detached Linux/x86_64 Qoder class guard (which had inadvertently become a Kiro guard) in `9faf3725`. Static comparison verified 449 original named methods and 36 class declarations with unchanged signatures and platform decorators. The next slice moves 56 original methods byte-for-byte into three narrowly scoped plain mixins: Marketing Kit receipts/refusal, source evidence, and native ownership. The historical `IsolatedClientEnvironmentTest` remains the only unittest collection class for them, preserving its original class-based test selectors. Frozen VS Code cases remain in their original class and source. A new discovery regression checks platform guards, duplicate collection and inherited methods; old tests are retained. The original file is now 12,692 lines, from 17,601 initially. The original 449 named methods plus one new regression remain in the suite; actual execution and independent review are still required.

## Mixed keyboard coverage checkpoint

The current-source mixed Codex/Claude gate now requires the real terminal keyboard path on all three OS families. Unix uses the retained rich PTY driver; Windows deliberately uses the product's Plain console through the existing private ConPTY and Job Object owner, not a synthetic responder or a non-interactive CLI shortcut. Both journeys require a mutation-free decline before acceptance, exact selected Skills/agents, and restored/closed terminal authority. Windows additionally records owner status and cleanup evidence. Real hosted execution, independent review, the rest of the client/platform matrix and resulting-main checks remain pending.

## Fourth decomposition slice

Move the four Claude cache retirement/custody/diagnostic contract classes together (17 named test selectors, including the Windows alias of the common gate). Keep the Linux and Windows platform guards, shared fixture methods, test bodies, legacy exports and default discovery unchanged. The legacy file is now 12,065 lines. Extend the existing discovery/guard regression and shared CI routing fixture for the new module. Exact class source and test selector inventory were compared statically; runtime qualification remains required.

## Foreign plugin native checkpoint

The existing Claude foreign user plugin is provisioned with the real vendor CLI before UAP touches the project. Reuse the strict native inventory validator at the mixed lifecycle baseline, installation, unchanged replay and removal, in both selected and unrelated projects. A surviving cache without an enabled exact user-scope native registration is not preservation. Record discovery and final preservation only after the corresponding native checks. This reuses the existing inert foreign plugin, with no new production behavior or vendor credentials; hosted execution remains outstanding.

## Fifth decomposition slice

Extract 31 Marketing Kit native cleanup, disjoint receipt/lock and foreign-profile contracts into a plain mixin. Preserve their exact method bodies, original IsolatedClientEnvironmentTest selectors, shared helpers, and frozen VS Code source. The legacy module is 11,016 lines (previously 12,066). Add a cold-interpreter comparison of legacy unittest module and discover entrypoints, including their actual class/method skip states, and exercise the direct-file entrypoint plus extracted Windows custody contracts in the existing Windows Firebase gate. The existing Linux and macOS full audit contract invocations remain required; no duplicate discovery, new heavy workflow or vendor execution is introduced. Static preservation is not runtime qualification.

## Sixth checkpoint: cross-platform current-source coverage and partial repair

The Linux full30 audit is retained. Six additional hosted cells in the existing live-install workflow exercise Gemini 0.66.0, Copilot 1.0.105 and Cline 3.0.74 on actual macOS and Windows, with one frozen plugin and one frozen Skill per cell. They bind checkout/tree, installer and fixture digests, require a matching native version, independently preserve both reports, and reject non-native or incomplete results rather than relabeling them as PASS. These representative cells are not the full published 30-source matrix.

The mixed-state journey now removes one exact receipt-owned Claude project directory inside the disposable fixture, repairs only that selected saved Skill through the public CLI, requires the original installation/binding/physical identity and full restored payload, and verifies the intact sibling, external Codex Skill and native Claude user plugin again before owned-only removal. Existing native inventories and custody helpers remain the authority. Actual hosted qualification is still required.

## Absent-client effects

The mixed selector requires exactly the real pinned Codex and Claude choices. In addition to the receipt and foreign-client checks, the journey now asserts that OpenCode's disposable user config/data/cache/state and both projects' native/managed paths remain absent from baseline through refusal, installation, repeat, repair and removal. The independent inert control rejects unexpected files and empty directories. This is a negative effect test, not a claim of OpenCode native execution.

## Coverage routing inventory (not qualification)

| Active client(s) | Current-source execution routes | Remaining boundary |
| --- | --- | --- |
| Codex, Claude, OpenCode | Native Client Runtime on Linux/macOS/Windows; mixed Codex/Claude keyboard and saved lifecycle required in Codex source lane | Exact-head completion and retained native discovery; OpenCode V1/V2 scopes stay distinct |
| Gemini, Copilot, Cline | Linux live full30 and project runtime; macOS/Windows representative plugin + Skill cells in live-install-audit | Additional full-cohort, trust/Prepared and actual native readback gaps must be reconciled, not inferred from historical npm |
| Pi | Linux live full30 registration and dual Skill cohorts; Pi Global and Project Native Runtime on all three OS families | Registration, Prepared, native discovery and actual tool call remain separate |
| Hermes, Antigravity | Dedicated three-OS native workflows; Hermes Project installation workflow | Prepared Project MCP/IDE boundaries per PROJECT_CLIENT_SUPPORT; no vendor authentication inferred |
| Kiro | Three-OS no-auth installation gate; macOS full30 Prepared cohorts | Native discovery/runtime beyond admitted no-auth capabilities must remain separately qualified |
| Kimi | Linux full30; current 2.5.2 project MCP/native call on Linux/macOS | Windows exact supported pinned host and per-kind current-source lifecycle require evidence; do not extrapolate 2.5.2 from another OS |
| Qoder | Linux full30 and scoped native diagnostics; historical npm macOS/Windows lanes | Current-source macOS/Windows native registration or exact Prepared/refusal still needs separate evidence |
| Cursor, Windsurf/Devin, Grok | Linux remaining-client audit and client-specific native/Prepared routes | macOS/Windows vendor provisioning and scope-specific evidence outstanding; optional authenticated model workflows not required |
| ChatGPT Desktop/Web | Linux Codex-backed Desktop audit and existing user/manual mapping | No supported native project filesystem adapter; keep Web/manual and any unsupported surfaces separate |
| VS Code | Frozen by owner; no new implementation or automatic native qualification | Preserve existing sources/fixtures |

The table is an inventory of existing workflow routes and outstanding gaps, not an assertion of support or PASS for every cell.

## Refusal custody checkpoints

Before the first terminal journey, bind the originally observed foreign Codex/Claude files, native Claude registration/marketplace files and absent OpenCode paths to one disposable-root-relative custody receipt. Both native terminal drivers verify these same authorities before consent, immediately after a declined review, and before the later accepted review. The Go acceptance requires the exact absent-path count and matching foreign custody counts across all three checkpoints, and verifies that the final receipt bytes match the original SHA-256. No later success can erase an observed refusal side effect. Local isolated Python controls exercise the actual new custody helper; hosted native qualification remains outstanding.

## Independent review corrections

The Windows audit fixtures now use an observable read-only attribute mutation for Copilot (restored before removal), keep the Unix execute-bit control unchanged, and explicitly skip only the two POSIX-only Marketing Kit permission-bit subcases on non-POSIX hosts. The Codex TOML fixtures serialize exact path strings and preserve the intended outside-root/wrong-marketplace refusal controls, including Windows paths. The shared terminal trust checkpoint retains both presence and the full value of the selected project trust record so a decline cannot silently create or alter an untrusted entry. These are narrow review-driven fixes, not reduced native acceptance requirements; real platform execution remains mandatory.

## Acceptance

- All prior tests discovered exactly once; no removed assertion, fixture or platform gate. Capture old/new inventory, real results and explicit skips, including direct file/module invocation and focused `-k` filters.
- Mixed native terminal proof on actual Linux/macOS/Windows; exact vendor versions/binary digests, selected agent list and absence controls, bounded terminal evidence, state/list/readback and before/after ownership checks.
- Per-client/OS/component matrix with explicit unsupported and manual activation boundaries. Fail on unexplained missing or misclassified evidence. No synthetic proof promoted to native.
- Independent review, applicable final-head E2E and ordinary authorized merge, then actual resulting-main checks. Pending/skipped/cancelled are not PASS. Avoid restarting #1078 just to add unrelated coverage.

Complexity: mixed TUI 7/10, platform matrix 8/10, mechanical split 4/10; estimated confidence before real host qualification 6/10. Test-only scope; no public product or security changes without a reproduced defect.

## Windows audit custody decomposition

Extract the platform-neutral Firebase lifecycle budget contract and Windows-only owned file capture contracts together (6 original named test methods, unchanged class source and Windows guard). Keep both original class exports, legacy discovery and shared path routing; extend the existing discovery regression to verify both class-level skip states. The monolith is now 10,713 lines (previously 11,016). Static selector equality and exact moved class text were checked; native Windows execution is still required.

## Current-source cross-platform evidence follow-up

The existing macOS/Windows representative audit now also schedules two actual Qoder 1.1.81 User-plugin cells using the same pinned vendor package as the published audit. Each requires a real native registered identity/version after repeat and native absence after removal, in addition to the complete lifecycle and foreign-file checks. The two Qoder Project Skill cells are still outstanding: their existing Linux-only Prepared observer is not a portable Ready claim. The earlier six Gemini/Copilot/Cline cells retain both kinds. The workflow attempts each admitted kind independently even if another report is missing or malformed, and binds each result to the exact checkout, PR head, run ID, host architecture and selected fixture. Local mocked report/admission controls do not qualify the actual vendor runtime or either host.

## Codex SQLite contract decomposition

Move 16 existing Codex plugin/Skill and Marketing Kit SQLite lifecycle tests plus their original helpers into two plain mixins in one cohesive module. Keep the original unittest classes in the legacy module, so fully qualified test IDs, explicit selectors and discovery remain stable. Original method bodies are preserved byte-for-byte (excluding surrounding boundary whitespace). The legacy file is now 10,229 lines (previously 10,716). Extend the existing discovery guard and CI routing contract for this module and the existing Windows custody module. Static inventory equality is not runtime or native qualification.

## Kimi current-source cross-platform Skill coverage

Extend the existing current-source audit with two representative genuine Kimi 2.3.2 Project Skill cells, macOS and Windows. Windows reuses the existing official GitHub asset SHA-256 pin and verified extractor, not an npm command shim; macOS reuses the existing pinned npm version. Require native public Ready after add and repeat, exact source lock and Skill bytes, owned removal and foreign preservation. Bind the Windows client executable and unchanged digest to the report; the read-only download token is restricted to its acquisition step. The Linux-only repeat-log exception is not broadened; unexpected native writes still fail. Kimi User plugin registration/reload is a distinct outstanding boundary. These are scheduled qualification cases, not claims of execution.

The pre-session snapshot also binds the SHA-256 of the complete ordinary `.claude.json` profile bytes, not only the selected and one foreign project record. This detects unrelated project trust entries, global preferences and even formatting-only changes that alter the bytes between opening the TUI and consent; the same full-profile digest is required after decline. The project `.claude/settings.json` is also compared by parsed content and byte digest. The profile-custody regression is exercised by the cross-platform native-client workflow's inert Windows-ConPTY controls on Linux, macOS and Windows.

## Windows hosted custody failure correction (2026-11-30)

The Windows Firebase capture job [141534290989](https://github.com/777genius/universal-agent-plugins/actions/runs/46322696766/job/141534290989) on `c50702db` passed its first 13 and 12 contract tests, then failed ten subcases of the newly routed real NTFS custody contracts before vendor provisioning. Five positive retirement/verdict subcases refused at the private ACL gate; five ACL mutation subcases failed with Windows error 5 before reaching the retirement verdict. The shared audit custody implementation is unchanged from the parent. Python 3.12.10 on Windows implements `mkdir(mode=0o700)` using a protected OWNER RIGHTS ACL, unlike Go's inherited directory creation. The disposable retirement fixture now inherits its already-private Windows parent rather than replacing its ACL with that Python special case; POSIX mode 0700 is unchanged. The ACL-negative fixture uses the documented named DACL mutation API, preserves private principals for cleanup on directory mutations, introduces an explicit foreign read trustee, and requires the same held object's ACL to actually change before testing fail-closed behavior. No production custody requirement or native verdict was relaxed. Two local mode-dispatch subcases and five inert API/readback subcases passed; Windows execution of the fix and the actual Firebase native lifecycle remain unqualified. References: [CPython OWNER RIGHTS behavior](https://github.com/python/cpython/issues/157876), [SetNamedSecurityInfoW](https://learn.microsoft.com/en-us/windows/win32/api/aclapi/nf-aclapi-setnamedsecurityinfow).

## Windows audit observer routing correction (2026-11-30)

The genuine hosted Windows [Firebase capture job 141579065353](https://github.com/777genius/universal-agent-plugins/actions/runs/46336857828/job/141579065353) at `c335392b` passed 25 earlier contracts and the actual NTFS held-retirement, marker, ACL/ADS refusal, and existing-case protection tests. The shared public/verdict control failed three positive subcases (baseline, unrelated source, other target); its negative subcases did not fail. The audit still gated `claude_before` on Linux alone, so the already implemented Windows retirement observer could never be constructed through `do_case`. Route Windows Claude Project Skills through the same pre-add snapshot and strict existing observer, keeping all receipt, native custody, raw residual and cleanup gates unchanged. The existing seven-subcase contract remains required, now with concise failure diagnostics. macOS admission is unchanged. Local execution of the extracted platform/kind/target predicate passed 12/12 controls after reproducing the Windows omission (11/12 before). These are not native vendor results; the real Windows Firebase vendor lifecycle was not reached on the failing head, and the new head requires actual hosted requalification.
