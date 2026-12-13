package grok

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// The decision schedules update staging only; repair and repeated add retain
// intact projections and the lifecycle verifies ownership before replacement.
func TestUserLegacyManifestRequestsUpdateProjection(t *testing.T) {
	for _, tc := range []struct {
		name, kind              string
		shadow, otherPath, want bool
	}{
		{name: "legacy owned delivery", kind: "managed_package_directory", shadow: true, want: true},
		{name: "current owned delivery", kind: "managed_package_directory"},
		{name: "foreign path", kind: "managed_package_directory", shadow: true, otherPath: true},
		{name: "unowned manifest", kind: "grok_plugin", shadow: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			active := filepath.Join(root, "plugins", "demo")
			if err := os.MkdirAll(active, 0700); err != nil {
				t.Fatal(err)
			}
			if tc.shadow {
				if err := os.WriteFile(filepath.Join(active, "plugin.json"), []byte(`{"name":"demo"}`), 0600); err != nil {
					t.Fatal(err)
				}
			}
			prior := domain.NativeObjectOwnership{Kind: tc.kind, Path: active}
			if tc.otherPath {
				prior.Path += "-foreign"
			}
			plan := (domain.DeliveryPlan{ClientID: domain.ClientGrok, Scope: domain.ScopeUser, ActivePath: active, PackageMode: domain.PackageNative}).WithNativeProjectionRefresh(true)
			in := clients.PlanInput{Client: domain.DetectedClient{ClientID: domain.ClientGrok, ConfigRoot: root}, PreviousNativeObjects: []domain.NativeObjectOwnership{prior}}
			if err := New().RefinePlan(t.Context(), in, &plan); err != nil {
				t.Fatal(err)
			}
			if plan.RequiresNativeProjectionRefresh() != tc.want {
				t.Fatalf("refresh=%t want=%t", plan.RequiresNativeProjectionRefresh(), tc.want)
			}
			if tc.shadow {
				if _, err := os.Stat(filepath.Join(active, "plugin.json")); err != nil {
					t.Fatalf("planning modified installed manifest: %v", err)
				}
			}
		})
	}
}
