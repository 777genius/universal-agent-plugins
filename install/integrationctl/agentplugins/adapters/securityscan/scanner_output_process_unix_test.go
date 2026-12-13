//go:build !windows

package securityscan

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCommandScannerActualProcessOutputBound(t *testing.T) {
	for _, stream := range []struct {
		name     string
		size     int
		redirect string
	}{{"stdout", maxScannerOutput, ""}, {"stderr", maxScannerError, " >&2"}} {
		t.Run(stream.name, func(t *testing.T) {
			dir := t.TempDir()
			program := filepath.Join(dir, "scanner")
			script := fmt.Sprintf("#!/bin/sh\nhead -c %d /dev/zero%s\nexit 1\n", stream.size+1, stream.redirect)
			if err := os.WriteFile(program, []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			_, err := (CommandScanner{Executable: program, Timeout: 10 * time.Second}).Scan(context.Background(), dir)
			if err == nil || !strings.Contains(err.Error(), "exceeded its output limit") {
				t.Fatalf("actual process overflow not rejected: %v", err)
			}
		})
	}
}
