# Critical audit remediation — bounded filesystem and execution guarantees

Baseline: 8a4e4b1dda7ece261765d8c4bdd90de466c94765. Owner request: one focused PR; implement and qualify end-to-end; do not wait idly on CI; no unrelated architecture or client-feature changes. The PR moved from Draft to Ready after the A2/A5 regression was fixed; merge remains gated on exact-head qualification and independent review.

## Scope and outcome

- A1 (9.0): bundle replacement must not destroy a live destination before a verified new tree is published.
- A2 (8.8), A5 (8.0): binary install must preserve the previous executable on failure/cancellation; no-force publication must be truly exclusive, including a concurrent writer after preflight.
- A3 (8.5): shared mutation lock must reject symlinks, hardlinks and non-regular objects before metadata/permission changes. Retain one stable OS lock and handle; read-only acquisition must share the same identity contract. Do not modify foreign files.
- A4 (8.3): scanner output caps must hold even when io.Copy uses ReaderFrom. The HOLD VS Code PR #530 contains the original fix; port only the small bounded-buffer fix and regression, not its research/scanner selection changes. Coordinate overlap; do not merge #530.
- A6 (7.5): management observation writer and reader must agree on the serialized byte cap (including newline); a rejected write cannot replace a valid previous record.
- A7 (7.0): binary downloader retries 429 with a bounded, cancellable Retry-After; no wait after final attempt, no unbounded or overflowed durations.

Exclude: #1078 Directory bootstrap refresh, #1152 native TUI coverage, #832 experimental Codex env forwarding, #1114 deferred resources/MCP, changes to Go/toolchain versions, releases, unrelated security policy or new global framework. Do not broaden --force into authorization for symlinks or special files.

## Execution plan and acceptance matrix

| Work | Implementation | Required evidence | Estimated production/test LOC |
|---|---|---|---:|
| A1 | Reuse existing dirswap Manager/receipts and verified rollback instead of delete-first. Stage in same parent; pin the old directory; verify empty destination again for no-force; use exclusive publication. Reject filesystem root and non-directory targets. Keep journal/backup on uncertain rollback/commit; never delete evidence or automatically replay untrusted journals from unrelated directories. | Real archive install/overwrite/no-force; injected errors before/after backup and activation; conflicting newcomer preserved; original bytes restored or retained in identifiable recovery path; committed cleanup. | 90–150 / 130–230 |
| A2/A5 | Add explicit publication capability at FS boundary without silently weakening existing custom adapters; keep public legacy method source compatible. Stage, verify size, chmod and sync, check context, then publish while retaining the staging file and parent-directory handles; close them only during identity-checked cleanup after publication (closing before publish would reopen a pathname race). No-force: atomic hardlink of private staged file (same filesystem), fail closed if unsupported. Force: same-directory platform replacement without pre-delete; never chmod/truncate old inode. | Real filesystem existing executable, deterministic reader cancellation/error, same-destination competing create, successful replacement, permissions; Windows sharing violation preserves old file. | 70–120 / 100–170 |
| A3 | Use platform no-follow handle open; reject nonregular objects and multiply-linked files via handle metadata (Unix fstat/Windows file information). Confirm path/handle identity before/after OS locking, use handle chmod, keep retained lock inode; apply validation on read-only path. | Hardlink sentinel unchanged incl. permissions; symlink and directory rejected; contention/release; Windows reparse/link test where supported; no FIFO blocking. | 90–150 / 70–130 |
| A4 | Named buffer field (not embedding), keep exact write contract, independently verify both streams and overflow. | io.Copy from reader without WriterTo forces original bypass; oversized stdout/stderr fails; normal/exit 1 reports continue existing behavior. | 10–20 / 25–45 |
| A6 | Count final bytes on write; boundary test actual Store Save/List/ByRequest. | Exactly limit round-trips, one above rejected, prior bytes retained. | 3–8 / 40–65 |
| A7 | Parse delta seconds or HTTP date; cap server delay at documented 30s; use one context-aware wait, preserve existing retry backoff and final failure semantics. | Local synthetic HTTP 429, cancellation, malformed/huge/date, final attempt no sleep; no real credentials. | 25–50 / 55–90 |

