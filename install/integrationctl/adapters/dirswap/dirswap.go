package dirswap

import (
	"context"
	"errors"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/directoryidentity"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/pathpolicy"
)

const receiptSchemaVersion = 4

const (
	OperationSwap   = "swap"
	OperationRemove = "remove"

	PhaseIntent            = "intent"
	PhaseBackupPending     = "backup_pending"
	PhaseOldBackedUp       = "old_backed_up"
	PhaseActivationPending = "activation_pending"
	PhaseActivated         = "activated"
	PhaseCommitPending     = "commit_pending"
	PhaseCommitted         = "committed"
	PhaseRollbackPending   = "rollback_pending"
	PhaseRolledBack        = "rolled_back"

	FaultBackupRenamed       = "backup_renamed"
	FaultPublicationVerified = "publication_verified"
	FaultActivationApplied   = "activation_applied"
	FaultBackupRemoved       = "backup_removed"
	FaultRollbackRemoved     = "rollback_active_removed"
)

type ProfileOwner struct {
	Namespace       string                       `json:"namespace"`
	InstallationID  string                       `json:"installation_id"`
	ClientID        string                       `json:"client_id"`
	ClientBindingID string                       `json:"client_binding_id"`
	Authority       *directoryidentity.Authority `json:"authority"`
}
type Receipt struct {
	PublicationParentAuthority *directoryidentity.Authority `json:"publication_parent_authority,omitempty"`
	EnvironmentID              string                       `json:"environment_id,omitempty"`
	ProfileOwners              []ProfileOwner               `json:"profile_owners,omitempty"`
	DataReceiptID              string                       `json:"data_receipt_id,omitempty"`
	OwnedBaseAuthority         *directoryidentity.Authority `json:"owned_base_authority,omitempty"`
	StagingParentAuthority     *directoryidentity.Authority `json:"staging_parent_authority,omitempty"`
	OldObject                  *directoryidentity.Entry     `json:"old_object,omitempty"`
	PublishedObject            *directoryidentity.Entry     `json:"published_object,omitempty"`
	SchemaVersion              int                          `json:"schema_version"`
	Operation                  string                       `json:"operation"`
	OperationID                string                       `json:"operation_id"`
	ClientBindingID            string                       `json:"client_binding_id"`
	Sequence                   int                          `json:"sequence"`
	OwnedBaseIdentity          string                       `json:"owned_base_identity"`
	StagingParentIdentity      string                       `json:"staging_parent_identity,omitempty"`
	OwnedBase                  string                       `json:"owned_base"`
	ActivePath                 string                       `json:"active_path"`
	StagingPath                string                       `json:"staging_path,omitempty"`
	BackupPath                 string                       `json:"backup_path"`
	HadActive                  bool                         `json:"had_active"`
	Phase                      string                       `json:"phase"`
	BackupIdentity             string                       `json:"backup_identity,omitempty"`
	BackupDigest               string                       `json:"backup_digest,omitempty"`
	QuarantinePath             string                       `json:"quarantine_path"`
	PublishedIdentity          string                       `json:"published_identity,omitempty"`
	PublishedDigest            string                       `json:"published_digest,omitempty"`
}

type Input struct {
	ExpectedPublication        PreparedPublication
	PublicationParentAuthority *directoryidentity.Authority
	EnvironmentID              string
	ProfileOwners              []ProfileOwner
	DataReceiptID              string
	OperationID                string
	ClientBindingID            string
	Sequence                   int
	OwnedBase                  string
	ActivePath                 string
	StagingPath                string
	Remove                     bool
	// RequireAbsent rejects the whole operation, before any journal write or
	// filesystem mutation, if ActivePath already exists. It exists for a caller
	// reconstructing a target it has independently confirmed absent: an earlier
	// absence check can go stale before this call runs, and normal Apply
	// semantics would otherwise treat newly appeared content as an existing
	// directory to back up and later discard on Commit. Publication also uses
	// an exclusive rename so a newly appeared target is never overwritten.
	RequireAbsent bool
	// VerifyActive authorizes replacement/removal using the caller's ownership
	// or reviewed digest. It must verify the supplied physical path, including
	// after the directory has moved to backup. Logical locators stay unchanged.
	VerifyActive func(context.Context, string) error
}

type Manager struct {
	RequiredOwners []ProfileOwner
	CheckOpen      bool
	Namespace      string
	JournalDir     string
	// Fault is a test seam around durable phases and otherwise unreachable
	// crash windows. Production callers leave it nil.
	Fault func(phase string) error
}

