//go:build linux

package process

import (
	"errors"
	"os"
	"testing"
	"time"
)

func TestLinuxSupervisorTraversalConfirmsDirectAdoption(t *testing.T) {
	const root, parent, child = 7, 41, 42
	for _, tc := range []struct {
		name          string
		firstParent   int
		recheckParent int
		recheckStart  uint64
		rootChildren  map[int]uint64
		censusErr     error
		recheckErr    error
		zombie        bool
		wantKeep      bool
		wantRefusal   bool
		wantCensus    bool
	}{
		{name: "confirmed adoption", firstParent: root, recheckParent: root, recheckStart: 102, rootChildren: map[int]uint64{parent: 101, child: 102}, wantKeep: true, wantCensus: true},
		{name: "missing membership", firstParent: root, recheckParent: root, recheckStart: 102, rootChildren: map[int]uint64{parent: 101}, wantRefusal: true, wantCensus: true},
		{name: "changed membership identity", firstParent: root, recheckParent: root, recheckStart: 102, rootChildren: map[int]uint64{child: 103}, wantRefusal: true, wantCensus: true},
		{name: "uncertain root census", firstParent: root, recheckParent: root, recheckStart: 102, rootChildren: map[int]uint64{child: 102}, censusErr: os.ErrPermission, wantRefusal: true, wantCensus: true},
		{name: "unrelated parent", firstParent: 99, recheckParent: 99, recheckStart: 102, wantRefusal: true},
		{name: "parent changes again", firstParent: root, recheckParent: 99, recheckStart: 102, wantRefusal: true},
		{name: "child identity changed", firstParent: root, recheckParent: root, recheckStart: 103, wantRefusal: true},
		{name: "child identity unavailable", firstParent: root, recheckErr: os.ErrPermission, wantRefusal: true},
		{name: "child exited", firstParent: root, recheckParent: root, recheckStart: 102, zombie: true},
		{name: "child disappeared", firstParent: root, recheckErr: os.ErrNotExist},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rootReads, childReads := 0, 0
			closed := map[int]int{}
			deadline := time.Now().Add(time.Second)
			ops := linuxDescendantTraversalOps{
				directChildren: func(pid int, gotDeadline time.Time, limit int) (map[int]uint64, error) {
					if !gotDeadline.Equal(deadline) {
						t.Fatal("adoption extended the cleanup deadline")
					}
					switch pid {
					case root:
						rootReads++
						if limit != 3 {
							t.Fatalf("root census limit = %d, want 3", limit)
						}
						if rootReads == 1 {
							return map[int]uint64{parent: 101}, nil
						}
						return tc.rootChildren, tc.censusErr
					case parent:
						return map[int]uint64{child: 102}, nil
					case child:
						return nil, nil
					default:
						t.Fatalf("unrelated process traversed: %d", pid)
						return nil, nil
					}
				},
				readIdentity: func(pid int) (linuxProcessIdentity, error) {
					switch pid {
					case parent:
						return linuxProcessIdentity{pid: parent, ppid: root, startTime: 101}, nil
					case child:
						childReads++
						if childReads == 1 {
							return linuxProcessIdentity{pid: child, ppid: tc.firstParent, startTime: 102}, nil
						}
						return linuxProcessIdentity{pid: child, ppid: tc.recheckParent, startTime: tc.recheckStart, zombie: tc.zombie}, tc.recheckErr
					default:
						t.Fatalf("unrelated process inspected: %d", pid)
						return linuxProcessIdentity{}, nil
					}
				},
				openPidfd: func(pid, flags int) (int, error) {
					if (pid != parent && pid != child) || flags != 0 {
						t.Fatalf("unexpected pidfd open: %d %d", pid, flags)
					}
					return 100 + pid, nil
				},
				closePidfd: func(fd int) error { closed[fd]++; return nil },
			}
			got, err := linuxDescendantIdentitiesWith(root, deadline, 4, ops)
			if tc.wantRefusal {
				if err == nil || ordinaryCleanupFailureReason(err) != "parent_changed" {
					t.Fatalf("uncertain adoption was not refused: %v", err)
				}
				if tc.censusErr != nil && !errors.Is(err, tc.censusErr) || tc.recheckErr != nil && !errors.Is(err, tc.recheckErr) {
					t.Fatalf("refusal lost observation error: %v", err)
				}
			} else if err != nil {
				t.Fatalf("proved adoption or natural exit refused: %v", err)
			}
			ownedParent, parentKept := got[parent]
			ownedChild, childKept := got[child]
			if !parentKept || ownedParent.process.pidfd != 100+parent || ownedParent.process.startTime != 101 || childKept != tc.wantKeep {
				t.Fatalf("incorrect retained descendants: %#v", got)
			}
			if childKept && (ownedChild.process.pidfd != 100+child || ownedChild.process.startTime != 102) {
				t.Fatalf("adoption lost the original stable handle: %#v", ownedChild)
			}
			if (rootReads == 2) != tc.wantCensus || rootReads > 2 || childReads != 2 {
				t.Fatalf("unexpected observation counts: root=%d child=%d", rootReads, childReads)
			}
			if closed[100+parent] != 0 || childKept && closed[100+child] != 0 || !childKept && closed[100+child] != 1 {
				t.Fatalf("unexpected handle closure: %v", closed)
			}
			for _, entry := range got {
				_ = ops.closePidfd(entry.process.pidfd)
			}
			if closed[100+parent] != 1 || closed[100+child] != 1 {
				t.Fatalf("leaked or doubly closed handles: %v", closed)
			}
		})
	}
}
