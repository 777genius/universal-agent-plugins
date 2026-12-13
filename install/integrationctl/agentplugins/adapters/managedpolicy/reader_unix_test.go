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

// A drop-in name comes from the disk, so it is quoted before it reaches the
// terminal.
func TestReaderQuotesADropInNameWithAControlCharacter(t *testing.T) {
	root := t.TempDir()
	writePolicy(t, root, "/etc/example/settings.d/20-\x1b[2Jbroken.json", `{"locked":`)
	findings := Reader{Root: root}.ReadManagedPolicy([]clients.ManagedPolicyDocument{allowlistDocument(clients.ManagedPolicyJSON)})
	if len(findings) != 1 || !strings.Contains(findings[0].Message, `"20-\x1b[2Jbroken.json" is not a valid JSON object`) {
		t.Fatalf("findings = %+v", findings)
	}
}

// A client that requires an administrator-owned policy file rejects a link,
// so the link is reported instead of followed.
func TestReaderReportsALinkWhereTheClientRequiresAnAdminOwnedFile(t *testing.T) {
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
	document := allowlistDocument(clients.ManagedPolicyJSON)
	document.AdminOwned = true
	findings := Reader{Root: root, AdminUID: uint32(os.Getuid())}.ReadManagedPolicy([]clients.ManagedPolicyDocument{document})
	if len(findings) != 1 || findings[0].Effect != domain.ManagedPolicyNotEvaluated || !strings.Contains(findings[0].Message, "is a link, and the client rejects such a file") {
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
