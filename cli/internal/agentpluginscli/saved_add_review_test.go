package agentpluginscli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/cli/internal/terminalprompts"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/sourceacquisition"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

type savedReviewPrompter struct {
	confirm func(prompt.ConfirmationRequest) (prompt.ConfirmationResult, error)
}

func (savedReviewPrompter) RichReview() bool { return true }
func (savedReviewPrompter) SelectTargets(context.Context, prompt.TargetSelectionRequest) (prompt.TargetSelectionResult, error) {
	return prompt.TargetSelectionResult{}, errors.New("unexpected selection")
}
func (p savedReviewPrompter) Confirm(_ context.Context, r prompt.ConfirmationRequest) (prompt.ConfirmationResult, error) {
	return p.confirm(r)
}

func savedReviewFixture(t *testing.T) (*cobra.Command, *options, dependencySyncRequest, *bytes.Buffer) {
	t.Helper()
	var out bytes.Buffer
	cmd := &cobra.Command{Use: "add"}
	cmd.SetContext(t.Context())
	cmd.SetOut(&out)
	opts := &options{format: "human", scope: "project"}
	adapter := &dependencyInstaller{cmd: cmd, opts: opts}
	envelope := domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "playwright", Version: "1.2"}, SnapshotRoot: "/private/snapshot", Source: domain.SourceIdentity{Repository: "https://github.com/owner/playwright", ResolvedRevision: strings.Repeat("a", 40)}, MCP: domain.MCPComponent{Servers: map[string]domain.MCPServer{"browser": {Type: "stdio", Decoded: map[string]any{"token": "secret"}}}}}
	actions := []dependencyAction{{Alias: "browser-tools", ClientID: "codex", Action: environment.ActionInstall}, {Alias: "browser-tools", ClientID: "opencode", Action: environment.ActionInstall}}
	for _, action := range actions {
		adapter.recordSavedAddEnvelope(action, envelope)
		plan := installer.Plan{ClientID: action.ClientID, Scope: "project", TargetPath: "/exact/" + action.ClientID, Delivery: installer.DeliveryPlan{Status: "ready", PackageMode: "projected", UserActions: []string{"Trust project /exact/workspace before native activation"}, Warnings: []string{"Review selected MCP startup"}, Components: []installer.ComponentDecision{{Kind: "mcp_server", Name: "browser", Support: "projected", Detail: "npx playwright"}}}}
		adapter.recordDependencyReview(action, plan)
		plan.Delivery.UserActions[0] = "mutated original"
	}
	return cmd, opts, dependencySyncRequest{prepared: actions}, &out
}

func TestSavedAddReviewReusesNativeCardsBeforeDefaultYesConsent(t *testing.T) {
	cmd, opts, request, out := savedReviewFixture(t)
	factoryCalls, confirmations := 0, 0
	app := App{Terminal: true, PromptFactory: func(io.Reader, io.Writer, io.Writer, bool, bool) (prompt.Prompter, io.Writer, error) {
		factoryCalls++
		return savedReviewPrompter{confirm: func(r prompt.ConfirmationRequest) (prompt.ConfirmationResult, error) {
			confirmations++
			if r.Title != "Apply this plan?" || !r.Default {
				t.Fatalf("lost old Yes-default consent: %+v", r)
			}
			for _, want := range []string{"Install plan", "playwright 1.2", "OpenAI Codex", "OpenCode", "Trust project /exact/workspace", "Review selected MCP startup", "Runs:", "npx playwright"} {
				if !strings.Contains(out.String(), want) {
					t.Fatalf("missing reviewed fact %q before consent:\n%s", want, out.String())
				}
			}
			return prompt.ConfirmationResult{Accepted: true}, nil
		}}, out, nil
	}}
	selected, rich, err := savedAddReviewApp(cmd, app, opts, false)
	if err != nil || !rich {
		t.Fatalf("review unavailable: rich=%v err=%v", rich, err)
	}
	if err := renderDependencyApplyReview(cmd, selected, opts, request, rich); err != nil {
		t.Fatal(err)
	}
	accepted, err := confirmDependencyApply(cmd, selected, opts, false, rich)
	if err != nil || !accepted || confirmations != 1 || factoryCalls != 1 {
		t.Fatalf("consent result accepted=%v err=%v prompts=%d factories=%d", accepted, err, confirmations, factoryCalls)
	}
	if strings.Contains(out.String(), "Install browser-tools for") || strings.Contains(out.String(), "mutated original") || strings.Contains(out.String(), "secret") {
		t.Fatalf("duplicate flat plan or mutable/private facts leaked: %s", out.String())
	}
	for _, review := range opts.dependencyReviews {
		if review.envelope.SnapshotRoot != "" || review.envelope.MCP.Servers["browser"].Decoded != nil {
			t.Fatal("preview retained authority/configuration")
		}
	}
}

