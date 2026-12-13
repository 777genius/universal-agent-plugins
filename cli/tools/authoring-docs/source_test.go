package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func fixtureGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	// Detached maintenance must not race cleanup of the disposable Git fixture.
	c := exec.CommandContext(t.Context(), "git", append([]string{"-c", "maintenance.auto=false", "-c", "gc.auto=0", "-C", dir}, args...)...)
	c.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=iliya", "GIT_AUTHOR_EMAIL=iliyazelenkog@gmail.com", "GIT_COMMITTER_NAME=iliya", "GIT_COMMITTER_EMAIL=iliyazelenkog@gmail.com")
	b, e := c.CombinedOutput()
	if e != nil {
		t.Fatalf("git %v: %v: %s", args, e, b)
	}
	return strings.TrimSpace(string(b))
}
func checkoutSHA(t *testing.T, dir string) string {
	t.Helper()
	return fixtureGit(t, dir, "rev-parse", "HEAD")
}
func writeFixture(t *testing.T, dir, name string, body []byte) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
}
func commitFixture(t *testing.T, dir string) string {
	t.Helper()
	fixtureGit(t, dir, "add", ".")
	for _, variable := range []string{"GIT_AUTHOR_IDENT", "GIT_COMMITTER_IDENT"} {
		if identity := fixtureGit(t, dir, "var", variable); !strings.HasPrefix(identity, "iliya <iliyazelenkog@gmail.com> ") {
			t.Fatalf("unexpected %s: %s", variable, identity)
		}
	}
	fixtureGit(t, dir, "-c", "commit.gpgsign=false", "commit", "-qm", "test(docs): capture disposable source fixture")
	return checkoutSHA(t, dir)
}

// Mutations use disposable Git metadata only. This minimal source-contract
// fixture is supplemental; DOCS_TEST_CHECKOUT makes the disk tests use the full
// clean integrated checkout on which the focused suite is being built.
func committedFixture(t *testing.T) string {
	t.Helper()
	if dir := os.Getenv("DOCS_TEST_CHECKOUT"); dir != "" {
		return dir
	}
	return newSourceFixture(t)
}

// This committed source contains the audited factory bytes after the module
// layout migration. It is a test input, not a new public documentation pin.
const sourceFixtureSHA = "0506dd888029ad69d07dd5263669fb53766dbdf9"

// The domain pins advanced after sourceFixtureSHA. Use their already-pinned
// historical bytes, independently checked below, rather than current S1 source.
const sourceFixtureDomainSHA = "c77c9975eb41d81bcca178b2974ecc6cd1eb1d22"

// The registry pin includes the later audited Grok/Kimi integration. Its exact
// historical blob must still match the unchanged production fingerprint.
const sourceFixtureRegistrySHA = "66710680c22cc0cf7cc926e1438bb9d647eff1a2"

