package filesystem

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/processlock"
)

const artifactStateFile = "state.json"
const artifactStateLimit int64 = 2 << 20

type artifactStatePhase string

const (
	artifactStatePrepared  artifactStatePhase = "prepared"
	artifactStateCommitted artifactStatePhase = "committed"
	artifactStateRolledBack artifactStatePhase = "rolled_back"
)

type artifactPendingState struct {
	Phase   artifactStatePhase   `json:"phase"`
	Journal artifactDocumentRef  `json:"journal"`
	Next    artifactDocumentRef  `json:"next"`
	Cleaned bool                 `json:"cleaned,omitempty"`
}

type artifactBuildingState struct {
	StageName string `json:"stage_name"`
	StageID   string `json:"stage_id,omitempty"`
	Retiring  bool   `json:"retiring,omitempty"`
}

type artifactDurableState struct {
	Version     int                               `json:"schema_version"`
	RootPath    string                            `json:"root_path"`
	RootID      string                            `json:"root_id"`
	StateID     string                            `json:"state_id"`
	Inventory   *artifactDocumentRef              `json:"inventory,omitempty"`
	Pending     *artifactPendingState             `json:"pending,omitempty"`
	Garbage     []artifactDocumentRef             `json:"garbage,omitempty"`
	Building    *artifactBuildingState            `json:"building,omitempty"`
	Directories map[string]artifactOwnedDirectory `json:"directories,omitempty"`
}

// The state directory is a dedicated, independently trusted user directory.
// Neither a project file nor a digest calculated from a project journal may
// select an inventory or a durable commit decision. Same-user modification of
// this private authority is outside its trust boundary.
type artifactStateOwner struct {
	project *heldArtifactProject
	state   *heldArtifactProject
	record  artifactDurableState
	body    []byte
	fileID  string
	unlock  func() error
}

// The caller must provision a dedicated private state directory independently
// of the selected project. Hold one writer lease across recovery, rendering,
// planning, staging and the durable state decision. No path is auto-adopted.
func openArtifactStateOwner(ctx context.Context, root, statePath string) (_ *artifactStateOwner, resultErr error) {
	project, err := openArtifactProject(root)
	if err != nil {
		return nil, err
	}
	owner := &artifactStateOwner{project: project}
	defer func() {
		if resultErr != nil {
			resultErr = errors.Join(resultErr, owner.close())
		}
	}()
	owner.state, err = openArtifactProject(statePath)
	if err != nil {
		return nil, err
	}
	if err := owner.verifyStateDirectory(); err != nil {
		return nil, err
	}
	owner.unlock, err = (processlock.Lock{Path: filepath.Join(owner.state.canonical, "mutation.lock")}).Acquire(ctx)
	if err != nil {
		return nil, err
	}
	if err := owner.verifyStateDirectory(); err != nil {
		return nil, err
	}
	if err := owner.loadState(); err != nil {
		return nil, err
	}
	if err := owner.verifyStateContents(); err != nil {
		return nil, err
	}
	return owner, nil
}

func (owner *artifactStateOwner) verifyStateDirectory() error {
	if err := errors.Join(owner.project.revalidate(), owner.state.revalidate()); err != nil {
		return err
	}
	if artifactPathContains(owner.project.canonical, owner.state.canonical) ||
		artifactPathContains(owner.state.canonical, owner.project.canonical) {
		return fmt.Errorf("artifact state must be independent of the selected project")
	}
	if err := validateArtifactPrivateDirectory(owner.state); err != nil {
		return err
	}
	return validateArtifactMutationProject(owner.project)
}

func artifactPathContains(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && filepath.IsLocal(rel) && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (owner *artifactStateOwner) close() error {
	var err error
	if owner.unlock != nil {
		err = owner.unlock()
	}
	if owner.state != nil {
		err = errors.Join(err, owner.state.close())
	}
	return errors.Join(err, owner.project.close())
}

func (owner *artifactStateOwner) initialState() artifactDurableState {
	return artifactDurableState{Version: 1, RootPath: owner.project.canonical, RootID: owner.project.directory.id, StateID: owner.state.directory.id}
}

func (owner *artifactStateOwner) loadState() error {
	body, id, err := owner.readState()
	if err != nil {
		return err
	}
	if body == nil {
		if err := owner.requireEmptyState(); err != nil {
			return err
		}
		owner.record = owner.initialState()
		return nil
	}
	record, err := decodeArtifactDurableState(body, owner.initialState())
	if err != nil {
		return err
	}
	owner.record, owner.body, owner.fileID = record, body, id
	return nil
}

// Missing authority is permitted only in a fresh namespace. It must never
// silently discard a surviving journal or inventory after a state loss.
func (owner *artifactStateOwner) requireEmptyState() (resultErr error) {
	dir, err := owner.state.directory.root.Open(".")
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, dir.Close()) }()
	names, err := dir.Readdirnames(2)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if len(names) != 1 || names[0] != "mutation.lock" {
		return fmt.Errorf("missing artifact state with retained files; refuse to adopt namespace")
	}
	return owner.verifyStateDirectory()
}