func TestSavedAddReviewKeepsExplicitAndAutomationConsent(t *testing.T) {
	for _, mode := range []string{"yes", "target-yes", "json", "plain", "nonterminal", "dry-run", "sync"} {
		t.Run(mode, func(t *testing.T) {
			cmd, opts, _, _ := savedReviewFixture(t)
			app := App{Terminal: true, PromptFactory: func(io.Reader, io.Writer, io.Writer, bool, bool) (prompt.Prompter, io.Writer, error) {
				t.Fatal("unexpected TUI factory")
				return nil, nil, nil
			}}
			yes := false
			switch mode {
			case "yes":
				opts.yes = true
				yes = true
			case "target-yes":
				opts.target, opts.yes = "codex", true
				yes = mutationConfirmed(app, opts)
			case "json":
				opts.format = "json"
			case "plain":
				opts.plain = true
			case "nonterminal":
				app.Terminal = false
			case "dry-run":
				opts.dryRun = true
			case "sync":
				cmd.Use = "sync"
			}
			_, rich, err := savedAddReviewApp(cmd, app, opts, yes)
			if err != nil || rich {
				t.Fatalf("mode=%s rich=%v err=%v", mode, rich, err)
			}
			if mode == "target-yes" || mode == "yes" {
				accepted, err := confirmDependencyApply(cmd, app, opts, yes, false)
				if err != nil || !accepted {
					t.Fatalf("explicit consent changed: %v %v", accepted, err)
				}
			}
		})
	}
}

func TestSavedAddExplicitTargetsGetCardsWithoutAnotherConfirmation(t *testing.T) {
	cmd, opts, request, out := savedReviewFixture(t)
	opts.target = "codex,opencode"
	// Collect facts with the explicit option set, as the public command does.
	opts.dependencyReviews = nil
	adapter := &dependencyInstaller{cmd: cmd, opts: opts}
	for _, action := range request.prepared {
		adapter.recordSavedAddEnvelope(action, domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "playwright", Version: "1.2"}})
		adapter.recordDependencyReview(action, installer.Plan{ClientID: action.ClientID, Scope: "project", TargetPath: "/exact/" + action.ClientID})
	}
	app := App{Terminal: true, Prompter: savedReviewPrompter{confirm: func(prompt.ConfirmationRequest) (prompt.ConfirmationResult, error) {
		t.Fatal("explicit saved-add consent was changed")
		return prompt.ConfirmationResult{}, nil
	}}}
	yes := mutationConfirmed(app, opts)
	selected, rich, err := savedAddReviewApp(cmd, app, opts, yes)
	if err != nil || !rich || !yes {
		t.Fatalf("explicit review unavailable: rich=%v yes=%v err=%v", rich, yes, err)
	}
	if err := renderDependencyApplyReview(cmd, selected, opts, request, rich); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Install plan", "playwright 1.2", "OpenAI Codex", "OpenCode"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("explicit preview missing %q:\n%s", want, out.String())
		}
	}
	if accepted, err := confirmDependencyApply(cmd, selected, opts, yes, rich); err != nil || !accepted {
		t.Fatalf("explicit consent changed: accepted=%v err=%v", accepted, err)
	}
}