func (manager Manager) Apply(ctx context.Context, input Input) (result Receipt, resultErr error) {
	input.PublicationParentAuthority = clonePublicationParent(input.PublicationParentAuthority)
	defer func() {
		if resultErr != nil && input.ExpectedPublication.parentIdentity != "" {
			resultErr = errors.Join(resultErr, input.ExpectedPublication.Close())
		}
		resultErr = manager.recoveryError(result, resultErr)
	}()
	if err := ctx.Err(); err != nil {
		return Receipt{}, err
	}
	if err := manager.validateOwners(ctx, input.ProfileOwners); err != nil {
		return Receipt{}, err
	}
	receipt, err := manager.newReceipt(ctx, input)
	if err != nil {
		return Receipt{}, err
	}
	if _, err := os.Lstat(manager.journalPath(receipt.OperationID)); err == nil {
		return Receipt{}, fmt.Errorf("directory swap operation %q already exists", receipt.OperationID)
	} else if !os.IsNotExist(err) {
		return Receipt{}, fmt.Errorf("inspect directory swap journal: %w", err)
	}
	if err := manager.save(receipt); err != nil {
		return Receipt{}, err
	}
	receipt.Phase = PhaseBackupPending
	if err := manager.save(receipt); err != nil {
		return receipt, err
	}
	if err := manager.inject(PhaseBackupPending); err != nil {
		return receipt, err
	}
	if receipt.HadActive {
		if err := manager.validateReceipt(receipt); err != nil {
			return receipt, err
		}
		if err := renameDirectoryExclusive(receipt.ActivePath, receipt.BackupPath); err != nil {
			return receipt, fmt.Errorf("move active directory to backup: %w", err)
		}
		if err := atomicfile.SyncDirectory(receipt.OwnedBase); err != nil {
			return receipt, fmt.Errorf("sync active parent after backup rename: %w", err)
		}
	}
	if err := manager.inject(FaultBackupRenamed); err != nil {
		return receipt, err
	}
	receipt.Phase = PhaseOldBackedUp
	if err := manager.save(receipt); err != nil {
		return receipt, err
	}
	if err := manager.inject(PhaseOldBackedUp); err != nil {
		return receipt, err
	}
	receipt.Phase = PhaseActivationPending
	if err := manager.save(receipt); err != nil {
		return receipt, err
	}
	if err := manager.inject(PhaseActivationPending); err != nil {
		return receipt, err
	}
	if err := manager.validateReceipt(receipt); err != nil {
		return receipt, err
	}
	if receipt.HadActive {
		if err := matchesBackup(receipt, receipt.BackupPath); err != nil {
			return receipt, err
		}
		if err := input.VerifyActive(ctx, receipt.BackupPath); err != nil {
			return receipt, fmt.Errorf("verify moved backup: %w", err)
		}
		if err := matchesBackup(receipt, receipt.BackupPath); err != nil {
			return receipt, err
		}
	}
	if err := manager.validateReceipt(receipt); err != nil {
		return receipt, err
	}
	if receipt.Operation == OperationSwap {
		if err := matchesPublication(receipt, receipt.StagingPath); err != nil {
			return receipt, err
		}
		if input.ExpectedPublication.parentIdentity != "" {
			if err := manager.inject(FaultPublicationVerified); err != nil {
				return receipt, err
			}
			if err := renamePreparedDirectory(input.ExpectedPublication, receipt.StagingPath, receipt.ActivePath); err != nil {
				return receipt, fmt.Errorf("activate prepared staging directory: %w", err)
			}
		} else if err := renameDirectoryExclusive(receipt.StagingPath, receipt.ActivePath); err != nil {
			return receipt, fmt.Errorf("activate staged directory: %w", err)
		}
	}
	if err := syncReceiptParents(receipt, receipt.Operation == OperationSwap); err != nil {
		return receipt, fmt.Errorf("sync directory swap parents after activation rename: %w", err)
	}
	if err := manager.inject(FaultActivationApplied); err != nil {
		return receipt, err
	}
	if err := manager.VerifyPending(receipt); err != nil {
		return receipt, err
	}
	receipt.Phase = PhaseActivated
	if err := manager.save(receipt); err != nil {
		return receipt, err
	}
	if err := manager.inject(PhaseActivated); err != nil {
		return receipt, err
	}
	return receipt, nil
}

