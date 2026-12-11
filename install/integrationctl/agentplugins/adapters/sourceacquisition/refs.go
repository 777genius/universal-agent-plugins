package sourceacquisition

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type RefResolution struct {
	RequestedRef  string
	ResolvedRef   string
	Commit        string
	DefaultBranch string
}

// ResolveGitHubSelector validates and resolves a direct Git selector using the
// same isolated runner as acquisition. Arguments are never shell-interpolated.
// Exact refs are compared to Git output; short refs require one branch/tag hit.
func (acquirer Acquirer) ResolveGitHubSelector(ctx context.Context, repository, selector string) (RefResolution, error) {
	return acquirer.resolveGitHubSelector(ctx, repository, selector, false)
}

// ResolveGitHubRef always treats ref as a branch/tag name, even for default or SHA-shaped names.
func (acquirer Acquirer) ResolveGitHubRef(ctx context.Context, repository, ref string) (RefResolution, error) {
	return acquirer.resolveGitHubSelector(ctx, repository, ref, true)
}

func (acquirer Acquirer) resolveGitHubSelector(ctx context.Context, repository, selector string, exactRef bool) (RefResolution, error) {
	if !repositoryPattern.MatchString(repository) {
		return RefResolution{}, fmt.Errorf("github repository must be owner/repo")
	}
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return RefResolution{}, fmt.Errorf("git selector is required")
	}
	if !exactRef && fullSHA.MatchString(selector) {
		return RefResolution{RequestedRef: selector, Commit: selector}, nil
	}
	url := "https://github.com/" + repository + ".git"
	if acquirer.URLForRepo != nil {
		url = acquirer.URLForRepo(repository)
	}
	run := func(args ...string) ([]byte, error) {
		return acquirer.runInScratch(ctx, acquirer.TempRoot, args)
	}
	if !exactRef && (selector == "HEAD" || selector == "default") {
		output, err := acquirer.lsRemote(ctx, acquirer.TempRoot, "ls-remote", "--symref", url, "HEAD")
		if err != nil {
			return RefResolution{}, gitReadFailure(err, repository, selector, "resolve repository default branch")
		}
		branch, commit, err := parseDefaultBranch(output)
		if err != nil {
			return RefResolution{}, err
		}
		return RefResolution{RequestedRef: selector, ResolvedRef: branch, Commit: commit, DefaultBranch: branch}, nil
	}
	return acquirer.resolveNamedGitRef(ctx, repository, selector, url, run)
}

type remoteRef struct{ object, name string }

func parseRefs(output []byte) []remoteRef {
	var refs []remoteRef
	for _, line := range strings.Split(string(output), "\n") {
		object, name, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if ok && fullSHA.MatchString(object) && strings.HasPrefix(name, "refs/") {
			refs = append(refs, remoteRef{object: object, name: name})
		}
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].name < refs[j].name })
	return refs
}

func parseDefaultBranch(output []byte) (string, string, error) {
	branch, commit := "", ""
	for _, line := range strings.Split(string(output), "\n") {
		if strings.HasPrefix(line, "ref: ") {
			ref, rest, ok := strings.Cut(strings.TrimSpace(strings.TrimPrefix(line, "ref: ")), "\t")
			if ok && rest == "HEAD" && strings.HasPrefix(ref, "refs/heads/") && len(ref) > len("refs/heads/") {
				branch = ref
			}
		}
		object, name, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if ok && name == "HEAD" && fullSHA.MatchString(object) {
			commit = object
		}
	}
	if branch == "" || commit == "" {
		return "", "", fmt.Errorf("git did not report one default branch and commit")
	}
	return branch, commit, nil
}

// lsRemote runs one stateless ls-remote read with the connect retry.
func (acquirer Acquirer) lsRemote(ctx context.Context, dir string, args ...string) ([]byte, error) {
	return withGitConnectRetry(ctx, func(ctx context.Context) ([]byte, error) {
		return acquirer.runInScratch(ctx, dir, args)
	})
}

