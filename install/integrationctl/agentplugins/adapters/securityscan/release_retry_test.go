package securityscan

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func pinRetryTestRelease(t *testing.T, archive []byte) {
	t.Helper()
	key := "test/test"
	original, exists := releaseAssets[key]
	digest := sha256.Sum256(archive)
	releaseAssets[key] = releaseAsset{Name: "lintai.tar.gz", Digest: hex.EncodeToString(digest[:])}
	t.Cleanup(func() {
		if exists {
			releaseAssets[key] = original
		} else {
			delete(releaseAssets, key)
		}
	})
}

func TestReleaseScannerRetriesTransientGatewayFailuresAndCachesVerifiedBytes(t *testing.T) {
	archive := tarArchive(t, "release/lintai", []byte("pinned-scanner"))
	pinRetryTestRelease(t, archive)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) < 3 {
			w.WriteHeader(http.StatusGatewayTimeout)
			return
		}
		_, _ = w.Write(archive)
	}))
	defer server.Close()

	scanner := ReleaseScanner{
		Root: t.TempDir(), HTTPClient: server.Client(), Origin: server.URL + "/",
		GOOS: "test", GOARCH: "test",
	}
	got, err := scanner.resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(got)
	if err != nil || string(body) != "pinned-scanner" {
		t.Fatalf("scanner bytes: got=%q err=%v", body, err)
	}
	if requests.Load() != 3 {
		t.Fatalf("expected two gateway refusals followed by one exact asset, requests=%d", requests.Load())
	}
	reused, err := scanner.resolve(context.Background())
	if err != nil || reused != got || requests.Load() != 3 {
		t.Fatalf("verified cache must be reused unchanged: path=%q err=%v requests=%d", reused, err, requests.Load())
	}
}

func TestReleaseScannerExhausts504WithoutInstallingOrBypassingScanner(t *testing.T) {
	archive := tarArchive(t, "lintai", []byte("pinned-scanner"))
	pinRetryTestRelease(t, archive)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusGatewayTimeout)
	}))
	defer server.Close()

	root := t.TempDir()
	_, err := (ReleaseScanner{
		Root: root, HTTPClient: server.Client(), Origin: server.URL + "/",
		GOOS: "test", GOARCH: "test",
	}).resolve(context.Background())
	if err == nil || !strings.Contains(err.Error(), "HTTP 504") || requests.Load() != 3 {
		t.Fatalf("persistent upstream gateway failure must fail closed: err=%v requests=%d", err, requests.Load())
	}
	if _, statErr := os.Lstat(filepath.Join(root, "0.1.3", "test-test", "lintai")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("failed download installed scanner executable: %v", statErr)
	}
}

func TestReleaseScannerDoesNotRetry403OrBadChecksum(t *testing.T) {
	archive := tarArchive(t, "lintai", []byte("pinned-scanner"))
	pinRetryTestRelease(t, archive)
	for _, tc := range []struct {
		name   string
		status int
		body   []byte
		reason string
	}{
		{name: "forbidden", status: http.StatusForbidden, reason: "HTTP 403"},
		{name: "bad checksum", status: http.StatusOK, body: []byte("wrong bytes"), reason: "checksum"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				w.WriteHeader(tc.status)
				_, _ = w.Write(tc.body)
			}))
			defer server.Close()
			root := t.TempDir()
			_, err := (ReleaseScanner{
				Root: root, HTTPClient: server.Client(), Origin: server.URL + "/",
				GOOS: "test", GOARCH: "test",
			}).resolve(context.Background())
			if err == nil || !strings.Contains(err.Error(), tc.reason) || requests.Load() != 1 {
				t.Fatalf("untrusted or invalid asset must not be retried: err=%v requests=%d", err, requests.Load())
			}
		})
	}
}

func TestReleaseScannerCancellationStopsRetryImmediately(t *testing.T) {
	archive := tarArchive(t, "lintai", []byte("pinned-scanner"))
	pinRetryTestRelease(t, archive)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		cancel()
	}))
	defer server.Close()
	_, err := (ReleaseScanner{
		Root: t.TempDir(), HTTPClient: server.Client(), Origin: server.URL + "/",
		GOOS: "test", GOARCH: "test",
	}).resolve(ctx)
	if !errors.Is(err, context.Canceled) || requests.Load() != 1 {
		t.Fatalf("cancellation must stop retry without fallback: err=%v requests=%d", err, requests.Load())
	}
}

type retryTestNetError struct{ temporary bool }