func TestSavedAddReviewDeclineAndOutputFailurePreventAcceptance(t *testing.T) {
	cmd, opts, request, _ := savedReviewFixture(t)
	app := App{Terminal: true, Prompter: savedReviewPrompter{confirm: func(r prompt.ConfirmationRequest) (prompt.ConfirmationResult, error) {
		return prompt.ConfirmationResult{}, nil
	}}}
	accepted, err := confirmDependencyApply(cmd, app, opts, false, true)
	if accepted || err != nil {
		t.Fatalf("decline accepted=%v err=%v", accepted, err)
	}
	failure := errors.New("review output closed")
	cmd.SetOut(targetNoticeWriter{err: failure})
	if err := renderDependencyApplyReview(cmd, app, opts, request, true); !errors.Is(err, failure) {
		t.Fatalf("lost review write failure: %v", err)
	}
}

func TestSavedAddReviewFactoryFallbackRequiresEstablishedConsent(t *testing.T) {
	for _, test := range []struct {
		name, target  string
		enableConsent bool
		cause         error
		fallback      bool
	}{
		{name: "explicit unavailable", target: "codex", cause: prompt.ErrPromptUnavailable, fallback: true},
		{name: "explicit wrapped unavailable", target: "codex", cause: fmt.Errorf("review host: %w", prompt.ErrPromptUnavailable), fallback: true},
		{name: "automatic requires consent", cause: prompt.ErrPromptUnavailable},
		{name: "native enable requires consent", target: "codex", enableConsent: true, cause: prompt.ErrPromptUnavailable},
		{name: "factory failure", target: "codex", cause: errors.New("prompt factory failed")},
		{name: "output failure", target: "codex", cause: io.ErrClosedPipe},
		{name: "canceled", target: "codex", cause: context.Canceled},
		{name: "input closed", target: "codex", cause: prompt.ErrPromptInputClosed},
	} {
		t.Run(test.name, func(t *testing.T) {
			cmd, opts, request, out := savedReviewFixture(t)
			opts.target, opts.confirmPluginEnable = test.target, test.enableConsent
			input := strings.NewReader("next-owner\n")
			cmd.SetIn(input)
			factories := 0
			app := App{Terminal: true, PromptFactory: func(io.Reader, io.Writer, io.Writer, bool, bool) (prompt.Prompter, io.Writer, error) {
				factories++
				return savedReviewPrompter{confirm: func(prompt.ConfirmationRequest) (prompt.ConfirmationResult, error) {
					t.Fatal("failed factory's partial prompter must not be used")
					return prompt.ConfirmationResult{}, nil
				}}, io.Discard, test.cause
			}}
			yes := mutationConfirmed(app, opts)
			selected, rich, err := savedAddReviewApp(cmd, app, opts, yes)
			if rich || factories != 1 || selected.Prompter != nil || selected.reviewOutput != nil || input.Len() != len("next-owner\n") {
				t.Fatalf("failed factory retained interaction: rich=%v factories=%d unread=%d", rich, factories, input.Len())
			}
			if !test.fallback {
				if !errors.Is(err, test.cause) || !reflect.DeepEqual(err, test.cause) {
					t.Fatalf("lost refusal: got %v, want %v", err, test.cause)
				}
				return
			}
			if err != nil || !yes {
				t.Fatalf("established consent failed: yes=%v err=%v", yes, err)
			}
			if err := renderDependencyApplyReview(cmd, selected, opts, request, rich); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), "Install browser-tools for OpenAI Codex") || strings.Contains(out.String(), "Install plan") {
				t.Fatalf("missing ordinary reviewed plan: %s", out.String())
			}
			if accepted, err := confirmDependencyApply(cmd, selected, opts, yes, rich); err != nil || !accepted || input.Len() != len("next-owner\n") {
				t.Fatalf("fallback changed consent: accepted=%v unread=%d err=%v", accepted, input.Len(), err)
			}
			failure := errors.New("fallback output closed")
			cmd.SetOut(targetNoticeWriter{err: failure})
			if err := renderDependencyApplyReview(cmd, selected, opts, request, rich); !errors.Is(err, failure) {
				t.Fatalf("fallback masked output failure: %v", err)
			}
		})
	}
}

