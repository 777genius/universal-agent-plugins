package agentpluginscli

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// A managed file edited by hand stays as it is until the person decides
// otherwise. Install with --yes, a preview and a declined terminal prompt all
// refuse before any change, keep the edit byte for byte and name the exact
// repair command; that explicit repair then restores the locked bytes.
func TestInstallKeepsEditedManagedFilesUntilExplicitRepair(t *testing.T) {
	client := fixtureClient(t, domain.ClientCodex)
	client.ExecutablePath = filepath.Join(t.TempDir(), "codex")
	fixture, _ := newDependencyHarness(t, "", []domain.DetectedClient{client}, installer.Config{Runner: &dependencyClaudeListing{root: client.ConfigRoot}})
	pin := seedDependencyCheckPackage(t, fixture, "demo", "")
	writeDependencyCheckAgreement(t, fixture, []environment.LockedPackage{pin}, "demo")
	fixture.app.SourceAcquirer, fixture.app.DirectoryClient = dependencyCheckForbiddenEffects{}, dependencyCheckForbiddenEffects{}
	dependencyRun(t, fixture, "install", "--scope", "user", "--yes", "--format", "json")
	binding := dependencyBinding(t, fixture)
	file := filepath.Join(binding.TargetPath, "plugin.json")
	original := dependencyRead(t, file)
	dependencyWrite(t, file, strings.Replace(original, "Offline check fixture", "Edited by hand", 1))
	edited := savedJourneyTree(t, binding.TargetPath)
	manifest, lock := fixture.app.dependencyPaths()
	state, intent, pins := dependencyRead(t, fixture.store.Path), dependencyRead(t, manifest), dependencyRead(t, lock)
	command := "agentplugins repair " + binding.Owner.InstallationID + " --target codex"
	for _, attempt := range []struct {
		terminal bool
		input    string
		args     []string
	}{
		{args: []string{"--yes", "--format", "json"}},
		{terminal: true, args: []string{"--yes"}},
		{terminal: true, args: []string{"--dry-run"}},
		{terminal: true, input: "n\n"},
	} {
		args := append([]string{"install", "--scope", "user"}, attempt.args...)
		stdout, _, err := fixture.executeInput(attempt.terminal, attempt.input, args...)
		var refusal *editedProjectionsError
		if !errors.As(err, &refusal) || !strings.Contains(err.Error(), command) || !ShouldWriteAgentFailure(err) {
			t.Fatalf("%v: install did not refuse the edited file with its repair command: %v", args, err)
		}
		if !reflect.DeepEqual(edited, savedJourneyTree(t, binding.TargetPath)) || dependencyRead(t, fixture.store.Path) != state || dependencyRead(t, manifest) != intent || dependencyRead(t, lock) != pins {
			t.Fatalf("%v: refused install changed the edited files, state or agreement", args)
		}
		if attempt.input != "" && !strings.Contains(stdout, "Edited managed files: demo for "+reviewClientName(domain.ClientCodex)) {
			t.Fatalf("the prompt did not say which edited files it would replace:\n%s", stdout)
		}
		if attempt.terminal {
			continue
		}
		// The entrypoint adds the only JSON document for this refusal.
		if stdout != "" {
			t.Fatalf("refusal wrote a result document before the failure envelope: %s", stdout)
		}
		var envelope bytes.Buffer
		if err := WriteAgentFailure(&envelope, err); err != nil {
			t.Fatal(err)
		}
		var document struct {
			Data struct {
				Error AgentFailure `json:"error"`
			} `json:"data"`
		}
		if err := json.Unmarshal(envelope.Bytes(), &document); err != nil {
			t.Fatal(err)
		}
		failure := document.Data.Error
		if failure.Code != "MANAGED_FILES_EDITED" || len(failure.NextActions) != 1 || failure.NextActions[0].Actor != "user" || !strings.Contains(failure.NextActions[0].Message, command) {
			t.Fatalf("machine refusal lost its code or repair action: %+v", failure)
		}
	}
	dependencyRun(t, fixture, "repair", binding.Owner.InstallationID, "--target", "codex", "--format", "json")
	if dependencyRead(t, file) != original || dependencyBinding(t, fixture).ProjectionStatus != "" {
		t.Fatal("explicit repair did not restore the locked bytes")
	}
}