func (manager Manager) Commit(ctx context.Context, receipt Receipt) (resultErr error) {
	defer func() { resultErr = manager.recoveryError(receipt, resultErr) }()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := manager.validateReceipt(receipt); err != nil {
		return err
	}
	if receipt.Phase != PhaseActivated && receipt.Phase != PhaseCommitPending && receipt.Phase != PhaseCommitted {
		return fmt.Errorf("cannot commit directory swap in phase %q", receipt.Phase)
	}
	if receipt.Phase == PhaseActivated {
		if err := manager.VerifyPending(receipt); err != nil {
			return err
		}
		receipt.Phase = PhaseCommitPending
		if err := manager.save(receipt); err != nil {
			return err
		}
		if err := manager.inject(PhaseCommitPending); err != nil {
			return err
		}
	}
	if err := manager.finishCommit(receipt); err != nil {
		return err
	}
	if err := manager.inject(FaultBackupRemoved); err != nil {
		return err
	}
	receipt.Phase = PhaseCommitted
	if err := manager.save(receipt); err != nil {
		return err
	}
	return manager.removeJournal(receipt)
}

func (manager Manager) Rollback(ctx context.Context, receipt Receipt) (resultErr error) {
	defer func() { resultErr = manager.recoveryError(receipt, resultErr) }()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := manager.validateReceipt(receipt); err != nil {
		return err
	}
	switch receipt.Phase {
	case PhaseIntent, PhaseBackupPending, PhaseOldBackedUp, PhaseActivationPending, PhaseActivated:
		receipt.Phase = PhaseRollbackPending
		if err := manager.save(receipt); err != nil {
			return err
		}
		if err := manager.inject(PhaseRollbackPending); err != nil {
			return err
		}
	case PhaseRollbackPending:
		// Resume the idempotent filesystem reconciliation below.
	default:
		return fmt.Errorf("cannot roll back directory swap in phase %q", receipt.Phase)
	}
	if err := manager.restoreOld(receipt); err != nil {
		return err
	}
	if err := syncReceiptParents(receipt, receipt.Operation == OperationSwap); err != nil {
		return fmt.Errorf("sync directory swap parents after rollback: %w", err)
	}
	receipt.Phase = PhaseRolledBack
	if err := manager.save(receipt); err != nil {
		return err
	}
	return manager.removeJournal(receipt)
}

func (manager Manager) Recover(ctx context.Context, operationID string, stateCommitted bool) error {
	receipt, err := manager.Load(operationID)
	if err != nil {
		return err
	}
	if err := manager.validateReceipt(receipt); err != nil && receipt.SchemaVersion != 3 {
		return err
	}
	if receipt.SchemaVersion == 3 {
		return manager.recoveryError(receipt, fmt.Errorf("legacy directory swap journal lacks physical ownership proof; preserve its files and resolve manually"))
	}
	if receipt.Phase == PhaseRolledBack {
		if stateCommitted {
			return fmt.Errorf("state committed but directory swap is rolled back")
		}
		return manager.removeJournal(receipt)
	}
	if (receipt.Phase == PhaseCommitPending || receipt.Phase == PhaseCommitted) && !stateCommitted {
		return fmt.Errorf("directory swap committed without a durable state receipt")
	}
	if stateCommitted {
		if receipt.Phase != PhaseActivated && receipt.Phase != PhaseCommitPending && receipt.Phase != PhaseCommitted {
			return fmt.Errorf("state references directory swap in unrecoverable phase %q", receipt.Phase)
		}
		return manager.Commit(ctx, receipt)
	}
	return manager.Rollback(ctx, receipt)
}

// Schema 3 is observable for recovery inventory, but lacks the identity and
// content proofs required to replay a filesystem mutation safely.
func validateLegacyReceipt(receipt Receipt) error {
	if receipt.SchemaVersion != 3 {
		return fmt.Errorf("unsupported directory swap receipt schema_version %d", receipt.SchemaVersion)
	}
	if err := pathpolicy.ValidateLeafID(receipt.OperationID); err != nil {
		return err
	}
	if err := pathpolicy.ValidateLeafID(receipt.ClientBindingID); err != nil {
		return err
	}
	if receipt.Sequence < 1 || (receipt.Operation != OperationSwap && receipt.Operation != OperationRemove) {
		return fmt.Errorf("invalid legacy directory swap identity")
	}
	switch receipt.Phase {
	case PhaseIntent, PhaseBackupPending, PhaseOldBackedUp, PhaseActivationPending,
		PhaseActivated, PhaseCommitPending, PhaseCommitted, PhaseRollbackPending, PhaseRolledBack:
	default:
		return fmt.Errorf("invalid legacy directory swap phase %q", receipt.Phase)
	}
	if !filepath.IsAbs(receipt.OwnedBase) || receipt.OwnedBase != filepath.Clean(receipt.OwnedBase) {
		return fmt.Errorf("unsafe legacy owned base")
	}
	sum := sha256.Sum256([]byte(receipt.OperationID))
	if receipt.BackupPath != filepath.Join(receipt.OwnedBase, ".agentplugins-backup-"+hex.EncodeToString(sum[:8])) {
		return fmt.Errorf("unexpected legacy backup path")
	}
	for _, path := range []string{receipt.ActivePath, receipt.BackupPath} {
		if !filepath.IsAbs(path) || path != filepath.Clean(path) || filepath.Dir(path) != receipt.OwnedBase {
			return fmt.Errorf("unsafe legacy directory swap path")
		}
		if err := pathpolicy.RequireContainedChild(receipt.OwnedBase, path); err != nil {
			return err
		}
	}
	if receipt.ActivePath == receipt.BackupPath {
		return fmt.Errorf("overlapping legacy directory swap paths")
	}
	if receipt.Operation == OperationSwap {
		if receipt.StagingPath == "" || receipt.StagingPath == receipt.ActivePath || receipt.StagingPath == receipt.BackupPath {
			return fmt.Errorf("invalid legacy staging path")
		}
		return validateStagingPath(receipt.OwnedBase, receipt.StagingPath)
	}
	if receipt.StagingPath != "" {
		return fmt.Errorf("remove receipt cannot contain staging path")
	}
	return nil
}

