//go:build !windows

package fs

import "testing"

// Other platforms do not require a Windows security-descriptor fixture.
func preparePublicationTestDirectory(t *testing.T, path string) {
	t.Helper()
}
