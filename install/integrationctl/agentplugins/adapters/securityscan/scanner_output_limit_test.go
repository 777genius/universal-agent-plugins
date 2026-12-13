package securityscan

import (
	"io"
	"strings"
	"testing"
)

// Hide WriterTo so io.Copy must choose the destination's interfaces. An
// embedded bytes.Buffer promotes ReaderFrom and bypasses the limiting Write.
func TestScannerBufferCopyCannotBypassLimit(t *testing.T) {
	for _, limit := range []int{maxScannerOutput, maxScannerError, 16} {
		for _, extra := range []int{0, 1, 1024} {
			buffer := &limitedBuffer{limit: limit}
			source := struct{ io.Reader }{strings.NewReader(strings.Repeat("x", limit+extra))}
			n, err := io.Copy(buffer, source)
			if err != nil || n != int64(limit+extra) {
				t.Fatalf("copy: %d %v", n, err)
			}
			if buffer.Len() != limit || buffer.overflow != (extra > 0) {
				t.Fatalf("limit=%d extra=%d len=%d overflow=%v", limit, extra, buffer.Len(), buffer.overflow)
			}
		}
	}
}
