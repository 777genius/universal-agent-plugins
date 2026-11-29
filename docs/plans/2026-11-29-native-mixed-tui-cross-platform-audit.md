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

## Acceptance

- All prior tests discovered exactly once; no removed assertion, fixture or platform gate. Capture old/new inventory, real results and explicit skips, including direct file/module invocation and focused `-k` filters.
- Mixed native terminal proof on actual Linux/macOS/Windows; exact vendor versions/binary digests, selected agent list and absence controls, bounded terminal evidence, state/list/readback and before/after ownership checks.
- Per-client/OS/component matrix with explicit unsupported and manual activation boundaries. Fail on unexplained missing or misclassified evidence. No synthetic proof promoted to native.
- Independent review, applicable final-head E2E and ordinary authorized merge, then actual resulting-main checks. Pending/skipped/cancelled are not PASS. Avoid restarting #1078 just to add unrelated coverage.

Complexity: mixed TUI 7/10, platform matrix 8/10, mechanical split 4/10; estimated confidence before real host qualification 6/10. Test-only scope; no public product or security changes without a reproduced defect.
