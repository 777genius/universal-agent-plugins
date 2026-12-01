//go:build !windows

package fs

import (
	"os"
	"testing"
)

func TestPublishFileAtomicParentCustodyPolicy(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode os.FileMode
		uid  int64
		want bool
	}{
		{"private", 0o700, 1001, true},
		{"user sticky", os.ModeSticky | 0o777, 1001, true},
		{"system sticky", os.ModeSticky | 0o777, 0, true},
		{"foreign sticky", os.ModeSticky | 0o777, 1002, false},
		{"foreign private", 0o700, 1002, false},
		{"shared nonsticky", 0o777, 1001, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateUnixParentMode(tc.mode, tc.uid, 1001); (err == nil) != tc.want {
				t.Fatalf("parent custody: %v, want allowed=%v", err, tc.want)
			}
		})
	}
}
