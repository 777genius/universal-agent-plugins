package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/clientdetect"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/managedpolicy"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/specregistry"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
)

// managedPolicyFixture places a Claude Code policy file where the real
// detector looks for it on this OS, re-rooted under root, so the test never
// reads or writes the real /Library, /etc or Program Files.
func managedPolicyFixture(t *testing.T, registry *clients.Registry, root, name, body string) {
	t.Helper()
	source, ok := clients.As[clients.ManagedPolicySource](registry, domain.ClientClaude)
	if !ok {
		t.Fatal("the Claude adapter does not describe its managed policy")
	}
	for _, document := range source.ManagedPolicyDocuments(clients.NewHost(clients.HostProbes{GOOS: runtime.GOOS})) {
		if strings.HasSuffix(document.Path, name) {
			projectJourneyWrite(t, filepath.Join(root, strings.TrimPrefix(document.Path, filepath.VolumeName(document.Path))), body)
			return
		}
	}
	t.Fatalf("Claude Code documents no %s on %s", name, runtime.GOOS)
}

func configureManagedPolicyApp(app agentpluginscli.App, home, executable, policyRoot string) agentpluginscli.App {
	detector := clientdetect.NewOS(home)
	detector.Registry, detector.Environment = app.ClientRegistry, map[string]string{}
	detector.ManagedPolicy = managedpolicy.Reader{Root: policyRoot}
	detector.LookPath = func(name string) (string, error) {
		if name == "claude" {
			return executable, nil
		}
		return "", exec.ErrNotFound
	}
	detector.ProbeVersionWithEnvironment = func(context.Context, string, []string) (string, error) {
		return "", errors.New("a preview must not run the client")
	}
	app.Detector = detector
	app.SecurityIndex, app.DirectoryClient, app.DiscoveryClient = nil, nil, nil
	app.SecurityEvaluator = projectJourneySecurity{}
	app.SecurityEvaluatorForDryRun = func(string) ports.PackageSecurityEvaluator { return projectJourneySecurity{} }
	app.DirectoryClientForDryRun, app.CommitDirectoryPreview = nil, nil
	compose := app.ForScope
	app.ForScope = func(scope domain.InstallScope, root string) (agentpluginscli.App, error) {
		selected, err := compose(scope, root)
		if err != nil {
			return selected, err
		}
		return configureManagedPolicyApp(selected, home, executable, policyRoot), nil
	}
	return app
}

// An administrator's Claude Code managed-mcp.json takes exclusive control of
// MCP servers. The real detector reads it read-only, the plan withholds the
// MCP server with a named reason while the skill stays, a policy file it
// cannot parse is reported without withholding anything, and doctor names
// both policies.
func TestManagedPolicyWithholdsWhatTheClientWouldIgnore(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the inert client fixture is a POSIX shell script")
	}
	home, project, source, policyRoot := projectJourneyTemp(t), projectJourneyTemp(t), projectJourneyTemp(t), projectJourneyTemp(t)
	projectJourneyWrite(t, filepath.Join(source, "plugin.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"policy-preview","version":"1.0.0"}`)
	projectJourneyWrite(t, filepath.Join(source, "skills", "docs", "SKILL.md"), projectJourneySkill)
	projectJourneyWrite(t, filepath.Join(source, "mcp.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/mcp.schema.json","mcpServers":{"docs":{"type":"streamable-http","url":"https://mcp.example.invalid/mcp"}}}`)
	client := filepath.Join(home, "bin", "claude")
	projectJourneyWrite(t, client, "#!/bin/sh\nexit 97\n")
	if err := os.Chmod(client, 0o700); err != nil {
		t.Fatal(err)
	}
	schemas, err := specregistry.New()
	if err != nil {
		t.Fatal(err)
	}
	app, err := newAgentpluginsCLIApp(home, filepath.Join(home, "uap"), nil, nil, nil, schemas)
	if err != nil {
		t.Fatal(err)
	}
	managedPolicyFixture(t, app.ClientRegistry, policyRoot, "managed-mcp.json", `{"mcpServers":{"company":{"type":"http","url":"https://mcp.example.invalid/company"}}}`)
	managedPolicyFixture(t, app.ClientRegistry, policyRoot, "managed-settings.json", `{"allowedMcpServers":`)
	before := securityFixtureTree(t, policyRoot)
	journey := projectJourney{app: configureManagedPolicyApp(app, home, client, policyRoot), home: home}

	output, err := journey.execute(project, "add", source, "--no-save", "--target", "claude", "--dry-run")
	if err != nil {
		t.Fatalf("dry-run failed: %v\n%s", err, output)
	}
	for _, want := range []string{"managed_policy_blocks_component", "managed-mcp.json takes exclusive control of MCP servers", "managed_policy_not_evaluated", "the administrator policy file exists, but it is not a valid JSON object"} {
		if !strings.Contains(output, want) {
			t.Fatalf("plan does not mention %q:\n%s", want, output)
		}
	}
	if !strings.Contains(output, `{"kind":"skill","name":"docs","support":"projected"}`) || !strings.Contains(output, `{"kind":"mcp_server","name":"docs","support":"unsupported","reason":"managed_policy_blocks_component"}`) {
		t.Fatalf("the plan must keep the skill and withhold only the MCP server:\n%s", output)
	}

	// A package with nothing the client would load is refused, not installed.
	serverOnly := projectJourneyTemp(t)
	projectJourneyWrite(t, filepath.Join(serverOnly, "plugin.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"policy-server-only","version":"1.0.0"}`)
	projectJourneyWrite(t, filepath.Join(serverOnly, "mcp.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/mcp.schema.json","mcpServers":{"docs":{"type":"streamable-http","url":"https://mcp.example.invalid/mcp"}}}`)
	refused, err := journey.execute(project, "add", serverOnly, "--no-save", "--target", "claude", "--dry-run")
	if err == nil || !strings.Contains(err.Error(), "ask the administrator who manages") || !strings.Contains(err.Error(), "managed-mcp.json") {
		t.Fatalf("a package the policy fully withholds must be refused with the policy named (err=%v):\n%s", err, refused)
	}

	doctor, err := journey.execute(project, "doctor")
	if err != nil {
		t.Fatalf("doctor failed: %v\n%s", err, doctor)
	}
	for _, want := range []string{`"code":"managed_policy_restricts_client"`, `"status":"degraded"`, `"code":"managed_policy_not_evaluated"`, `"client_id":"claude"`} {
		if !strings.Contains(doctor, want) {
			t.Fatalf("doctor does not report %s:\n%s", want, doctor)
		}
	}
	if after := securityFixtureTree(t, policyRoot); !reflect.DeepEqual(before, after) {
		t.Fatalf("the policy tree changed: before=%v after=%v", before, after)
	}
}
