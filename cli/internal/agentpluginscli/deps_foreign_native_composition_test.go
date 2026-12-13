package agentpluginscli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/clientdetect"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/opencodehost"
)

// The production Gemini inspector refuses a same-name foreign MCP entry. The
// native runner and OpenCode version probe are explicit fixtures, not live CLI
// evidence. All configuration and package bytes belong to this disposable home.
func TestDependencySyncForeignGeminiIdentityPreservesEntryAndOpenCodeSuccess(t *testing.T) {
	gemini, openCode := fixtureClient(t, domain.ClientGemini), fixtureClient(t, domain.ClientOpenCode)
	openCode.ExecutablePath = filepath.Join(t.TempDir(), "opencode")
	dependencyWrite(t, openCode.ExecutablePath, "explicit vendor fixture; never executed\n")
	if err := os.MkdirAll(gemini.ConfigRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(gemini.ConfigRoot, "settings.json")
	foreign := `{"theme":"night","mcpServers":{"demo":{"command":"existing-private-program","args":["preserve-me"]}}}` + "\n"
	dependencyWrite(t, settings, foreign)
	runner := &dependencyFixtureRunner{id: domain.ClientOpenCode}
	f, source := newDependencyHarness(t, "", []domain.DetectedClient{gemini, openCode}, installer.Config{
		Runner: runner, EnableNativeObserver: true,
		OpenCodeProbe: func(_ context.Context, target clientdetect.ProbeTarget) (clientdetect.ProbeEvidence, error) {
			return clientdetect.ProbeEvidence{VersionEvidence: opencodehost.VersionEvidence{Version: "1.18.34", Source: "executable_version", ProbeStatus: "ok", ExecutableIdentity: "fixture:" + target.Executable}}, nil
		},
	})
	pin := seedDependencyTimeoutPackage(t, f)
	pin.Targets = []string{"gemini", "opencode"}
	lock := writeDependencyCheckAgreement(t, f, []environment.LockedPackage{pin}, "demo")
	mp, lp := f.app.dependencyPaths()
	dependencyWrite(t, mp, strings.Replace(dependencyRead(t, mp), "codex =", "gemini =", 1)+"opencode = [\"demo\"]\n")
	requirements, err := readDependencyManifest(mp)
	if err != nil {
		t.Fatal(err)
	}
	lock.ManifestDigest, err = environment.ManifestDigest(requirements)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeDependencyLock(lp, lock); err != nil {
		t.Fatal(err)
	}

	output, diagnostics, err := f.execute(false, "deps", "sync", "--locked", "--yes")
	var failed *environment.SyncError
	if !errors.Is(err, domain.ErrForeignNativeIdentity) || !errors.As(err, &failed) || failed.Stopped != nil {
		t.Fatalf("foreign Gemini entry lost its typed refusal or stopped OpenCode: %v\n%s\n%s", err, output, diagnostics)
	}
	if len(failed.Outcomes) != 2 || failed.Outcomes[0].Status != environment.BindingFailed || failed.Outcomes[1].Status != environment.BindingApplied {
		t.Fatalf("wrong per-agent outcomes: %+v", failed.Outcomes)
	}
	for _, want := range []string{"Install demo for Gemini CLI:", "Install demo for OpenCode: completed", "not owned by UAP", "Keep using it", "owning client or installer", "Failure codes: FOREIGN_DESTINATION"} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing actionable human result %q: %s", want, output)
		}
	}
	if strings.Contains(output+diagnostics, "existing-private-program") || strings.Contains(output, "To retry") {
		t.Fatalf("private bytes or pointless retry guidance escaped: %s\n%s", output, diagnostics)
	}
	if actual := dependencyRead(t, settings); actual != foreign {
		t.Fatalf("foreign Gemini configuration changed: %q", actual)
	}
	if _, err := os.Stat(filepath.Join(gemini.ConfigRoot, "skills", "demo")); !os.IsNotExist(err) {
		t.Fatalf("refused Gemini installation wrote a native skill: %v", err)
	}
	binding := dependencyBinding(t, f)
	if binding.ClientID != string(domain.ClientOpenCode) || binding.Activation != string(domain.ActivationActive) {
		t.Fatalf("independent OpenCode success was not durable: %+v", binding)
	}
	if runner.calls == 0 || source.downloads != 0 || source.lookups != 0 {
		t.Fatalf("fixture missed native observation or unexpectedly acquired a source: runner=%+v source=%+v", runner, source)
	}
	assertForeignNativeHasNoAutomaticRetry(t, err, reportByAgent(outcomeAgentItems(failed.Outcomes)))
}
