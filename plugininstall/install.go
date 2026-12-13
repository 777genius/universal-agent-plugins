package plugininstall

import (
	"context"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
)

// Params configures Install (plugin binary from GitHub Releases).
type Params struct {
	Owner, Repo, Tag string
	UseLatest        bool   // if true, Tag is ignored; use GitHub releases/latest
	InstallDir       string // default "bin" (relative to cwd resolved to abs)
	Force            bool
	Token            string // optional; also read from GITHUB_TOKEN in CLI
	AllowPrerelease  bool   // default false
	OutputName       string // empty = name from archive
	GitHubBaseURL    string // empty = default
	GOOS             string // optional explicit target override
	GOARCH           string // optional explicit target override
}

type Result struct {
	ResolvedInstallPath string
	InstalledFileName   string
	ReleaseRef          string
	ReleaseSource       string
	AssetName           string
	TargetGOOS          string
	TargetGOARCH        string
	Overwrote           bool
	PayloadKind         string
}

// CommittedPublicationError distinguishes a committed binary from a failed publication.
type CommittedPublicationError = domain.CommittedPublicationError

// Install downloads and verifies a release tarball and writes the binary to InstallDir.
// If a CommittedPublicationError is returned, the populated result describes the
// committed publication; its path is empty when the location could not be verified.
// This file is the module composition root: the only place that wires concrete adapters into usecase.Installer.
func Install(ctx context.Context, p Params) (Result, error) {
	got, err := newInstaller(p).Run(ctx, buildInstallInput(p))
	return resultFromUsecase(got), err
}
