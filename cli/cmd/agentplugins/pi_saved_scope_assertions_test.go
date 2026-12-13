package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/pathpolicy"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/packagesnapshot"
)

// Pin the complete current source hook, not just its generated marker. These
// tests admit its disclosed User side effect without granting a subtree ignore.
const piSavedTrustHookSHA256 = "eb4fa44cb880e1df05e42356f7e4bef9efef4abad82495cdfc87867b76b90a73"
const piSavedTrustDirectory = "extensions/agentplugins-project-trust"

type piSavedTrustOwner struct {
	Extensions map[string]string `json:"extensions"`
	Skills     map[string]string `json:"skills"`
	MCPServers map[string]string `json:"mcp_servers"`
}

type piSavedTrustDocument struct {
	SchemaVersion int                                     `json:"schema_version"`
	Projects      map[string]map[string]piSavedTrustOwner `json:"projects"`
}

type piSavedTrustModes struct{ directory, file os.FileMode }

type piSavedSourceKey struct{ tree, manifest string }
type piSavedResourceNames struct{ skills, mcp []string }
type piSavedSourceResources struct {
	mu    sync.Mutex
	names map[piSavedSourceKey]piSavedResourceNames
}

type piSavedSourceLoader struct {
	ports.PackageLoader
	sources *piSavedSourceResources
}

// Freeze names from the acquired source before planning or native projection.
// Neither saved NativeObjects nor the generated trust record supplies them.
func (loader piSavedSourceLoader) Load(ctx context.Context, input domain.LoadInput) (domain.PackageEnvelope, error) {
	envelope, err := loader.PackageLoader.Load(ctx, input)
	if err != nil {
		return envelope, err
	}
	// These exact frozen sources have no authored commands. Their projected
	// Skills need an explicit source expectation if the fixture pins change.
	if len(envelope.Commands)+len(envelope.InvalidCommands) != 0 || slices.ContainsFunc(envelope.Diagnostics, func(d domain.Diagnostic) bool { return d.Boundary == domain.BoundaryCommand }) {
		return envelope, fmt.Errorf("Pi saved source fixture includes commands; extend the independent expected Skill inventory before changing source pins")
	}
	names := piSavedResourceNames{skills: slices.Clone(envelope.Inventory.Skills)}
	if envelope.Inventory.MCPEnabled {
		names.mcp = slices.Clone(envelope.Inventory.MCPServers)
	}
	sort.Strings(names.skills)
	sort.Strings(names.mcp)
	key := piSavedSourceKey{envelope.TreeDigest, envelope.ManifestDigest}
	loader.sources.mu.Lock()
	defer loader.sources.mu.Unlock()
	if previous, exists := loader.sources.names[key]; exists &&
		(!slices.Equal(previous.skills, names.skills) || !slices.Equal(previous.mcp, names.mcp)) {
		return envelope, fmt.Errorf("immutable source resource names changed between loads")
	}
	loader.sources.names[key] = names
	return envelope, nil
}

func recordPiSavedSources(app agentpluginscli.App, sources *piSavedSourceResources) agentpluginscli.App {
	app.PackageLoader = piSavedSourceLoader{PackageLoader: app.PackageLoader, sources: sources}
	parent := app.ForScope
	app.ForScope = func(scope domain.InstallScope, root string) (agentpluginscli.App, error) {
		selected, err := parent(scope, root)
		if err != nil {
			return selected, err
		}
		return recordPiSavedSources(selected, sources), nil
	}
	return app
}

func (sources *piSavedSourceResources) requireNames(node domain.Installation, binding domain.ClientBinding) error {
	if sources == nil {
		return fmt.Errorf("independent source resource names are missing")
	}
	sources.mu.Lock()
	expected, exists := sources.names[piSavedSourceKey{node.Source.TreeDigest, node.Package.ManifestDigest}]
	sources.mu.Unlock()
	if !exists {
		return fmt.Errorf("independent source resource names are missing")
	}
	var skills, mcp []string
	for _, object := range binding.NativeObjects {
		switch object.Kind {
		case "pi_project_skill_directory":
			skills = append(skills, object.LogicalName)
		case "pi_project_mcp_server":
			mcp = append(mcp, object.LogicalName)
		}
	}
	sort.Strings(skills)
	sort.Strings(mcp)
	if !slices.Equal(skills, expected.skills) || !slices.Equal(mcp, expected.mcp) {
		return fmt.Errorf("saved ownership differs from exact source resource names")
	}
	return nil
}

