// Package nativeconfig applies ownership-aware MCP server patches to native
// JSON and JSONC client configuration files.
package nativeconfig

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Codec string

const (
	// CodecMCPServers is the explicit generic mcpServers profile: stdio uses
	// command/args/env/cwd and remote uses url/headers with no transport tag.
	// Clients with different native transport keys require their own codec.
	CodecMCPServers Codec = "mcpServers"
	// CodecQoder retains Qoder CLI HTTP transport spelling in root .mcp.json.
	CodecQoder      Codec = "qoder-mcpServers"
	CodecCopilot    Codec = "copilot-mcpServers"
	CodecVSCode     Codec = "vscode-project-servers"
	CodecKimi       Codec = "kimi-project-mcpServers"
	CodecGemini     Codec = "gemini-mcpServers"
	CodecCodex      Codec = "codex-mcp-servers"
	CodecOpenCode   Codec = "opencode-mcp"
	CodecOpenCodeV2 Codec = "opencode-v2-mcp"
	CodecWindsurf   Codec = "windsurf-mcpServers"
	CodecDevin      Codec = "devin-mcpServers"
	CodecCline      Codec = "cline-mcpServers"
	CodecHermes     Codec = "hermes-mcp-servers-yaml"
	// CodecQwen is Qwen Code settings.json. Qwen Code reads the Gemini CLI
	// settings dialect; its own codec keeps its receipts independent.
	CodecQwen Codec = "qwen-mcpServers"
	// CodecGoose writes Goose extensions in config.yaml (stdio or
	// streamable_http ExtensionEntry, Goose 1.61).
	CodecGoose Codec = "goose-extensions-yaml"
	// CodecContinue writes Continue mcpServers in config.yaml: a list of
	// entries identified by their name member (config-yaml schema, cn 1.5.47).
	CodecContinue Codec = "continue-mcpServers-yaml"
	// CodecAmp writes the flat "amp.mcpServers" key of Amp settings.json or
	// settings.jsonc (amp_settings.go).
	CodecAmp Codec = "amp-mcpServers"
	// CodecOpenClaw writes the nested mcp.servers object of OpenClaw's
	// openclaw.json (openclaw_config.go).
	CodecOpenClaw Codec = "openclaw-mcp-servers"
	// CodecZed writes context_servers in Zed's settings.json, which Zed reads
	// as JSON with comments and trailing commas (Zed 1.31): stdio
	// command/args/env and Streamable HTTP url/headers.
	CodecZed Codec = "zed-context-servers"
)

type Action string

const (
	ActionAdd    Action = "add"
	ActionUpdate Action = "update"
	ActionRemove Action = "remove"
)

var (
	ErrAmbiguousConfig  = errors.New("both JSON and JSONC native config files exist")
	ErrCollision        = errors.New("native MCP entry already exists")
	ErrNotOwned         = errors.New("native MCP entry is not exactly owned")
	ErrMalformed        = errors.New("native config is malformed")
	ErrConcurrentChange = errors.New("native config changed during patch")
	// ErrNativeMigrationRequired rejects unqualified mixed-generation roots.
	// A managed-leaf writer cannot convert unrelated V1 configuration to V2.
	ErrNativeMigrationRequired = errors.New("native_migration_required")
)

// CommittedCleanupError reports that the requested native config bytes and
// receipts were committed, but releasing the cooperating writer lock did not
// complete cleanly. Callers must keep the returned receipts and must not roll
// back other state that was committed in the same provider transaction. The
// wrapped error remains available so the cleanup degradation is observable.
type CommittedCleanupError struct{ Err error }

func (err *CommittedCleanupError) Error() string {
	return "native config committed but lock cleanup degraded: " + err.Err.Error()
}

func (err *CommittedCleanupError) Unwrap() error { return err.Err }

func IsCommittedCleanup(err error) bool {
	var committed *CommittedCleanupError
	return errors.As(err, &committed)
}

