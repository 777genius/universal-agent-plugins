package nativeconfig

import (
	"fmt"
	"sort"
	"strings"
)

// gooseExtensionTimeout is Goose's own DEFAULT_EXTENSION_TIMEOUT in seconds.
const gooseExtensionTimeout = 300

// gooseDroppedEnv is Envs::DISALLOWED_KEYS in Goose 1.61.1
// (crates/oi-kit-agent/src/extension.rs). Goose silently drops these from an
// extension's envs, so a server that needs one would not run as packaged.
var gooseDroppedEnv = []string{
	"PATH", "PATHEXT", "SystemRoot", "windir",
	"LD_LIBRARY_PATH", "LD_PRELOAD", "LD_AUDIT", "LD_DEBUG", "LD_BIND_NOW", "LD_ASSUME_KERNEL",
	"DYLD_LIBRARY_PATH", "DYLD_INSERT_LIBRARIES", "DYLD_FRAMEWORK_PATH",
	"PYTHONPATH", "PYTHONHOME", "NODE_OPTIONS", "RUBYOPT", "GEM_PATH", "GEM_HOME",
	"CLASSPATH", "GO111MODULE", "GOROOT",
	"APPINIT_DLLS", "SESSIONNAME", "ComSpec", "TEMP", "TMP", "LOCALAPPDATA",
	"USERPROFILE", "HOMEDRIVE", "HOMEPATH",
}

// projectGooseServer renders one Goose ExtensionEntry. stdio uses
// cmd/args/envs/cwd, remote uses streamable_http uri/headers. Goose requires
// enabled and, for stdio, args; it no longer loads SSE extensions. The entry
// name is the config key, which the YAML codec writes separately.
func projectGooseServer(server Server, placeholders Placeholders) (map[string]any, error) {
	remote := strings.EqualFold(strings.TrimSpace(server.Type), "remote")
	if remote {
		if server.RemoteTransport != "streamable-http" {
			return nil, fmt.Errorf("goose remote MCP requires streamable-http transport")
		}
		server.RemoteTransport = ""
	}
	base, err := projectBaseServer(CodecMCPServers, server, placeholders)
	if err != nil {
		return nil, err
	}
	entry := map[string]any{"enabled": true, "timeout": gooseExtensionTimeout}
	if remote {
		entry["type"], entry["uri"] = "streamable_http", base["url"]
		if headers, ok := base["headers"]; ok {
			entry["headers"] = headers
		}
		return entry, nil
	}
	args, ok := base["args"]
	if !ok {
		args = []string{}
	}
	entry["type"], entry["cmd"], entry["args"] = "stdio", base["command"], args
	if env, ok := base["env"].(map[string]string); ok {
		if err := rejectGooseDroppedEnv(env); err != nil {
			return nil, err
		}
		entry["envs"] = env
	}
	if cwd, ok := base["cwd"]; ok {
		entry["cwd"] = cwd
	}
	return entry, nil
}

func rejectGooseDroppedEnv(env map[string]string) error {
	names := make([]string, 0, len(env))
	for name := range env {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, dropped := range gooseDroppedEnv {
			if strings.EqualFold(name, dropped) {
				return fmt.Errorf("goose drops environment variable %s from extensions, so this MCP server cannot run as packaged", name)
			}
		}
	}
	return nil
}