// Let the OS normalize precisely the same private 0700/0600 contract. In
// particular Windows reports its supported read-only permission semantics.
func piSavedExpectedModes(t *testing.T) piSavedTrustModes {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "private")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	d, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return piSavedTrustModes{directory: d.Mode(), file: f.Mode()}
}

type piSavedScopeAssertion struct {
	journey                              projectJourney
	modes                                piSavedTrustModes
	sources                              *piSavedSourceResources
	root, other                          string
	beforeB, beforeOther, installedOther map[string]string
}

func capturePiSavedScopes(t *testing.T, j *projectJourney, root string) *piSavedScopeAssertion {
	t.Helper()
	other := j.a
	if root != "" {
		other = ""
	}
	sources := &piSavedSourceResources{names: make(map[piSavedSourceKey]piSavedResourceNames)}
	j.app = recordPiSavedSources(j.app, sources)
	return &piSavedScopeAssertion{journey: *j, root: root, other: other, modes: piSavedExpectedModes(t), sources: sources,
		beforeB:     securityFixtureTree(t, piSignedProjectNativeRoot(*j, j.b)),
		beforeOther: securityFixtureTree(t, piSignedProjectNativeRoot(*j, other))}
}

func (a *piSavedScopeAssertion) installed(t *testing.T, state domain.StateFileV2) {
	t.Helper()
	a.check(t, state, false)
	a.installedOther = securityFixtureTree(t, piSignedProjectNativeRoot(a.journey, a.other))
}

func (a *piSavedScopeAssertion) replayed(t *testing.T, state domain.StateFileV2) {
	t.Helper()
	a.check(t, state, false)
	requirePiSavedTree(t, "locked replay changed the unselected scope or exact trust state", a.installedOther,
		securityFixtureTree(t, piSignedProjectNativeRoot(a.journey, a.other)))
}

func (a *piSavedScopeAssertion) removed(t *testing.T) {
	t.Helper()
	a.check(t, domain.StateFileV2{}, true)
}

func (a *piSavedScopeAssertion) check(t *testing.T, state domain.StateFileV2, removed bool) {
	t.Helper()
	requirePiSavedTree(t, "changed independent Project B", a.beforeB, securityFixtureTree(t, piSignedProjectNativeRoot(a.journey, a.journey.b)))
	otherRoot := piSignedProjectNativeRoot(a.journey, a.other)
	after := securityFixtureTree(t, otherRoot)
	if a.root == "" {
		requirePiSavedTree(t, "changed unselected project", a.beforeOther, after)
		return
	}
	if err := verifyPiSavedTrustFootprint(otherRoot, a.root, a.beforeOther, after, state, removed, a.modes, a.sources); err != nil {
		t.Fatalf("Pi Project trust footprint: %v; changed paths: %s", err, piSavedTreeChanges(a.beforeOther, after))
	}
}

func requirePiSavedTree(t *testing.T, reason string, before, after map[string]string) {
	t.Helper()
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("%s: %s", reason, piSavedTreeChanges(before, after))
	}
}

// Diagnostics are bounded paths, modes and hashes, never file contents.
func piSavedTreeChanges(before, after map[string]string) string {
	keys := make(map[string]bool, len(before)+len(after))
	for k := range before {
		keys[k] = true
	}
	for k := range after {
		keys[k] = true
	}
	changed := make([]string, 0)
	for k := range keys {
		if before[k] != after[k] {
			changed = append(changed, k)
		}
	}
	sort.Strings(changed)
	out := make([]string, 0, 13)
	for i, k := range changed {
		if i == 12 {
			out = append(out, fmt.Sprintf("... %d more", len(changed)-12))
			break
		}
		out = append(out, fmt.Sprintf("%q [%s -> %s]", k, before[k], after[k]))
	}
	return strings.Join(out, "; ")
}