func TestSavedAddUnavailableReviewPublicConsentBoundary(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		name := "automatic requires consent"
		if explicit {
			name = "explicit target applies"
		}
		t.Run(name, func(t *testing.T) {
			client := fixtureClient(t, domain.ClientCursor)
			fixture, _ := newDependencyHarness(t, "", []domain.DetectedClient{client}, installer.Config{})
			authored := writeCLIPlugin(t)
			writeCLIMCP(t, authored)
			fixture.app.SourceAcquirer = &localBackedSourceAcquirer{delegate: sourceacquisition.Acquirer{}, root: authored}
			before, err := fixture.store.Load()
			if err != nil {
				t.Fatal(err)
			}
			manifest, lock := fixture.app.dependencyPaths()
			input := strings.NewReader("next-owner\n")
			var stdout, stderr bytes.Buffer
			app := fixture.app
			app.Terminal, app.Input, app.Output, app.ErrorOutput = true, input, &stdout, &stderr
			factories := 0
			app.PromptFactory = func(in io.Reader, out, errOut io.Writer, plain, noColor bool) (prompt.Prompter, io.Writer, error) {
				factories++
				return terminalprompts.New(in, out, errOut, plain, noColor)
			}
			root := NewRoot(app)
			args := []string{"add", "github:acme/demo@" + strings.Repeat("a", 40) + "//plugin", "--no-color"}
			if explicit {
				args = append(args, "--target", "cursor")
			}
			root.SetArgs(args)
			err = root.ExecuteContext(t.Context())
			if explicit && err != nil || !explicit && !errors.Is(err, prompt.ErrPromptUnavailable) {
				t.Fatalf("saved add consent boundary: %v\n%s\n%s", err, stdout.String(), stderr.String())
			}
			if factories != 1 || input.Len() != len("next-owner\n") || strings.Contains(stdout.String(), "Apply this plan?") || strings.Contains(stdout.String(), "Apply these changes?") {
				t.Fatalf("fallback acquired hidden consent: factories=%d unread=%d\n%s", factories, input.Len(), stdout.String())
			}
			after, err := fixture.store.Load()
			if err != nil {
				t.Fatal(err)
			}
			if explicit {
				if len(after.Installations) != 1 || len(after.EnvironmentReceipts) != 1 || len(savedJourneyTree(t, client.ConfigRoot)) == 0 {
					t.Fatalf("explicit saved add did not publish binding, receipt and native configuration: %+v", after)
				}
				for _, path := range []string{manifest, lock} {
					if body, err := os.ReadFile(path); err != nil || len(body) == 0 {
						t.Fatalf("accepted saved intent absent at %s: %v", path, err)
					}
				}
				return
			}
			if !reflect.DeepEqual(after, before) || len(savedJourneyTree(t, client.ConfigRoot)) != 0 {
				t.Fatal("unavailable required consent changed state or native configuration")
			}
			for _, path := range []string{manifest, lock} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatalf("unaccepted saved intent exists at %s: %v", path, err)
				}
			}
		})
	}
}

func TestSavedAddReviewEscapeExplainsNoChanges(t *testing.T) {
	for _, retry := range []int{0, 1} {
		cmd, opts, _, out := savedReviewFixture(t)
		opts.retryAttempt = retry
		app := App{Terminal: true, Prompter: savedReviewPrompter{confirm: func(prompt.ConfirmationRequest) (prompt.ConfirmationResult, error) {
			return prompt.ConfirmationResult{}, prompt.ErrPromptCanceled
		}}}
		accepted, err := confirmDependencyApply(cmd, app, opts, false, true)
		if accepted || !errors.Is(err, prompt.ErrPromptCanceled) {
			t.Fatalf("accepted=%v error=%v", accepted, err)
		}
		want := "No installation changes made."
		if retry > 0 {
			want = "No additional installation changes made. Earlier results still apply."
		}
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing cancellation explanation: %q", out.String())
		}
	}
}
