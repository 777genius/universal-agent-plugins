package agentpluginscli

import (
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
)

func TestDecodeDependencyLockExplainsMergeConflictAndNewerVersion(t *testing.T) {
	t.Parallel()
	conflicted := "{\n  \"lock_version\": 1,\n<<<<<<< HEAD\n  \"packages\": []\n=======\n  \"packages\": [1]\n>>>>>>> feature\n}\n"
	_, err := decodeDependencyLockBytes([]byte(conflicted), environment.Requirements{}, false)
	if err == nil || !strings.Contains(err.Error(), "merge conflict marker on line 3") {
		t.Fatalf("err = %v, want the conflict line named", err)
	}
	newer := "{\"lock_version\": 99, \"from_the_future\": true}\n"
	_, err = decodeDependencyLockBytes([]byte(newer), environment.Requirements{}, false)
	if err == nil || !strings.Contains(err.Error(), "upgrade agentplugins") {
		t.Fatalf("err = %v, want an upgrade hint", err)
	}
}

func TestMergeConflictMarkerLineIgnoresMarkerLookalikes(t *testing.T) {
	t.Parallel()
	if line := mergeConflictMarkerLine([]byte("{\n  \"a\": \"=======\",\n  \"b\": \"<<<<<<< x\"\n}\n")); line != 0 {
		t.Fatalf("line = %d, want 0 for markers inside values", line)
	}
	if line := mergeConflictMarkerLine([]byte("x\n=======\n")); line != 2 {
		t.Fatalf("line = %d, want 2", line)
	}
}
