//go:build darwin

package gemini

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
)

func emptyGeminiInventoryDirectory(file *os.File) error {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if _, err := file.Readdirnames(1); err != io.EOF {
		return fmt.Errorf("Gemini registry lease is not empty")
	}
	return nil
}

// Darwin can retain a nonzero link count on a removed held directory.
// Observe the exact vnode before the native command instead of inferring
// deletion from its link count or a failed pathname reconstruction.
func observeGeminiInventoryRemoval(file *os.File) (func() error, func(), error) {
	// Kqueue has no close-on-exec creation flag. Exclude concurrent fork/exec
	// until its descriptor has been marked, as required by syscall.ForkLock.
	syscall.ForkLock.RLock()
	queue, err := syscall.Kqueue()
	if err == nil {
		syscall.CloseOnExec(queue)
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return nil, nil, err
	}
	closeObservation := func() { _ = syscall.Close(queue) }
	change := syscall.Kevent_t{
		Ident:  uint64(file.Fd()),
		Filter: syscall.EVFILT_VNODE,
		Flags:  syscall.EV_ADD | syscall.EV_CLEAR,
		Fflags: syscall.NOTE_DELETE | syscall.NOTE_RENAME | syscall.NOTE_REVOKE,
	}
	if _, err := syscall.Kevent(queue, []syscall.Kevent_t{change}, nil, nil); err != nil {
		closeObservation()
		return nil, nil, err
	}
	check := func() error {
		var events [1]syscall.Kevent_t
		count, err := syscall.Kevent(queue, nil, events[:], &syscall.Timespec{})
		if err != nil {
			return err
		}
		event := events[0]
		if count != 1 || event.Ident != uint64(file.Fd()) ||
			event.Filter != syscall.EVFILT_VNODE || event.Flags&syscall.EV_ERROR != 0 ||
			event.Fflags&syscall.NOTE_DELETE == 0 ||
			event.Fflags&(syscall.NOTE_RENAME|syscall.NOTE_REVOKE) != 0 {
			return fmt.Errorf("Gemini registry lease deletion was not witnessed")
		}
		return nil
	}
	return check, closeObservation, nil
}

// Called only after the held-vnode deletion witness and final namespace and
// identity checks. Live-directory enumeration retains its strict EOF rule.
func emptyRemovedGeminiInventoryDirectory(file *os.File) error {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	names, err := file.Readdirnames(1)
	if len(names) == 0 && (err == io.EOF || errors.Is(err, syscall.ENOENT)) {
		return nil
	}
	return fmt.Errorf("Gemini removed registry lease is not empty")
}
