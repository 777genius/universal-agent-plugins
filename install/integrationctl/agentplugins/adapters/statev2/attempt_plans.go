package statev2

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/pathpolicy"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
)

const maxAttemptPlanBytes = 4 << 20

// AttemptPlansDirName is the plan directory inside an agentplugins state root.
const AttemptPlansDirName = "native-attempt-plans"

var _ ports.NativeAttemptPlans = AttemptPlans{}

// AttemptPlans keeps one strict JSON file per bare native attempt in Dir, a
// sibling of the state file. The state schema does not change: a binary that
// predates plans decodes state-v2.json strictly and never opens this
// directory, so it keeps reading the state and keeps such attempts manual.
// The plan of a settled attempt is deleted. One left behind by a crash between
// the state write and that delete is inert, because a plan is only read for
// the open attempt with its random id, and it may be deleted by hand.
type AttemptPlans struct {
	Dir string
}

// AttemptPlansIn returns the plan store of one state root. Every writer of a
// state root must use it, so that repair finds the plan of any killed run.
func AttemptPlansIn(stateRoot string) AttemptPlans {
	return AttemptPlans{Dir: filepath.Join(stateRoot, AttemptPlansDirName)}
}

func (plans AttemptPlans) path(attemptID string) (string, error) {
	if !filepath.IsAbs(plans.Dir) || filepath.Clean(plans.Dir) != plans.Dir {
		return "", fmt.Errorf("native attempt plan directory must be a clean absolute path")
	}
	if err := pathpolicy.ValidateLeafID(attemptID); err != nil {
		return "", fmt.Errorf("unsafe native attempt id: %w", err)
	}
	return filepath.Join(plans.Dir, attemptID+".json"), nil
}

// SaveAttemptPlan durably replaces the plan of its attempt. A plan directory
// it creates is synced into the state root, so the plan does not vanish with
// its directory entry after a power loss. Saves run under the state mutation
// lock, so any atomic-write temp file already in Dir was left by a killed
// save and is removed first.
func (plans AttemptPlans) SaveAttemptPlan(plan domain.NativeAttemptPlan) error {
	if err := plan.Validate(); err != nil {
		return err
	}
	path, err := plans.path(plan.AttemptID)
	if err != nil {
		return err
	}
	body, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return err
	}
	if err := plans.ensureDir(); err != nil {
		return err
	}
	if stale, err := filepath.Glob(filepath.Join(plans.Dir, "*.json.tmp-*")); err == nil {
		for _, temp := range stale {
			_ = os.Remove(temp)
		}
	}
	return atomicfile.Write(path, append(body, '\n'), 0o600)
}

func (plans AttemptPlans) ensureDir() error {
	if _, err := os.Lstat(plans.Dir); err == nil || !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(plans.Dir, 0o700); err != nil {
		return fmt.Errorf("create native attempt plan directory: %w", err)
	}
	if err := atomicfile.SyncDirectory(filepath.Dir(plans.Dir)); err != nil {
		return fmt.Errorf("sync native attempt plan directory: %w", err)
	}
	return nil
}

// LoadAttemptPlan reads the plan of one attempt. An absent file is not found;
// a file that is not exactly one valid plan for this attempt is an error.
func (plans AttemptPlans) LoadAttemptPlan(attemptID string) (domain.NativeAttemptPlan, bool, error) {
	path, err := plans.path(attemptID)
	if err != nil {
		return domain.NativeAttemptPlan{}, false, err
	}
	body, err := atomicfile.ReadBoundedRegularFile(path, maxAttemptPlanBytes)
	if errors.Is(err, os.ErrNotExist) {
		return domain.NativeAttemptPlan{}, false, nil
	}
	if err != nil {
		return domain.NativeAttemptPlan{}, false, fmt.Errorf("read native attempt plan: %w", err)
	}
	var plan domain.NativeAttemptPlan
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&plan); err != nil {
		return domain.NativeAttemptPlan{}, false, fmt.Errorf("decode native attempt plan: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return domain.NativeAttemptPlan{}, false, fmt.Errorf("native attempt plan contains trailing JSON values")
	}
	if err := plan.Validate(); err != nil || plan.AttemptID != attemptID {
		return domain.NativeAttemptPlan{}, false, errors.Join(err, fmt.Errorf("native attempt plan does not describe attempt %s", attemptID))
	}
	return plan, true, nil
}

// DeleteAttemptPlan forgets the plan of a settled attempt; a missing plan is
// already forgotten.
func (plans AttemptPlans) DeleteAttemptPlan(attemptID string) error {
	path, err := plans.path(attemptID)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
