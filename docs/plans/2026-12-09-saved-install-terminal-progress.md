# Saved installation progress and isolated native probe failures

## User problem and evidence

The released `0.1.119` saved `add playwright --target codex,opencode` flow on
macOS arm64 prints security review on an active preparation line, then reduces
both agents to one `Applying changes` activity. Two supplied diagnostic records
show a Codex native identity timeout; another shows an explicitly canceled retry.
The multi-target record marks OpenCode not attempted after the Codex timeout.
These records identify the failing step, not why the vendor command stalled.

Current main inspected: `005cf5e8a5ba46fa1af7978f160ecfea03d4cf8e`.
No supplied user paths or full private diagnostics are copied into this plan.

## Scope and implementation

1. Give stdout and stderr one activity handoff. Join animation before ordinary
   output, retain terminal identity and theme through wrappers, and restore the
   command streams before subsequent prompts or results.
2. Connect saved dependency installation to the existing per-agent binding
   board. Show queued, preparing, applying and actual final outcomes, with a
   visible active-row animation. Retain per-binding counters for multiple
   packages. Final transaction outcomes override interim animation events.
3. Isolate only a positively identified, closed, read-only Codex registry probe
   timeout. Keep parent cancellation/deadline, unknown process cleanup, recovery,
   changed reviewed authority and unclassified deadlines as stop conditions.
   Preserve cleanup errors when the child context also expires. Do not extend
   the timeout or claim that a timed-out Codex installation succeeded.
4. Use the paired binding identity in human failure summaries, including
   pre-commit failures with no native client result. Keep public JSON semantics,
   package ownership, locking, retries and durable state authoritative.
5. Review multi-target retry and partial success presentation for adjacent
   defects. Fix demonstrated issues within this flow; record remaining limits.

The saved coordinator still prepares and commits each binding against fresh
state. Displaying all agents together does not introduce concurrent writes to
the shared transaction state. No second installer, renderer or resolver is added.
Frozen VS Code behavior and release publication are outside this change.

## Verification

- Actual PTY: changing frames, multiple agents, review and warning handoff,
  terminal resize/narrow fallback, cleanup before retry input.
- Outcome contracts: success, local closed timeout with a subsequent successful
  target, parent cancellation, raw deadline, unknown cleanup, partial results,
  setup required, unchanged bindings and multiple packages for one agent.
- Human summary keeps package and agent names on a pre-commit failure; public
  JSON, plain and redirected output retain their contracts.
- Run focused tests and race checks, then required `make lint` and
  `make test-core`. Report host limitations and any pre-existing failures
  separately; skipped, queued and unrun cases are not passes.
- Independent review of final code before considering integration. No release
  or successful live macOS vendor installation is claimed from fixture results.

## Estimate and decisions

Initial estimate: 250–450 production LOC and 250–450 test LOC, reusing existing
presentation and outcome owners. Complexity 4/10, expected reliability 8/10,
confidence in the reproduced output/peer-stop defects 9/10. Confidence in the
underlying vendor hang cause remains low until native command evidence exists.

The existing Bubbles spinner accepts zero-valued tick messages and advances.
The initial suspicion that its message identity froze animation was disproved
by dependency source inspection; the missing per-agent board and competing
output streams are the demonstrated presentation defects.

## Exact Codex version investigation

