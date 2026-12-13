package domain

import (
	"fmt"
	"sort"
)

// NativeObjectPresence is what a read-only probe found at the location of one
// native object: nothing, exactly the object's managed digest, or anything
// else. A probe that cannot tell returns an error instead.
type NativeObjectPresence string

const (
	NativeObjectAbsent    NativeObjectPresence = "absent"
	NativeObjectExact     NativeObjectPresence = "exact"
	NativeObjectDifferent NativeObjectPresence = "different"
)

// NativeAttemptPlanVersion is the only plan format this binary writes or reads.
const NativeAttemptPlanVersion = 1

// ManagedPackageDirectoryKind is the ownership record of the installed package
// directory itself. It lives in the managed root, not in the client, so no
// plan or client probe ever covers it.
const ManagedPackageDirectoryKind = "managed_package_directory"

// NativeAttemptPlanMissingCauses completes "the attempt is ..." for an open
// attempt of a plan-recovered client that has no usable plan. Only an install,
// update or repair records one, before its first client write, and a failed
// save does not stop that run.
const NativeAttemptPlanMissingCauses = "an interrupted removal, a run started by an older agentplugins, or a run whose plan was not saved (killed before saving it, or the save failed, for example on a full disk)"

// SharesNativeLocation reports whether two ownership records name the same
// object in the client: the same kind, path and logical name. Which binding
// records it, its id and its digests do not matter.
func (object NativeObjectOwnership) SharesNativeLocation(other NativeObjectOwnership) bool {
	return object.Kind == other.Kind && object.Path == other.Path && object.LogicalName == other.LogicalName
}

// ClientNativeObjects returns the objects written into the client, without
// the managed package directory, in ObjectID order. It does not change its
// argument.
func ClientNativeObjects(objects []NativeObjectOwnership) []NativeObjectOwnership {
	var result []NativeObjectOwnership
	for _, object := range objects {
		if object.Kind != ManagedPackageDirectoryKind {
			result = append(result, object)
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].ObjectID < result[j].ObjectID })
	return result
}

// NativeAttemptPlan is recorded after a bare native attempt is persisted and
// before its first native write. Planned is the exact projection the
// activation writes; AbsentBefore names the planned objects that were not
// owned and were proven absent at that moment. It is the only evidence that
// lets recovery adopt an object without a persisted intent.
type NativeAttemptPlan struct {
	Version        int                     `json:"version"`
	AttemptID      string                  `json:"attempt_id"`
	InstallationID string                  `json:"installation_id"`
	BindingID      string                  `json:"binding_id"`
	ClientID       string                  `json:"client_id"`
	Scope          string                  `json:"scope"`
	Planned        []NativeObjectOwnership `json:"planned"`
	AbsentBefore   []string                `json:"absent_before"`
}

// Validate checks the plan's own shape: identity, unique non-package objects
// and absence proofs that name planned objects only.
func (plan NativeAttemptPlan) Validate() error {
	if plan.Version != NativeAttemptPlanVersion || plan.AttemptID == "" || plan.InstallationID == "" || plan.BindingID == "" || plan.ClientID == "" || plan.Scope == "" {
		return fmt.Errorf("native attempt plan has an unsupported version or incomplete identity")
	}
	planned := map[string]bool{}
	for _, object := range plan.Planned {
		if object.ObjectID == "" || object.Kind == "" || object.Kind == ManagedPackageDirectoryKind || object.ManagedDigest == "" || planned[object.ObjectID] {
			return fmt.Errorf("native attempt plan has an incomplete or duplicate object %q", object.ObjectID)
		}
		planned[object.ObjectID] = true
	}
	for _, id := range plan.AbsentBefore {
		if !planned[id] {
			return fmt.Errorf("native attempt plan proves absence of an unplanned object %q", id)
		}
	}
	return nil
}

// Matches binds the plan to the binding whose attempt it describes.
func (plan NativeAttemptPlan) Matches(installationID string, binding ClientBinding) error {
	if err := plan.Validate(); err != nil {
		return err
	}
	if plan.AttemptID != binding.NativeActivationAttempt || plan.InstallationID != installationID || plan.BindingID != binding.ClientBindingID ||
		plan.ClientID != binding.ClientID || plan.Scope != binding.Scope || binding.PendingNativeIntent != nil {
		return fmt.Errorf("native attempt plan belongs to another attempt or binding")
	}
	return nil
}

