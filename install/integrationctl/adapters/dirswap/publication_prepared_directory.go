package dirswap

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/directoryidentity"
)

// preparedDirectoryCustody keeps the original parent and staging directory
// objects open from sealing through activation. It is transient: journals
// persist only the identity and content digest.
type preparedDirectoryCustody struct {
	parent       *os.File
	staging      *os.File
	parentPath   string
	stagingName  string
	closeParent  sync.Once
	closeStaging sync.Once
	parentErr    error
	stagingErr   error
}

func (custody *preparedDirectoryCustody) closeStagingHandle() error {
	if custody == nil {
		return nil
	}
	custody.closeStaging.Do(func() {
		if custody.staging != nil {
			custody.stagingErr = custody.staging.Close()
			custody.staging = nil
		}
	})
	return custody.stagingErr
}

func (custody *preparedDirectoryCustody) closeParentHandle() error {
	if custody == nil {
		return nil
	}
	custody.closeParent.Do(func() {
		if custody.parent != nil {
			custody.parentErr = custody.parent.Close()
			custody.parent = nil
		}
	})
	return custody.parentErr
}

func (custody *preparedDirectoryCustody) Close() error {
	return errors.Join(custody.closeStagingHandle(), custody.closeParentHandle())
}

// Close releases the transient handles carried by an ordinary prepared
// directory proof. Call it after Apply/Commit/Rollback has settled. It is a
// no-op for the bounded original-object proof profile.
func (proof PreparedPublication) Close() error {
	if proof.custody == nil {
		return nil
	}
	return proof.custody.Close()
}

func (proof PreparedPublication) hasDirectoryCustody() bool {
	return proof.custody != nil && proof.custody.parent != nil && proof.custody.staging != nil
}

// CapturePreparedDirectory seals an ordinary sibling tree and retains handles
// to the original parent and staging directory. stagedInfo must come from the
// caller's held staging handle; the caller may close that handle after capture.
func CapturePreparedDirectory(path string, parent *os.File, stagedInfo os.FileInfo) (proof PreparedPublication, resultErr error) {
	if parent == nil || stagedInfo == nil || !stagedInfo.IsDir() || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return proof, fmt.Errorf("prepared directory requires held parent and staging identity")
	}
	parentIdentity, err := directoryidentity.LegacyHandleIdentity(parent)
	if err != nil {
		return proof, err
	}
	if err := matchesDirectoryIdentity(filepath.Dir(path), parentIdentity); err != nil {
		return proof, err
	}
	identity, digest, err := publicationProof(path)
	if err != nil {
		return proof, err
	}
	parentHandle, stagingHandle, err := openPreparedDirectoryHandles(path, parent, stagedInfo)
	if err != nil {
		return proof, err
	}
	custody := &preparedDirectoryCustody{
		parent: parentHandle, staging: stagingHandle,
		parentPath: filepath.Dir(path), stagingName: filepath.Base(path),
	}
	defer func() {
		if resultErr != nil {
			resultErr = errors.Join(resultErr, custody.Close())
		}
	}()
	heldParentIdentity, err := directoryidentity.LegacyHandleIdentity(parentHandle)
	if err != nil {
		return proof, err
	}
	heldStagingIdentity, err := directoryidentity.LegacyHandleIdentity(stagingHandle)
	if err != nil {
		return proof, err
	}
	heldStagingInfo, err := stagingHandle.Stat()
	if err != nil {
		return proof, err
	}
	if heldParentIdentity != parentIdentity || heldStagingIdentity != identity || !os.SameFile(stagedInfo, heldStagingInfo) {
		return proof, fmt.Errorf("prepared directory changed while acquiring publication custody")
	}
	if err := matchesDirectoryIdentity(filepath.Dir(path), parentIdentity); err != nil {
		return proof, err
	}
	if err := matchesDirectoryIdentity(path, identity); err != nil {
		return proof, err
	}
	if err := matchesProof(path, identity, digest); err != nil {
		return proof, err
	}
	proof = PreparedPublication{
		identity: identity, digest: digest, parentIdentity: parentIdentity, custody: custody,
	}
	return proof, nil
}

// VerifyDirectoryParent checks both the held parent object and its current
// pathname. A path-only identity check is not sufficient for activation.
func (proof PreparedPublication) VerifyDirectoryParent(path string) error {
	if proof.parentIdentity == "" || proof.identity == "" || proof.digest == "" || !proof.hasDirectoryCustody() {
		return fmt.Errorf("prepared directory publication proof unavailable")
	}
	if filepath.Clean(path) != proof.custody.parentPath {
		return fmt.Errorf("prepared directory publication parent path changed")
	}
	identity, err := directoryidentity.LegacyHandleIdentity(proof.custody.parent)
	if err != nil {
		return err
	}
	if identity != proof.parentIdentity {
		return fmt.Errorf("held prepared directory parent changed")
	}
	return matchesDirectoryIdentity(path, proof.parentIdentity)
}

func (proof PreparedPublication) directoryParentIdentity(path string) (string, error) {
	if proof.parentIdentity == "" {
		return physicalDirectoryIdentity(path)
	}
	if err := proof.VerifyDirectoryParent(path); err != nil {
		return "", err
	}
	return proof.parentIdentity, nil
}

func verifyPreparedDirectoryForRename(proof PreparedPublication, stagingPath, activePath string) (*preparedDirectoryCustody, error) {
	if !proof.hasDirectoryCustody() {
		return nil, fmt.Errorf("prepared directory publication custody unavailable")
	}
	custody := proof.custody
	if filepath.Clean(filepath.Dir(stagingPath)) != custody.parentPath ||
		filepath.Clean(filepath.Dir(activePath)) != custody.parentPath ||
		filepath.Base(stagingPath) != custody.stagingName {
		return nil, fmt.Errorf("prepared directory publication paths changed")
	}
	if err := proof.VerifyDirectoryParent(custody.parentPath); err != nil {
		return nil, err
	}
	identity, err := directoryidentity.LegacyHandleIdentity(custody.staging)
	if err != nil {
		return nil, err
	}
	if identity != proof.identity {
		return nil, fmt.Errorf("held staging directory identity changed")
	}
	if err := matchesDirectoryIdentity(stagingPath, proof.identity); err != nil {
		return nil, fmt.Errorf("staging directory name no longer identifies the sealed object: %w", err)
	}
	if err := matchesProof(stagingPath, proof.identity, proof.digest); err != nil {
		return nil, err
	}
	return custody, nil
}