// Server is the transport-aware neutral MCP shape accepted by the supported
// codecs. Type must be "stdio" or "remote". Portable placeholders are resolved
// once in raw args, env values, and cwd. RemoteTransport is codec-specific and is
// rejected unless the selected codec explicitly defines it.
type Server struct {
	// Trusted adapters set these only after portable expansion. They are not
	// native fields or persisted payload flags; projection readers restore them.
	StdioValuesResolved bool              `json:"-"`
	CWDResolved         bool              `json:"-"`
	Type                string            `json:"type"`
	Command             string            `json:"command,omitempty"`
	Args                []string          `json:"args,omitempty"`
	Env                 map[string]string `json:"env,omitempty"`
	CWD                 string            `json:"cwd,omitempty"`
	URL                 string            `json:"url,omitempty"`
	Headers             map[string]string `json:"headers,omitempty"`
	// RemoteTransport selects codec-specific native keys where supported.
	// OpenCode V2 accepts empty (native default) or streamable-http; V1 keeps
	// rejecting an explicit transport. Unsupported transports are never dropped.
	RemoteTransport string `json:"remote_transport,omitempty"`
	// OpenCodeV2 carries only the pinned V2 disabled/timeout contract. Other
	// codecs reject it rather than silently discard dialect-specific intent.
	OpenCodeV2 *OpenCodeV2Options `json:"opencode_v2,omitempty"`
	// CodexAuth contains only nonsecret references from compatibility hints.
	CodexAuth *CodexAuthOptions `json:"codex_auth,omitempty"`
}

type CodexAuthOptions struct {
	BearerTokenEnvVar string `json:"bearer_token_env_var,omitempty"`
	OAuthResource     string `json:"oauth_resource,omitempty"`
}

// OpenCodeV2Options is a closed subset of the pinned native MCP entry schema.
// Nil options render disabled:false and omit timeout.
type OpenCodeV2Options struct {
	Disabled bool               `json:"disabled"`
	Timeout  *OpenCodeV2Timeout `json:"timeout,omitempty"`
}

// OpenCodeV2Timeout uses milliseconds. Zero omits a field; configured values
// must be positive, as in @opencode/schema 2.0.21 Mcp.TimeoutConfig.
type OpenCodeV2Timeout struct {
	Startup   int `json:"startup,omitempty"`
	Catalog   int `json:"catalog,omitempty"`
	Execution int `json:"execution,omitempty"`
}

// Paths names the mutually exclusive client config variants. If neither
// exists, JSON is created. The paths must be explicit and must not use HOME.
type Paths struct {
	JSON  string
	JSONC string
}

type Placeholders struct {
	PackageRoot string
	DataRoot    string
}

// Receipt identifies one exact projected entry. Ownership intentionally covers
// the complete entry: if another writer adds even one foreign field inside the
// entry, the receipt becomes stale and update/remove fail closed. It is safe to
// persist because it contains no original file bytes or unrelated config.
type Receipt struct {
	Version string `json:"version"`
	Path    string `json:"path"`
	Codec   Codec  `json:"codec"`
	Name    string `json:"name"`
	Digest  string `json:"digest"`
}

type Request struct {
	Paths        Paths
	Codec        Codec
	Action       Action
	Name         string
	Server       Server
	Placeholders Placeholders
	Owned        *Receipt
	// Desired optionally binds add/update to the exact projected receipt the
	// caller staged. ApplyBatch compares it before any config write, including
	// the selected JSON/JSONC path, so selection drift cannot commit first and
	// fail only during a provider postcondition.
	Desired *Receipt
}

// FileIO abstracts exact no-follow reads and atomic replacement. WriteAtomic
// preserves the requested file mode in the default implementation; platform
// metadata beyond the mode (for example ACLs and extended attributes) is not
// guaranteed to survive replacement.
type FileIO interface {
	ReadNoFollow(path string) (body []byte, mode os.FileMode, exists bool, err error)
	WriteAtomic(path string, body []byte, mode os.FileMode) error
	RemoveNoFollow(path string) error
}

// conditionalFileIO moves the final precondition check inside the mutation
// boundary. This prevents test seams and cooperating implementations from
// inserting work between validation and replacement. Ordinary filesystems do
// not expose a portable linearizable content-CAS, so external clients that do
// not honor our locks can still win the final syscall-sized race; post-write
// verification remains mandatory. Rollback repeats the same immediate
// precondition check, but it has the same residual syscall-sized limitation.
type conditionalFileIO interface {
	CompareAndSwap(path string, expected []byte, expectedExists bool, body []byte, mode os.FileMode) error
	RemoveIfUnchanged(path string, expected []byte) error
}

type lockAcquirer func(Paths, Codec) (func() error, error)

type Kernel struct {
	files        FileIO
	acquireLocks lockAcquirer
	codexParser  CodexDocumentParser
}

func New() Kernel { return Kernel{files: conditionalOSFiles{}} }

func NewWithFileIO(files FileIO) Kernel { return Kernel{files: files} }