func (manager Manager) ListOpen() ([]Receipt, error) {
	if strings.TrimSpace(manager.JournalDir) == "" {
		return nil, fmt.Errorf("directory swap journal dir is required")
	}
	entries, err := os.ReadDir(manager.JournalDir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var receipts []Receipt
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		operationID := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		receipt, err := manager.Load(operationID)
		if err != nil {
			return nil, fmt.Errorf("read directory swap journal %s: %w", entry.Name(), err)
		}
		receipts = append(receipts, receipt)
	}
	sort.Slice(receipts, func(i, j int) bool { return receipts[i].OperationID < receipts[j].OperationID })
	return receipts, nil
}

func (manager Manager) newReceipt(ctx context.Context, input Input) (Receipt, error) {
	if strings.TrimSpace(manager.JournalDir) == "" {
		return Receipt{}, fmt.Errorf("directory swap journal dir is required")
	}
	if err := pathpolicy.ValidateLeafID(input.OperationID); err != nil {
		return Receipt{}, fmt.Errorf("unsafe directory swap operation id: %w", err)
	}
	if err := pathpolicy.ValidateLeafID(input.ClientBindingID); err != nil && (len(input.ProfileOwners) == 0 || input.DataReceiptID == "" || input.ClientBindingID != "") {
		return Receipt{}, fmt.Errorf("unsafe directory swap client binding id: %w", err)
	}
	if input.Sequence < 1 {
		return Receipt{}, fmt.Errorf("directory swap sequence must be positive")
	}
	ownedBase, err := filepath.Abs(input.OwnedBase)
	if err != nil {
		return Receipt{}, err
	}
	activePath, err := filepath.Abs(input.ActivePath)
	if err != nil {
		return Receipt{}, err
	}
	ownedBase, activePath = filepath.Clean(ownedBase), filepath.Clean(activePath)
	operation := OperationSwap
	stagingPath := ""
	if input.Remove {
		operation = OperationRemove
	} else {
		stagingPath, err = filepath.Abs(input.StagingPath)
		if err != nil {
			return Receipt{}, err
		}
		stagingPath = filepath.Clean(stagingPath)
		if activePath == stagingPath {
			return Receipt{}, fmt.Errorf("active and staging paths must be distinct")
		}
	}
	parent := clonePublicationParent(input.PublicationParentAuthority)
	if err := validatePublicationInputRole(input); err != nil {
		return Receipt{}, err
	}
	if err := validatePublicationParent(ctx, parent, ownedBase, activePath, stagingPath); err != nil {
		return Receipt{}, err
	}
	if filepath.Dir(activePath) != ownedBase {
		return Receipt{}, fmt.Errorf("active path must be a direct child of owned base")
	}
	if err := pathpolicy.RequireContainedChild(ownedBase, activePath); err != nil {
		return Receipt{}, fmt.Errorf("unsafe active directory: %w", err)
	}
	if operation == OperationSwap {
		if err := validateStagingPath(ownedBase, stagingPath); err != nil {
			return Receipt{}, fmt.Errorf("unsafe staging directory: %w", err)
		}
		stagingInfo, statErr := os.Lstat(stagingPath)
		if statErr != nil {
			return Receipt{}, fmt.Errorf("inspect staging path: %w", statErr)
		}
		if !stagingInfo.IsDir() || stagingInfo.Mode()&os.ModeSymlink != 0 {
			return Receipt{}, fmt.Errorf("staging path must be a real directory")
		}
	}
	hadActive := false
	if activeInfo, activeErr := os.Lstat(activePath); activeErr == nil {
		if !activeInfo.IsDir() || activeInfo.Mode()&os.ModeSymlink != 0 {
			return Receipt{}, fmt.Errorf("active path must be a real directory")
		}
		hadActive = true
	} else if !os.IsNotExist(activeErr) {
		return Receipt{}, activeErr
	}
	if input.Remove && input.RequireAbsent {
		return Receipt{}, fmt.Errorf("removal requires an existing owned directory")
	}
	if input.RequireAbsent && hadActive {
		return Receipt{}, fmt.Errorf("active path unexpectedly exists; concurrent modification detected")
	}
	if !input.RequireAbsent && input.VerifyActive == nil {
		return Receipt{}, fmt.Errorf("replacement/removal requires caller ownership verification")
	}
	if !input.RequireAbsent && !hadActive {
		return Receipt{}, fmt.Errorf("expected owned active directory is missing")
	}
	physical := Receipt{}
	if len(input.ProfileOwners) > 0 {
		physical.OwnedBaseAuthority, err = captureAuthority(ctx, ownedBase)
		if err == nil && operation == OperationSwap {
			physical.StagingParentAuthority, err = captureAuthority(ctx, filepath.Dir(stagingPath))
		}
		if err == nil && hadActive {
			physical.OldObject, err = captureObject(ctx, activePath)
		}
		if err == nil && operation == OperationSwap {
			physical.PublishedObject, err = captureObject(ctx, stagingPath)
		}
		if err != nil {
			return Receipt{}, err
		}
	}
	backupIdentity, backupDigest := "", ""
	if hadActive {
		backupIdentity, backupDigest, err = publicationProof(activePath)
		if err != nil {
			return Receipt{}, err
		}
		if err := input.VerifyActive(ctx, activePath); err != nil {
			return Receipt{}, fmt.Errorf("verify active ownership: %w", err)
		}
		if err := matchesProof(activePath, backupIdentity, backupDigest); err != nil {
			return Receipt{}, err
		}
	}
	sum := sha256.Sum256([]byte(input.OperationID))
	backupPath := filepath.Join(ownedBase, ".agentplugins-backup-"+hex.EncodeToString(sum[:8]))
	if err := pathpolicy.RequireContainedChild(ownedBase, backupPath); err != nil {
		return Receipt{}, fmt.Errorf("unsafe backup directory: %w", err)
	}
	if _, err := os.Lstat(backupPath); err == nil {
		return Receipt{}, fmt.Errorf("directory swap backup already exists")
	} else if !os.IsNotExist(err) {
		return Receipt{}, err
	}
	quarantinePath := filepath.Join(ownedBase, ".agentplugins-quarantine-"+hex.EncodeToString(sum[:8]))
	if _, err := os.Lstat(quarantinePath); err == nil {
		return Receipt{}, fmt.Errorf("directory swap quarantine already exists: %s", quarantinePath)
	} else if !os.IsNotExist(err) {
		return Receipt{}, err
	}
	if activePath == backupPath || stagingPath == backupPath || activePath == quarantinePath || stagingPath == quarantinePath {
		return Receipt{}, fmt.Errorf("directory swap paths must be distinct")
	}
	publishedIdentity, publishedDigest, err := publicationInputProof(input, stagingPath)
	if err != nil {
		return Receipt{}, fmt.Errorf("capture staged ownership: %w", err)
	}
	ownedBaseIdentity, err := input.ExpectedPublication.directoryParentIdentity(ownedBase)
	if err != nil {
		return Receipt{}, err
	}
	stagingParentIdentity := ""
	if operation == OperationSwap {
		stagingParentIdentity, err = input.ExpectedPublication.directoryParentIdentity(filepath.Dir(stagingPath))
		if err != nil {
			return Receipt{}, err
		}
	}
	receipt := Receipt{
		PublicationParentAuthority: parent,
		OwnedBaseIdentity:          ownedBaseIdentity, StagingParentIdentity: stagingParentIdentity,
		PublishedIdentity: publishedIdentity, PublishedDigest: publishedDigest,
		BackupIdentity: backupIdentity, BackupDigest: backupDigest, QuarantinePath: quarantinePath,
		SchemaVersion:   receiptSchemaVersion,
		EnvironmentID:   input.EnvironmentID,
		Operation:       operation,
		OperationID:     input.OperationID,
		ClientBindingID: input.ClientBindingID,
		Sequence:        input.Sequence,
		OwnedBase:       ownedBase,
		ActivePath:      activePath,
		StagingPath:     stagingPath,
		BackupPath:      backupPath,
		HadActive:       hadActive,
		Phase:           PhaseIntent,
	}
	if len(input.ProfileOwners) > 0 {
		receipt.SchemaVersion = 5
		receipt.DataReceiptID = input.DataReceiptID
		for _, owner := range input.ProfileOwners {
			token := *owner.Authority
			owner.Authority = &token
			receipt.ProfileOwners = append(receipt.ProfileOwners, owner)
		}
		receipt.OwnedBaseAuthority = physical.OwnedBaseAuthority
		receipt.StagingParentAuthority = physical.StagingParentAuthority
		receipt.OldObject = physical.OldObject
		receipt.PublishedObject = physical.PublishedObject
	}
	if input.EnvironmentID != "" {
		receipt.SchemaVersion += 2
	}
	if err := manager.validateReceipt(receipt); err != nil {
		return Receipt{}, err
	}
	return receipt, nil
}