func verifyPiSavedTrustFootprint(user, project string, before, after map[string]string, state domain.StateFileV2, removed bool, modes piSavedTrustModes, sources *piSavedSourceResources) error {
	dir := filepath.FromSlash(piSavedTrustDirectory)
	allowed := []string{dir, filepath.Join(dir, "index.ts.agentplugins.lock"), filepath.Join(dir, "projects.json.agentplugins.lock")}
	if !removed {
		allowed = append(allowed, filepath.Join(dir, "index.ts"), filepath.Join(dir, "projects.json"))
	}
	filtered := make(map[string]string, len(after))
	for k, v := range after {
		filtered[k] = v
	}
	for _, rel := range allowed {
		if _, exists := before[rel]; exists {
			return fmt.Errorf("test fixture already owns trust footprint %q", rel)
		}
		info, err := os.Lstat(filepath.Join(user, rel))
		if err != nil {
			return fmt.Errorf("required trust footprint %q: %w", rel, err)
		}
		if rel == dir {
			if info.Mode() != modes.directory {
				return fmt.Errorf("trust directory mode = %s, want %s", info.Mode(), modes.directory)
			}
		} else {
			if info.Mode() != modes.file {
				return fmt.Errorf("trust file %q mode = %s, want %s", rel, info.Mode(), modes.file)
			}
			limit := int64(1 << 20)
			if strings.HasSuffix(rel, ".agentplugins.lock") {
				limit = 0
			}
			if _, err := piSavedReadRegular(filepath.Join(user, rel), limit); err != nil {
				return err
			}
		}
		delete(filtered, rel)
	}
	if !reflect.DeepEqual(before, filtered) {
		return fmt.Errorf("changed unrelated User entries: %s", piSavedTreeChanges(before, filtered))
	}
	if removed {
		return nil
	} // Any retained hook/record is outside the exact residual allowlist.
	hook, err := piSavedReadRegular(filepath.Join(user, dir, "index.ts"), 16<<10)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(hook)
	if hex.EncodeToString(digest[:]) != piSavedTrustHookSHA256 {
		return fmt.Errorf("trust hook differs from pinned current source")
	}
	want, err := piSavedExpectedTrust(project, state, sources)
	if err != nil {
		return err
	}
	body, err := piSavedReadRegular(filepath.Join(user, dir, "projects.json"), 1<<20)
	if err != nil {
		return err
	}
	if !bytes.Equal(body, want) {
		return fmt.Errorf("trust record differs from exact selected-project owners and live resource digests")
	}
	return nil
}

func piSavedExpectedTrust(project string, state domain.StateFileV2, sources *piSavedSourceResources) ([]byte, error) {
	native := filepath.Join(project, ".pi")
	owners := make(map[string]piSavedTrustOwner, len(state.Installations))
	if len(state.Installations) == 0 {
		return nil, fmt.Errorf("no saved installations for project trust")
	}
	var servers map[string]any
	for _, node := range state.Installations {
		if node.InstallationID == "" || len(node.Clients) != 1 {
			return nil, fmt.Errorf("trust owner lacks one exact saved binding")
		}
		for key, binding := range node.Clients {
			artifact := binding.PhysicalArtifact
			if pathpolicy.ValidateLeafID(artifact) != nil || key != binding.ClientBindingID || key == "" || binding.ClientID != "pi" || binding.Scope != "project" || binding.NativeProfileRoot != native || binding.TargetLocator != filepath.Join(native, "extensions", artifact) || binding.Materialization != domain.MaterializationMaterialized {
				return nil, fmt.Errorf("trust owner differs from selected project and saved artifact")
			}
			if _, duplicate := owners[artifact]; duplicate {
				return nil, fmt.Errorf("duplicate trust artifact")
			}
			if err := sources.requireNames(node, binding); err != nil {
				return nil, err
			}
			owner := piSavedTrustOwner{Extensions: map[string]string{}, Skills: map[string]string{}, MCPServers: map[string]string{}}
			digest, err := piSavedTrustTreeDigest(binding.TargetLocator)
			if err != nil {
				return nil, err
			}
			owner.Extensions[artifact] = digest
			packages := 0
			for _, object := range binding.NativeObjects {
				switch object.Kind {
				case "managed_package_directory":
					if object.ObjectID != "package:pi:"+artifact || object.Path != binding.TargetLocator || object.LogicalName != node.DeclaredName || object.ProtectionClass != "managed" || object.UserModified {
						return nil, fmt.Errorf("managed package receipt differs from exact Pi owner")
					}
					actual, digestErr := (packagesnapshot.Builder{}).Digest(context.Background(), object.Path)
					if digestErr != nil {
						return nil, digestErr
					}
					if actual != object.ManagedDigest {
						return nil, fmt.Errorf("managed package receipt differs from live bytes")
					}
					packages++
				case "pi_project_skill_directory":
					if pathpolicy.ValidatePortablePathSegment(object.LogicalName) != nil || object.Path != filepath.Join(native, "skills", object.LogicalName) {
						return nil, fmt.Errorf("trust Skill differs from selected project")
					}
					if _, dup := owner.Skills[object.LogicalName]; dup {
						return nil, fmt.Errorf("duplicate trust Skill")
					}
					owner.Skills[object.LogicalName], err = piSavedTrustTreeDigest(object.Path)
					if err != nil {
						return nil, err
					}
				case "pi_project_mcp_server":
					if object.LogicalName == "" || object.Path != filepath.Join(native, "mcp.json") {
						return nil, fmt.Errorf("trust MCP differs from selected project")
					}
					if _, dup := owner.MCPServers[object.LogicalName]; dup {
						return nil, fmt.Errorf("duplicate trust MCP")
					}
					if servers == nil {
						body, readErr := piSavedReadRegular(object.Path, 4<<20)
						if readErr != nil {
							return nil, readErr
						}
						if _, decodeErr := shared.DecodeStrictJSONObject(body); decodeErr != nil {
							return nil, decodeErr
						}
						// Pi hashes ordinary parsed JSON numbers as IEEE-754 values.
						var document struct {
							MCPServers map[string]any `json:"mcpServers"`
						}
						if decodeErr := json.Unmarshal(body, &document); decodeErr != nil {
							return nil, decodeErr
						}
						servers = document.MCPServers
						if servers == nil {
							return nil, fmt.Errorf("native MCP servers absent")
						}
					}
					value, ok := servers[object.LogicalName]
					if !ok {
						return nil, fmt.Errorf("owned native MCP server absent")
					}
					var framed bytes.Buffer
					if err = piSavedTrustFrame(&framed, value); err != nil {
						return nil, err
					}
					sum := sha256.Sum256(framed.Bytes())
					owner.MCPServers[object.LogicalName] = "sha256:" + hex.EncodeToString(sum[:])
				default:
					return nil, fmt.Errorf("unexpected scoped native object kind %q", object.Kind)
				}
			}
			if packages != 1 {
				return nil, fmt.Errorf("managed package receipt missing or duplicated")
			}
			owners[artifact] = owner
		}
	}
	body, err := json.MarshalIndent(piSavedTrustDocument{SchemaVersion: 1, Projects: map[string]map[string]piSavedTrustOwner{project: owners}}, "", "  ")
	return append(body, '\n'), err
}

