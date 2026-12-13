package agentpluginscli

import (
	"bytes"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestSavedAddSkipsConfigOnlyCLIWhileKeepingFileOnlyEditor(t *testing.T) {
	journey := newSavedJourney(t, t.TempDir())
	app := journey.cli.app
	app.Terminal = true
	copilot, cursor := fixtureClient(t, domain.ClientCopilot), fixtureClient(t, domain.ClientCursor)
	copilot.ExecutablePath, cursor.ExecutablePath = "", ""
	app.Detector = staticDetector{clients: []domain.DetectedClient{copilot, cursor}}
	app.PromptFactory = func(io.Reader, io.Writer, io.Writer, bool, bool) (prompt.Prompter, io.Writer, error) {
		t.Fatal("one eligible target must not ask to select unavailable Copilot")
		return nil, nil, nil
	}
	if !app.Installer.RequiresClientExecutable("copilot") || app.Installer.RequiresClientExecutable("cursor") {
		t.Fatal("fixture must use the installer's actual CLI and file-only contracts")
	}
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetContext(t.Context())
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	targets, err := savedAddTargets(cmd, app, &options{format: "human", scope: "user"}, writeCLIPlugin(t), nil)
	if err != nil || !reflect.DeepEqual(targets, []domain.ClientID{domain.ClientCursor}) {
		t.Fatalf("eligible targets=%v err=%v output=%s", targets, err, output.String())
	}
	for _, want := range []string{"GitHub Copilot CLI", "command-line program was not found on PATH", "install it or add it to PATH"} {
		if !strings.Contains(output.String(), want) {
			t.Fatalf("missing skipped-client guidance %q: %s", want, output.String())
		}
	}
	if copilot.Status != domain.DetectionDetected || cursor.Status != domain.DetectionDetected || journey.runner.calls != 0 {
		t.Fatal("selection must preserve observed detection and never launch a client")
	}
}

func TestSavedAddOnlyConfigRemnantDoesNotAcquirePackage(t *testing.T) {
	journey := newSavedJourney(t, t.TempDir())
	app := journey.cli.app
	app.Terminal = true
	client := fixtureClient(t, domain.ClientCopilot)
	client.ExecutablePath = ""
	app.Detector = staticDetector{clients: []domain.DetectedClient{client}}
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetContext(t.Context())
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	_, err := savedAddTargets(cmd, app, &options{format: "human", scope: "user"}, "owner/repo", nil)
	if err == nil || !strings.Contains(err.Error(), "no eligible detected client") {
		t.Fatalf("config remnant should not select a CLI target: err=%v output=%s", err, output.String())
	}
	if !strings.Contains(output.String(), "command-line program was not found on PATH") || journey.source.downloads != 0 || journey.runner.calls != 0 {
		t.Fatalf("selection must explain the missing program before acquisition: %s", output.String())
	}
}
