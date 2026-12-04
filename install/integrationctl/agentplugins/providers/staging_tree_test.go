package providers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/internal/goldentest"
)

type stagingTree struct {
	Digests map[string]string
	Objects []domain.NativeObjectOwnership
}

func TestStagerGoldenTreesAcrossClients(t *testing.T) {
	t.Parallel()
	for _, definition := range domain.ClientDefinitions() {
		t.Run(string(definition.ID), func(t *testing.T) {
			t.Parallel()
			envelope := stagingEnvelope(t)
			plan := stagingPlan(t, definition.ID, domain.PackageProjection)
			// The legacy snapshot selects an unsupported extension. New native
			// adapters must receive only explicitly qualified Skills and MCP.
			if definition.ID == domain.ClientHermes || definition.ID == domain.ClientAntigravity || definition.ID == domain.ClientGoose || definition.ID == domain.ClientContinue || definition.ID == domain.ClientOpenClaw || definition.ID == domain.ClientZed {
				plan.PackageMode = domain.PackageNative
				plan.Components = plan.Components[:2]
				for i := range plan.Components {
					plan.Components[i].Support = domain.SupportNative
				}
				// Zed takes no Skills: the planner marks them unsupported.
				if definition.ID == domain.ClientZed {
					plan.Components[0].Support = domain.SupportUnsupported
				}
				if definition.ID == domain.ClientAntigravity {
					plan.NativeRegistryRoot = filepath.Join(t.TempDir(), ".gemini", "config")
					plan.TargetAnchor = plan.NativeRegistryRoot
					plan.TargetRoot = filepath.Join(plan.NativeRegistryRoot, "plugins")
					plan.ActivePath = filepath.Join(plan.TargetRoot, "demo-0123456789ab")
				}
				plan.TargetContext = domain.TargetContext{Scope: domain.ScopeUser, UserConfigRoot: plan.NativeRegistryRoot}
			}
			dataRoot := ""
			if definition.ID == domain.ClientPi {
				envelope, plan, dataRoot = piGoldenStagingFixture(t, envelope, plan)
			}
			if definition.ID == domain.ClientOpenCode {
				plan.OpenCodeHost = openCodeV1FixtureProfile{}
			}
			stager := testStager(Stager{})
			var delivery domain.StagedDelivery
			var err error
			if dataRoot != "" {
				delivery, err = stager.StageWithPluginData(context.Background(), envelope, plan, "golden", domain.CompatibilityHints{}, dataRoot)
			} else {
				delivery, err = stager.Stage(context.Background(), envelope, plan, "golden", domain.CompatibilityHints{})
			}
			if err != nil {
				t.Fatal(err)
			}
			replace := []goldentest.Replacement{
				{From: plan.ActivePath, To: "${ACTIVE}"},
				{From: plan.NativeRegistryRoot, To: "${CONFIG}"},
				{From: delivery.StagingPath, To: "${STAGING}"},
				{From: plan.TargetRoot, To: "${TARGET}"},
				{From: plan.TargetAnchor, To: "${ANCHOR}"},
			}
			if dataRoot != "" {
				replace = append(replace, goldentest.Replacement{From: dataRoot, To: "${DATA}"})
			}
			files, err := digestTree(delivery.StagingPath, replace)
			if err != nil {
				t.Fatal(err)
			}
			objects := append([]domain.NativeObjectOwnership(nil), delivery.NativeObjects...)
			for i := range objects {
				if objects[i].Kind == "managed_package_directory" {
					objects[i].ManagedDigest = "${ARTIFACT}"
				}
			}
			goldentest.Golden{
				Dir:     filepath.Join("testdata", "golden", "staging"),
				Replace: replace,
			}.Assert(t, string(definition.ID), stagingTree{Digests: files, Objects: objects})
		})
	}
}

func digestTree(root string, replace []goldentest.Replacement) (map[string]string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			files[rel+"/"] = "dir"
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(body)
		for _, replacement := range replace {
			text = strings.ReplaceAll(text, replacement.From, replacement.To)
		}
		if filepath.Separator != '/' {
			text = strings.ReplaceAll(text, string(filepath.Separator), "/")
		}
		sum := sha256.Sum256([]byte(text))
		files[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	ordered := make(map[string]string, len(files))
	for _, key := range keys {
		ordered[key] = files[key]
	}
	return ordered, nil
}
