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

The local full `make test-core` attempt encountered unavailable native process
containment (`/proc/.../children`) and Unix-socket prerequisites. Full lint's
size/architecture passes succeeded in all four modules, but its root-module
all-linter pass was killed by host memory pressure. Scoped checks retain the
same configured rules; neither host limitation is reported as a full gate pass.
The PR records final focused tests, race checks, scoped lint and exact-head CI
separately. Its existing `ci:github-hosted` route enables ordinary native-host
qualification without changing gates or relaxing process containment.

Remaining unknown: the stall inside the user's Codex 0.162.0 process. Its
successful live macOS retry and a published replacement for npm `@latest` are
not established by this change.
