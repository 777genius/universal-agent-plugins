# Changelog

This log preserves repository changes across the earlier `plugin-kit-ai`
product and the current `agentplugins` installer. The accumulated Unreleased
section contains historical entries that have since shipped; its wording is not
the current availability contract. Use the versioned
[Agentplugins release notes](https://github.com/777genius/universal-agent-plugins/releases)
and [current documentation](https://universal-agent-plugins.com/docs/en/) for
published commands. Runtime SDK history remains in [sdk/CHANGELOG.md](sdk/CHANGELOG.md);
TypeScript Management SDK releases are in [sdks/typescript/CHANGELOG.md](sdks/typescript/CHANGELOG.md).

## [Unreleased]

Changes after `v1.2.4` land here.

### Added

- OpenClaw (the `openclaw` personal assistant CLI, formerly Clawdbot and
  Moltbot) is a new target, `--target openclaw`, in user scope. MCP servers
  become owned entries of `mcp.servers` in `~/.openclaw/openclaw.json`: stdio
  servers keep their `cwd`, Streamable HTTP and SSE servers get an explicit
  `transport`. Skills go to the managed Skills folder beside it,
  `~/.openclaw/skills/<name>`. Comments, a leading byte order mark, other
  settings and the user's own servers are never touched, and removal takes
  out only the installed entries plus the `mcp` and `servers` objects the
  install created. A file with no `mcp`, with `mcp` but no `servers`, or
  with entries in `mcp.servers` comes back byte for byte, with two
  exceptions: a trailing comma after the last member of the object the
  servers went into (the root, `mcp` or `mcp.servers`) is dropped, and if
  OpenClaw rewrote the file between the install and the removal, the created
  `mcp` and `servers` stay as empty objects. An empty `"servers": {}` comes
  back as an empty object over two lines, and a missing `openclaw.json` is
  left as an empty `{}` object. The directory follows `OPENCLAW_STATE_DIR`,
  `OPENCLAW_PROFILE` and `OPENCLAW_HOME` as OpenClaw does; an
  `OPENCLAW_CONFIG_PATH` naming any other file, relative paths and an
  immutable config (`OPENCLAW_CONFIG_READONLY=1`, `OPENCLAW_NIX_MODE=1`) are
  refused. A config that uses other JSON5 syntax, such as unquoted keys or
  single-quoted strings, or that takes its MCP servers from `$include`, is
  refused before anything changes, and so is a server that would make
  OpenClaw reject the whole file: one named `__proto__`, or a url OpenClaw's
  parser refuses although the package check admits it, such as a port above
  65535 or `<` in the host. `${NAME}` references are delivered and OpenClaw
  expands them for uppercase names; a remote url with one in its scheme,
  host or port is already skipped by the package check, so in a url they
  only reach the path and query.
  Project scope is not offered, and the landing keeps OpenClaw hidden until a
  qualified CLI release carries the adapter.
- Amp (Sourcegraph's Amp CLI) is a new target, `--target amp`. User scope
  installs Skills into `~/.config/amp/skills` and MCP servers into the flat
  `amp.mcpServers` key of `~/.config/amp/settings.json` (or `settings.jsonc`
  when only that file exists). Comments, other settings and the user's own
  servers are never touched, and removal takes out only the installed
  entries; a file that had no `amp.mcpServers` key keeps an empty
  `"amp.mcpServers": {}` object, and a trailing comma at its root may be
  dropped. Project scope writes MCP servers into
  `.amp/settings.json`; they stay prepared until the user runs
  `amp mcp approve <name>`. Project Skills are not delivered, because Amp
  reads them only from `.agents/skills` and `.claude/skills`, which other
  clients own here. Amp ignores a stdio `cwd`, so stdio servers start through
  the agentplugins launcher, which enters the package or data directory;
  `${NAME}` references are delivered and expanded by Amp (`${NAME:-default}`
  is not supported by Amp and reaches the server literally). Detection refuses
  `AMP_SETTINGS_FILE` and an `XDG_CONFIG_HOME` other than `~/.config`, because
  Amp would then read settings from one directory and Skills from another.
  Amp's `managed-settings.json` is read: a same-name `amp.mcpServers` entry
  withholds that server, and `amp.mcpPermissions` is reported as not
  evaluated. The landing keeps Amp hidden until a qualified CLI release
  carries the adapter.
- A Zed client (`--target zed`) installs MCP servers into the Zed editor's
  User `settings.json` (`~/.config/zed` on macOS, `$XDG_CONFIG_HOME/zed` on
  Linux, `%APPDATA%\Zed` on Windows) as owned `context_servers` entries.
  Flatpak Zed, which reads `FLATPAK_XDG_CONFIG_HOME` first, is not handled.
  Every other setting, comment and trailing comma is kept. Removal takes out
  only the installed entries and a `context_servers` object the install
  created, so the file returns to its bytes before the install, Zed's own
  initial file with its trailing commas included. Some layouts come back
  reformatted: an object that is empty or closes on the line of its last
  member gets its closing brace on its own line. So a root `{}` returns as `{`
  and `}` on two lines, `{"a":1}` as `{"a":1` and `}` on two lines, and an
  existing empty `"context_servers": {}` as `{` and `}` on two lines. A
  `settings.json` the install created stays, as an empty object. stdio
  servers start through the managed launcher, because Zed has no working
  directory field. Zed 1.31 runs the command through the user's shell and
  quotes the command and each argument for that shell without expanding
  variables. The launcher path and its package, data and cwd arguments rely
  on that quoting, which a real run with a state path containing a space
  passed. The child command and arguments travel base64-encoded, so they do
  not depend on any shell's quoting rules. Streamable HTTP servers are
  written as `url` and `headers`. SSE servers, Skills and servers that use
  `${NAME}` are withheld: Zed has no SSE transport, reads Skills only from the
  shared `~/.agents/skills`, and does not expand variables. User scope only.
  Zed stays hidden on the public site until a qualified release carries it.
- Client detection now reads, without changing them, the machine-wide
  administrator policy files that Claude Code, Codex, Gemini CLI, Qwen Code,
  GitHub Copilot CLI, OpenCode, Kiro and Grok Build document. A new
  installation no longer writes a component the client would silently ignore:
  the plan marks it unsupported with the reason
  `managed_policy_blocks_component`, names the policy file, and refuses a
  package left with nothing to deliver. A component is withheld only when the
  client's documented behavior makes the outcome certain from the files read.
  Examples: Claude Code `managed-mcp.json` withholds MCP servers, a Gemini CLI
  or Qwen Code system `mcp.excluded` entry or a system `mcpServers` entry with
  the same name withholds that server, `skills.disabled` withholds the skill
  whatever its letter case, and a GitHub Copilot CLI empty `allowedMcpServers`
  list withholds MCP servers. Rules that a source agentplugins cannot read may
  override are reported as `managed_policy_not_evaluated` and never block:
  Gemini CLI and Qwen Code `mcp.allowed` (combined with the user and workspace
  lists), Claude Code marketplace and customization locks in
  `managed-settings.json` (server-managed settings or an MDM profile win),
  Codex `requirements.toml` (cloud and MDM requirements merge over it) and
  Copilot `strictKnownMarketplaces`. The same goes for a policy file that
  cannot be read or parsed, rules that match by patterns, commands or URLs, a
  relative `GEMINI_CLI_SYSTEM_SETTINGS_PATH` or
  `QWEN_CODE_SYSTEM_SETTINGS_PATH`, and the presence of a Claude Code, Codex or
  Copilot macOS MDM profile or HKLM policy key, which are not parsed. An update
  or repair never removes an installed component; it withholds only a blocked
  component the new revision adds, when the installation records components by
  name. `agentplugins doctor` lists every policy found. Server-managed settings
  are not read.
- `--target continue` installs Skills and stdio, Streamable HTTP and SSE MCP
  servers for Continue (the `cn` CLI and the editor extensions) in user scope.
  MCP servers become owned items of the `mcpServers` list in
  `~/.continue/config.yaml` (or `$CONTINUE_GLOBAL_DIR/config.yaml`); other
  items, Hub `uses:` blocks, comments and order are kept, and removal drops only
  the installed items (a file that had no `mcpServers` list keeps an empty one).
  Skills go to `~/.continue/skills/<name>`. The installer never
  creates `config.yaml`: until Continue has written it, a package with MCP
  servers is refused before anything changes. A package is also refused for
  Continue when a server uses `${NAME}` references, because Continue fills only
  `${{ ... }}` templates, or when any value contains `${{`, because Continue
  would fill it with the user's secrets. Project scope is not offered. Continue is
  not listed on the public site until a qualified release carries the adapter.
- A dependency conflict names the path from `uap.toml` to each side, for
  example `uap.toml -> app@1.0.0 -> pkg-a@1.2.0 -> shared commit b2535d4...;
  uap.toml -> app@1.0.0 -> pkg-b@2.0.0 -> shared commit b3383f6...`, instead of
  only the direct consumers (`pkg-a commit ..., pkg-b commit ...`). Each
  consumer shows its selected version. At most eight paths are listed in a
  stable order with an `and N more` count; paths longer than eight steps keep
  the root dependency and the nearest consumers. Names and versions from
  package manifests are stripped of control and formatting characters. The
  refusal is still the typed dependency conflict; only its text changes.

- The install review shows what each MCP server runs or connects to: a
  `Runs` row with the stdio command and arguments, or a `Connects to` row with
  the remote URL, plus the names of the environment variables or headers it
  sets. Values are never shown, and the URL loses user information, query and
  fragment. The text is capped at 200 characters and is not part of the
  machine-readable plan output.

- Every package snapshot, fresh or taken from the dependency store, is scanned
  offline before it is parsed or assessed. Installation is refused for Unicode
  that can hide instructions from a reviewer: tag characters, supplementary
  variation selectors and bidirectional embeddings or overrides used outside
  their legitimate forms, unbalanced bidirectional isolates (and any isolate
  outside prose files), and runs of eight or more invisible characters. The
  England, Scotland and Wales flags, ideographic variation sequences after an
  ideograph, single balanced isolates in prose files, emoji joiners and emoji variation
  selectors stay allowed. Text, script, extensionless and dot files are scanned
  in full whatever their size; files with another extension are scanned when
  they are valid UTF-8, so opaque binaries are skipped. The refusal names
  the first findings and has no override. The check does not depend on the
  lintai scanner, the signed index or the network.

- Interactive saved installation shows unavailable agents below the choices,
  explains preparation-only Kiro installs, and reports discovery progress.
  Existing unsaved installations identify their agents without promising that
  disconnecting them migrates ownership into the dependency list.

- Unreleased source commands `agentplugins deps export` and `deps import`
  transfer the exact validated `uap.toml` / `uap.lock` pair through the current
  folder (or an optional directory), with a preview and confirmation for every
  copy. `deps import --install` restores through the strict locked installer;
  installation failures after saving retain the imported desired state.

- Dependency environments now accept stable exact/caret registry versions and
  transitive `plugin.json` dependencies, choosing one compatible minimum version
  per source in the existing `uap.lock`. Compatible pins replay unchanged;
  shared packages remain while required. Offline `deps tree` shows the graph,
  and `deps update <alias>` refreshes registry ranges without changing intent.
  Locked replay verifies pinned declarations and rejects incomplete graphs
  before installation or repair. This remains an unreleased source workflow.

- Locked install/sync fetches each missing immutable pin once per command,
  stages verified bytes through preflight and publishes the store after
  confirmation. Exact copied-lock restore permits superseded, non-revoked
  registry releases without changing versions or claiming installed history;
  publication identity, revocation, suspension and compatibility checks remain
  enforced. Ordinary fresh registry selection still requires an active release.

- `agentplugins install` is the everyday environment converge verb, matching
  how package managers are used: a first run installs everything declared in
  `uap.toml` and `uap.lock`, a repeat run is a successful nothing-to-do, and
  missing or drifted environment-owned projections are repaired from their
  recorded lock pin before converging to the locked state. It accepts
  `--locked`, `--yes` and `--external-uninstalled` with the same fail-closed
  meaning as `deps sync`. `install <name-or-source>` keeps the historical
  `add` alias contract, so the bare `install` command replaces the old alias;
  `agentplugins add` remains the canonical single-package verb.
- The `agentplugins` lifecycle commands now accept ordered, comma-separated
  targets such as `--target codex,cursor`, with versioned batch JSON output and
  explicit partial-failure reporting that preserves successful client changes.
- `agentplugins info <name> --target copilot --format json` now reports
  receipt reconciliation, exact native discovery, the observed client version,
  and path-free command evidence without changing its additive schema-version 1
  envelope or mutating installation state.
- Portable commands for Agent Plugins packages. A Markdown file in
  `io.github.777genius.agentplugins/commands/` becomes the skill
  `<slug>-<name>` in every client that takes skills. A command marked
  `disable-model-invocation: true` is explicit-only: it reaches a client only
  when that client is confirmed to keep it out of automatic invocation, and is
  otherwise withheld with the `explicit_invocation_not_enforceable` warning. No
  client is confirmed yet, so explicit-only commands are withheld everywhere in
  this release. GitHub Copilot CLI and Visual Studio Code receive no commands
  at all while Visual Studio Code is frozen: they share one installed package,
  so each command is withheld from both with the
  `command_not_supported_by_client` warning. See [docs/UAP_COMMANDS.md](docs/UAP_COMMANDS.md) and
  [ADR 0008](docs/adr/0008-portable-commands.md).
- `agentplugins validate` counts `commands` and `invalid_commands`, plans of
  `add`, `update` and `info` mark rendered skills with `source` and
  `source_name`, and command problems are diagnostics with `boundary: command`.

### Changed

The following `agentplugins` changes are breaking. They ship in the next minor
0.x release without a compatibility layer; each item says how to move.

- **MCP servers with `${NAME}` references are skipped for agents that would
  read them literally.** When a server's command, arguments, environment
  values, URL or header values contain `${NAME}` or `${NAME:-default}` (other
  than `${PLUGIN_ROOT}` and `${PLUGIN_DATA}`), it is no longer installed for
  OpenAI Codex, ChatGPT, Cursor, OpenCode, Cline, Windsurf / Devin, Grok Build,
  Kimi Code, Qoder, Google Antigravity or Pi. The plan and `compat` give the
  reason `env_interpolation_not_supported_by_client`, and the rest of the
  package still installs. Before, the entry was written as is and the server
  received the text `${NAME}` instead of the value. Claude Code, GitHub Copilot
  CLI, Gemini CLI, Kiro, Hermes Agent and Visual Studio Code still receive it
  unchanged. Values are never rewritten into another syntax. To move, add the
  server in that agent's own settings with its syntax (`${env:NAME}` in Cursor
  and Windsurf, `{env:NAME}` in OpenCode, `env_vars` in Codex). The per-agent
  table is in `docs/MCP_PORTABLE_STANDARD.md`.

- **One agent that cannot be prepared no longer stops the others.** In
  `agentplugins add <plugin> --target a,b,c`, an agent whose own preflight or
  package preparation fails for a cause that concerns only it (permission
  denied, read-only location, agent program missing, agent facts unavailable,
  unsupported agent, something UAP does not own at its install location) is
  left out; the other agents install exactly as if only they had been
  selected. Every other cause, unclassified ones included, still stops every
  agent with "no selected client was changed", as does a selection with VS
  Code. How to move: automation must treat a non-zero exit with
  `status: "external_partial_failure"` as "some agents installed" and read the
  per-target rows. A failed row with `error.stage: "preparation"` means that
  agent was not prepared and nothing was applied for it; `external_failed` now
  also has this meaning. Retry it with the same command and `--target <agent>`;
  the retry is pinned to the package already installed for its peers.
- **`agentplugins install` keeps managed files you edited.** Before, the
  argumentless install, `--yes` included, replaced an environment-owned
  package whose files had been edited (`projection_mismatch`) with the locked
  version without a warning. Now it stops before any change, keeps the edits,
  exits with status 1 and names the exact
  `agentplugins repair <installation-id> --target <agent>` command (plus
  `--scope project --project-root <root>` for a project). JSON output uses the
  failure code `MANAGED_FILES_EDITED` with a `repair_edited_files` next action
  per edited binding. In an interactive terminal without `--yes`, install lists
  the edited paths and asks first. Missing managed files are still restored
  automatically, and `deps sync` already refused both. How to move: when you
  really want to throw the edits away, run the named `agentplugins repair`
  command and then `agentplugins install` again; scripts that relied on
  `install --yes` to reset hand edits must call repair first.
- **`io.github.777genius.agentplugins/commands/` is now read.** Every entry in
  it except dotfiles must be a valid command; an invalid one is reported and
  not delivered. Move unrelated files elsewhere, and add the CI check from
  [docs/UAP_COMMANDS.md](docs/UAP_COMMANDS.md#checking-commands-in-ci), since
  `agentplugins validate` still exits with success on invalid commands.
- **Update refreshes command skills first.** For a package with commands,
  `update` of an unchanged revision now re-renders the command skills with the
  current rules before the ordinary update when the installed command skills
  differ from the current rendering, and changes nothing otherwise; other
  host projection changes are left alone, as for a package without commands. Its preview, single or grouped, is never unchanged:
  `update --all` and the batch update plan such a package instead of skipping
  it as current, and an embedded installer's preview reports
  `RequiresConfirmation` rather than `NoChange`. Hosts that skip unchanged
  previews need no change. After upgrading the installer, run
  `agentplugins update <name>` for packages with commands; `update --all`
  still skips Directory installations reported current by Discovery. Saved
  dependency environments pick up new rules at their next pin change.
- **Outdated command projections are refused.** Operations that keep the
  installed tree return `usecase.ErrProjectionRefreshRequired` (the same
  value as the new `domain.ErrProjectionRefreshRequired`) when the command
  skills of an intact package would render differently today: repair, both
  single-target and the group repair behind `agentplugins repair`, and, on
  clients that track native objects, a repeated add, a resumed activation and
  an unchanged group target. The embedded installer wraps it in
  `ErrUpdateRequired` with the `update_required` reason. Check for either with
  `errors.Is` and run `OpUpdate` instead. A saved dependency gets
  `usecase.ErrProjectionPinChangeRequired` instead, reported by the embedded
  installer with the `pin_change_required` reason and no next action, because
  it applies new command rules only at its next pin change.
- **Go API.** `installer.ComponentDecision` gains `Source` and `SourceName`, so
  unkeyed literals must name their fields. `clients.OpenCodeNativeRequirements`
  takes the client definition, because commands alone can deliver skills.
  `domain.SecurityEvaluationInput` gains `Commands` and `PluginName`; hosts
  that call the evaluator directly pass them so the scan covers the rendered
  commands. An adapter that sets `ClientTraits.EnforcesExplicitSkillInvocation`
  must implement `clients.ExplicitSkillDecorator`, and an adapter whose
  projection moves the package's `skills/` elsewhere must implement
  `clients.SkillsLocator`, so installed command skills can be read back.
- **Security review.** A package with commands is always scanned locally, or
  served from a cache entry for the same rendered commands; a signed Directory
  verdict is not accepted for it.
- **Authoring reports.** Invalid commands fail Readiness as `installer_policy`
  findings without changing Conformance or HostSafety. Compatibility reports a
  withheld explicit-only command as the warning `target_command_withheld`, and
  as an error only when the client gets nothing else.
- **Workspace lock renamed to `.uap-integrations.lock`.** The workspace desired
  state file written by `plugin-kit-ai integrations sync` is now
  `<repo>/.uap-integrations.lock`, so its name no longer collides with the
  legacy `plugin-kit-ai` branding or with the dependency environment lock
  `uap.lock`. `plugin-kit-ai integrations` commands read and write only the new
  name: a repository whose lock still carries the legacy
  `.plugin-kit-ai.lock` name fails with rename guidance instead of silently
  adopting or rewriting it, so migrate with `mv .plugin-kit-ai.lock
  .uap-integrations.lock`. The legacy name remains an accepted package-tree
  exclusion everywhere digests are computed, so existing workspaces see no
  digest drift. Authoring reports list the tree exclusion as
  `root non-directory .uap-integrations.lock`.

### Fixed

- An unreadable `uap.lock` now names a merge conflict marker line or
  a newer `lock_version` and never rewrites the file. MCP server names that
  cannot safely be a native config key (control or invisible characters,
  padding, over 128 bytes) are skipped with a diagnostic. A FIFO at a client
  config path no longer hangs the installer, waiting for a config lock held by
  another process ends with an error naming the lock file after 60 seconds, and
  symlinked or special config files are explained by path. Commit resolution at
  project scope no longer runs `git ls-remote` inside the user's repository,
  where a local `url.insteadOf` could rewrite the source. Rewriting Claude
  settings and Cursor CLI permissions keeps `&&`, `<` and `>` unescaped.

- Native `.codex-plugin` packages (local path, exact Git source or Directory,
  including the ChatGPT Desktop and Codex flows) were installed without the
  automated security review. They now go through the same pinned lintai scan
  and blocking policy as standard packages: a blocking finding stops the
  install unless `--accept-security-risk` is given, and a scanner that cannot
  run stops it too. lintai only reads packages with a root `plugin.json`, so
  the scan runs on a private copy with a synthesized one; the package itself is
  not changed. Coverage is the package's skills, `.mcp.json` and instruction
  files such as `AGENTS.md`; lintai does not assess `.app.json` or
  `.codex-plugin/plugin.json`. The signed Security Index covers standard
  packages only, so these packages are always scanned locally, which needs the
  scanner download or an existing scanner cache. Existing native packages with a
  blocking finding are now stopped on install and update.

- A Gemini CLI or Cline install, update or repair in user scope that was
  killed mid-write (SIGKILL, power loss) no longer needs a hand edit of
  `state-v2.json`. Before its first client write, agentplugins records which
  skill folders and MCP entries it will write and which of them did not exist
  yet, in `native-attempt-plans/` next to the state file. `doctor` then points
  to `repair <installation> --target <client> --yes`, which reads the client
  files and finishes the install. An object is adopted only when its content
  matches the plan exactly, it did not exist before the run and no other
  installation owns it. A copy that was already there, one edited after the
  crash or one another installation owns is not adopted: repair refuses,
  names the object and says what to do next. A copy with exactly the planned
  content that you created yourself after the crash cannot be told apart from
  the run's own write, so it is adopted and later removed with the
  installation. Interrupted removals, runs started by an older agentplugins
  and runs whose plan was not saved (killed first, or the save failed, which
  the run reports when it ends uncertain) keep manual recovery, and `doctor`
  says so. Other clients and project scopes keep their existing recovery
  (Claude Code project confirmation, OpenCode and Grok journals) or stay
  manual. The state file format is unchanged, so older binaries still read
  it.

- `agentplugins doctor` no longer reports `native_projection_not_checked` for
  healthy OpenCode, Cursor, Codex project and Kiro project installations whose
  owned files verify intact. Native discovery that is still unobserved keeps
  its own finding.
- Claude Code project installs now record workspace trust in the file a plain
  `claude` reads. Without `CLAUDE_CONFIG_DIR` that is `~/.claude.json`; it was
  written to `~/.claude/.claude.json`, and native checks ran with
  `CLAUDE_CONFIG_DIR=~/.claude`, so `active` was reported while Claude Code
  still listed the project as untrusted. A set `CLAUDE_CONFIG_DIR` keeps using
  `$CLAUDE_CONFIG_DIR/.claude.json`. For a project installed before this fix,
  run the same `agentplugins add ... --scope project` again; the old
  `~/.claude/.claude.json` is left untouched.
- A pending ChatGPT registration no longer cancels a multi-client Context7
  installation. Other selected clients are installed and ChatGPT is reported
  as a separate setup step with a ChatGPT-only resume command.
- `agentplugins add` now enters the guided Context7 setup for ChatGPT and Kiro
  automatically. The former `--prepare` flag has been removed, and ChatGPT
  registration guidance is formatted as four short, executable steps.
- Context7 preparation for ChatGPT now directs users to the working public
  `/mcp` endpoint with no authentication, accepts the `asdk_app_` identifier
  shown by ChatGPT, and reports authentication as not required. The previous
  `/mcp/oauth` guidance failed before Context7's OAuth flow could start.
- NPM registry publish workflows now require an explicit `NPM_PUBLISH_READY=true` repository variable before auto-running from release asset publication, while keeping manual dispatch available for credential repair.
- npm publication workflows now support npm Trusted Publishing through GitHub OIDC by default, while keeping token-based publishing as an explicit `NPM_PUBLISH_AUTH=token` fallback.
- Runtime package registry smoke now falls back to the registry's published latest version when a manual publish workflow cannot expose its dispatch tag through `workflow_run`.

## [1.2.4] - 2026-05-24

### Fixed

- Reissued the Cursor package installation release from current `main` so downstream Homebrew, npm, and PyPI publication workflows resolve the stable tag from the expected branch state.
- Hardened release asset publication so future stable tags must point at current `origin/main` before artifacts are built.

## [1.2.3] - 2026-05-24

### Added

- Cursor package installs now support `.cursor-plugin/plugin.json` bundles with generated `skills`, while preserving the older `.cursor/mcp.json` projection path for MCP-only Cursor plugins.

### Fixed

- Cursor integration state no longer reports the Cursor CLI as missing for local plugin package installs, because local Cursor plugin materialization does not require `cursor-agent` in `PATH`.

## [1.1.2] - 2026-04-19

### Fixed

- routed Gemini installs for GitHub repo-path sources through the managed local projection flow so first-party aliases such as `gitlab` and `notion` no longer fail during full multi-target `plugin-kit-ai add <source>` runs

## [1.1.1] - 2026-04-19

### Fixed

- restored integration installer compatibility with both legacy `src/plugin.yaml` trees and current `plugin/plugin.yaml` trees, which fixes `plugin-kit-ai add <source>` for first-party aliases such as `gitlab` and `notion` when the published CLI resolves current `universal-plugins-for-ai-agents` sources

## [1.1.0] - 2026-04-18

### Added

- repo-level lifecycle e2e coverage for managed integrations across `cursor`, `codex`, `opencode`, and `claude`, including add, update, remove, dry-run, persisted-state, and journal-phase verification
- public release pages for `v1.1.0` across the docs locales, plus generated sidebar updates so the current release appears in the published navigation

### Changed

- pinned Go SDK and shared `plugin-kit-ai-runtime` starter references now align on the `v1.1.0` version contract
- runtime authoring package upgrade smoke now exercises upgrades into `1.1.0` instead of stopping on the older patch line
- docs and website baseline messaging now point to `v1.1.0` as the current public release instead of leaving `v1.0.6` as the visible top-line baseline

Post-`v1.0.0` hardening on `main` continues here. The initial stable release was tagged as `v1.0.0` at commit `6e9379868a666e79d7530a02e171a160c2cb1689`.

### Added

- dedicated `polyglot-smoke` CI workflow for Ubuntu and Windows covering generated launcher smoke for `go`, `python`, `node`, and `shell`
- executable-ABI passthrough e2e coverage for stdin/stdout/stderr/exit-code preservation across generated runtime paths
- dedicated `release-assets` workflow to publish root GitHub Release archives and `checksums.txt` from a selected stable tag before downstream Homebrew/npm/PyPI channels consume the release

### Changed

- Windows launcher validation now accepts extensionless configured entrypoints such as `./bin/x` when the generated launcher file is `./bin/x.cmd`
- documentation now reflects post-`v1.0.0` contract status, the executable-ABI beta boundary, Windows runtime resolution rules, and the TypeScript-over-Node supported path
- Go SDK module root moved from `sdk/plugin-kit-ai/` to `sdk/`, making `github.com/777genius/plugin-kit-ai/sdk@v1.0.4` the first truthful normal-module release; `v1.0.3` remains published but is known-bad for Go SDK consumption
- maintainer-facing docs now distinguish monorepo Go `1.25.10` requirements from generated Go plugin projects that remain on Go `1.22+`, and the repository now ships root `LICENSE` and `SECURITY.md`

## [1.0.0] - 2026-03-26

Release tag: `v1.0.0`  
Release commit: `6e9379868a666e79d7530a02e171a160c2cb1689`

### Added

- **`docs/ARCHITECTURE.md`**, **`repotests/README.md`** — composition roots, exit-code notes, env vars for optional E2E.
- **`docs/FOUNDATION_REWRITE_VNEXT.md`** — Codex-first rewrite target: descriptor-driven core, platform-first API, explicit delivery phases, and acceptance bar for the foundation rewrite.
- **`docs/adr/`** — accepted rewrite ADR set for runtime foundation, descriptor system, unified capability policy, and transport model.
- **`cli/internal/app`** — `InstallRunner` / `InitRunner` between Cobra and `plugininstall` / `scaffold`; `plugin-kit-ai install` uses **signal-aware context** (interrupt/terminate).
- **`install/plugininstall`:** module `github.com/777genius/plugin-kit-ai/plugininstall` — GitHub Releases install with SHA256 (`checksums.txt`), `.tar.gz` / raw binary; **`domain.PickInstallAsset`**; **`ports.FileSystem`** **`PathExists`** / **`RemoveBestEffort`**; GitHub adapter split **`release.go`** / **`download.go`** (`NewClient` unchanged).
- **`plugin-kit-ai install`:** `owner/repo` with **`--tag`** or **`--latest`**; GoReleaser **`.tar.gz`** or **raw** `*-<goos>-<goarch>[.exe]` + mandatory **`checksums.txt`**; `[--dir bin] [--force] [--pre] [--output-name]`; optional `GITHUB_TOKEN` / `--github-token`; hidden `--github-api-base` for tests/Enterprise.
- **`cli`:** Cobra commands `init`, `install`, `version` (`runtime/debug.ReadBuildInfo`).
- **Workspace / tests:** `go.work` uses `./cli`, `./install/plugininstall`, `./sdk`; integration/guard tests live under **`repotests/`** (mock GitHub install, module guards, optional live E2E).
- **Integration test:** `plugin-kit-ai init` in a temp dir → `go mod edit -replace` to local SDK → `go test` / `go vet` on the generated module.
- **Repository tooling:** root `Makefile` (`make test`, `make vet`, optional **`make test-e2e-live`** — live GitHub install checks), `.goreleaser.yml`, `.github/workflows/ci.yml`, `scripts/install.sh` (bootstrap plugin-kit-ai; see comments for `plugin-kit-ai install`).

### Changed

- **Release candidate contract:** root docs, support policy, SDK stability notes, rehearsal artifacts, and audit ledger now describe the approved `v1.0` stable set plus the remaining beta leftovers.
- **Phase 1 foundation prep:** primary docs now describe only current shipped behavior; rewrite-target claims moved to `docs/FOUNDATION_REWRITE_VNEXT.md` and `docs/adr/`.
- **`plugin-kit-ai install`:** **`--latest`** (GitHub `releases/latest`); raw binary assets matching `claude-notifications-<goos>-<goarch>`; `--pre` for prerelease; **`--output-name`**; GitHub API client rejects release JSON above 32 MiB with a clear network error.
- **`install/plugininstall`:** atomic install writes `fsync` the temp file and best-effort `fsync` the install directory after `rename` (skipped on Windows).
- **Downloads:** HTTP client follows **HTTP→HTTP** redirects (e.g. `httptest`) while still blocking insecure downgrades from HTTPS; integration tests cover **302** asset URLs and **429** then success on `checksums.txt`.
- **Raw binary releases:** when several assets match `-GOOS-GOARCH`, companion tools named `sound-preview-*`, `list-devices-*`, `list-sounds-*` are ignored so repos like claude-notifications-go resolve to the main binary. Optional **`make test-e2e-live`** (`PLUGIN_KIT_AI_E2E_LIVE=1`, package **`./repotests`**) runs real GitHub install + `--version` checks.