func (r Receipt) isPhysical() bool { return r.SchemaVersion == 5 || r.SchemaVersion == 7 }

func (manager Manager) validateReceipt(receipt Receipt) error {
	if err := receipt.validatePublicationParent(); err != nil {
		return err
	}
	if (receipt.SchemaVersion >= 6) != (receipt.EnvironmentID != "") {
		return fmt.Errorf("directory swap receipt environment authority is inconsistent with schema")
	}
	if err := manager.validatePhysical(receipt); err != nil {
		return err
	}
	if receipt.SchemaVersion != receiptSchemaVersion && receipt.SchemaVersion != 5 && receipt.SchemaVersion != 6 && receipt.SchemaVersion != 7 {
		return fmt.Errorf("unsupported directory swap receipt schema_version %d", receipt.SchemaVersion)
	}
	if err := pathpolicy.ValidateLeafID(receipt.OperationID); err != nil {
		return fmt.Errorf("unsafe directory swap receipt operation id: %w", err)
	}
	if err := pathpolicy.ValidateLeafID(receipt.ClientBindingID); err != nil && (!receipt.isPhysical() || receipt.DataReceiptID == "" || receipt.ClientBindingID != "") {
		return fmt.Errorf("unsafe directory swap receipt client binding id: %w", err)
	}
	if receipt.Sequence < 1 {
		return fmt.Errorf("directory swap receipt sequence must be positive")
	}
	if receipt.Operation != OperationSwap && receipt.Operation != OperationRemove {
		return fmt.Errorf("unsupported directory operation %q", receipt.Operation)
	}
	if receipt.HadActive && (receipt.BackupIdentity == "" || receipt.BackupDigest == "") {
		return fmt.Errorf("original backup ownership proof unavailable")
	}
	if err := validatePublicationProof(receipt); err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(receipt.OperationID))
	if receipt.BackupPath != filepath.Join(receipt.OwnedBase, ".agentplugins-backup-"+hex.EncodeToString(sum[:8])) ||
		receipt.QuarantinePath != filepath.Join(receipt.OwnedBase, ".agentplugins-quarantine-"+hex.EncodeToString(sum[:8])) {
		return fmt.Errorf("unexpected directory recovery paths")
	}
	if err := matchesDirectoryIdentity(receipt.OwnedBase, receipt.OwnedBaseIdentity); err != nil {
		return err
	}
	if receipt.Operation == OperationSwap {
		if err := matchesDirectoryIdentity(filepath.Dir(receipt.StagingPath), receipt.StagingParentIdentity); err != nil {
			return err
		}
	}
	paths := map[string]string{
		"active": receipt.ActivePath, "backup": receipt.BackupPath, "quarantine": receipt.QuarantinePath,
	}
	if receipt.Operation == OperationSwap {
		if strings.TrimSpace(receipt.StagingPath) == "" {
			return fmt.Errorf("swap receipt requires staging path")
		}
		paths["staging"] = receipt.StagingPath
	} else if receipt.StagingPath != "" {
		return fmt.Errorf("remove receipt cannot contain staging path")
	}
	seen := map[string]bool{}
	for label, path := range paths {
		if !filepath.IsAbs(path) || path != filepath.Clean(path) || seen[path] {
			return fmt.Errorf("directory swap paths must be absolute, clean and distinct")
		}
		seen[path] = true
		if label == "staging" {
			if err := validateStagingPath(receipt.OwnedBase, path); err != nil {
				return fmt.Errorf("unsafe staging path: %w", err)
			}
			continue
		}
		if filepath.Dir(filepath.Clean(path)) != filepath.Clean(receipt.OwnedBase) {
			return fmt.Errorf("%s path is not a direct child of owned base", label)
		}
		if err := pathpolicy.RequireContainedChild(receipt.OwnedBase, path); err != nil {
			return fmt.Errorf("unsafe %s path: %w", label, err)
		}
	}
	return validatePublicationObjectsRoles(receipt)
}

