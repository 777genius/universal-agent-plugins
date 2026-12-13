package agentpluginscli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/grok"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// A matching pin must still reach ordinary update for a verified legacy native
// layout. Foreign, drifted, incomplete and non-update selections stay untouched.
func TestSavedUpdateReviewsOwnedGrokLegacyProjection(t *testing.T) {
	for _, control := range []string{"legacy", "current", "add", "repair", "project", "foreign-installation", "foreign-binding", "foreign-client", "drift", "missing-digest", "unowned", "missing-receipt", "already-update"} {
		t.Run(control, func(t *testing.T) {
			root := t.TempDir()
			manifest := filepath.Join(root, "plugin.json")
			if control != "current" {
				if err := os.WriteFile(manifest, []byte("portable source"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			registry, err := clients.NewRegistry(grok.New())
			if err != nil {
				t.Fatal(err)
			}
			authority := &domain.EnvironmentAuthority{ReceiptID: "receipt", ExpectedAction: "unchanged"}
			action := dependencyAction{ClientID: "grok", InstallationID: "install", BindingID: "binding", Action: environment.ActionUnchanged, Authority: authority}
			binding := installer.InspectedBinding{ClientID: "grok", BindingID: "binding", Scope: "user", TargetPath: root, ProjectionDigest: "verified"}
			installation := installer.InspectedInstallation{InstallationID: "install"}
			command := "update"
			switch control {
			case "add", "repair":
				command = control
			case "project":
				binding.Scope = "project"
			case "foreign-installation":
				installation.InstallationID = "foreign"
			case "foreign-binding":
				binding.BindingID = "foreign"
			case "foreign-client":
				binding.ClientID = "claude"
			case "drift":
				binding.ProjectionStatus = "projection_mismatch"
			case "missing-digest":
				binding.ProjectionDigest = ""
			case "unowned":
				action.Authority = nil
			case "missing-receipt":
				authority.ReceiptID = ""
			case "already-update":
				action.Action = environment.ActionUpdate
			}
			installation.Bindings = []installer.InspectedBinding{binding}
			view := installer.Inspection{Installations: []installer.InspectedInstallation{installation}}
			got := reviewedSavedUpdateProjections(&cobra.Command{Use: command}, App{ClientRegistry: registry}, view, []dependencyAction{action})
			want := action.Action
			if control == "legacy" {
				want = environment.ActionUpdate
			}
			if got[0].Action != want {
				t.Fatalf("action=%s want=%s", got[0].Action, want)
			}
			if authority.ExpectedAction != "unchanged" {
				t.Fatal("review mutated original authority")
			}
			if control == "legacy" && (got[0].Authority == authority || got[0].Authority.ExpectedAction != "update") {
				t.Fatal("review did not clone update authority")
			}
			if control != "current" {
				body, err := os.ReadFile(manifest)
				if err != nil || string(body) != "portable source" {
					t.Fatalf("review changed installed bytes: %v", err)
				}
			}
		})
	}
}
