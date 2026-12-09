package installer

import (
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestContinuationCloseRetainsFailedCleanup(t *testing.T) {
	root := filepath.Join(t.TempDir(), "unrecognized-snapshot")
	handle := &PreparedContinuation{snapshot: domain.PackageSnapshot{Root: root}}
	for i := 0; i < 2; i++ {
		if err := handle.Close(); err == nil || !handle.closed || handle.snapshot.Root != root {
			t.Fatalf("cleanup failure was lost on attempt %d: %v", i, err)
		}
	}
}
