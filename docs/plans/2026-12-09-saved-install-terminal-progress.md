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