The user confirmed `codex-cli 0.162.0`. Official source at
[`rust-v0.162.0`](https://github.com/openai/codex/tree/rust-v0.162.0) supports
`plugin list --json`; the arguments do not launch the interactive agent.
However, [`run_plugin_list`](https://github.com/openai/codex/blob/rust-v0.162.0/codex-rs/cli/src/plugin_cmd.rs#L244-L273)
loads configuration/authentication and awaits the remote catalog before printing
installed plugins. Omitting `--available` only changes the output filter.

The catalog has per-request budgets and pagination; authentication happens
before that request budget. This gives possible delay boundaries but does not
identify the user's actual stall. Restricting to one marketplace changes the
observed identity set, disabling the plugin feature can hide installed entries,
and using a fresh profile would inspect the wrong user state. None is used as a
shortcut. The scoped error now records the actual command, budget, elapsed time
and confirmed process cleanup; its human explanation identifies the agent check
without guessing a network failure.

## Review refinements

- A joined timeout plus another runner/persistence failure is not isolated.
  The Codex marker requires the actual deadline through a single-cause chain.
- A failed Prepare has no installer Result. The board now receives that real
  failure immediately, so the first agent cannot keep spinning while another
  agent proceeds.
- Paired binding metadata remains private human presentation data. Public
  native result fields are not filled with invented successful identity.
- A stored technical log does not make raw provider errors suitable for the
  human summary. The same concise classified explanation is shown with or
  without a log, and user-scope output omits an empty project-root line.

## Qualification boundaries

The CLI composition regression invokes public `deps sync --locked --yes` with
the actual installer facade, immutable package store and Codex/OpenCode adapters.
Only vendor execution and version evidence are explicit fixtures. It asserts
the Codex isolated timeout, subsequent OpenCode completion and durable active
binding, readable package/agent names, and a retry set containing only Codex.
The native fixtures are not evidence of a live vendor installation.

Complete `make lint` now passes both size/architecture and all-rule changed-line
checks in all four modules. The shrink-only baseline remains at 137 exclusions.
The portable final CLI race suite passes 52 top-level tests and 90 subtests with
zero skips, failures or race reports. This includes the public saved-add PTY
journeys and both mixed-agent timeout/foreign-identity compositions.

The broader local `make test-core` attempt encounters unavailable native
process-containment (`/proc/.../children`) and Unix-socket prerequisites. An
expanded CLI selection also fails its existing real-Git saved-target journey on
the same containment prerequisite; the successful portable suite does not claim
that Git test passed. Checks and assertions are not weakened to qualify the host.
The PR records exact-head native/CI results separately; queued, pending and
skipped work is not a pass.

A production-binary PTY matrix revealed a false-positive negative case: an early
containment refusal could satisfy the intended synthetic Codex registry refusal.
The fixture now logs the actual query to its bound absolute path and requires
that observation before qualifying the refusal. A failure before native launch
is consequently a failed case. The real Cursor installation journey passes;
Codex process qualification still requires a supported native host.

Remaining unknown: the stall inside the user's Codex 0.162.0 process. Its
successful live macOS retry and a published replacement for npm `@latest` are
not established by this change.

## Additional reported selection and confirmation regressions (2026-12-10)

The owner requested completion, E2E qualification and merge of this PR, and
reported three adjacent problems in the released saved-add path:

1. Copilot was automatically selected from its configuration directory even
   though its required CLI executable was absent. Detection is evidence of a
   surface, not installation eligibility. Saved automatic selection now asks
   the existing scope-aware installer `RequiresClientExecutable` policy and
   explains unavailable targets. Explicit targets retain installer admission;
   file-only Cursor and supported project surfaces remain eligible. Detection
   itself is not changed and no client-ID branch is added.
2. Saved add bypassed `renderInstallReview` and the shared terminal prompter,
   displaying flat lines and a raw `[y/N]` question. Ordinary interactive add
   now reuses the existing plan cards and `Apply this plan?` confirmation with
   Yes selected by default. Minimal detached display facts come from the same
   preflight plans. They are not prepared-operation authority, do not retain
   raw MCP configuration or snapshot handles, and are reset for each preflight.
   Explicit `--target`, `--yes`, JSON, plain/nonterminal and other dependency
   commands retain their consent contracts. A real PTY regression also checks
   retained-target notice handoff before any later cursor repaint. A nonempty
   notice starts a fresh, sequential preparation activity for remaining slow
   preflight work; the old activity stays joined. Later output and every exit
   stop the new activity. Plain and machine output receive no duplicate phase.
3. The supplied later log shows Gemini refusing a foreign native identity and
   OpenCode completing. Gemini's existing inspector is correct to preserve an
   unowned requested Skill path or MCP key; the log does not identify which one
   or its original installer. The actual defect is classification: the existing
   typed `ErrForeignNativeIdentity` became generic retryable `FAILED`. It now
   uses the existing `FOREIGN_DESTINATION` category, explains the ownership
   decision and suppresses an automatic unchanged retry. Other foreign-file
   policies and higher-priority cleanup/recovery/security errors are retained.

The composed Gemini/OpenCode regression verifies unchanged foreign bytes, no
Gemini ownership receipt or new skill, and a durable active OpenCode binding.
This does not adopt a native installation. Continuation of verified older
UAP-owned installations is the separate work in
[#1192](https://github.com/777genius/universal-agent-plugins/pull/1192).

The terminal acceptance cases exercise the actual shared prompter, keyboard
input, preview-before-consent, default Yes, No/Escape with unchanged intent and
state, and terminal restoration. A two-agent picker followed by queued double
Enter is required to decline; stale input is not fresh installation consent. Acquisition/native fixtures are identified as
fixtures; real TTY evidence is not advertised as live vendor qualification.

## Completion follow-up (2026-12-10)

The first implementation merged as PR #1193, commit
`73708cc56cbcd0d75693c02a90e9eacbdf9cf063`. The local qualification above belongs
to that implementation. The owner's renewed E2E request includes closing the
remaining presentation gaps and qualifying the complete CLI suite.

The follow-up has four concrete parts:

1. Reuse the same binding board in `deps repair`, argumentless `install` drift
   repair, and dependency import/copy with installation. Keep their existing
   consent, policy checks, prepared operations and transaction coordinator.
2. Suspend cursor painting before diagnostic output and prompts. Resume only at
   explicit work boundaries, including successful security authorization before
   SDK preparation. Start below completed output; never resume from a timer or
   a writer callback while a prompt may be active. Preserve sticky fallback
   after resize/output failure and join the renderer on every exit.
3. Complete the diagnostic contract: failed human rows always show classified
   wording, while the existing private, sanitized technical detail retains both
   the typed error chain and the native result's explanation/instructions.
   Original native/public JSON facts and healthy peers remain unchanged.
4. Reconcile the two complete-suite assertions that still expect the previous
   raw-human-detail and generic foreign-native classification policies. Retain
   their privacy, native fact and failure-priority assertions; do not delete a
   test to conceal a failure.

Acceptance includes real PTY progress through warnings/security consent and
blocked preparation, two-agent repair/install/import, cancellation and terminal
reuse, multiple diagnostic writes, plain/JSON output, and private log contents.
Run the full relevant gates and independent code review on the final commit.
Record local process-host limitations separately from actual hosted failures.

The existing native matrix pins Codex 0.162.0 for current source. Its genuine
client results are required evidence, distinct from composed timeout fixtures;
neither proves why the user's authenticated Mac process stalled. No supported
complete offline registry query has been identified in that vendor version.
Ownership and process containment are not relaxed to work around the stall.

Estimated additional production code: 150–280 LOC; tests: 250–500 LOC.
Complexity 4/10, expected reliability 8/10, design confidence 9/10. The live
vendor-hang cause remains unconfirmed. PR #1192 continues to own continuation
of eligible older UAP installations; this follow-up does not change that policy.
Release publication remains subject to the existing owner authorization and
qualification contract.
