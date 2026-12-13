package pi

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestPiSkillCatalogDisablesOnlyChildCompilerCaches(t *testing.T) {
	t.Setenv("NODE_DISABLE_COMPILE_CACHE", "0")
	t.Setenv("JITI_FS_CACHE", "true")
	t.Setenv("NODE_COMPILE_CACHE", "foreign-cache-must-not-be-inherited")
	for _, scope := range []domain.InstallScope{domain.ScopeUser, domain.ScopeProject} {
		t.Run(string(scope), func(t *testing.T) {
			request, env, runner := piSkillFixture(t, scope)
			before := append([]string(nil), os.Environ()...)
			result, err := completePiSkills(t.Context(), env, request, piSkillOutcome(request))
			if err != nil || result.Activation != domain.ActivationActive || runner.calls != 1 {
				t.Fatal(result, err)
			}
			got := map[string]string{}
			for _, entry := range runner.command.Env {
				key, value, ok := strings.Cut(entry, "=")
				if !ok {
					t.Fatal("invalid subprocess environment", entry)
				}
				if _, exists := got[key]; exists {
					t.Fatal("duplicate subprocess environment", key)
				}
				got[key] = value
			}
			for key, want := range map[string]string{"NODE_DISABLE_COMPILE_CACHE": "1", "JITI_FS_CACHE": "false", "PI_OFFLINE": "1", "PI_CODING_AGENT_DIR": request.Client.ConfigRoot} {
				if got[key] != want {
					t.Fatalf("subprocess %s=%q want%q", key, got[key], want)
				}
			}
			if _, exists := got["NODE_COMPILE_CACHE"]; exists {
				t.Fatal("foreign compiler cache inherited")
			}
			for _, key := range []string{"TMPDIR", "TEMP", "TMP", "HOME", "PATH"} {
				want, exists := os.LookupEnv(key)
				if actual, has := got[key]; has != exists || exists && actual != want {
					t.Fatal("existing native environment changed", key, actual, want)
				}
			}
			wantArgv := []string{request.Client.ExecutablePath, "--mode", "rpc", "--no-session", "--offline"}
			if !reflect.DeepEqual(runner.command.Argv, wantArgv) || !runner.bounded {
				t.Fatal("native execution contract changed", runner.command)
			}
			if !reflect.DeepEqual(os.Environ(), before) {
				t.Fatal("caller/global environment changed")
			}
		})
	}
}
