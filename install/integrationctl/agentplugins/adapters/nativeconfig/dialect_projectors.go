package nativeconfig

import "github.com/tailscale/hujson"

// dialectServerProjectors are the codecs whose entries have their own shape.
// projectServer consults them after the shared Codex and OpenCode V2 option
// checks; frozen VS Code keeps its own branch there.
var dialectServerProjectors = map[Codec]func(Server, Placeholders) (map[string]any, error){
	CodecKimi:     projectKimiServer,
	CodecDevin:    projectDevinServer,
	CodecCopilot:  projectCopilotServer,
	CodecGoose:    projectGooseServer,
	CodecContinue: projectContinueServer,
	CodecAmp:      projectAmpServer,
	CodecOpenClaw: projectOpenClawServer,
	CodecZed:      projectZedServer,
}

// addCodecEntry and removeCodecEntry change one owned entry of a collection.
// Zed keeps its trailing commas (zed_project.go); every other codec uses the
// shared writer unchanged.
func addCodecEntry(codec Codec, obj *hujson.Object, name string, value hujson.Value) {
	if codec == CodecZed {
		addZedEntry(obj, name, value)
		return
	}
	setEntry(obj, name, value)
}

func removeCodecEntry(codec Codec, obj *hujson.Object, name string) {
	if codec == CodecZed {
		removeZedEntry(obj, name)
		return
	}
	removeEntry(obj, name)
}
