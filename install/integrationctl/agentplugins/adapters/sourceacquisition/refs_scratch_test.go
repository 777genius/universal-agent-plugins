package sourceacquisition

import (
	"context"
	"os"
	"testing"
)

type dirRecordingRunner struct{ dirs []string }

func (runner *dirRecordingRunner) Run(_ context.Context, command Command) ([]byte, error) {
	runner.dirs = append(runner.dirs, command.Dir)
	return nil, nil
}

// With no configured temp root a git read must not run in the caller's working
// directory (the user's project at project scope), where a local .git/config
// could rewrite the source URL.
func TestGitReadWithoutTempRootRunsInAnEmptyScratchDirectory(t *testing.T) {
	t.Parallel()
	runner := &dirRecordingRunner{}
	acquirer := Acquirer{Runner: runner}
	if _, err := acquirer.lsRemote(context.Background(), acquirer.TempRoot, "ls-remote", "--refs", "https://example.test/r.git"); err != nil {
		t.Fatal(err)
	}
	if len(runner.dirs) != 1 || runner.dirs[0] == "" {
		t.Fatalf("git ran in dirs %q, want one non-empty scratch directory", runner.dirs)
	}
	if _, err := os.Stat(runner.dirs[0]); !os.IsNotExist(err) {
		t.Fatalf("scratch directory %q was not removed (err=%v)", runner.dirs[0], err)
	}
}
