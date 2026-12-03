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
| `${VAR}` in an MCP entry was written verbatim to Cursor, OpenCode, Codex and other clients that use another syntax or none, so the server received the literal text | APM's per-client variable matrix; ToolHive issue 7408 ("silently broken entries") | Owner accepted a refusal: `ClientTraits.RefusesMCPEnvReferences` plus `domain.HasMCPEnvReference`; the planner skips the server with `env_interpolation_not_supported_by_client` and never rewrites values. Clients that expand `${NAME}` (Claude Code, Copilot CLI, Gemini CLI, Kiro, Hermes) and frozen VS Code are unchanged. Table and sources in `MCP_PORTABLE_STANDARD.md` |
| Conflict messages for transitive dependencies named direct consumers, not the path from the root | APM dependency chains (not re-checked against APM source in this change) | Each demand records its consumer's source key; the conflict follows each consumer's first demand back to `uap.toml` (`uap.toml -> app@1.0.0 -> pkg-a@1.2.0 -> shared commit ...`). At most 8 paths in a stable order plus `and N more`, 8 steps per path with the root dependency and nearest consumers kept, a 64-step walk bound, manifest text stripped of control and formatting characters. The old-format test in `resolver_conflicts_test.go` asserts the exact new text |
| `install --yes` replaced a user-edited managed package (`projection_mismatch`) instead of refusing | APM keeps user edits unless told otherwise | `install` refuses before any change with `--yes`, `--dry-run`, JSON or without a terminal, keeps the edits and names the exact `agentplugins repair` command (JSON code `MANAGED_FILES_EDITED`); an interactive terminal run asks first. Missing managed files are still restored. No new flag: the repair command is the explicit intent |
| Native `.codex-plugin` packages were installed without a security assessment: the evaluator was never called for them | Found in this audit | `securityscan` scans them through a private copy with a synthesized root `plugin.json` (lintai 0.1.3 refuses a root without one), same policy and fail-closed behavior, own cache key, never the signed index. Partial coverage: skills, `.mcp.json` and instruction files; lintai does not read `.app.json` or `.codex-plugin/plugin.json`. These installs now need the scanner, and native packages with a blocking finding are stopped |

## Open, with the reason they were not done here

| Gap | Why not now | Decision needed |
| --- | --- | --- |
| `install --yes` repairs a user-edited managed package (`projection_mismatch`) instead of refusing; APM refuses and keeps user edits | Documented, tested behavior of the converge verb (`docs/UAP_DEPENDENCIES.md`, `install_e2e_test.go`); changing it is a product decision | Owner: refuse with the exact `repair` command, or keep |
| `${VAR}` in an MCP entry is written verbatim to Cursor, OpenCode and Codex, which use other syntaxes | Deferred in `MCP_PORTABLE_STANDARD.md`. A refusal per client was prototyped (local branch `feat/mcp-env-syntax-refusal`), but Agent Plugins 1.0 section 9.2 says such tokens are literal and shared fixtures and E2E rely on that | Owner: amend the standard, then take the prototype |
| Interrupted native install after SIGKILL needs manual `state-v2.json` recovery for most clients | Larger shared confirmer, about 150-250 lines | Owner |
| Clients present in ToolHive or APM and absent here (Zed, Continue, OpenClaw, Amp, Trae, LM Studio, Mistral Vibe, Factory; Qwen Code and Goose now have source adapters proven against the real CLIs on one macOS arm64 machine, hidden on the public site until a qualified release) | A client needs an adapter, golden files, a native E2E and a landing/README row (about 1,200-2,500 lines); `.agents/skills` is owned by Codex at project scope, so clients that read only that folder need a shared-ownership design | Owner: which client first (research favours Qwen Code, then Goose) |
| Managed or MDM policies that silently neutralize a client config are only detected for some clients | Policy paths must be re-verified against current client documentation | Owner |
