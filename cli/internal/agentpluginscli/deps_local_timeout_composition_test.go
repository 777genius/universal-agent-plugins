package agentpluginscli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/clientdetect"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/packagedigest"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/codex"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/opencode"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/managedstdio"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/opencodehost"
	legacyports "github.com/777genius/plugin-kit-ai/install/integrationctl/ports"
)

// Retain the production Codex adapter and shorten only its discovery budget.
type dependencyShortCodexDiscovery struct{ *codex.Adapter }

func (dependencyShortCodexDiscovery) NativeDiscoveryTimeout() time.Duration {
	return 100 * time.Millisecond
}

type dependencyLocalTimeoutRunner struct{ codexQueries, openCodeQueries int }

func (runner *dependencyLocalTimeoutRunner) Run(ctx context.Context, command legacyports.Command) (legacyports.CommandResult, error) {
	if len(command.Argv) >= 4 && command.Argv[1] == "plugin" && command.Argv[2] == "list" && command.Argv[len(command.Argv)-1] == "--json" {
		runner.codexQueries++
		<-ctx.Done()
		// This is explicit fixture closure evidence; no vendor process starts.
		return legacyports.CommandResult{CleanupComplete: true}, ctx.Err()
	}
	runner.openCodeQueries++
	return fixtureOpenCodeNative(command)
}

func TestDependencySyncLocalCodexTimeoutKeepsOpenCodeSuccess(t *testing.T) {
	selected := []domain.DetectedClient{fixtureClient(t, domain.ClientCodex), fixtureClient(t, domain.ClientOpenCode)}
	for i := range selected {
		selected[i].ExecutablePath = filepath.Join(t.TempDir(), string(selected[i].ClientID))
		dependencyWrite(t, selected[i].ExecutablePath, "explicit vendor fixture; never executed\n")
		if err := os.MkdirAll(selected[i].ConfigRoot, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	runner := &dependencyLocalTimeoutRunner{}
	cfg := installer.Config{Runner: runner, EnableNativeObserver: true, OpenCodeProbe: func(_ context.Context, target clientdetect.ProbeTarget) (clientdetect.ProbeEvidence, error) {
		return clientdetect.ProbeEvidence{VersionEvidence: opencodehost.VersionEvidence{Version: "1.18.34", Source: "executable_version", ProbeStatus: "ok", ExecutableIdentity: "fixture:" + target.Executable}}, nil
	}}
	f, source := newDependencyHarness(t, "", selected, cfg)
	registry, err := clients.NewRegistry(dependencyShortCodexDiscovery{codex.New()}, opencode.New())
	if err != nil {
		t.Fatal(err)
	}
	f.app.ClientRegistry = registry
	root := filepath.Join(f.root, "data")
	cfg.Registry, cfg.StateRoot, cfg.StateFile, cfg.LockFile = registry, root, f.store.Path, filepath.Join(root, "mutation.lock")
	cfg.OperationsDir, cfg.PluginDataBase, cfg.ManagedRoot = f.operations, filepath.Join(root, "plugin-data"), f.app.ManagedRoot
	cfg.TempRoot = filepath.Join(root, "installer-tmp")
	cfg.HelperExecutable = filepath.Join(t.TempDir(), managedstdio.ExecutableName)
	if err := os.WriteFile(cfg.HelperExecutable, []byte("explicit trusted helper fixture; never executed\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	f.app.Installer, err = installer.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pin := seedDependencyTimeoutPackage(t, f)
	pin.Targets = []string{"codex", "opencode"}
	lock := writeDependencyCheckAgreement(t, f, []environment.LockedPackage{pin}, "demo")
	mp, lp := f.app.dependencyPaths()
	dependencyWrite(t, mp, dependencyRead(t, mp)+"opencode = [\"demo\"]\n")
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
	if !errors.As(err, &failed) || failed.Stopped != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("local Codex deadline must remain a failed binding without stopping peers: %v\n%s\n%s", err, output, diagnostics)
	}
	if len(failed.Outcomes) != 2 || failed.Outcomes[0].Status != environment.BindingFailed || failed.Outcomes[1].Status != environment.BindingApplied {
		t.Fatalf("binding results: %+v", failed.Outcomes)
	}
	if !domain.IsIsolatedProbeTimeout(failed.Outcomes[0].Err) {
		t.Fatalf("Codex failure lost its scoped timeout: %v", failed.Outcomes[0].Err)
	}
	for _, want := range []string{"Install demo for OpenAI Codex:", "Install demo for OpenCode: installed", "Needs attention", "OpenAI Codex"} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing public result %q: %s", want, output)
		}
	}
	retry := retryableAgents(reportByAgent(outcomeAgentItems(failed.Outcomes)))
	if len(retry) != 1 || retry[0].ClientID != domain.ClientCodex {
		t.Fatalf("successful OpenCode must not be offered for retry: %+v", retry)
	}
	binding := dependencyBinding(t, f)
	if binding.ClientID != string(domain.ClientOpenCode) || binding.Activation != string(domain.ActivationActive) {
		t.Fatalf("OpenCode success was not durable: %+v", binding)
	}
	if runner.codexQueries == 0 || runner.openCodeQueries == 0 || source.downloads != 0 || source.lookups != 0 {
		t.Fatalf("expected injected vendor observations and stored acquisition only: runner=%+v source=%+v", runner, source)
	}
}

// Real skill and MCP components make OpenCode activation and native verification
// meaningful; the package enters the same immutable store used by acquisition.
func seedDependencyTimeoutPackage(t *testing.T, f cliFixture) environment.LockedPackage {
	t.Helper()
	root := writeCLIPlugin(t)
	dependencyWrite(t, filepath.Join(root, "mcp.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/mcp.schema.json","mcpServers":{"demo":{"type":"stdio","command":"go","args":["version"],"env":{"DATA":"${PLUGIN_DATA}"}}}}`)
	skill := filepath.Join(root, "skills", "demo")
	if err := os.MkdirAll(skill, 0o700); err != nil {
		t.Fatal(err)
	}
	dependencyWrite(t, filepath.Join(skill, "SKILL.md"), "---\nname: demo\ndescription: Fixture skill\n---\nFixture instructions.\n")
	revision := strings.Repeat("a", 40)
	source := domain.SourceIdentity{Repository: "acme/demo", ResolvedRevision: revision}
	snapshot, err := (packagedigest.Builder{}).SnapshotWithExecutables(context.Background(), root, source, []string{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = packagedigest.Remove(snapshot) }()
	envelope, err := f.app.PackageLoader.Load(context.Background(), domain.LoadInput{SnapshotRoot: snapshot.Root, TreeDigest: snapshot.TreeDigest, ExecutableFiles: snapshot.ExecutableFiles, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.app.dependencyStore().Put(context.Background(), snapshot); err != nil {
		t.Fatal(err)
	}
	return environment.LockedPackage{Alias: "demo", Version: "1.0.0", SourceKey: "github:acme/demo:", DigestAlgorithm: domain.TreeDigestAlgorithm, TreeDigest: snapshot.TreeDigest, ManifestDigest: envelope.ManifestDigest, ExecutableFiles: snapshot.ExecutableFiles, Source: environment.LockedSource{Git: &environment.LockedGitSource{Repository: "acme/demo", Commit: revision, Requested: environment.Selector{Kind: environment.SelectorCommit, Value: revision}}}}
}
