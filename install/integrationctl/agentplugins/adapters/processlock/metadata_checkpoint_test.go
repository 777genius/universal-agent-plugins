package processlock

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type cancelOnLockFileContext struct {
	context.Context
	path   string
	cancel context.CancelFunc
}

func (ctx cancelOnLockFileContext) Err() error {
	if _, err := os.Stat(ctx.path); err == nil {
		ctx.cancel()
	}
	return ctx.Context.Err()
}

func TestMutationLockCompletesMetadataBeforeCallerCancellationCheckpoint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mutation.lock")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	checkpoint := cancelOnLockFileContext{Context: ctx, path: path, cancel: cancel}
	release, err := (Lock{Path: path}).Acquire(checkpoint)
	if err != nil {
		t.Fatalf("writer exposed a partially acquired lock to caller cancellation: %v", err)
	}
	defer func() {
		if release != nil {
			_ = release()
		}
	}()
	if ctx.Err() != nil {
		t.Fatal("caller checkpoint ran before completed acquisition")
	}
	if !errors.Is(checkpoint.Err(), context.Canceled) {
		t.Fatal("caller cancellation checkpoint did not fire")
	}
	// Windows enforces the held byte-range lock against separate readers,
	// even within this process. Inspect persisted metadata after release.
	releaseErr := release()
	release = nil
	if releaseErr != nil {
		t.Fatal(releaseErr)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var record metadata
	if err := json.Unmarshal(body, &record); err != nil || record.PID != os.Getpid() || record.AcquiredAt == "" {
		t.Fatalf("incomplete acquired-lock metadata: %q %v", body, err)
	}
}