Estimated total: production 288–498 LOC, tests 420–730 LOC. Complexity 6/10, risk before fixes 8/10, expected confidence after full qualification 8/10. Estimates, not measured results.

## Seven critical review passes (plan revision record)

1. Failure atomicity: delete-first is invalid even if staging is complete. Prefer existing proven directory swap; never remove backup on failed publish; binary force uses replace rather than unlink; distinguish uncertain commit from rollback.
2. Race review: preflight is not authorization at commit. Pin existing directory identity; repeat empty check on its moved copy; use exclusive rename/link instead of check-then-overwriting. Preserve foreign newcomer on conflict. Avoid a broad inter-process lock framework.
3. Security review: lock files are user/project-controlled paths; no-follow and link-count validation must happen on actual handle before chmod/truncate. Reject FIFO/device and reparse points. No real secrets or unsafe shell runs in tests.
4. Platform review: Linux/macOS and Windows differ in overwrite and lock semantics. Use existing dirswap platform primitives; no cross-device copy fallback. File install stays on Go 1.22 module baseline; do not add a dependency on the higher-Go integrationctl module to plugininstall. Windows replacement must not pre-delete on sharing violation.
5. Compatibility/DRY review: maintain existing commands and metadata; retain old FS method for direct legacy callers, add narrow explicit install-publication capability, refuse unsafe adapters rather than assuming atomicity. Preserve stable lock names and contention semantics. #530 overlap limited to named-buffer change; no scanner version changes.
6. Failure/recovery review: directory commit errors may already publish; return actionable retained evidence instead of destructive retry. Do not auto-trust sibling journals. Persisted management records must round-trip; cap exact serialized bytes. Retry cancellation must use request context and not stack server sleep on exponential backoff.
7. Qualification/scope review: separate static reasoning, local executed tests, hosted matrix, and independent review. No claims of E2E PASS for queued/skipped or synthetic-only checks. Run focused tests and broader existing tests where possible; keep implementation and fixes in this one focused PR. Move it to Ready once known blocking source findings are fixed; merge only after independent APPROVED and qualified exact HEAD.

## Runbook / release gate

1. Re-fetch current main/open PR paths, record overlap. Commit plan before implementation.
2. Add A1/A2/A5 filesystem regression tests with fault injection only where existing real filesystem cannot deterministically reproduce; avoid widening production injection surfaces.
3. Add A3 platform regression, A4 bounded-buffer tests, A6 exact size, A7 HTTP cancellation. Reuse repo test helpers; no flaky wall-clock assertions with long sleeps.
4. Run gofmt on changed Go files, package tests with race where supported, full existing relevant modules and native lifecycle CI for touched shared lock/scanner. Suggested commands: plugininstall `go test ./...`; cli `go test ./internal/app ./internal/agentpluginscli/managementstate`; agentplugins `go test ./adapters/processlock ./adapters/securityscan`; native Linux/macOS/Windows lanes via existing workflows. Inspect actual HEAD check selection; no artificial reruns.
5. Review final diff for seven concerns again, check no unrelated files, verify branches #1078/#1152/#530 for conflicts; record executed tests with exact commit and limitations.
6. Keep all work in this focused PR; no release. Merge only after independent approval and qualified exact HEAD. If local checkout/toolchain is unavailable, document this fact, use exact pinned source and safe isolated harness where possible; do not fabricate local/E2E evidence.

### Evidence ledger
- [x] Baseline and open PR heads checked.
- [x] Seven plan review passes documented above.
- [ ] Implementation complete.
- [ ] Regression tests executed against exact source.
- [ ] Cross-platform qualification and independent review.