// runInScratch runs a stateless git read in dir, or in a throwaway empty
// directory when none is configured. An empty Dir would make git run in the
// caller's working directory, which at project scope is the user's repository:
// its .git/config (for example url.insteadOf) would then rewrite the source URL
// of a read that must be independent of the project.
func (acquirer Acquirer) runInScratch(ctx context.Context, dir string, args []string) ([]byte, error) {
	if dir == "" {
		scratch, err := os.MkdirTemp("", "agentplugins-git-read-*")
		if err != nil {
			return nil, fmt.Errorf("create scratch directory for git read: %w", err)
		}
		defer func() { _ = os.RemoveAll(scratch) }()
		dir = scratch
	}
	return acquirer.runner().Run(ctx, Command{Dir: dir, Args: args, MaxOutputBytes: maxGitHubDiscoveryMetadataBytes})
}

func (acquirer Acquirer) resolveCommit(ctx context.Context, url, repository, object string) (string, error) {
	return withGitConnectRetry(ctx, func(ctx context.Context) (string, error) {
		return acquirer.resolveCommitOnce(ctx, url, repository, object)
	})
}

func (acquirer Acquirer) resolveCommitOnce(ctx context.Context, url, repository, object string) (string, error) {
	if !fullSHA.MatchString(object) {
		return "", fmt.Errorf("git returned an invalid object ID")
	}
	tempRoot, err := os.MkdirTemp(acquirer.TempRoot, "agentplugins-ref-*")
	if err != nil {
		return "", gitAcquisitionFailure(repository, object, "create temporary ref workspace")
	}
	defer func() { _ = os.RemoveAll(tempRoot) }()
	repoRoot := filepath.Join(tempRoot, "repository")
	run := func(args ...string) ([]byte, error) {
		return acquirer.runner().Run(ctx, Command{Dir: tempRoot, Args: args, MaxOutputBytes: maxGitHubDiscoveryMetadataBytes})
	}
	if _, err := run("init", "--quiet", repoRoot); err != nil {
		return "", gitAcquisitionFailure(repository, object, "initialize ref repository")
	}
	if _, err := run("-C", repoRoot, "remote", "add", "origin", url); err != nil {
		return "", gitAcquisitionFailure(repository, object, "configure ref remote")
	}
	if _, err := run("-C", repoRoot, "fetch", "--quiet", "--depth=1", "--no-tags", "origin", object); err != nil {
		return "", gitReadFailure(err, repository, object, "fetch exact Git object")
	}
	output, err := run("-C", repoRoot, "rev-parse", "FETCH_HEAD^{commit}")
	if err != nil {
		return "", gitAcquisitionFailure(repository, object, "resolve annotated tag commit")
	}
	commit := strings.TrimSpace(string(output))
	if !fullSHA.MatchString(commit) {
		return "", fmt.Errorf("git returned an invalid commit for %s", object)
	}
	return commit, nil
}

func (acquirer Acquirer) resolveNamedGitRef(ctx context.Context, repository, selector, url string, run func(...string) ([]byte, error)) (RefResolution, error) {
	var patterns []string
	resolvedRef := ""
	switch {
	case strings.HasPrefix(selector, "refs/heads/"), strings.HasPrefix(selector, "refs/tags/"):
		patterns = []string{selector}
		resolvedRef = selector
	case strings.HasPrefix(selector, "refs/"):
		return RefResolution{}, fmt.Errorf("only refs/heads/ and refs/tags/ exact refs are supported")
	default:
		patterns = []string{"refs/heads/" + selector, "refs/tags/" + selector}
	}
	for _, ref := range patterns {
		if _, err := run("check-ref-format", ref); err != nil {
			return RefResolution{}, fmt.Errorf("invalid exact Git ref %q", selector)
		}
	}
	output, err := acquirer.lsRemote(ctx, acquirer.TempRoot, append([]string{"ls-remote", "--refs", url}, patterns...)...)
	if err != nil {
		return RefResolution{}, gitReadFailure(err, repository, selector, "resolve Git ref")
	}
	match, err := selectExactGitRef(output, patterns, selector, resolvedRef)
	if err != nil {
		return RefResolution{}, err
	}
	commit, err := acquirer.resolveRemoteRefCommit(ctx, url, repository, match)
	if err != nil {
		return RefResolution{}, err
	}
	return RefResolution{RequestedRef: selector, ResolvedRef: match.name, Commit: commit}, nil
}

func (acquirer Acquirer) resolveRemoteRefCommit(ctx context.Context, url, repository string, ref remoteRef) (string, error) {
	// A branch ref already names its commit. The subsequent immutable tree
	// acquisition verifies the object; fetching a second repository here would
	// download all blobs merely to repeat that observation. Tags may name an
	// annotated tag object and still require peeling to a commit.
	if strings.HasPrefix(ref.name, "refs/heads/") && fullSHA.MatchString(ref.object) {
		return ref.object, nil
	}
	return acquirer.resolveCommit(ctx, url, repository, ref.object)
}