// Independent test oracle for the documented Pi trust framing. It reads actual
// installed resources; saved counts or matching name sets cannot substitute.
func piSavedTrustTreeDigest(root string) (string, error) {
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("owned trust resource is not a real directory")
	}
	sum := sha256.New()
	entries, total := 0, int64(0)
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == root {
			return nil
		}
		entries++
		if entries > 16384 {
			return fmt.Errorf("trust resource entry budget exceeded")
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.IsDir() {
			_, err = sum.Write([]byte("d\x00" + rel + "\x00"))
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("trust resource contains a link or special entry")
		}
		body, err := piSavedReadRegular(path, (64<<20)-total)
		if err != nil {
			return err
		}
		total += int64(len(body))
		digest := sha256.Sum256(body)
		_, err = sum.Write([]byte("f\x00" + rel + "\x00" + hex.EncodeToString(digest[:]) + "\x00"))
		return err
	})
	return "sha256:" + hex.EncodeToString(sum.Sum(nil)), err
}

func piSavedTrustFrame(out *bytes.Buffer, value any) error {
	switch v := value.(type) {
	case nil:
		out.WriteByte('n')
	case bool:
		if v {
			out.WriteByte('t')
		} else {
			out.WriteByte('f')
		}
	case float64:
		var bits [8]byte
		binary.BigEndian.PutUint64(bits[:], math.Float64bits(v))
		out.WriteString("d" + hex.EncodeToString(bits[:]))
	case string:
		out.WriteString("s" + strconv.Itoa(len(v)) + ":" + v)
	case []any:
		out.WriteString("a" + strconv.Itoa(len(v)) + ":")
		for _, item := range v {
			if err := piSavedTrustFrame(out, item); err != nil {
				return err
			}
		}
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out.WriteString("o" + strconv.Itoa(len(keys)) + ":")
		for _, k := range keys {
			if err := piSavedTrustFrame(out, k); err != nil {
				return err
			}
			if err := piSavedTrustFrame(out, v[k]); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported native JSON type %T", value)
	}
	return nil
}

// Match the Pi owner's read contract: one real, single-link file, the same
// lstat/open identity and a bounded read of exactly the captured size.
func piSavedReadRegular(path string, limit int64) ([]byte, error) {
	before, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("trust input is not a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || !os.SameFile(before, info) || !piSavedSingleLink(file, info) {
		return nil, fmt.Errorf("trust input is not an unchanged single-link regular file")
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("trust input exceeds byte budget")
	}
	body, err := io.ReadAll(io.LimitReader(file, info.Size()+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) != info.Size() {
		return nil, fmt.Errorf("trust input size changed while reading")
	}
	after, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, after) || info.Size() != after.Size() || info.Mode() != after.Mode() {
		return nil, fmt.Errorf("trust input identity changed while reading")
	}
	return body, nil
}
