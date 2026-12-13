# Universal Agent Plugins and ToolHive: different emphases

> Factual, non-affiliated comparison; ToolHive facts read from
> [`stacklok/toolhive` at commit `a24f71c0d5f5`](https://github.com/stacklok/toolhive/tree/a24f71c0d5f5)
> (2026-12-02) and not executed. Capabilities change; check current releases and
> documentation before relying on any row.

| Question | Universal Agent Plugins (UAP) | [ToolHive](https://github.com/stacklok/toolhive) |
| --- | --- | --- |
| Core job | Install and maintain native plugins, MCP servers and standalone Skills in the agents a person already uses, with ownership tracking | Run MCP servers in isolated containers behind a local proxy, then register that proxy with AI clients |
| What is written into a client config | The package's own MCP entry, per client syntax, with a receipt of what UAP wrote | The URL of ToolHive's local proxy for the server (`pkg/transport/url.go`), not the server's launch command |
| Clients | 16 agents in the README matrix, each with an evidence-backed adapter, version profile and per-scope support (see [README](../README.md#supported-clients)) | A single table of 26 MCP clients plus 2 LLM-gateway-only clients in `pkg/client/config.go`; breadth is higher than ours |
| Scope | User and Project; refuses rather than silently falling back | "ToolHive manages global configs"; project MCP files are left to the user ([client compatibility](https://docs.stacklok.com/toolhive/reference/client-compatibility)); Skills have user and project scope |
| Config edits | Atomic replace with parent-directory fsync, compare-before-replace, comment-preserving JSONC/TOML edits, per-entry ownership receipts, journal recovery | Atomic temp-and-rename, `flock` plus in-process mutex, JSONC patch via `hujson` that reformats the whole file, YAML/TOML round-trip through a map that drops comments |
| Foreign entry with the same name | Refused, never overwritten | An entry with the same name is replaced whole |
| Lock file and drift | `uap.toml` and `uap.lock`, `install --locked`, `deps check`, `doctor`, `repair`, SBOM | `toolhive.lock.yaml` for Skills only, `sync --check` for CI |
| Supply-chain checks | Signed Directory, exact pins, local scanner, offline hidden-Unicode gate | Sigstore provenance for registry images and Skills with trust-on-first-use |
| Isolation | None: UAP installs files and configuration, it does not run servers | Container runtime and permission profiles |

## When each is a better fit

**Consider UAP** to put the same package into several local agents with
ownership-aware install, update, repair and removal, including project scope.

**Consider ToolHive** to run MCP servers in containers, put a proxy in front of
them, or reach one of the clients UAP does not support yet.

## Evidence and limits

- ToolHive behavior is from reading source, not from running it. Items marked
  "(inferred)" in the research notes, such as Windows OpenCode Skills paths, were
  not verified and are not claimed here.
- Client breadth is the one clear ToolHive advantage. UAP does not add a client
  without a native adapter and E2E evidence, so some listed clients are absent on
  purpose. See [the competitive gap register](COMPETITIVE_GAP_REGISTER.md).
