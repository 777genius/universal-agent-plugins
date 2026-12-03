# Competitive gap register (2026-12-03)

Result of comparing UAP's installer with [Microsoft APM](COMPARISON_MICROSOFT_APM.md)
and [ToolHive](COMPARISON_TOOLHIVE.md) by reading both projects' source and
auditing this repository's code. Statuses describe this repository at the
commit that introduced the file. Nothing here is a release claim.

## Closed in this change

| Gap | Source of the idea | Change |
| --- | --- | --- |
| Hidden-instruction Unicode in package content was not checked by UAP itself (the pinned lintai 0.1.3 reported nothing for tag characters, bidi controls or variation selectors) | APM content scan | `adapters/contentguard`, wired in `loadSnapshotMode` and in the stored-snapshot loader; offline, all sources. Text and script files are scanned in full, opaque binaries are skipped, legitimate flag, ideographic and balanced-isolate uses are accepted |
| A FIFO at a client config path hung the installer while holding the path lock; `flock` waited forever | ToolHive atomic-write and lock notes; APM FIFO fix | `O_NONBLOCK` open, bounded lock polling, errors that name the file |
| Conflicted or newer `uap.lock` produced a raw JSON error | APM lockfile versioning | Named merge-marker line and version hint; file never rewritten |
| MCP server name was only checked for emptiness before becoming a config key | ToolHive name validation | `domain.ValidateMCPServerName`, applied by the loader |
| `git ls-remote` ran in the user's project directory at project scope | APM "never runs git from the project folder" | Throwaway working directory |
| Rewriting Claude/Cursor settings escaped `&&`, `<`, `>` in user commands | ToolHive/APM care for user-owned files | `shared.MarshalIndentJSON` |
| The review card showed only "1 MCP server", not what it runs | APM shows the command before install | `ComponentDecision.Detail`, built once in the planner: stdio command and args plus env names, or the remote URL without user info, query and fragment plus header names; never values; capped at 200 characters; shown as a `Runs` or `Connects to` row |
| Interrupted native install after SIGKILL needed manual `state-v2.json` recovery (closed for Gemini CLI and Cline in user scope only) | Audit of this repository | Before the first client write a bare attempt records a plan (`domain.NativeAttemptPlan`: planned skill and MCP objects plus which were absent) in `native-attempt-plans/<attempt>.json` beside the state file, written by both the CLI lifecycle and the installer facade. The state schema is unchanged because `state-v2.json` is decoded strictly and a new field would break older binaries. `clients.NativeObjectProbe` (shared skill-directory and MCP-entry probes) and one shared confirmer behind `ports.InterruptedAttemptConfirmer` let `repair --yes` adopt an object only on an exact planned match with a recorded absence proof, so a user's pre-existing or edited copy is never adopted. Doctor names the repair. Still manual: interrupted removals; runs started by older binaries or killed before the plan was saved; Kimi, Kiro, Windsurf and Hermes in user scope; every project scope except Claude Code (own confirmer); VS Code (frozen). OpenCode and Grok keep their journals. The estimate of 150-250 lines was low: about 700 production and 450 test lines |

## Open, with the reason they were not done here

| Gap | Why not now | Decision needed |
| --- | --- | --- |
| `install --yes` repairs a user-edited managed package (`projection_mismatch`) instead of refusing; APM refuses and keeps user edits | Documented, tested behavior of the converge verb (`docs/UAP_DEPENDENCIES.md`, `install_e2e_test.go`); changing it is a product decision | Owner: refuse with the exact `repair` command, or keep |
| Native `.codex-plugin` packages are installed without a security assessment (checked: the evaluator is never called for them; the hidden-Unicode gate above does run) | lintai fails on a root without `plugin.json`, so the package has to be scanned through a synthesized view; it would not cover `.app.json` or `.codex-plugin/plugin.json`, would make lintai mandatory for these installs and would block existing packages with blocking findings | Owner: synthesize a view (about 100-150 lines) or refuse native packages when the scanner is on |
| `${VAR}` in an MCP entry is written verbatim to Cursor, OpenCode and Codex, which use other syntaxes | Deferred in `MCP_PORTABLE_STANDARD.md`. A refusal per client was prototyped (local branch `feat/mcp-env-syntax-refusal`), but Agent Plugins 1.0 section 9.2 says such tokens are literal and shared fixtures and E2E rely on that | Owner: amend the standard, then take the prototype |
| Interrupted native install after SIGKILL is still manual for the clients and scopes listed in the Closed row | Kimi user records a registry entry that is not a native object, Kiro registers through its CLI, Windsurf and Hermes user probes are not yet proven by tests, project scopes also depend on trust or effective-settings records, and a killed removal records no plan | Owner: which client or removal next; each needs a probe proven by crash tests |
| Clients present in ToolHive or APM and absent here (Zed, Goose, Continue, Qwen Code, OpenClaw, Amp, Trae, LM Studio, Mistral Vibe, Factory) | A client needs an adapter, golden files, a native E2E and a landing/README row (about 1,200-2,500 lines); `.agents/skills` is owned by Codex at project scope, so clients that read only that folder need a shared-ownership design | Owner: which client first (research favours Qwen Code, then Goose) |
| Managed or MDM policies that silently neutralize a client config are only detected for some clients | Policy paths must be re-verified against current client documentation | Owner |
| Conflict messages for transitive dependencies name direct consumers, not the path from the root | Message format is asserted by tests | Low priority |