func validateStagingPath(ownedBase, stagingPath string) error {
	ownedBase, stagingPath = filepath.Clean(ownedBase), filepath.Clean(stagingPath)
	stagingParent := filepath.Dir(stagingPath)
	if stagingParent == ownedBase {
		return pathpolicy.RequireContainedChild(ownedBase, stagingPath)
	}
	if !strings.HasPrefix(filepath.Base(stagingPath), ".agentplugins-staging-") {
		return fmt.Errorf("cross-parent staging path does not have the reserved leaf prefix")
	}
	ownedParent := filepath.Dir(ownedBase)
	if stagingParent != ownedParent {
		return fmt.Errorf("staging path is not a child of owned base or its exact parent")
	}
	return pathpolicy.RequireContainedChild(ownedParent, stagingPath)
}

func syncReceiptParents(receipt Receipt, includeStaging bool) error {
	parents := []string{filepath.Clean(receipt.OwnedBase)}
	if includeStaging {
		parents = append(parents, filepath.Dir(receipt.StagingPath))
	}
	seen := map[string]bool{}
	for _, parent := range parents {
		parent = filepath.Clean(parent)
		if seen[parent] {
			continue
		}
		seen[parent] = true
		if err := atomicfile.SyncDirectory(parent); err != nil {
			return err
		}
	}
	return nil
}

