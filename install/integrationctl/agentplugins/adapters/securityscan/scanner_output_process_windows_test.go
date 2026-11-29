package securityscan

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Use a real executable rather than a shell script on Windows. It accepts
// the production scanner argument shape and emits one byte over each cap.
func TestCommandScannerActualProcessOutputBoundWindows(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "scanner.exe")
	source := filepath.Join(dir, "scanner.go")
	body := fmt.Sprintf(`package main
import ("bytes"; "os"; "path/filepath")
func main() {
	switch filepath.Base(os.Args[2]) {
	case "stdout":
		_, _ = os.Stdout.Write(bytes.Repeat([]byte("x"), %d))
	case "stderr":
		_, _ = os.Stderr.Write(bytes.Repeat([]byte("x"), %d))
	default:
		os.Exit(2)
	}
	os.Exit(1)
}
`, maxScannerOutput+1, maxScannerError+1)
	if err := os.WriteFile(source, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	build := exec.CommandContext(ctx, filepath.Join(runtime.GOROOT(), "bin", "go.exe"), "build", "-o", program, source)
	build.Dir = dir
	build.Env = append(os.Environ(), "GOWORK=off", "GO111MODULE=off", "GOFLAGS=", "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build scanner fixture: %v %s", err, output)
	}
	for _, stream := range []string{"stdout", "stderr"} {
		t.Run(stream, func(t *testing.T) {
			root := filepath.Join(dir, stream)
			if err := os.Mkdir(root, 0o700); err != nil {
				t.Fatal(err)
			}
			_, err := (CommandScanner{Executable: program, Timeout: 10 * time.Second}).Scan(context.Background(), root)
			if err == nil || !strings.Contains(err.Error(), "exceeded its output limit") {
				t.Fatalf("actual process overflow not rejected: %v", err)
			}
		})
	}
}
