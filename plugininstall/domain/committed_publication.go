package domain

import "fmt"

// CommittedPublicationError reports publication to the held destination
// directory followed by failed path verification or staging cleanup. Callers
// must not assume rollback or blindly retry the installation.
type CommittedPublicationError struct {
	Destination string
	Cause       error
}

func (e *CommittedPublicationError) Error() string {
	return fmt.Sprintf("binary publication committed for %q; path verification or staging cleanup incomplete: %v", e.Destination, e.Cause)
}

func (e *CommittedPublicationError) Unwrap() error { return e.Cause }
