//go:build windows

package fs

import "testing"

// Force replacement on Windows is admitted only in a directory with a
// protected, trusted DACL. Keep shared port-contract tests on that fixture.
func preparePublicationTestDirectory(t *testing.T, path string) {
	t.Helper()
	protectWindowsPublicationDirectory(t, path)
}