func (manager Manager) save(receipt Receipt) error {
	if err := receipt.validatePublicationParent(); err != nil {
		return err
	}
	if err := manager.validatePhysical(receipt); err != nil {
		return err
	}
	if err := os.MkdirAll(manager.JournalDir, 0o700); err != nil {
		return err
	}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	return atomicfile.Write(manager.journalPath(receipt.OperationID), body, 0o600)
}

func (manager Manager) removeJournal(receipt Receipt) error {
	if err := receipt.validatePublicationParent(); err != nil {
		return err
	}
	path := manager.journalPath(receipt.OperationID)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return atomicfile.SyncDirectory(manager.JournalDir)
}

func (manager Manager) journalPath(operationID string) string {
	return filepath.Join(manager.JournalDir, operationID+".json")
}

func (manager Manager) inject(phase string) error {
	if manager.Fault == nil {
		return nil
	}
	return manager.Fault(phase)
}

func realDirectoryExists(path string) (bool, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("path %q is not a real directory", path)
	}
	return true, nil
}

func removeOwnedDirectory(base, path string) error {
	if err := pathpolicy.RequireContainedChild(base, path); err != nil {
		return err
	}
	if err := os.RemoveAll(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func captureAuthority(ctx context.Context, path string) (*directoryidentity.Authority, error) {
	token, err := directoryidentity.Capture(ctx, path)
	if err != nil {
		return nil, err
	}
	return &token, nil
}
func captureObject(ctx context.Context, path string) (*directoryidentity.Entry, error) {
	token, err := directoryidentity.Capture(ctx, path)
	if err != nil {
		return nil, err
	}
	facts := token.Facts()
	e := facts.Ancestry[len(facts.Ancestry)-1]
	return &e, nil
}
func (manager Manager) validateOwners(ctx context.Context, owners []ProfileOwner) error {
	if len(owners) > 256 {
		return fmt.Errorf("profile owner scope limit")
	}
	seen := map[[4]string]bool{}
	for _, o := range owners {
		key := [4]string{o.Namespace, o.InstallationID, o.ClientID, o.ClientBindingID}
		if manager.Namespace == "" || o.Namespace != manager.Namespace || o.InstallationID == "" || o.ClientID == "" || o.ClientBindingID == "" || o.Authority == nil || o.Authority.IsZero() || seen[key] {
			return fmt.Errorf("invalid exact profile owner scope")
		}
		seen[key] = true
		if err := directoryidentity.Revalidate(ctx, *o.Authority); err != nil {
			return err
		}
	}
	return nil
}
func (manager Manager) validatePhysical(r Receipt) error {
	if manager.CheckOpen {
		scan := manager
		scan.CheckOpen = false
		if _, err := scan.ListOpen(); err != nil {
			return err
		}
	}
	if err := manager.validateOwners(context.Background(), manager.RequiredOwners); err != nil {
		return err
	}
	if !r.isPhysical() {
		if len(r.ProfileOwners) != 0 || r.OwnedBaseAuthority != nil || r.StagingParentAuthority != nil || r.OldObject != nil || r.PublishedObject != nil {
			return fmt.Errorf("physical proofs require schema 5")
		}
		return nil
	}
	if r.DataReceiptID != "" {
		if err := pathpolicy.ValidateLeafID(r.DataReceiptID); err != nil {
			return err
		}
		if r.ClientBindingID != "" {
			return fmt.Errorf("data operation cannot invent a binding")
		}
	}
	if len(r.ProfileOwners) == 0 {
		return fmt.Errorf("schema 5 requires exact profile owners")
	}
	if err := manager.validateOwners(context.Background(), r.ProfileOwners); err != nil {
		return err
	}
	for _, role := range []struct {
		path  string
		token *directoryidentity.Authority
	}{{r.OwnedBase, r.OwnedBaseAuthority}, {filepath.Dir(r.StagingPath), r.StagingParentAuthority}} {
		if role.token == nil && r.Operation == OperationRemove && role.path == "." {
			continue
		}
		if role.token == nil || role.token.IsZero() || role.token.Facts().CanonicalRoot != role.path {
			return fmt.Errorf("physical parent proof missing or misplaced")
		}
		if err := directoryidentity.Revalidate(context.Background(), *role.token); err != nil {
			return err
		}
	}
	if r.HadActive != (r.OldObject != nil) || (r.Operation == OperationSwap) != (r.PublishedObject != nil) {
		return fmt.Errorf("physical object role proof missing")
	}
	if r.OldObject != nil && r.OldObject.CanonicalPath != r.ActivePath || r.PublishedObject != nil && r.PublishedObject.CanonicalPath != r.StagingPath {
		return fmt.Errorf("physical object proof has wrong original role")
	}
	return validatePhysicalRoles(r)
}

func validatePhysicalRoles(r Receipt) error {
	quarantineOld := r.Phase == PhaseCommitPending || r.Phase == PhaseCommitted
	for _, role := range []struct {
		path string
		old  bool
	}{{r.BackupPath, true}, {r.StagingPath, false}, {r.QuarantinePath, quarantineOld}} {
		if role.path == "" {
			continue
		}
		// Once activation is pending, rollback is allowed to encounter a
		// substituted staging name. That name is foreign evidence: validate its
		// syntax and parent authority, but never follow, adopt, or remove it.
		// The active/backup roles below still have to prove the exact recovery
		// object before any mutation is allowed.
		if role.path == r.StagingPath && (r.Phase == PhaseActivationPending ||
			r.Phase == PhaseRollbackPending || r.Phase == PhaseRolledBack) {
			if _, err := os.Lstat(role.path); os.IsNotExist(err) {
				continue
			} else if err != nil {
				return err
			}
			if err := matchesPublication(r, role.path); err != nil {
				continue
			}
		}
		if exists, err := realDirectoryExists(role.path); err != nil {
			return err
		} else if exists {
			check := matchesPublication
			if role.old {
				check = matchesBackup
			}
			if err := check(r, role.path); err != nil {
				return err
			}
		}
	}
	if exists, err := realDirectoryExists(r.ActivePath); err != nil {
		return err
	} else if exists {
		old := r.Phase == PhaseIntent || r.Phase == PhaseBackupPending || r.Phase == PhaseRolledBack
		if r.Phase == PhaseRollbackPending && matchesObject(r.ActivePath, r.OldObject) == nil {
			old = true
		}
		check := matchesPublication
		if old {
			check = matchesBackup
		}
		if err := check(r, r.ActivePath); err != nil {
			return err
		}
	}
	return validateRequiredPhysicalRoles(r)
}

// A pending decision also needs its remaining recovery object. Checking only
// present roles would let a missing late backup evade whole-journal preflight.
func validateRequiredPhysicalRoles(r Receipt) error {
	switch r.Phase {
	case PhaseActivated, PhaseCommitPending, PhaseCommitted:
		if r.Operation == OperationSwap {
			if err := matchesPublication(r, r.ActivePath); err != nil {
				return err
			}
		} else if err := requireMissing(r.ActivePath); err != nil {
			return err
		}
		if r.Phase != PhaseActivated {
			// Finalization can already have deleted the proven original backup.
			return nil
		}
	case PhaseRolledBack:
		return requireRollbackResult(r)
	}
	if r.HadActive {
		backup, err := realDirectoryExists(r.BackupPath)
		if err != nil {
			return err
		}
		if backup {
			return matchesBackup(r, r.BackupPath)
		}
		// Before backup rename or after rollback, the original can be active.
		return matchesBackup(r, r.ActivePath)
	}
	return nil
}
func matchesObject(path string, expected *directoryidentity.Entry) error {
	if expected == nil {
		return fmt.Errorf("physical object proof missing for %s", path)
	}
	actual, err := captureObject(context.Background(), path)
	if err != nil {
		return err
	}
	if actual.Scheme != expected.Scheme || actual.VolumeID != expected.VolumeID || actual.ObjectID != expected.ObjectID {
		return fmt.Errorf("physical object changed at %s", path)
	}
	return nil
}

// VerifyRecorded revalidates immutable role proofs without replay or journal writes.
func (manager Manager) VerifyRecorded(r Receipt) error { return manager.validateReceipt(r) }