func (owner *artifactStateOwner) readState() (_ []byte, _ string, resultErr error) {
	if err := owner.verifyStateDirectory(); err != nil {
		return nil, "", err
	}
	root := owner.state.directory.root
	before, err := root.Lstat(artifactStateFile)
	if os.IsNotExist(err) {
		return nil, "", owner.verifyStateDirectory()
	}
	if err != nil || !boundedArtifactFile(before) || before.Size() <= 0 || before.Size() > artifactStateLimit {
		return nil, "", errors.Join(err, fmt.Errorf("artifact state is not a bounded ordinary file"))
	}
	file, err := atomicfile.OpenRootReadFile(root, artifactStateFile)
	if err != nil {
		return nil, "", err
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	if err := validateArtifactPrivateFile(file); err != nil {
		return nil, "", err
	}
	id, err := artifactLeafIdentity(file)
	if err != nil {
		return nil, "", err
	}
	ref := artifactDocumentRef{Name: artifactStateFile, FileID: id}
	if err := verifyArtifactDocument(root, ref, file, before); err != nil {
		return nil, "", err
	}
	body, err := io.ReadAll(io.LimitReader(file, artifactStateLimit+1))
	if err != nil || int64(len(body)) != before.Size() {
		return nil, "", errors.Join(err, fmt.Errorf("artifact state changed during read"))
	}
	if err := verifyArtifactDocument(root, ref, file, before); err != nil {
		return nil, "", err
	}
	return body, id, owner.verifyStateDirectory()
}

// The private state anchor, rather than the journal, is the authority for
// every subsequent transition. Recheck the last loaded object and bytes before
// replacing it; keep a failed/uncertain publication for the next invocation.
func (owner *artifactStateOwner) saveState(next artifactDurableState) error {
	body, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if _, err := decodeArtifactDurableState(body, owner.initialState()); err != nil {
		return err
	}
	current, id, err := owner.readState()
	if err != nil || id != owner.fileID || !bytes.Equal(current, owner.body) {
		return errors.Join(err, fmt.Errorf("artifact state authority changed before publication"))
	}
	if err := atomicfile.WriteRoot(owner.state.directory.root, artifactStateFile, body, 0600); err != nil {
		return err
	}
	actual, id, err := owner.readState()
	if err != nil || id == "" || !bytes.Equal(actual, body) {
		return errors.Join(err, fmt.Errorf("artifact state publication could not be verified"))
	}
	owner.record, owner.body, owner.fileID = next, actual, id
	return nil
}

func decodeArtifactDurableState(body []byte, identity artifactDurableState) (artifactDurableState, error) {
	var record artifactDurableState
	if len(body) == 0 || int64(len(body)) > artifactStateLimit {
		return record, fmt.Errorf("artifact state byte limit differs")
	}
	if err := json.Unmarshal(body, &record); err != nil {
		return record, err
	}
	if record.Version != identity.Version || record.RootPath != identity.RootPath ||
		record.RootID != identity.RootID || record.StateID != identity.StateID {
		return artifactDurableState{}, fmt.Errorf("artifact state root authority differs")
	}
	if err := validateArtifactStateReferences(record); err != nil {
		return artifactDurableState{}, err
	}
	canonical, err := json.Marshal(record)
	if err != nil || !bytes.Equal(canonical, body) {
		return artifactDurableState{}, errors.Join(err, fmt.Errorf("artifact state encoding is not canonical"))
	}
	return record, nil
}

func validateArtifactStateReferences(record artifactDurableState) error {
	if err := validateArtifactOwnedDirectories(record.Directories); err != nil {
		return err
	}
	if record.Inventory != nil {
		if err := validateArtifactDocumentRef(*record.Inventory, domain.MaxArtifactReceiptBytes); err != nil {
			return err
		}
		if !strings.HasPrefix(record.Inventory.Name, "inventory-") {
			return fmt.Errorf("invalid artifact inventory reference")
		}
	}
	if record.Building != nil {
		if record.Pending != nil || len(record.Garbage) != 0 || !domain.ValidArtifactStageName(record.Building.StageName) ||
			len(record.Building.StageID) > 256 || record.Building.StageID == record.RootID ||
			record.Building.Retiring && record.Building.StageID == "" {
			return fmt.Errorf("invalid artifact pre-intent state")
		}
	}
	if len(record.Garbage) > 2 || record.Pending != nil && len(record.Garbage) != 0 {
		return fmt.Errorf("invalid artifact retirement state")
	}
	for _, ref := range record.Garbage {
		if err := validateArtifactDocumentRef(ref, domain.MaxArtifactJournalBytes); err != nil {
			return err
		}
		if !strings.HasPrefix(ref.Name, "journal-") && !strings.HasPrefix(ref.Name, "inventory-") ||
			record.Inventory != nil && (record.Inventory.Name == ref.Name || record.Inventory.FileID == ref.FileID) {
			return fmt.Errorf("artifact retirement reference aliases current inventory")
		}
	}
	if len(record.Garbage) == 2 && (record.Garbage[0].Name == record.Garbage[1].Name || record.Garbage[0].FileID == record.Garbage[1].FileID) {
		return fmt.Errorf("duplicate artifact retirement reference")
	}
	if record.Pending == nil {
		return nil
	}
	pending := record.Pending
	if pending.Cleaned && pending.Phase == artifactStatePrepared {
		return fmt.Errorf("prepared artifact transaction cannot be cleaned")
	}
	switch pending.Phase {
	case artifactStatePrepared, artifactStateCommitted, artifactStateRolledBack:
	default:
		return fmt.Errorf("unknown artifact state decision")
	}
	if err := validateArtifactDocumentRef(pending.Journal, domain.MaxArtifactJournalBytes); err != nil {
		return err
	}
	if err := validateArtifactDocumentRef(pending.Next, domain.MaxArtifactReceiptBytes); err != nil {
		return err
	}
	if !strings.HasPrefix(pending.Journal.Name, "journal-") || !strings.HasPrefix(pending.Next.Name, "inventory-") ||
		pending.Journal.FileID == pending.Next.FileID {
		return fmt.Errorf("artifact journal and inventory references conflict")
	}
	if record.Inventory != nil && (record.Inventory.Name == pending.Next.Name || record.Inventory.FileID == pending.Next.FileID ||
		record.Inventory.FileID == pending.Journal.FileID) {
		return fmt.Errorf("artifact pending state aliases original inventory")
	}
	return nil
}

func (owner *artifactStateOwner) inventory(ref *artifactDocumentRef) (map[string]domain.ArtifactFacts, error) {
	if ref == nil {
		return map[string]domain.ArtifactFacts{}, nil
	}
	if err := owner.verifyStateDirectory(); err != nil {
		return nil, err
	}
	body, err := readSealedArtifactDocument(owner.state.directory.root, *ref, domain.MaxArtifactReceiptBytes)
	if err != nil {
		return nil, err
	}
	return domain.DecodeArtifactInventory(body, owner.record.RootID, ref.SHA256)
}

func (owner *artifactStateOwner) verifyAuthority() error {
	body, id, err := owner.readState()
	if err != nil || id != owner.fileID || !bytes.Equal(body, owner.body) {
		return errors.Join(err, fmt.Errorf("artifact state authority changed"))
	}
	return nil
}

func (owner *artifactStateOwner) verifyStateContents() (resultErr error) {
	// An interrupted private document publication is not an invitation to
	// rebaseline. Keep unknown entries for explicit inspection, boundedly.
	expected := map[string]bool{"mutation.lock": true, artifactStateFile: true}
	if ref := owner.record.Inventory; ref != nil {
		expected[ref.Name] = true
	}
	if pending := owner.record.Pending; pending != nil {
		expected[pending.Journal.Name], expected[pending.Next.Name] = true, true
	}
	for _, ref := range owner.record.Garbage {
		expected[ref.Name] = true
	}
	file, err := owner.state.directory.root.Open(".")
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	names, err := file.Readdirnames(len(expected) + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	for _, name := range names {
		if !expected[name] {
			return fmt.Errorf("unrecorded artifact state entry %q; preserve namespace for recovery", name)
		}
	}
	return owner.verifyAuthority()
}
