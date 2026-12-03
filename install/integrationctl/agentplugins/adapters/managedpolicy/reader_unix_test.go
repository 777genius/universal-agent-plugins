//go:build !windows

package managedpolicy

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// A FIFO at a policy location must be reported, not opened: a blocking open
// would hang every command that detects clients.
func TestReaderDoesNotOpenAFIFO(t *testing.T) {
	root := t.TempDir()
	path := Reader{Root: root}.locate(policyPath)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Skip("cannot create a FIFO here:", err)
	}
	findings := Reader{Root: root}.ReadManagedPolicy([]clients.ManagedPolicyDocument{allowlistDocument(clients.ManagedPolicyJSON)})
	if len(findings) != 1 || findings[0].Effect != domain.ManagedPolicyNotEvaluated || !strings.Contains(findings[0].Message, "not a regular file") {
		t.Fatalf("findings = %+v", findings)
	}
}

// Clients document symlinked policy files as a deployment option, so a link
// is followed to a regular file.
func TestReaderFollowsALinkToARegularFile(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "deployed.json")
	if err := os.WriteFile(target, []byte(`{"locked":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	link := Reader{Root: root}.locate(policyPath)
	if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	findings := Reader{Root: root}.ReadManagedPolicy([]clients.ManagedPolicyDocument{allowlistDocument(clients.ManagedPolicyJSON)})
	if len(findings) != 1 || findings[0].Effect != domain.ManagedPolicyBlocks {
		t.Fatalf("findings = %+v", findings)
	}
}