func selectExactGitRef(output []byte, patterns []string, selector, resolvedRef string) (remoteRef, error) {
	matches := parseRefs(output)
	for _, match := range matches {
		exact := false
		for _, ref := range patterns {
			if ref == match.name {
				exact = true
			}
		}
		if !exact {
			return remoteRef{}, fmt.Errorf("git returned an unexpected ref %q", match.name)
		}
	}
	if len(matches) == 0 {
		return remoteRef{}, fmt.Errorf("git selector %q matched no branch or tag", selector)
	}
	if resolvedRef == "" && len(matches) != 1 {
		names := make([]string, 0, len(matches))
		for _, match := range matches {
			names = append(names, match.name)
		}
		return remoteRef{}, fmt.Errorf("git selector %q is ambiguous between %s", selector, strings.Join(names, " and "))
	}
	match := matches[0]
	if resolvedRef != "" && match.name != resolvedRef {
		return remoteRef{}, fmt.Errorf("git returned ref %q for exact selector %q", match.name, selector)
	}
	return match, nil
}

// ResolveGitHubURLPath compares ref/path boundaries against one bounded remote
// refs observation. It never guesses that a ref ends at the first slash.
func (acquirer Acquirer) ResolveGitHubURLPath(ctx context.Context, repository, tail, explicitRef string) (RefResolution, string, error) {
	if !repositoryPattern.MatchString(repository) || tail == "" || len(tail) > 4096 {
		return RefResolution{}, "", fmt.Errorf("invalid GitHub URL ref/path")
	}
	if explicitRef != "" {
		short := shortGitRef(explicitRef)
		if tail != short && !strings.HasPrefix(tail, short+"/") {
			return RefResolution{}, "", fmt.Errorf("URL does not match explicit ref")
		}
		p := strings.TrimPrefix(strings.TrimPrefix(tail, short), "/")
		if err := ValidateSkillPath(p); err != nil {
			return RefResolution{}, "", err
		}
		r, e := acquirer.ResolveGitHubRef(ctx, repository, explicitRef)
		return r, p, e
	}
	first, p, _ := strings.Cut(tail, "/")
	if fullSHA.MatchString(first) {
		if err := ValidateSkillPath(p); err != nil {
			return RefResolution{}, "", err
		}
		return RefResolution{RequestedRef: first, Commit: first}, p, nil
	}
	url := "https://github.com/" + repository + ".git"
	if acquirer.URLForRepo != nil {
		url = acquirer.URLForRepo(repository)
	}
	out, err := acquirer.lsRemote(ctx, acquirer.TempRoot, "ls-remote", "--refs", url)
	if err != nil {
		return RefResolution{}, "", gitReadFailure(err, repository, "URL", "enumerate Git refs")
	}
	matches, paths := urlRefMatches(out, tail)
	if len(matches) != 1 {
		return RefResolution{}, "", fmt.Errorf("GitHub URL ref/path is unavailable or ambiguous; provide --ref")
	}
	r := matches[0]
	commit, err := acquirer.resolveRemoteRefCommit(ctx, url, repository, r)
	if err != nil {
		return RefResolution{}, "", err
	}
	return RefResolution{RequestedRef: r.name, ResolvedRef: r.name, Commit: commit}, paths[0], nil
}

func shortGitRef(ref string) string {
	for _, prefix := range []string{"refs/heads/", "refs/tags/"} {
		if strings.HasPrefix(ref, prefix) {
			return strings.TrimPrefix(ref, prefix)
		}
	}
	return ref
}
func urlRefMatches(output []byte, tail string) ([]remoteRef, []string) {
	var matches []remoteRef
	var paths []string
	for _, r := range parseRefs(output) {
		short := shortGitRef(r.name)
		if short == r.name {
			continue
		}
		if tail != short && !strings.HasPrefix(tail, short+"/") {
			continue
		}
		p := strings.TrimPrefix(strings.TrimPrefix(tail, short), "/")
		if ValidateSkillPath(p) != nil {
			continue
		}
		matches = append(matches, r)
		paths = append(paths, p)
	}
	return matches, paths
}
