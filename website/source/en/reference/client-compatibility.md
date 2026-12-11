---
title: "UAP client compatibility evidence"
description: "Exact client versions, source identity, tested runtime layers, and release limitations."
canonicalId: "page:reference:client-compatibility"
section: "reference"
locale: "en"
generated: false
translationRequired: false
---

# UAP client compatibility evidence

## Supported agents {#supported-agents}

UAP installs or prepares packages for these agents. Pass the `--target`
value to choose agents explicitly, or omit `--target` to pick from the agents
detected on your computer.

| Agent | `--target` |
| --- | --- |
| Claude Code | `claude` |
| Codex CLI | `codex` |
| OpenCode | `opencode` |
| Cursor | `cursor` |
| GitHub Copilot CLI | `copilot` |
| Gemini CLI | `gemini` |
| Qoder | `qoder` |
| Pi | `pi` |
| Windsurf / Devin | `windsurf` |
| Kimi Code | `kimi` |
| Cline | `cline` |
| Kiro | `kiro` |
| Grok Build | `grok` |
| Hermes Agent | `hermes` |
| Google Antigravity | `antigravity` |
| OpenClaw | `openclaw` |
| Zed | `zed` |
| ChatGPT | `chatgpt` (Desktop), `chatgptweb` (Web) |