func (e retryTestNetError) Error() string   { return "injected network error" }
func (e retryTestNetError) Timeout() bool   { return false }
func (e retryTestNetError) Temporary() bool { return e.temporary }

type retryTestTransport func(*http.Request) (*http.Response, error)

func (f retryTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestDownloadReleaseArchiveRetriesTemporaryNetError(t *testing.T) {
	const asset = "immutable scanner bytes"
	var requests atomic.Int32
	client := &http.Client{Transport: retryTestTransport(func(req *http.Request) (*http.Response, error) {
		if requests.Add(1) < 3 {
			return nil, retryTestNetError{temporary: true}
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(asset)),
			Header:     make(http.Header),
			Request:    req,
		}, nil
	})}
	got, err := downloadReleaseArchive(context.Background(), client, "https://github.com/immutable/lintai")
	if err != nil || string(got) != asset || requests.Load() != 3 {
		t.Fatalf("temporary network errors must retry to immutable bytes: data=%q err=%v requests=%d", got, err, requests.Load())
	}
}

func TestDownloadReleaseArchiveDoesNotRetryPermanentNetError(t *testing.T) {
	var requests atomic.Int32
	client := &http.Client{Transport: retryTestTransport(func(_ *http.Request) (*http.Response, error) {
		requests.Add(1)
		return nil, retryTestNetError{temporary: false}
	})}
	_, err := downloadReleaseArchive(context.Background(), client, "https://github.com/immutable/lintai")
	if err == nil || requests.Load() != 1 {
		t.Fatalf("permanent network error must fail on first attempt: err=%v requests=%d", err, requests.Load())
	}
}

func TestReleaseScannerReusesReadOnlyCacheWithoutDownloadingOrWriting(t *testing.T) {
	archive := tarArchive(t, "lintai", []byte("pinned-scanner"))
	pinRetryTestRelease(t, archive)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = w.Write(archive)
	}))
	defer server.Close()
	shared := t.TempDir()
	installed := filepath.Join(shared, domain.SecurityScannerVersion, "test-test", "lintai")
	if err := os.MkdirAll(filepath.Dir(installed), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed, []byte("already-installed"), 0o700); err != nil {
		t.Fatal(err)
	}
	private := t.TempDir()
	scanner := ReleaseScanner{Root: private, ReadOnlyRoot: shared, HTTPClient: server.Client(), Origin: server.URL + "/", GOOS: "test", GOARCH: "test"}
	got, err := scanner.resolve(context.Background())
	if err != nil || got != installed {
		t.Fatalf("path=%q err=%v, want the shared scanner %q", got, err, installed)
	}
	if requests.Load() != 0 {
		t.Fatalf("a scanner already in the shared cache must not be downloaded, requests=%d", requests.Load())
	}
	if entries, _ := os.ReadDir(private); len(entries) != 0 {
		t.Fatalf("reusing the shared scanner must not write the private root: %v", entries)
	}
	if body, err := os.ReadFile(installed); err != nil || string(body) != "already-installed" {
		t.Fatalf("the shared scanner must stay untouched: %q %v", body, err)
	}
}

// Only an ordinary file counts as an installed scanner; anything else in the
// shared cache is ignored and the verified download goes to the private root.
func TestReleaseScannerIgnoresNonRegularEntriesInReadOnlyCache(t *testing.T) {
	archive := tarArchive(t, "lintai", []byte("pinned-scanner"))
	pinRetryTestRelease(t, archive)
	for name, place := range map[string]func(t *testing.T, path string){
		"directory": func(t *testing.T, path string) {
			if err := os.MkdirAll(path, 0o700); err != nil {
				t.Fatal(err)
			}
		},
		"symlink": func(t *testing.T, path string) {
			target := filepath.Join(filepath.Dir(path), "elsewhere")
			if err := os.WriteFile(target, []byte("planted"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, path); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				_, _ = w.Write(archive)
			}))
			defer server.Close()
			shared, private := t.TempDir(), t.TempDir()
			slot := filepath.Join(scannerDirectory(shared, "test/test"), "lintai")
			if err := os.MkdirAll(filepath.Dir(slot), 0o700); err != nil {
				t.Fatal(err)
			}
			place(t, slot)
			scanner := ReleaseScanner{Root: private, ReadOnlyRoot: shared, HTTPClient: server.Client(), Origin: server.URL + "/", GOOS: "test", GOARCH: "test"}
			got, err := scanner.resolve(context.Background())
			if err != nil || !strings.HasPrefix(got, private) || requests.Load() != 1 {
				t.Fatalf("path=%q err=%v requests=%d, want one verified download into the private root", got, err, requests.Load())
			}
		})
	}
}

