package domain

import "fmt"

// CommittedPublicationError reports publication to the held destination
// directory followed by failed verification, durability sync, or staging
// cleanup. Callers must not assume rollback or blindly retry the installation.
type CommittedPublicationError struct {
	// Destination is empty when the installed location cannot be verified.
	Destination   string
	RequestedPath string
	Cause         error
}

func (e *CommittedPublicationError) Error() string {
	if e.Destination == "" {
		return fmt.Sprintf("binary publication committed; requested path %q is not a verified installed location: %v", e.RequestedPath, e.Cause)
	}
	if e.RequestedPath != "" && e.RequestedPath != e.Destination {
		return fmt.Sprintf("binary publication committed at %q for requested path %q; post-publication verification, durability, or staging cleanup incomplete: %v", e.Destination, e.RequestedPath, e.Cause)
	}
	return fmt.Sprintf("binary publication committed for %q; post-publication verification, durability, or staging cleanup incomplete: %v", e.Destination, e.Cause)
}

func (e *CommittedPublicationError) Unwrap() error { return e.Cause }
