package agentpluginscli

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
)

// diagnoseUndecodableLock explains the two causes of an unreadable uap.lock that
// a user can act on, instead of surfacing a raw JSON parser message. It returns
// nil when neither applies, leaving the caller's own error in place. The lock is
// never rewritten or regenerated here.
func diagnoseUndecodableLock(body []byte) error {
	if line := mergeConflictMarkerLine(body); line > 0 {
		return fmt.Errorf("uap.lock has an unresolved merge conflict marker on line %d: resolve the conflict by hand and keep one side's pins, then rerun; nothing was changed", line)
	}
	var header struct {
		LockVersion int `json:"lock_version"`
	}
	if json.Unmarshal(body, &header) == nil && header.LockVersion > environment.LockVersion {
		return fmt.Errorf("uap.lock uses lock_version %d but this agentplugins understands %d: upgrade agentplugins; nothing was changed", header.LockVersion, environment.LockVersion)
	}
	return nil
}

// mergeConflictMarkerLine reports the 1-based line of the first Git conflict
// marker at the start of a line, or 0.
func mergeConflictMarkerLine(body []byte) int {
	for index, line := range bytes.Split(body, []byte("\n")) {
		for _, marker := range [][]byte{[]byte("<<<<<<< "), []byte(">>>>>>> "), []byte("=======")} {
			if bytes.HasPrefix(line, marker) && (len(marker) > 7 || len(bytes.TrimSpace(line)) == 7) {
				return index + 1
			}
		}
	}
	return 0
}
