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
| `install --yes` replaced a user-edited managed package (`projection_mismatch`) instead of refusing | APM keeps user edits unless told otherwise | `install` refuses before any change with `--yes`, `--dry-run`, JSON or without a terminal, keeps the edits and names the exact `agentplugins repair` command (JSON code `MANAGED_FILES_EDITED`); an interactive terminal run asks first. Missing managed files are still restored. No new flag: the repair command is the explicit intent |

## Open, with the reason they were not done here

| Gap | Why not now | Decision needed |
| --- | --- | --- |
| Native `.codex-plugin` packages are installed without a security assessment (checked: the evaluator is never called for them; the hidden-Unicode gate above does run) | lintai fails on a root without `plugin.json`, so the package has to be scanned through a synthesized view; it would not cover `.app.json` or `.codex-plugin/plugin.json`, would make lintai mandatory for these installs and would block existing packages with blocking findings | Owner: synthesize a view (about 100-150 lines) or refuse native packages when the scanner is on |
| `${VAR}` in an MCP entry is written verbatim to Cursor, OpenCode and Codex, which use other syntaxes | Deferred in `MCP_PORTABLE_STANDARD.md`. A refusal per client was prototyped (local branch `feat/mcp-env-syntax-refusal`), but Agent Plugins 1.0 section 9.2 says such tokens are literal and shared fixtures and E2E rely on that | Owner: amend the standard, then take the prototype |
| Interrupted native install after SIGKILL needs manual `state-v2.json` recovery for most clients | Larger shared confirmer, about 150-250 lines | Owner |
| Clients present in ToolHive or APM and absent here (Zed, Goose, Continue, Qwen Code, OpenClaw, Amp, Trae, LM Studio, Mistral Vibe, Factory) | A client needs an adapter, golden files, a native E2E and a landing/README row (about 1,200-2,500 lines); `.agents/skills` is owned by Codex at project scope, so clients that read only that folder need a shared-ownership design | Owner: which client first (research favours Qwen Code, then Goose) |
| Managed or MDM policies that silently neutralize a client config are only detected for some clients | Policy paths must be re-verified against current client documentation | Owner |
| Conflict messages for transitive dependencies name direct consumers, not the path from the root | Message format is asserted by tests | Low priority |
