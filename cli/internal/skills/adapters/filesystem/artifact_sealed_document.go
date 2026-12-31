package filesystem

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

// The durable authority stores this reference independently of the immutable
// document. A document cannot authenticate itself by calculating a new seal.
type artifactDocumentRef struct {
	Name   string `json:"name"`
	FileID string `json:"file_id"`
	SHA256 string `json:"sha256"`
}

func validArtifactDocumentName(name string) bool {
	return len(name) > 0 && len(name) <= 128 && filepath.Base(name) == name && filepath.IsLocal(name) &&
		name != "." && name != ".." && !strings.ContainsAny(name, "/\\:\x00") && strings.HasSuffix(name, ".json")
}

func validateArtifactDocumentRef(ref artifactDocumentRef, limit int64) error {
	if !validArtifactDocumentName(ref.Name) || ref.FileID == "" || len(ref.FileID) > 256 || len(ref.SHA256) != sha256.Size*2 || limit <= 0 || limit > maxObservedArtifactBytes {
		return fmt.Errorf("invalid artifact document reference or limit")
	}
	digest, err := hex.DecodeString(ref.SHA256)
	if err != nil || hex.EncodeToString(digest) != ref.SHA256 {
		return fmt.Errorf("invalid artifact document seal")
	}
	return nil
}

// writeSealedArtifactDocument creates an immutable file through the caller's
// held, independently authorized private state directory. It never replaces or
// adopts an existing name. On an uncertain write it leaves the file intact.
func writeSealedArtifactDocument(root *os.Root, name string, body []byte, limit int64) (artifactDocumentRef, error) {
	if root == nil || !validArtifactDocumentName(name) || limit <= 0 || limit > maxObservedArtifactBytes || int64(len(body)) > limit || len(body) == 0 {
		return artifactDocumentRef{}, fmt.Errorf("invalid artifact document write")
	}
	file, err := root.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return artifactDocumentRef{}, err
	}
	identity, writeErr := writeArtifactDocumentBytes(file, body)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return artifactDocumentRef{}, err
	}
	if err := atomicfile.SyncRoot(root); err != nil {
		return artifactDocumentRef{}, err
	}
	ref := artifactDocumentRef{Name: name, FileID: identity, SHA256: fmt.Sprintf("%x", sha256.Sum256(body))}
	if _, err := readSealedArtifactDocument(root, ref, limit); err != nil {
		return artifactDocumentRef{}, err
	}
	return ref, nil
}

func writeArtifactDocumentBytes(file *os.File, body []byte) (string, error) {
	identity, err := artifactLeafIdentity(file)
	if err != nil {
		return "", err
	}
	n, err := file.Write(body)
	if err != nil || n != len(body) {
		return "", errors.Join(err, io.ErrShortWrite)
	}
	if err := file.Sync(); err != nil {
		return "", err
	}
	after, err := artifactLeafIdentity(file)
	if err != nil || after != identity {
		return "", errors.Join(err, fmt.Errorf("artifact document changed while writing"))
	}
	return identity, nil
}

// readSealedArtifactDocument joins the expected file identity and content seal
// to a bounded stable read from the retained state directory. The state owner
// must verify directory custody/privacy and hold its writer lock separately.
func readSealedArtifactDocument(root *os.Root, ref artifactDocumentRef, limit int64) (_ []byte, resultErr error) {
	if root == nil {
		return nil, fmt.Errorf("artifact document state root is required")
	}
	if err := validateArtifactDocumentRef(ref, limit); err != nil {
		return nil, err
	}
	before, err := root.Lstat(ref.Name)
	if err != nil || !boundedArtifactFile(before) || before.Size() > limit {
		return nil, errors.Join(err, fmt.Errorf("artifact document is not a bounded ordinary file"))
	}
	file, err := atomicfile.OpenRootReadFile(root, ref.Name)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	if err := verifyArtifactDocument(root, ref, file, before); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || int64(len(body)) > limit || int64(len(body)) != before.Size() || ref.SHA256 != fmt.Sprintf("%x", sha256.Sum256(body)) {
		return nil, errors.Join(err, fmt.Errorf("artifact document bytes or original seal differ"))
	}
	if err := verifyArtifactDocument(root, ref, file, before); err != nil {
		return nil, err
	}
	return body, nil
}

func verifyArtifactDocument(root *os.Root, ref artifactDocumentRef, file *os.File, before os.FileInfo) error {
	held, err := file.Stat()
	if err != nil || !sameObservedArtifact(before, held) {
		return errors.Join(err, fmt.Errorf("held artifact document changed"))
	}
	named, err := root.Lstat(ref.Name)
	if err != nil || !sameObservedArtifact(held, named) {
		return errors.Join(err, fmt.Errorf("named artifact document changed"))
	}
	identity, err := artifactLeafIdentity(file)
	if err != nil || identity != ref.FileID {
		return errors.Join(err, fmt.Errorf("artifact document original identity differs"))
	}
	return nil
}

func persistArtifactJournal(root *os.Root, name string, journal domain.ArtifactJournal) (artifactDocumentRef, error) {
	body, _, err := domain.EncodeArtifactJournal(journal)
	if err != nil {
		return artifactDocumentRef{}, err
	}
	return writeSealedArtifactDocument(root, name, body, domain.MaxArtifactJournalBytes)
}

func loadArtifactJournal(root *os.Root, ref artifactDocumentRef, rootID string) (domain.ArtifactJournal, error) {
	body, err := readSealedArtifactDocument(root, ref, domain.MaxArtifactJournalBytes)
	if err != nil {
		return domain.ArtifactJournal{}, err
	}
	return domain.DecodeArtifactJournal(body, rootID, ref.SHA256)
}
