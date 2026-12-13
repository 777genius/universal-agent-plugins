//go:build linux

package process

import (
	"errors"
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

type linuxSupervisorDescendant struct {
	process linuxTrackedProcess
}

type linuxDescendantTraversalOps struct {
	directChildren func(int, time.Time, int) (map[int]uint64, error)
	readIdentity   func(int) (linuxProcessIdentity, error)
	openPidfd      func(int, int) (int, error)
	closePidfd     func(int) error
}

var defaultLinuxDescendantTraversalOps = linuxDescendantTraversalOps{
	directChildren: linuxDirectChildIdentities,
	readIdentity:   readLinuxProcessIdentity,
	openPidfd:      unix.PidfdOpen,
	closePidfd:     unix.Close,
}

func closeLinuxSupervisorDescendants(descendants map[int]linuxSupervisorDescendant) {
	for _, descendant := range descendants {
		_ = unix.Close(descendant.process.pidfd)
	}
}

func linuxDescendantIdentities(root int, deadline time.Time) (map[int]linuxSupervisorDescendant, error) {
	return linuxDescendantIdentitiesWith(root, deadline, linuxSupervisorTraversalMaxVisits, defaultLinuxDescendantTraversalOps)
}

// Linux can reparent a child to this supervisor before its original parent
// is observable as exited. Keep only the same pidfd-bound identity when a
// fresh bounded census independently proves direct supervisor adoption.
// Unrelated reparenting, ambiguous observations and PID reuse remain errors.
func revalidateLinuxSupervisorAdoption(root, parent int, identity linuxProcessIdentity, deadline time.Time, maxVisits int, ops linuxDescendantTraversalOps) (bool, error) {
	pid := identity.pid
	current, currentErr := ops.readIdentity(pid)
	if linuxProcessGone(currentErr) || (currentErr == nil && current.startTime == identity.startTime && current.zombie) {
		return false, nil
	}
	if currentErr == nil && parent != root && identity.ppid == root && current.ppid == root && current.startTime == identity.startTime {
		children, err := ops.directChildren(root, deadline, maxVisits-1)
		start, present := children[pid]
		if err == nil && present && start == identity.startTime && time.Now().Before(deadline) {
			return true, nil
		}
		currentErr = err
	}
	return false, withOrdinaryCleanupOrigin("parent_changed", errors.Join(fmt.Errorf("revalidate stable supervisor descendant %d: live parent changed from %d to %d", pid, parent, identity.ppid), currentErr))
}