func TestReleaseScannerFallsBackToPrivateRootWhenSharedCacheIsEmpty(t *testing.T) {
	archive := tarArchive(t, "lintai", []byte("pinned-scanner"))
	pinRetryTestRelease(t, archive)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = w.Write(archive)
	}))
	defer server.Close()
	shared, private := t.TempDir(), t.TempDir()
	scanner := ReleaseScanner{Root: private, ReadOnlyRoot: shared, HTTPClient: server.Client(), Origin: server.URL + "/", GOOS: "test", GOARCH: "test"}
	got, err := scanner.resolve(context.Background())
	if err != nil || !strings.HasPrefix(got, private) || requests.Load() != 1 {
		t.Fatalf("path=%q err=%v requests=%d, want one download into the private root", got, err, requests.Load())
	}
	if entries, _ := os.ReadDir(shared); len(entries) != 0 {
		t.Fatalf("the shared cache must never be written: %v", entries)
	}
}

func TestReleaseScannerRefreshesExpiredGitHubSignedRedirect(t *testing.T) {
	archive := tarArchive(t, "release/lintai", []byte("pinned-scanner"))
	pinRetryTestRelease(t, archive)

	var originRequests, assetRequests atomic.Int32
	assetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assetRequests.Add(1)
		if r.URL.Query().Get("token") == "expired" {
			w.WriteHeader(expiredGitHubReleaseRedirect)
			return
		}
		_, _ = w.Write(archive)
	}))
	defer assetServer.Close()

	originServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/lintai.tar.gz" {
			t.Errorf("retry must restart at the original release URL, got %q", r.URL.Path)
		}
		attempt := originRequests.Add(1)
		if attempt == 1 && r.Header.Get("Cache-Control") != "" {
			t.Errorf("initial request unexpectedly bypassed caches: %q", r.Header.Get("Cache-Control"))
		}
		if attempt > 1 && r.Header.Get("Cache-Control") != "no-cache" {
			t.Errorf("retry must revalidate the original release URL, Cache-Control=%q", r.Header.Get("Cache-Control"))
		}
		if attempt == 1 {
			http.Redirect(w, r, assetServer.URL+"/asset?token=expired", http.StatusFound)
			return
		}
		http.Redirect(w, r, assetServer.URL+"/asset?token=fresh", http.StatusFound)
	}))
	defer originServer.Close()

	scanner := ReleaseScanner{
		Root: t.TempDir(), HTTPClient: originServer.Client(), Origin: originServer.URL + "/",
		GOOS: "test", GOARCH: "test",
	}
	got, err := scanner.resolve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(got)
	if err != nil || string(body) != "pinned-scanner" {
		t.Fatalf("verified scanner bytes: got=%q err=%v", body, err)
	}
	if originRequests.Load() != 2 || assetRequests.Load() != 2 {
		t.Fatalf("expired redirect must refresh from original URL exactly once: origin=%d asset=%d",
			originRequests.Load(), assetRequests.Load())
	}
}

func TestReleaseScannerFailsClosedAfterRepeatedExpiredSignedRedirect(t *testing.T) {
	archive := tarArchive(t, "lintai", []byte("pinned-scanner"))
	pinRetryTestRelease(t, archive)

	var originRequests, assetRequests atomic.Int32
	assetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		assetRequests.Add(1)
		w.WriteHeader(expiredGitHubReleaseRedirect)
	}))
	defer assetServer.Close()
	originServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originRequests.Add(1)
		http.Redirect(w, r, assetServer.URL+"/asset?token=expired", http.StatusFound)
	}))
	defer originServer.Close()

	root := t.TempDir()
	_, err := (ReleaseScanner{
		Root: root, HTTPClient: originServer.Client(), Origin: originServer.URL + "/",
		GOOS: "test", GOARCH: "test",
	}).resolve(context.Background())
	if err == nil || !strings.Contains(err.Error(), "HTTP 618") ||
		originRequests.Load() != 3 || assetRequests.Load() != 3 {
		t.Fatalf("repeated expired redirects must fail after three original-URL attempts: err=%v origin=%d asset=%d",
			err, originRequests.Load(), assetRequests.Load())
	}
	if _, statErr := os.Lstat(filepath.Join(root, "0.1.3", "test-test", "lintai")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("expired redirect installed an unverified scanner: %v", statErr)
	}
}