// SettleInterruptedAttempt decides the ownership a killed attempt left behind.
// Every previously owned and every planned object must be found in a state
// that needs no guess: exactly its planned content (adopted only when it was
// owned or proven absent before the attempt), exactly its recorded content,
// or absent. Anything else returns an error naming each object, and nothing
// is adopted. A recorded and a planned object with one ObjectID must name the
// same client object. The result is the owned non-package objects, in
// ObjectID order.
func SettleInterruptedAttempt(plan NativeAttemptPlan, previous []NativeObjectOwnership, probe func(NativeObjectOwnership) (NativeObjectPresence, error)) ([]NativeObjectOwnership, error) {
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	planned, absent := map[string]NativeObjectOwnership{}, map[string]bool{}
	var ids []string
	for _, object := range plan.Planned {
		planned[object.ObjectID] = object
		ids = append(ids, object.ObjectID)
	}
	recorded, unplanned, err := recordedClientObjects(planned, previous)
	if err != nil {
		return nil, err
	}
	ids = append(ids, unplanned...)
	for _, id := range plan.AbsentBefore {
		absent[id] = true
	}
	sort.Strings(ids)
	var owned []NativeObjectOwnership
	var problems []string
	for _, id := range ids {
		object, reason, err := settleNativeObject(planned, recorded, absent[id], id, probe)
		if err != nil {
			return nil, err
		}
		if reason != "" {
			problems = append(problems, fmt.Sprintf("%s %q at %s %s", object.Kind, object.LogicalName, object.Path, reason))
			continue
		}
		if object.ObjectID != "" {
			owned = append(owned, object)
		}
	}
	if len(problems) != 0 {
		return nil, fmt.Errorf("the interrupted attempt left native objects that cannot be settled without a guess: %v; agentplugins cannot tell whether they are yours, so check each one, move it aside or delete it (keep anything you need), then retry: the retry writes agentplugins' own copy", problems)
	}
	return owned, nil
}

// recordedClientObjects indexes the recorded client objects by ObjectID and
// lists the ones the plan does not cover. A recorded object that shares an
// ObjectID with a planned one at another kind, path or name is refused: the
// plan and the state would describe two objects as one.
func recordedClientObjects(planned map[string]NativeObjectOwnership, previous []NativeObjectOwnership) (map[string]NativeObjectOwnership, []string, error) {
	recorded := map[string]NativeObjectOwnership{}
	var unplanned []string
	for _, object := range ClientNativeObjects(previous) {
		if _, seen := recorded[object.ObjectID]; seen {
			return nil, nil, fmt.Errorf("recorded native ownership has a duplicate object %q", object.ObjectID)
		}
		recorded[object.ObjectID] = object
		want, both := planned[object.ObjectID]
		if !both {
			unplanned = append(unplanned, object.ObjectID)
			continue
		}
		if !want.SharesNativeLocation(object) {
			return nil, nil, fmt.Errorf("native object %q is recorded as %s %q at %s but planned as %s %q at %s; agentplugins does not settle it by guessing, so it needs manual recovery",
				object.ObjectID, object.Kind, object.LogicalName, object.Path, want.Kind, want.LogicalName, want.Path)
		}
	}
	return recorded, unplanned, nil
}

// settleNativeObject returns the object still owned (zero when none), or a
// reason why its state is not recognized.
func settleNativeObject(planned, recorded map[string]NativeObjectOwnership, provenAbsent bool, id string, probe func(NativeObjectOwnership) (NativeObjectPresence, error)) (NativeObjectOwnership, string, error) {
	want, isPlanned := planned[id]
	had, isRecorded := recorded[id]
	if isPlanned {
		presence, err := probe(want)
		if err != nil {
			return NativeObjectOwnership{}, "", err
		}
		switch {
		case presence == NativeObjectExact && (isRecorded || provenAbsent):
			return want, "", nil
		case presence == NativeObjectExact:
			return want, "has the planned content but was not proven absent before the attempt, so it is not adopted", nil
		case presence == NativeObjectAbsent:
			return NativeObjectOwnership{}, "", nil
		case presence != NativeObjectDifferent:
			return want, fmt.Sprintf("returned an unknown probe result %q", presence), nil
		case !isRecorded:
			return want, "exists with content agentplugins did not plan, so it is not adopted", nil
		}
	}
	presence, err := probe(had)
	if err != nil {
		return NativeObjectOwnership{}, "", err
	}
	switch presence {
	case NativeObjectExact:
		return had, "", nil
	case NativeObjectAbsent:
		return NativeObjectOwnership{}, "", nil
	default:
		return had, "differs from both the recorded and the planned content", nil
	}
}
