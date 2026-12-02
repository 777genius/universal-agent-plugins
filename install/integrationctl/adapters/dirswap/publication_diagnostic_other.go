//go:build !windows

package dirswap

import "os"

// Private instrumentation only; non-Windows behavior is unchanged.
func publicationIdentityDiagnostic(string, os.FileInfo, os.FileInfo, *os.File) {}
