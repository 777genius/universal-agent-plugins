package nativeconfig

import "fmt"

func projectServer(codec Codec, server Server, placeholders Placeholders) (map[string]any, error) {
	if codec != CodecCodex && server.CodexAuth != nil {
		return nil, fmt.Errorf("%s does not accept Codex authentication options", codec)
	}
	if !supportedCodec(codec) {
		return nil, fmt.Errorf("unsupported native config codec %q", codec)
	}
	if codec == CodecOpenCodeV2 {
		return projectOpenCodeV2Server(server, placeholders)
	}
	if codec == CodecCodex {
		return projectCodexServer(server, placeholders)
	}
	if server.OpenCodeV2 != nil {
		return nil, fmt.Errorf("%s does not accept OpenCode V2 options", codec)
	}
	if project, ok := dialectServerProjectors[codec]; ok {
		return project(server, placeholders)
	}
	if codec == CodecVSCode {
		return projectVSCodeServer(server, placeholders)
	}
	return projectBaseServer(codec, server, placeholders)
}
