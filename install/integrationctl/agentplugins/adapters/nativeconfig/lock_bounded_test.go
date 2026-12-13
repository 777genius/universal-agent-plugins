package nativeconfig

import (
	"errors"
	"testing"
	"time"
)

func TestAcquireLockWithinFailsNamingTheFileAfterTheDeadline(t *testing.T) {
	t.Parallel()
	calls := 0
	err := acquireLockWithin("/cfg/.claude.json.lock", 30*time.Millisecond, time.Millisecond, func() (bool, error) {
		calls++
		return false, nil
	})
	if !errors.Is(err, ErrLockTimeout) {
		t.Fatalf("err = %v, want ErrLockTimeout", err)
	}
	if calls < 2 {
		t.Fatalf("lock was tried %d times, want repeated polling", calls)
	}
}

func TestAcquireLockWithinReturnsOnceHeldAndPropagatesFailures(t *testing.T) {
	t.Parallel()
	attempts := 0
	if err := acquireLockWithin("p", time.Second, time.Millisecond, func() (bool, error) {
		attempts++
		return attempts == 3, nil
	}); err != nil || attempts != 3 {
		t.Fatalf("err = %v after %d attempts, want success on the third", err, attempts)
	}
	boom := errors.New("boom")
	if err := acquireLockWithin("p", time.Second, time.Millisecond, func() (bool, error) { return false, boom }); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want the lock failure", err)
	}
}