func NewWithLockAcquirer(acquireLocks func(Paths, Codec) (func() error, error)) Kernel {
	return Kernel{files: conditionalOSFiles{}, acquireLocks: acquireLocks}
}

// Keep dialect-specific config path admission separate from generic
// request validation. These checks run before any native file access.
func validateCodecPath(req Request) error {
	if profile, ok := yamlCodec(req.Codec); ok && (req.Paths.JSONC != "" || filepath.Base(req.Paths.JSON) != "config.yaml") {
		return fmt.Errorf("%s YAML requires one selected config.yaml path", profile.client)
	}
	if req.Codec == CodecCodex && req.Paths.JSONC != "" {
		return fmt.Errorf("codex requires one TOML config path")
	}
	if req.Codec == CodecVSCode && req.Paths.JSONC != "" {
		return fmt.Errorf("VS Code requires one mcp.json config path with native JSONC syntax")
	}
	if req.Codec == CodecZed && (req.Paths.JSONC != "" || filepath.Base(req.Paths.JSON) != "settings.json") {
		return fmt.Errorf("zed requires one settings.json path with native JSONC syntax")
	}
	return nil
}

func validateRequest(req Request) error {
	if err := validateCodecPath(req); err != nil {
		return err
	}
	if err := validateExactPath(req.Paths.JSON, "JSON native config path"); err != nil {
		return err
	}
	if req.Paths.JSONC != "" {
		if err := validateExactPath(req.Paths.JSONC, "JSONC native config path"); err != nil {
			return err
		}
	}
	if req.Paths.JSONC != "" && filepath.Clean(req.Paths.JSON) == filepath.Clean(req.Paths.JSONC) {
		return fmt.Errorf("JSON and JSONC native config paths must differ")
	}
	if err := validateEntryName(req.Codec, req.Name); err != nil {
		return err
	}
	if !supportedCodec(req.Codec) {
		return fmt.Errorf("unsupported native config codec %q", req.Codec)
	}
	if req.Action != ActionAdd && req.Action != ActionUpdate && req.Action != ActionRemove {
		return fmt.Errorf("unsupported native config action %q", req.Action)
	}
	if req.Action != ActionAdd && req.Owned == nil {
		return fmt.Errorf("%s requires an ownership receipt: %w", req.Action, ErrNotOwned)
	}
	if req.Action == ActionRemove && req.Desired != nil {
		return fmt.Errorf("remove must not declare a desired receipt")
	}
	return nil
}

func supportedCodec(codec Codec) bool {
	return codec == CodecMCPServers || codec == CodecQoder || codec == CodecCopilot || codec == CodecVSCode || codec == CodecKimi || codec == CodecGemini || codec == CodecCodex || codec == CodecOpenCode || codec == CodecOpenCodeV2 || codec == CodecWindsurf || codec == CodecDevin || codec == CodecCline || codec == CodecHermes || codec == CodecQwen || codec == CodecGoose || codec == CodecContinue || codec == CodecAmp || codec == CodecOpenClaw || codec == CodecZed
}

// validateEntryName applies a dialect's key rule before any file access. Goose
// looks extensions up by name_to_key(name) (lowercase ASCII letters, digits,
// '-' and '_'), so any other key would be found under a second, different key.
// Continue fills ${{ ... }} templates anywhere in config.yaml, names included.
func validateEntryName(codec Codec, name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("MCP entry name is required")
	}
	if codec == CodecContinue {
		return rejectContinueTemplate(name)
	}
	if codec == CodecOpenClaw {
		return rejectOpenClawName(name)
	}
	if codec != CodecGoose {
		return nil
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return fmt.Errorf("goose extension key %q must use only lowercase letters, digits, '-' and '_'", name)
		}
	}
	return nil
}

func codecCollectionKey(codec Codec) string {
	if profile, ok := yamlCodec(codec); ok {
		return profile.collection
	}
	if codec == CodecVSCode {
		return "servers"
	}
	if codec == CodecCodex {
		return "mcp_servers"
	}
	if codec == CodecOpenCode || codec == CodecOpenCodeV2 || codec == CodecOpenClaw {
		return "mcp"
	}
	if codec == CodecAmp {
		return ampCollectionKey
	}
	if codec == CodecZed {
		return "context_servers"
	}
	return "mcpServers"
}

func validateExactPath(path, label string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("%s is required", label)
	}
	if !filepath.IsAbs(path) {
		return fmt.Errorf("%s must be absolute", label)
	}
	if filepath.Clean(path) != path {
		return fmt.Errorf("%s must be clean", label)
	}
	return nil
}