User and project support, setup and the steps that remain after installation
differ by agent; see the [agent support table](https://universal-agent-plugins.com/#agent-support). Support for an agent
does not mean that every package, component, version or scope works there.

Grok Project preparation is limited to 1.0.67 (Skills only) and 1.0.70 (Skills and MCP). Grok 2.0.13 currently supports User scope only. Project MCP setup and Skill verification require 1.0.70. Opt-in Project enablement additionally requires Linux with Grok 1.0.70; existing trust and disabled preferences are preserved. Follow the printed trust and verification steps, then reload and verify.

## Current release and scope

The [currently published native CLI](https://github.com/777genius/universal-agent-plugins/releases/latest)
provides an owned local management API, read-only client/profile discovery
and Pi native extensions, Skills and stdio/Streamable HTTP MCP in user and
eligible project scope. See [local management](../use/manage#local-management-api).
Package-manager channels may lag; check `agentplugins version`.

Since CLI 0.1.94, an `install` without a source argument automatically selects
project scope when the exact current folder contains a regular `uap.toml`.
Explicit scope wins; parent folders are not searched. Existing locks
are checked strictly even without `--locked`. Explicit project delivery was
introduced in 0.1.93. This installer release evidence does not qualify every native agent
runtime. `agentplugins author` is included in the stable CLI since 0.1.114; see the
[Build guide](../build/) for its availability and limits.

Read compatibility as several separate questions:

| Check | Meaning |
| --- | --- |
| Package conformance | The package's standard files satisfy the loader/schema contract. |
| Component delivery | The adapter prepared or installed the components it owns. |
| Native discovery | A particular client observed the intended component. |
| MCP runtime | A recorded process or connection initialized and performed the tested calls. |
| Authentication and model use | Only established when the evidence explicitly exercises them. |

Project delivery commonly remains **Prepared** while trust, reload, explicit
configuration or session work remains. ChatGPT project installation is explicitly
unsupported.
See [project support by client](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_CLIENT_SUPPORT.md)
and the [project evidence index](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/PROJECT_INSTALLATION.md).

The records below preserve exact historical releases, client versions, platform
identities and observed limitations. They do not automatically apply to the current release,
a later client version, another scope or an untested package. UAP is independent
community tooling; these are bounded maintainer observations, not vendor
certification or a claim of universal production readiness.

## Hermes and Antigravity: released installer support {#hermes-antigravity-source}

Native CLI **0.1.110 and later** (current stable: [0.1.119](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.119)) include Hermes and Antigravity. UAP configures supported components automatically; follow the remaining actions printed for your client. Signed Directory package eligibility remains separate. Installation does not establish vendor authentication or runtime activation.

First released in [0.1.110](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.110) · source `1b7d2db803dd5eea2d632d8f4e149b4d7bb4a48e`.

Hermes Project MCP is **Prepared** only with a standalone Hermes host distribution whose bundle manifest UAP verifies, followed by an explicitly confirmed UAP project session. Ordinary Hermes startup does not select this MCP configuration. A Hermes host installed from source cannot use Project MCP; use User MCP or Project Skills only. This host requirement does not restrict installing plugins from Git. Project Skills still require trust and a new session. The dated observations below retain their historical scope.

**Historical lifecycle evidence (2026-11-10–13):**

[0.1.108 (2026-11-13)](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.108) · [43337036671](https://github.com/777genius/universal-agent-plugins/actions/runs/43337036671) · [43454712919](https://github.com/777genius/universal-agent-plugins/actions/runs/43454712919) · source `8c3cfa28e332c533b0cc0845739c0275730a4285`.

**Hermes 0.23.0:** User Skills and owned stdio/Streamable HTTP MCP configuration; Project Skills only. Project MCP is refused without redirecting to User configuration. Linux x64, macOS arm64 and native Windows x64 passed first/repeated add, update, repair, removal, untrusted Project discovery and A/B isolation in [42813277862](https://github.com/777genius/universal-agent-plugins/actions/runs/42813277862) at UAP `a50c8a245f1c273efb3d171f4c54ed540475336a`. Four loopback HTTP `initialize`/`tools/list` exchanges per OS prove connection and tool discovery, not `tools/call`, model use, authentication or trusted Project execution. SSE and hooks are unsupported. Portable commands are projected as Skills; explicit-only commands are withheld when explicit invocation cannot be enforced.

Later native evidence [#884](https://github.com/777genius/universal-agent-plugins/pull/884) proves Hermes 0.23.0 User stdio `tools/call` on Linux/macOS/Windows through the official legacy `run_agent.py` driver and a local scripted provider. Default `hermes chat`, vendor authentication and trusted Project execution remain unqualified.

**Antigravity:** owned native plugin bundles with Skills and stdio/Streamable HTTP MCP in User and Project scopes remain **Prepared**. Actual `agy` 1.5.3 passed strict validation and isolated CLI import/list/uninstall on Linux, macOS and Windows in [42804680737](https://github.com/777genius/universal-agent-plugins/actions/runs/42804680737). These CLI observations do not prove actual IDE discovery or enablement, MCP startup, tool execution or authentication; IDE qualification remains separate. UAP does not grant project trust.

## Pi extensions, Skills and MCP {#pi-native-extensions}

Since CLI `0.1.102`, the published CLI accepts `--target pi` for compatible Agent Plugins 1.0
packages containing native [Pi extensions](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PI_NATIVE_EXTENSION_CONTRACT.md),
Skills and/or stdio/Streamable HTTP MCP servers. User and eligible **project**
scopes are supported; SSE and generic app components are not. Project extension
files live under `.pi/extensions/<artifact>`, Skills under `.pi/skills`, and
owned MCP entries in `.pi/mcp.json`. For a project, select
`--scope project --project-root /path/to/workspace`, then review Pi's trust
prompt and reload or restart. UAP does not grant trust or claim runtime activation.

**Installer capability is not signed Directory eligibility.** At the
2026-11-09 checkpoint, none of the 37 active signed Directory release policies
included Pi, even though the current CLI can prepare compatible direct Git
packages. A short-name install such as `add context7 --target pi` therefore
correctly refuses to invent an authorized Pi target. An immutable
`github:owner/repo@FULL_SHA//package/path` selector is an explicit *different*
source-acquisition path, still subject to UAP's package and adapter checks.
Use disposable profiles for qualification; do not treat source validity, package
installation, MCP tool execution or OAuth as interchangeable evidence.

The [project E2E matrix](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_CLIENT_SUPPORT.md)
records real Pi v1.4.0 Linux, macOS and Windows project A/B loading, update
and removal qualification, separate from the
[historical user-scope Linux evidence](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PI_NATIVE_EXTENSION_EVIDENCE.md).

The separately qualified [Pi Skills/MCP integration (#640)](https://github.com/777genius/universal-agent-plugins/pull/640)
also manages exact owned project Skills in `.pi/skills` and individual stdio or
Streamable HTTP server entries in `.pi/mcp.json`; user-profile and other-project
configuration stays separate. Its pinned real Pi project E2E observes trusted
Skill discovery and native stdio MCP `initialize`/`tools/list`. A subsequent
[native Pi `tools/call` E2E (#656)](https://github.com/777genius/universal-agent-plugins/pull/656)
also proved exactly one real Pi-driven tool execution and its result on Linux,
macOS and Windows using a local scripted model. **Neither this nor the earlier
handshake establishes vendor-model authorization or automatic project trust.**
UAP retains the Prepared state until a separate native observation establishes
activation.

OpenCode has separate [V1/V2 native project lifecycle evidence (#626)](https://github.com/777genius/universal-agent-plugins/pull/626)
and source-bound [V2 MCP handshake qualification (#638)](https://github.com/777genius/universal-agent-plugins/pull/638).
The latter confirms real V2 client `initialize` and `tools/list` with a
controlled stdio server; subsequent [native call #655](https://github.com/777genius/universal-agent-plugins/pull/655) proves native Project stdio `tools/call` on Linux/macOS/Windows through a local scripted model. Vendor-model use remains unqualified.
These tests do not establish desktop notifications, audio, terminal focus or
third-party model authorization.

## Historical draft installer 0.1.55

**At the recorded September 2026 checkpoint, 0.1.55 was an unpublished draft.** These results qualify those draft snapshots; they are not current release status or an upgrade instruction. The released 0.1.53 evidence below remains valid and separate.

Across two independently qualified scopes, **12 native-client lanes passed all 24 top-level required tests without skips**. Each used the original producer npm tarball, offline npm installation with scripts disabled, cold bootstrap from the frozen native binary, and a warm launch without the proof source. Genuine pinned clients then ran in fresh disposable profiles.

| Tested client | Linux arm64 | Linux amd64 | macOS arm64 | Windows amd64 |
| --- | --- | --- | --- | --- |
| Codex 0.153.4 | Lifecycle, stdio/HTTP and skill context passed | Same scope passed | Same scope passed | Same scope passed |
| Claude Code 2.1.263 | Lifecycle, stdio/HTTP and installed skills passed | Same scope passed | Same scope passed | HTTP/installed-skill lifecycle passed; managed stdio unsupported |
| OpenCode 1.18.29 | Lifecycle, extended stdio/skill and collision-observation suites passed | Same scope passed | Same scope passed | Same scope passed |

Lifecycle covers install, update, same-version refresh, repair and removal. Windows Claude reports `managed_stdio_platform_unsupported`; its stdio runtime and cwd/argv/env/data behavior are not established. OpenCode's observed collision remains unresolved, with advisory `opencode_tool_namespace_not_evaluated`. JSONC lifecycle does not establish JSONC stdio/body runtime. The Codex Git acquisition seam is not a new public-Git native runtime claim.

The [historical-nine run](https://github.com/777genius/universal-agent-plugins/actions/runs/34309083566) passed nine lanes and 18 required tests with harness `0cfa2b7`; its final draft recheck was **2026-09-09T04:10:39.529018+00:00**. The [Linux amd64 run](https://github.com/777genius/universal-agent-plugins/actions/runs/34307075390) passed three lanes and six required tests with harness `fde7298`; its final draft recheck was **2026-09-09T03:36:42.614887+00:00**. Both bind the same frozen [producer run](https://github.com/777genius/universal-agent-plugins/actions/runs/34305637370). [Compact evidence metadata](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-draft-0.1.55.json) records exact producer, package, harness, qualification and archive identities.

Both retained scopes passed offline verification. A fresh verifier checkout at `0cfa2b7` also rechecked the retained `fde7298` Linux amd64 scope; this was no new native run or live draft recheck and adds no qualification time. Archive hash consistency is not fresh attestation verification or evidence of current draft state. Raw logs and archives remain private pending disclosure review; only metadata is public.

These are maintainer-run observations using genuine clients with scripted loopback model providers and network access. Disposable profiles and explicit child environments do not provide OS/process isolation. No real-model, OAuth/login, desktop, live-service, vendor-certification, official-status or independent-adoption claim follows. Package validity, installation, activation, runtime and OAuth remain separate evidence layers. This installer proof does not qualify the standard authoring executable release (D5).

## Released installer 0.1.53

[Public release 0.1.53](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.53)
uses installer commit `28cf05af0a1e4fea642825dd34b78f9c99094ab5`.
[Native run 34166817934](https://github.com/777genius/universal-agent-plugins/actions/runs/34166817934)
passed all nine jobs and 18 required tests without skips. It downloaded the public
binaries, checked their manifest and attestations before execution, and used
separate source-built test/probe helpers at harness commit
`9c33cfac81fc00e61205591321c89c5675fedb60`.

| Tested client | Linux arm64 | macOS arm64 | Windows amd64 |
| --- | --- | --- | --- |
| Codex 0.153.4 | Passed stdio/HTTP and skill-context lifecycle | Same scope passed | Same scope passed |
| Claude Code 2.1.263 | Passed stdio/HTTP/skill lifecycle | Same scope passed | Passed HTTP/installed-skill lifecycle; managed stdio unsupported |
| OpenCode 1.18.29 | Passed lifecycle, collision-observation and extended stdio/skill suites | Same scope passed | Same scope passed |

Lifecycle includes install, update, same-version refresh, repair and removal.
OpenCode JSON/JSONC lifecycle and HTTP collision fixtures are separate from its
global JSON stdio/skill-body suite; JSONC stdio/body coverage is not inferred.
The observed colliding OpenCode tool names remain a limitation, with
`opencode_tool_namespace_not_evaluated` advisory. The required Codex suite's Git
acquisition seam is not a new public-Git native runtime claim.

These are maintainer-run observations in fresh GitHub-hosted profiles with
scripted loopback providers and network access. They do not prove real-model
quality, OAuth/login, desktop applications, live services, independent adoption
or vendor certification. Package validation, installation, activation/discovery
and runtime remain separate evidence layers. The separate
[six-platform launcher run](https://github.com/777genius/universal-agent-plugins/actions/runs/34164699278)
does not extend this native-client table to other architectures.

[Released evidence identities](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-released-0.1.53.json)
record all nine lanes and exact hashes. A verified archive contains 529 original
files plus its summary, SHA-256
`0d315f3a24bb6c41d184f0632d76a7228e18a6c1c41be2774e23c8066dfd3af6`.
[Public evidence archive](https://github.com/777genius/universal-agent-plugins/releases/download/native-evidence-0.1.53-34166817934/uap-0.1.53-native-34166817934.zip)
and [checksum sidecar](https://github.com/777genius/universal-agent-plugins/releases/download/native-evidence-0.1.53-34166817934/uap-0.1.53-native-34166817934.zip.sha256)
were re-downloaded and hash-checked after publication on the
[separate evidence release](https://github.com/777genius/universal-agent-plugins/releases/tag/native-evidence-0.1.53-34166817934).
[Reproduction and publication procedure](https://github.com/777genius/universal-agent-plugins/blob/main/docs/released-native-client-proof.md)
keeps those assets separate from the immutable installer release.

## Supplemental Linux amd64 proof for 0.1.53

[Run 34195481283](https://github.com/777genius/universal-agent-plugins/actions/runs/34195481283)
passed all three Linux amd64 jobs and six required tests without skips on
Ubuntu 24.04 GitHub-hosted runners. It downloaded the same public UAP 0.1.53
release identified above, with native binary SHA-256
`d9d1a99a6d0d5e497bad793df017efc8e59a1e53c4012e6375ade6a3d12c3df9`.
Harness commit: `376d06b3b71c3826a3c3dbbbf8ed5def43eb5c72`.

| Tested client | Linux amd64 observation |
| --- | --- |
| Codex 0.153.4 | Passed native lifecycle, stdio/HTTP and skill-context assertions |
| Claude Code 2.1.263 | Passed native lifecycle and stdio/HTTP/skill runtime assertions |
| OpenCode 1.18.29 | Passed lifecycle, extended stdio/skill and collision-observation suites |

This supplements the original nine jobs; it does not rewrite their evidence.
The same loopback-provider, real-model/OAuth and OpenCode collision limitations
apply. JSONC lifecycle still does not establish JSONC stdio/body runtime.
The earlier Windows Claude managed-stdio limitation is unchanged.

[Evidence identities and file hashes](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-linux-amd64-0.1.53.json)
identify the exact release and harness. The separate
[evidence archive](https://github.com/777genius/universal-agent-plugins/releases/tag/native-evidence-0.1.53-linux-amd64-34195481283)
contains 175 original files plus its verifier summary; archive SHA-256:
`d4baaf822ea1cc9c29d46d4393e2ae7771d34bd68b80864aaf0ceed34ac1df8d`.
Verify it using `scripts/verify-released-native-evidence.py --scope linux-amd64`
with the recorded release and harness identities.

## Historical source-built observations

Snapshot: **2026-09-07**. These are bounded native CLI observations for the
`agentplugins` installer. They do not establish support for every version of a
client, Desktop application, operating system, package, or authentication flow.
UAP is independent community tooling; this matrix is not vendor certification.

### Historical source and release boundary

The macOS/Windows checkpoint below is `ef20b93`; Linux evidence retains its
separate historical identity. No result is implicitly carried to another SHA.

The Linux runs below used a **source-built installer**, binary SHA-256
`3e5d4b8ee25a16d274b0f3bbdaf35f6963416650fed972995e65817f274cf8d8`,
from product tree `dcd9090458b036515c9aed77ee5d3e66f0dcb4f5`, base commit
`1c831fa8b2016fda68c73fc60fe6f691581d0b13`, and binary/full-index patch SHA-256
`d768da15903e0db5138dab72d2dbf8c94fbb5ca2e3b46f06492cbd3ac2bcaa42`.

The delivery was merged in [PR #184](https://github.com/777genius/universal-agent-plugins/pull/184)
as [`7d17c77599306d662e0bec0e0fd77d35a4f8941c`](https://github.com/777genius/universal-agent-plugins/commit/7d17c77599306d662e0bec0e0fd77d35a4f8941c).
These historical runs identify their tested premerge product tree, not a runtime
rerun of that merge commit. The latest release verified for the 2026-09-07 source snapshot is
**0.1.51 (2026-09-06)**, which does **not** contain PR #184. Do not apply these
candidate runtime results to that published binary.

[Compact evidence identities](https://github.com/777genius/universal-agent-plugins/blob/main/docs/evidence/client-compatibility-2026-09-07.json)
record image, client, installer, test, probe, invocation, and log hashes for
`codex-03`, `claude-03`, `opencode-03`, `git-01`, and the independently
audited `opencode-extended-11`. Raw transcripts are not
bundled with this summary; hashes identify retained artifacts, not a publicly
replayable transcript archive.

### Historical Linux arm64 native CLI matrix

Each run used a fresh test project and isolated HOME/client/XDG roots in a
container. Runtime used loopback MCP servers and scripted providers, without
user credentials or a real model. Container image digest:
`sha256:df6ab45e95c4425fcdccfc9a143bec29e2bf08293b63482c7843f398e06baabb`.
The compact record does not specify a distribution version.

| Evidence layer | Codex 0.153.4 | Claude Code 2.1.263 | OpenCode 1.18.29 |
| --- | --- | --- | --- |
| Standard package validity | Separate loader/conformance gate | Separate loader/conformance gate | Separate loader/conformance gate |
| Installation route | Local package, managed marketplace/native plugin | Local package, personal `@skills-dir` | Global JSON and JSONC, separate fixtures |
| Install, version update, same-version refresh, repair, remove | Passed | Passed | Passed |
| Activation/discovery | Native app-server plugin and skill discovery | Native CLI skill discovery | Native config/discovery; runtime HTTP catalog |
| Native MCP tool execution | Default/explicit stdio and HTTP | Two stdio servers and HTTP | Default/explicit stdio and HTTP, separate suites |
| Stdio cwd, argv, env, data continuity | Passed through update/refresh/repair | Passed through update/refresh/repair | Passed through update/refresh/repair in extended JSON suite |
| Skill body in outgoing context | Passed, explicitly selected skill with scripted Responses provider | Passed, native Skill tool with scripted Messages provider | Passed, native skill tool with scripted provider |
| Real model behavior | Not evaluated | Not evaluated | Not evaluated |
| OAuth/login | Not evaluated | Not evaluated | Not evaluated |

Installation, activation, and runtime are separate observations. None replaces
validation against the published Agent Plugins contract. The historical Linux adapter
cycle did not rerun the pinned conformance corpus and makes no new conformance
claim. Scripted-provider requests prove the observed client behavior and tool
calls; they do not prove real-model reasoning or successful OAuth.

The extended OpenCode run uses image
`sha256:cf4b5019fbb6d887a96ff066402594b367b7df75c90a86813d9ab9ef5fa491cb`
with offline ripgrep 14.1.1. It reuses the exact installer identity above; its
test source SHA-256 is
`55314bbed0587390965914a2d685a3b16d0ea926950625cc4dd91ab95ea2b0d4`.
Independent review verified all 21 referenced transcript hashes and 81 source
manifest hashes. The skill BODY nonce reaches outgoing tool context and is
absent from initial metadata/tool definitions; this does not establish model
comprehension. The run does not prove new installer code or another OS.

### Historical limitations and narrower proofs

- **OpenCode tool-name collision:** logical keys `api/server` and `api server`
  each work alone, but together expose one `api_server_inspect_runtime` callable
  name even though both MCP catalogs are visible. Config-key
  preservation is not callable-name uniqueness. Source checkpoint `c154185`
  adds the advisory `opencode_tool_namespace_not_evaluated` to CLI delivery
  output. It warns about unsupported colliding runtime combinations; it does
  not rename tools, prove uniqueness, or invalidate a standard package.
- OpenCode HTTP fixtures establish JSON/JSONC foreign-config preservation and
  collision refusal. The separate `opencode-extended-11` global JSON run proves
  stdio cwd, argv/env, once-only token expansion, and data continuity. Both tools
  and skill metadata are absent after removal, with no probe activity and a
  real main provider request observed. JSONC stdio/body coverage is not inferred.
- Codex excluded SSE, invalid skills, and missing runtimes; isolated executable
  startup failure; kept healthy calls working; and refused all-unsupported input
  without mutation. Claude did not exercise that full failure matrix. OpenCode
  proved SSE exclusion with healthy siblings, not the full Codex matrix.
- Codex observed HTTP protocol/header priority and a redirect that the client
  did not follow cross-origin. Claude and OpenCode proved HTTP calls, without
  independently testing redirect/header-priority behavior.
- Codex and Claude proved static foreign-content/drift protection within their
  fixtures. Separate regression tests cover publication rollback races; this is
  not a guarantee against arbitrary concurrent filesystem writers.
- `git-01` proved actual public immutable Git acquisition, installation,
  activation, native Codex skill discovery, and removal. Its skill-only fixture
  was [AP-6.2-MISSING-LOCATION-OK at the pinned corpus commit](https://github.com/Booyaka101/agent-plugins-conformance-kit/tree/4d163c6281a9b4929f482f387efe340b4dc175a1/fixtures/core/AP-6.2-MISSING-LOCATION-OK/plugin).
  Network access ended before native discovery. Git MCP execution and immutable
  switch/update were not evaluated. Claude/OpenCode native Git runs were not
  evaluated. Local and immutable Git installation do not require the Directory.

### Historical macOS arm64 and Windows amd64 source checkpoint

[GitHub Actions run 34158664586](https://github.com/777genius/universal-agent-plugins/actions/runs/34158664586)
passed all six required native client lanes without skips on source commit
[`ef20b9314b69d4094f4922946b8ad39024371202`](https://github.com/777genius/universal-agent-plugins/commit/ef20b9314b69d4094f4922946b8ad39024371202),
tree `4ba999db51304b056ec559c5429ed9aab9aace60`. All **348 indexed artifact
hashes** were verified. This is native evidence for that exact source-built
checkpoint, not the historical Linux installer, a published binary, or a claim
that all repository quality/release gates passed.

| Tested client | macOS arm64 | Windows amd64 |
| --- | --- | --- |
| Codex 0.153.4 | Native lifecycle, stdio/HTTP runtime and scripted skill context passed | Native lifecycle, stdio/HTTP runtime and scripted skill context passed, including removal, repeat-removal checks and foreign-content preservation |
| Claude Code 2.1.263 | Native discovery and scripted stdio/HTTP runtime lifecycle passed | HTTP and installed-skill lifecycle passed; managed stdio explicitly unsupported |
| OpenCode 1.18.29 | All three suites passed: JSON/JSONC lifecycle, extended stdio/skill body, HTTP tool collision | All three suites passed: JSON/JSONC lifecycle, extended stdio/skill body, HTTP tool collision |

For Codex and OpenCode, passing lifecycle includes install, version update,
same-version refresh, repair and remove. OpenCode's extended global JSON suite
separately proves stdio cwd/argv/env/data continuity and outgoing skill body;
that does not infer JSONC stdio/body coverage or resolve the observed tool-name
collision. Codex also exercises immutable acquisition within its native suite.
Standard package validity remains separate from these client observations.

**Claude on Windows has a narrower runtime contract.** The native HTTP and
installed-skill stages passed through A/B/C, repair and remove, with installer
data retention verified. Managed stdio reports the exact readiness diagnostic
`managed_stdio_platform_unsupported`. Stdio runtime is observed unsupported;
stdio cwd/argv/env/data behavior remains not evaluated. This explicit platform
limitation does not invalidate the portable package or block the tested healthy
HTTP/skill components.

These were disposable GitHub-hosted machines with fresh profiles and test
projects. The OS versions were not captured in the compact runner records.
**Network was not blocked**; model endpoints were scripted loopback services.
Exact client/build and runner-evidence digests are in the compact record. No
real-model, login, OAuth, or Desktop claim follows from these runs.

The native fixtures, runner wrapper and native workflow are byte-identical to
the independently reviewed `a6462a7` checkpoint. Their semantic review is reused;
the new run artifacts were independently hash-verified. This does not substitute
for review of other product changes between the commits.

Earlier checkpoints, including failed Windows lanes, remain in the evidence
identities as history. This run supersedes their platform summary; their
failures have not been relabeled as passes.

## Other platforms and clients

| Surface | Evidence boundary |
| --- | --- |
| macOS arm64 source checkpoint | All required native suites passed at `ef20b93`, including OpenCode extended runtime |
| Windows amd64 source checkpoint | All required native suites passed at `ef20b93`; Claude managed stdio remains explicitly unsupported |
| Linux amd64 | Released 0.1.53 supplemental proof above; not part of the historical runs |
| Desktop applications | Not evaluated by these CLI runs |
| Historical macOS 15.6.1 arm64, UAP 0.1.22 | Discovery/lifecycle only; Claude 2.1.205, Gemini 0.36.0, OpenCode 1.18.4; Cline/Windsurf config projection, client versions unrecorded |

The [historical macOS record](https://github.com/777genius/universal-agent-plugins/blob/main/docs/AGENTPLUGINS_CLIENT_E2E.md)
has its own installer, package, and transcript digests. It proves no browser
tool call, model, OAuth, or runtime claim for the current candidate. New results
must identify their own source SHA and client/OS versions before replacing any
pending cell.

## Project scope evidence

Explicit project delivery is released in CLI 0.1.93. The historical release and
native observations above retain their original scope. Project installation has
a separate per-client contract: installed ownership, native discovery and MCP/model operation are
reported separately. ChatGPT project scope refuses explicitly; other targets
have their own component, preparation or harness restrictions.

VS Code project preparation uses `.github/skills` and `.vscode/mcp.json`.
The [pinned VS Code 1.143.1 observation](https://github.com/777genius/universal-agent-plugins/actions/runs/40188310034) verified metadata in
separate A/B folders, a fresh A launch and removal, with workspace trust ungranted.
This is metadata evidence; the adapter reports Prepared and installed-file
verification, without claiming MCP startup, tool calls or model execution.

[Project installation guide](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_INSTALLATION.md) · [Current project support and limitations](https://github.com/777genius/universal-agent-plugins/blob/main/docs/PROJECT_CLIENT_SUPPORT.md)

## Qwen Code, Goose, Continue and Amp in CLI 0.1.119 {#clients-0119}

CLI 0.1.119 adds these four clients. All support User Skills and MCP. Qwen also installs Project Skills and prepares Project MCP pending approval; Amp prepares Project MCP pending approval and does not install Project Skills. Goose and Continue support User scope only. Native observations cover macOS arm64 only; Linux and Windows native runtime are not qualified by those observations. Continue evidence covers the cn CLI, not its editor extensions. Installation does not prove authentication, a model session or live tools/call. Amp default-form environment references are withheld. Signed Directory eligibility remains package- and scope-specific.

## OpenClaw and Zed {#openclaw-zed}

The [current stable CLI](https://github.com/777genius/universal-agent-plugins/releases/latest) supports these User-scope installations:

| Client | User scope | Project scope |
| --- | --- | --- |
| OpenClaw | Skills and stdio, Streamable HTTP or SSE MCP | Not supported |
| Zed | stdio or Streamable HTTP MCP; no Skills or SSE | Not supported |

OpenClaw uses its selected user profile; start a new OpenClaw session after installation. Zed reloads its user settings while running; check Agent settings, MCP Servers. UAP preserves unrelated configuration. Model, Gateway, provider authentication and editor activation remain separate client steps. Signed Directory eligibility is still specific to each package, target and scope; an explicit Git source is validated by the released CLI.

Flatpak Zed is not supported by this integration: its Flatpak-specific configuration directory is not discovered automatically. MCP servers containing environment references such as `${API_KEY}` are withheld.