func newSourceFixture(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	paths := []string{"docs/PHASE6_CLI_EXPORTER_PREPARATION.md"}
	pinned := make(map[string]string, len(factoryPins))
	for _, pin := range factoryPins {
		paths = append(paths, pin.Path)
		pinned[pin.Path] = pin.SHA256
	}
	for _, name := range adapterFiles {
		paths = append(paths, "cli/tools/authoring-docs/"+name)
	}
	for _, path := range paths {
		b, e := os.ReadFile(filepath.Join(root, path))
		if want, ok := pinned[path]; ok && (e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != want) {
			// Current factory implementations may evolve; the rejection tests
			// must begin with the unchanged audited source contract.
			sha := sourceFixtureSHA
			if strings.HasPrefix(path, "install/integrationctl/agentplugins/domain/") {
				sha = sourceFixtureDomainSHA
			}
			if path == "install/integrationctl/agentplugins/domain/clients.go" {
				sha = sourceFixtureRegistrySHA
			}
			cmd := exec.CommandContext(t.Context(), "git", "-C", root, "show", sha+":"+path)
			b, e = cmd.Output()
			if e != nil {
				t.Fatalf("audited fixture input %s unavailable; fetch %s: %v", path, sha, e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(b)) != want {
				t.Fatalf("audited fixture fingerprint differs: %s", path)
			}
		}
		if e != nil {
			t.Fatal(e)
		}
		writeFixture(t, dir, path, b)
	}
	fixtureGit(t, dir, "init", "-q")
	commitFixture(t, dir)
	return dir
}
func rejectedBeforeOutput(t *testing.T, dir, sha, want string, load func() ([]*cobra.Command, error)) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "output")
	err := exportTrees(dir, sha, out, load)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want %q, got %v", want, err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("rejected export created output")
	}
}
func TestCommittedSourceAndDocsOnlyCommit(t *testing.T) {
	dir := newSourceFixture(t)
	first := checkoutSHA(t, dir)
	a := filepath.Join(t.TempDir(), "a")
	if err := exportTrees(dir, first, a, auditedAncestorFixtureTrees); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, dir, "docs/later.md", []byte("docs only\n"))
	second := commitFixture(t, dir)
	b := filepath.Join(t.TempDir(), "b")
	if err := exportTrees(dir, second, b, auditedAncestorFixtureTrees); err != nil {
		t.Fatal(err)
	}
	for _, base := range []struct{ path, sha string }{{a, first}, {b, second}} {
		body, err := os.ReadFile(filepath.Join(base.path, namespace, "manifest.json"))
		if err != nil {
			t.Fatal(err)
		}
		var m manifest
		if err := json.Unmarshal(body, &m); err != nil {
			t.Fatal(err)
		}
		if m.SourceSHA != base.sha || m.FactoryBaseline != factoryBaselineSHA || m.Released || m.Status != "prepared-not-release" {
			t.Fatal("provenance/status")
		}
		count := 0
		for _, s := range m.Surfaces {
			for _, e := range s.Commands {
				count++
				if _, err := os.Stat(filepath.Join(base.path, e.FileName)); err != nil {
					t.Fatal(err)
				}
			}
		}
		if count != 40 {
			t.Fatal(count)
		}
	}
	err := filepath.WalkDir(a, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(a, path)
		x, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		y, err := os.ReadFile(filepath.Join(b, rel))
		if err != nil {
			return err
		}
		if !bytes.Equal(bytes.ReplaceAll(x, []byte(first), []byte("SHA")), bytes.ReplaceAll(y, []byte(second), []byte("SHA"))) {
			t.Fatalf("non-provenance difference: %s", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
func TestSourceDriftRejections(t *testing.T) {
	cases := []struct {
		name, path, body, want string
		remove, stage, commit  bool
	}{
		{name: "unstaged", path: "docs/PHASE6_CLI_EXPORTER_PREPARATION.md", body: "dirty", want: "tracked checkout"},
		{name: "staged", path: "docs/PHASE6_CLI_EXPORTER_PREPARATION.md", body: "dirty", want: "tracked checkout", stage: true},
		{name: "factory-root", path: "cli/internal/agentpluginscli/root.go", body: "package agentpluginscli\n", want: "source input mismatch", commit: true},
		{name: "factory-flags", path: "cli/internal/authoringcli/flags.go", body: "package authoringcli\n", want: "source input mismatch", commit: true},
		{name: "target-helper", path: "cli/internal/agentpluginscli/target_batch.go", body: "package agentpluginscli\n", want: "source input mismatch", commit: true},
		{name: "client-registry", path: "install/integrationctl/agentplugins/domain/clients.go", body: "package domain\n", want: "source input mismatch", commit: true},
		{name: "workspace-replace", path: "go.work", body: "go 1.25.0\nuse ./cli\nreplace github.com/spf13/pflag => ./override\n", want: "source input mismatch", commit: true},
		{name: "workspace-module-dependency", path: "install/integrationctl/go.mod", body: "module github.com/777genius/plugin-kit-ai/install/integrationctl\ngo 1.25.0\nrequire github.com/spf13/pflag v1.0.8\n", want: "source input mismatch", commit: true},
		{name: "missing-factory", path: "cli/internal/agentpluginscli/target_batch.go", remove: true, want: "source input unavailable", commit: true},
		{name: "new-committed-go", path: "cli/internal/authoringcli/new.go", body: "package authoringcli\nfunc init() {}\n", want: "unexpected Go input", commit: true},
		{name: "untracked-go", path: "cli/internal/authoringcli/new.go", body: "package authoringcli\n", want: "unexpected Go input"},
		{name: "ignored-go", path: "cli/internal/authoringcli/ignored.go", body: "package authoringcli\n", want: "unexpected Go input"},
		{name: "adapter-go", path: "cli/tools/authoring-docs/new.go", body: "package main\n", want: "unexpected Go input"},
		{name: "ignored-adapter-go", path: "cli/tools/authoring-docs/ignored.go", body: "package main\n", want: "unexpected Go input"},
		{name: "missing-adapter", path: "cli/tools/authoring-docs/main.go", remove: true, want: "adapter input unavailable", commit: true},
		{name: "nested-workspace", path: "cli/go.work", body: "go 1.25.0\nuse .\n", want: "unexpected dependency control"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := newSourceFixture(t)
			if strings.Contains(c.name, "ignored") {
				writeFixture(t, dir, ".git/info/exclude", []byte("ignored.go\n"))
			}
			if c.remove {
				if err := os.Remove(filepath.Join(dir, c.path)); err != nil {
					t.Fatal(err)
				}
			} else {
				writeFixture(t, dir, c.path, []byte(c.body))
			}
			if c.stage {
				fixtureGit(t, dir, "add", c.path)
			}
			if c.commit {
				commitFixture(t, dir)
			}
			rejectedBeforeOutput(t, dir, checkoutSHA(t, dir), c.want, trees)
		})
	}
	t.Run("unrelated-untracked", func(t *testing.T) {
		dir := newSourceFixture(t)
		writeFixture(t, dir, "unrelated/new.go", []byte("unrelated"))
		if _, err := validateSource(dir, checkoutSHA(t, dir)); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("empty-checkout", func(t *testing.T) { rejectedBeforeOutput(t, "", factoryBaselineSHA, "--checkout is required", trees) })
}
func TestLoadedProjectionMismatch(t *testing.T) {
	dir := newSourceFixture(t)
	for _, fact := range []string{"help", "flag", "markdown"} {
		t.Run(fact, func(t *testing.T) {
			rejectedBeforeOutput(t, dir, checkoutSHA(t, dir), "loaded documentation projection mismatch", func() ([]*cobra.Command, error) {
				roots, err := auditedAncestorFixtureTrees()
				if err != nil {
					return nil, err
				}
				switch fact {
				case "help":
					roots[0].Short += " changed"
				case "flag":
					roots[1].Parent().PersistentFlags().Lookup("target").Usage += " changed"
				case "markdown":
					roots[0].Run = func(*cobra.Command, []string) { t.Fatal("executed") }
				}
				return roots, nil
			})
		})
	}
}

// Preparation is explicit and separate from the ordinary offline assertions.
// Reuse the real historical fixture so its complete graph, not a handwritten
// list of old module versions, is populated through Go's checksum verification.
func TestPrepareOfflineFixtureCache(t *testing.T) {
	if os.Getenv("AUTHORING_DOCS_PREPARE_FIXTURE_CACHE") != "1" {
		t.Skip("explicit preparation only: make prepare-authoring-fixture-cache")
	}
	if flag.Lookup("test.run").Value.String() != "^TestPrepareOfflineFixtureCache$" {
		t.Fatal("fixture cache preparation requires the exact preparation test selection")
	}
	warm := newSourceFixture(t)
	alignOfflineFixtureDependencies(t, warm)
	fixtureCacheGo(t, warm, "https://proxy.golang.org", "sum.golang.org", "mod", "download", "-json", "all")

	// Go may legitimately complete go.work.sum during this preparation-only
	// query. The drift assertions construct their own fresh canonical fixtures
	// and retain their original offline query and unchanged-control checks.
	fixtureCacheGo(t, warm, "off", "off", "list", "-m", "-json", "all")
}

func fixtureCacheGo(t *testing.T, dir, proxy, sumdb string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", args...)
	cmd.Dir = filepath.Join(dir, "cli")
	flags := ""
	if proxy == "off" {
		flags = "-mod=readonly"
	}
	cmd.Env = append(os.Environ(), "GOWORK="+filepath.Join(dir, "go.work"),
		"GOFLAGS="+flags, "GOENV=off", "GOTOOLCHAIN=local",
		"GOPROXY="+proxy, "GOSUMDB="+sumdb, "GONOSUMDB=", "GOPRIVATE=",
		"GONOPROXY=", "GOINSECURE=", "GOMAXPROCS=2")
	body, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fixture dependency graph %v: %v: %s", args, err, body)
	}
	t.Logf("fixture graph %v completed through proxy %s", args, proxy)
}

// Exercise Go's effective selection, not just arbitrary changed control bytes.
// Only module metadata is queried; no product compilation or dependency fetch.
func TestEffectiveDependencyDrift(t *testing.T) {
	for _, control := range []string{"go.work", "install/integrationctl/go.mod"} {
		t.Run(control, func(t *testing.T) {
			dir := newSourceFixture(t)
			alignOfflineFixtureDependencies(t, dir)
			replacement := filepath.Join(filepath.Dir(control), "docs-pflag-replacement")
			writeFixture(t, dir, filepath.ToSlash(filepath.Join(replacement, "go.mod")), []byte("module github.com/spf13/pflag\n\ngo 1.22\n"))
			path := filepath.Join(dir, control)
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			body = append(body, []byte("\nreplace github.com/spf13/pflag => ./docs-pflag-replacement\n")...)
			writeFixture(t, dir, control, body)
			sha := commitFixture(t, dir)
			cmd := exec.CommandContext(t.Context(), "go", "list", "-m", "-json", "github.com/spf13/pflag")
			cmd.Dir = filepath.Join(dir, "cli")
			cmd.Env = append(os.Environ(), "GOWORK="+filepath.Join(dir, "go.work"), "GOFLAGS=-mod=readonly", "GOENV=off", "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off", "GOMAXPROCS=2")
			selected, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("effective dependency query: %v: %s", err, selected)
			}
			var module struct{ Replace *struct{ Dir string } }
			if err := json.Unmarshal(selected, &module); err != nil {
				t.Fatal(err)
			}
			if module.Replace == nil || module.Replace.Dir != filepath.Join(dir, replacement) {
				t.Fatalf("replacement did not become effective: %s", selected)
			}
			if dirty := fixtureGit(t, dir, "status", "--porcelain"); dirty != "" {
				t.Fatalf("offline module query changed checkout: %s", dirty)
			}
			rejectedBeforeOutput(t, dir, sha, "source input mismatch", trees)
		})
	}
}

func alignOfflineFixtureDependencies(t *testing.T, dir string) {
	t.Helper()
	// Align historical test metadata with the dependencies warmed by current CI.
	// Production source fingerprints and the offline query remain unchanged.
	for _, module := range []string{
		"go.mod", "cli/go.mod", "cli/go.sum", "go.work.sum",
		"install/integrationctl/go.mod", "install/integrationctl/go.sum",
		"install/integrationctl/agentplugins/go.mod", "install/integrationctl/agentplugins/go.sum",
	} {
		path := filepath.Join(dir, module)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		updated := bytes.ReplaceAll(data,
			[]byte("github.com/pelletier/go-toml/v2 v2.3.0 h1:k59bC/lIZREW0/iVaQR8nDHxVq8OVlIzYCOJf421CaM="),
			[]byte("github.com/pelletier/go-toml/v2 v2.4.3 h1:GTRvJQutkOSftxIFD5xw9aepkYNuPWmVJpffdDPYVpY="))
		updated = bytes.ReplaceAll(updated,
			[]byte("github.com/pelletier/go-toml/v2 v2.3.0/go.mod"),
			[]byte("github.com/pelletier/go-toml/v2 v2.4.3/go.mod"))
		updated = bytes.ReplaceAll(updated,
			[]byte("github.com/pelletier/go-toml/v2 v2.3.0"),
			[]byte("github.com/pelletier/go-toml/v2 v2.4.3"))
		updated = bytes.ReplaceAll(updated,
			[]byte("golang.org/x/text v0.40.0 h1:Ub2Z6/xjgF1WrYQz2nuITOEegKFtiIy+rieRJ5lHZKs="),
			[]byte("golang.org/x/text v0.41.0 h1:vz/seA0lnX87Othu2f/0L24RcgrXD9/YFTSuGjj3rH8="))
		updated = bytes.ReplaceAll(updated,
			[]byte("golang.org/x/text v0.40.0/go.mod h1:hpnzDAfGV753zIKo+wk3u1bVKCGPbrnF7+7LBF/UHVY="),
			[]byte("golang.org/x/text v0.41.0/go.mod h1:jvf1O8ajNzZqhSrQBPbutR/EB83Cc0CFrezNQIwbb5M="))
		updated = bytes.ReplaceAll(updated,
			[]byte("golang.org/x/text v0.40.0"),
			[]byte("golang.org/x/text v0.41.0"))
		writeFixture(t, dir, module, updated)
	}
}
