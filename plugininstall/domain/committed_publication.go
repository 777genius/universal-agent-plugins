package domain

import "fmt"

// CommittedPublicationError reports an installed binary whose staging cleanup
// failed. The destination was published; callers must not assume rollback or
// blindly retry the installation.
type CommittedPublicationError struct {
	Destination string
	Cause       error
}

func (e *CommittedPublicationError) Error() string {
	return fmt.Sprintf("binary publication committed at %q; staging cleanup incomplete: %v", e.Destination, e.Cause)
}

func (e *CommittedPublicationError) Unwrap() error { return e.Cause }
