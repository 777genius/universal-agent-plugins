package sourceacquisition

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/packagedigest"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/sourcespec"
)

type partialNativeRunner struct {
	nativeFetches   atomic.Int32
	filteredFetches atomic.Int32
	nativeReads     atomic.Int32
	checkoutSeen    atomic.Bool
	checkoutNative  atomic.Bool
}

func (r *partialNativeRunner) Run(ctx context.Context, command Command) ([]byte, error) {
	args := command.Args
	if len(args) > 2 && args[0] == "-C" {
		args = args[2:]
	}
	if len(args) > 0 {
		switch args[0] {
		case "fetch":
			if command.NativeCredentials {
				r.nativeFetches.Add(1)
			}
			if slices.Contains(args, "--filter=blob:none") {
				r.filteredFetches.Add(1)
			}
		case "cat-file":
			if command.NativeCredentials {
				r.nativeReads.Add(1)
			}
		case "checkout":
			r.checkoutSeen.Store(true)
			r.checkoutNative.Store(command.NativeCredentials)
		}
	}
	return (OSRunner{}).Run(ctx, command)
}

func partialNativeFixture(t *testing.T, filter bool) (string, string, string, string) {
	t.Helper()
	root, work, _ := nativeFixtureRepository(t)
	for name, body := range map[string]string{
		"skills/demo/resource.txt": "complete selected resource\n",
		"unrelated/large.bin":      strings.Repeat("unrelated resource bytes\n", 4096),
	} {
		p := filepath.Join(work, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	nativeFixtureGit(t, work, "add", ".")
	nativeFixtureGit(t, work, "-c", "user.name=Source Fixture", "-c", "user.email=fixture@example.invalid", "commit", "--quiet", "-m", "partial fixture")
	commit := nativeFixtureGit(t, work, "rev-parse", "HEAD")
	blob := nativeFixtureGit(t, work, "rev-parse", "HEAD:unrelated/large.bin")
	selected := nativeFixtureGit(t, work, "rev-parse", "HEAD:skills/demo/resource.txt")
	bare := filepath.Join(root, "repo.git")
	nativeFixtureGit(t, bare, "fetch", "--quiet", work, "HEAD")
	nativeFixtureGit(t, bare, "update-ref", "refs/heads/main", commit)
	nativeFixtureGit(t, bare, "config", "uploadpack.allowFilter", map[bool]string{true: "true", false: "false"}[filter])
	return root, commit, blob, selected
}

func TestNativePartialObjectsPreserveAuthenticationAndIsolatedCheckout(t *testing.T) {
	for _, test := range []struct {
		name            string
		private, filter bool
	}{{"public-filtered", false, true}, {"private-filtered", true, true}, {"private-server-without-filter", true, false}} {
		t.Run(test.name, func(t *testing.T) {
			root, commit, unrelated, selected := partialNativeFixture(t, test.filter)
			server := nativeHTTPSFixture(t, root, test.private)
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", home)
			configureNativeFixtureCredentials(t, home, server.URL, test.private)
			source := sourcespec.Git{URL: server.URL + "/repo.git", Path: "skills/demo"}
			runner := &partialNativeRunner{}
			acquirer := Acquirer{TempRoot: t.TempDir(), Runner: runner}
			tree, err := acquirer.OpenGitTree(t.Context(), source, commit)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := tree.Close(); err != nil {
					t.Error(err)
				}
			}()
			localObjects := nativeFixtureGit(t, tree.root, "cat-file", "--batch-all-objects", "--batch-check=%(objectname)")
			if test.filter && (strings.Contains(localObjects, unrelated) || strings.Contains(localObjects, selected)) {
				t.Fatal("filtered discovery downloaded unrelated or selected blob before its read")
			}
			size, err := tree.BlobSize(t.Context(), selected)
			if err != nil || size != int64(len("complete selected resource\n")) {
				t.Fatalf("authenticated promised metadata: size=%d err=%v", size, err)
			}
			body, err := tree.Blob(t.Context(), selected, 1024)
			if err != nil || string(body) != "complete selected resource\n" {
				t.Fatalf("authenticated promised body: %q %v", body, err)
			}
			localObjects = nativeFixtureGit(t, tree.root, "cat-file", "--batch-all-objects", "--batch-check=%(objectname)")
			if test.filter && strings.Contains(localObjects, unrelated) {
				t.Fatal("reading a selected object hydrated an unrelated subtree")
			}
			snapshot, err := acquirer.AcquireGitSkill(t.Context(), source, commit, "")
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = packagedigest.Remove(snapshot) }()
			body, err = os.ReadFile(filepath.Join(snapshot.Root, "resource.txt"))
			if err != nil || string(body) != "complete selected resource\n" || snapshot.TreeDigest == "" || snapshot.Source.ResolvedRevision != commit {
				t.Fatalf("incomplete or wrong immutable snapshot: %q %v %+v", body, err, snapshot.Source)
			}
			if runner.filteredFetches.Load() < 2 || runner.nativeReads.Load() == 0 || !runner.checkoutSeen.Load() || runner.checkoutNative.Load() {
				t.Fatal("partial native reads or isolated checkout boundary lost")
			}
			for _, marker := range []string{"filter-ran", "hook-ran"} {
				if _, err := os.Stat(filepath.Join(home, marker)); !os.IsNotExist(err) {
					t.Fatalf("source checkout executed user %s", marker)
				}
			}
		})
	}
}

func TestGitFailurePreservesOnlySafeContextSentinel(t *testing.T) {
	for _, sentinel := range []error{context.Canceled, context.DeadlineExceeded} {
		provider := errors.Join(sentinel, errors.New("private provider detail never expose"))
		got := gitFailure(provider, "bounded public failure")
		if got.Error() != "bounded public failure" || !errors.Is(got, sentinel) || errors.Is(got, provider) {
			t.Fatalf("safe timeout/cancellation identity lost or provider retained: %v", got)
		}
	}
}

func TestNativeRootAcquisitionKeepsCompleteSingleFetch(t *testing.T) {
	root, commit, _, _ := partialNativeFixture(t, true)
	server := nativeHTTPSFixture(t, root, true)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	configureNativeFixtureCredentials(t, home, server.URL, true)
	runner := &partialNativeRunner{}
	acquirer := Acquirer{TempRoot: t.TempDir(), Runner: runner}
	snapshot, err := acquirer.AcquireGit(t.Context(), sourcespec.Git{URL: server.URL + "/repo.git"}, commit, "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = packagedigest.Remove(snapshot) }()
	for name, wanted := range map[string]string{
		"skills/demo/resource.txt": "complete selected resource\n",
		"unrelated/large.bin":      strings.Repeat("unrelated resource bytes\n", 4096),
	} {
		body, err := os.ReadFile(filepath.Join(snapshot.Root, filepath.FromSlash(name)))
		if err != nil || string(body) != wanted {
			t.Fatalf("root package omitted %s: %v", name, err)
		}
	}
	if runner.nativeFetches.Load() != 1 || runner.filteredFetches.Load() != 0 || runner.nativeReads.Load() != 0 || !runner.checkoutSeen.Load() || runner.checkoutNative.Load() {
		t.Fatal("root package lost complete single authenticated fetch and isolated checkout")
	}
	for _, marker := range []string{"filter-ran", "hook-ran"} {
		if _, err := os.Stat(filepath.Join(home, marker)); !os.IsNotExist(err) {
			t.Fatalf("root checkout executed user %s", marker)
		}
	}
}
