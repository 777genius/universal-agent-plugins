package cursor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.RecordedProfileResolver = (*Adapter)(nil)

func TestRecordedProfileRootRequiresExactPreparedLayout(t *testing.T) {
	root := filepath.Join(testBase(t), "profile")
	artifact := "test-plugin-123456789abc"
	binding := domain.ClientBinding{
		ClientID: string(domain.ClientCursor), Scope: string(domain.ScopeUser),
		PhysicalArtifact: artifact, TargetLocator: filepath.Join(root, "plugins", "local", artifact),
		Activation: domain.ActivationManual, Verification: domain.VerificationPackageValid,
	}
	mustMkdir(t, binding.TargetLocator)
	if got, err := New().RecordedProfileRoot(binding); err != nil || got != root {
		t.Fatalf("recorded prepared profile = %q, err = %v", got, err)
	}
	for _, tc := range []struct {
		name   string
		change func(*domain.ClientBinding)
	}{
		{"project", func(b *domain.ClientBinding) { b.Scope = string(domain.ScopeProject) }},
		{"native registration", func(b *domain.ClientBinding) { b.Verification = domain.VerificationInstalled }},
		{"different artifact", func(b *domain.ClientBinding) { b.PhysicalArtifact = "foreign" }},
		{"missing artifact", func(b *domain.ClientBinding) {
			b.TargetLocator = filepath.Join(root, "plugins", "local", "missing")
			b.PhysicalArtifact = "missing"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := binding
			tc.change(&b)
			if _, err := New().RecordedProfileRoot(b); err == nil {
				t.Fatal("unproven profile was accepted")
			}
		})
	}
	t.Run("regular file", func(t *testing.T) {
		b := binding
		b.PhysicalArtifact = "regular-file"
		b.TargetLocator = filepath.Join(root, "plugins", "local", b.PhysicalArtifact)
		mustWrite(t, b.TargetLocator, "not a package", 0600)
		if _, err := New().RecordedProfileRoot(b); err == nil {
			t.Fatal("regular file was accepted as prepared package")
		}
	})
	t.Run("redirected package", func(t *testing.T) {
		other := filepath.Join(root, "other")
		mustMkdir(t, other)
		if err := os.Remove(binding.TargetLocator); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(other, binding.TargetLocator); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
		if _, err := New().RecordedProfileRoot(binding); err == nil {
			t.Fatal("redirected package was accepted")
		}
	})
}
