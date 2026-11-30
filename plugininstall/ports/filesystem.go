package ports

import (
	"context"
	"io"
)

type PathInfo struct {
	Exists bool
	IsDir  bool
}

// FileSystem writes installed binaries and inspects install paths.
type FileSystem interface {
	MkdirAll(ctx context.Context, path string, perm uint32) error
	WriteFileAtomic(ctx context.Context, dir, name string, r io.Reader, size int64, perm uint32) error
	// PathInfo reports whether a path exists and whether it is a directory.
	PathInfo(ctx context.Context, path string) (PathInfo, error)
	// RemoveBestEffort removes path if present; ignores not-exist. Legacy callers only.
	RemoveBestEffort(ctx context.Context, path string) error
}

// InstallPublisher expresses the final publication policy. A false replace flag
// must atomically refuse any existing destination, including a concurrent creator.
// A true flag must retain the previous file until successful publication.
// A domain.CommittedPublicationError means publication succeeded but cleanup
// did not; callers must retain the committed result and report the residue.
type InstallPublisher interface {
	PublishFileAtomic(ctx context.Context, dir, name string, r io.Reader, size int64, perm uint32, replace bool) error
}
