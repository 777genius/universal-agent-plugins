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
	if codec == CodecKimi {
		return projectKimiServer(server, placeholders)
	}
	if codec == CodecDevin {
		return projectDevinServer(server, placeholders)
	}
	if codec == CodecCopilot {
		return projectCopilotServer(server, placeholders)
	}
	if codec == CodecVSCode {
		return projectVSCodeServer(server, placeholders)
	}
	if codec == CodecGoose {
		return projectGooseServer(server, placeholders)
	}
	if codec == CodecContinue {
		return projectContinueServer(server, placeholders)
	}
	if codec == CodecAmp {
		return projectAmpServer(server, placeholders)
	}
	if codec == CodecOpenClaw {
		return projectOpenClawServer(server, placeholders)
	}
	return projectBaseServer(codec, server, placeholders)
}
