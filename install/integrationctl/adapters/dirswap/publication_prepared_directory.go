package dirswap

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/directoryidentity"
)

// CapturePreparedDirectory seals an ordinary sibling tree using the caller's
// held parent and staging directory identities. Unlike the small original-object
// profile, it supports arbitrary bundle trees and replacement of an authorized
// existing destination, using the same tree proof already persisted by dirswap.
func CapturePreparedDirectory(path string, parent, staged *os.File) (PreparedPublication, error) {
	if parent == nil || staged == nil || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return PreparedPublication{}, fmt.Errorf("prepared directory requires held parent and staging handles")
	}
	parentIdentity, err := directoryidentity.LegacyHandleIdentity(parent)
	if err != nil {
		return PreparedPublication{}, err
	}
	stageIdentity, err := directoryidentity.LegacyHandleIdentity(staged)
	if err != nil {
		return PreparedPublication{}, err
	}
	if err := matchesDirectoryIdentity(filepath.Dir(path), parentIdentity); err != nil {
		return PreparedPublication{}, err
	}
	if err := matchesDirectoryIdentity(path, stageIdentity); err != nil {
		return PreparedPublication{}, err
	}
	identity, digest, err := publicationProof(path)
	if err != nil {
		return PreparedPublication{}, err
	}
	if identity != stageIdentity {
		return PreparedPublication{}, fmt.Errorf("prepared staging directory changed during sealing")
	}
	if err := matchesDirectoryIdentity(filepath.Dir(path), parentIdentity); err != nil {
		return PreparedPublication{}, err
	}
	if err := matchesDirectoryIdentity(path, stageIdentity); err != nil {
		return PreparedPublication{}, err
	}
	return PreparedPublication{identity: identity, digest: digest, parentIdentity: parentIdentity}, nil
}

// VerifyDirectoryParent rejects a missing ordinary proof or a changed parent.
// Callers can use this before creating their own operation journal.
func (proof PreparedPublication) VerifyDirectoryParent(path string) error {
	if proof.parentIdentity == "" || proof.identity == "" || proof.digest == "" {
		return fmt.Errorf("prepared directory publication proof unavailable")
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
