package dirswap

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

func (manager Manager) receiptRoot() (*os.Root, error) {
	if manager.JournalRoot == nil {
		return nil, nil
	}
	expected, err := filepath.Abs(manager.JournalDir)
	if err != nil {
		return nil, err
	}
	actual, err := filepath.Abs(manager.JournalRoot.Name())
	if err != nil || filepath.Clean(actual) != filepath.Clean(expected) {
		return nil, fmt.Errorf("receipt directory capability differs from journal directory")
	}
	return manager.JournalRoot, nil
}

func (manager Manager) statJournal(operationID string) (os.FileInfo, error) {
	root, err := manager.receiptRoot()
	if err != nil {
		return nil, err
	}
	if root != nil {
		return root.Lstat(operationID + ".json")
	}
	return os.Lstat(manager.journalPath(operationID))
}

func (manager Manager) openJournal(operationID string) (*os.File, error) {
	root, err := manager.receiptRoot()
	if err != nil {
		return nil, err
	}
	if root != nil {
		return root.Open(operationID + ".json")
	}
	return os.OpenInRoot(manager.JournalDir, operationID+".json")
}

func (manager Manager) save(receipt Receipt) error {
	if err := receipt.validatePublicationParent(); err != nil {
		return err
	}
	if err := manager.validatePhysical(receipt); err != nil {
		return err
	}
	root, err := manager.receiptRoot()
	if err != nil {
		return err
	}
	if root == nil {
		if err := os.MkdirAll(manager.JournalDir, 0o700); err != nil {
			return err
		}
	}
	body, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	if root != nil {
		return atomicfile.WriteRoot(root, receipt.OperationID+".json", body, 0o600)
	}
	return atomicfile.Write(manager.journalPath(receipt.OperationID), body, 0o600)
}

func (manager Manager) removeJournal(receipt Receipt) error {
	if err := receipt.validatePublicationParent(); err != nil {
		return err
	}
	root, err := manager.receiptRoot()
	if err != nil {
		return err
	}
	if root != nil {
		err = root.Remove(receipt.OperationID + ".json")
	} else {
		err = os.Remove(manager.journalPath(receipt.OperationID))
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if root != nil {
		return atomicfile.SyncRoot(root)
	}
	return atomicfile.SyncDirectory(manager.JournalDir)
}

func (manager Manager) journalPath(operationID string) string {
	return filepath.Join(manager.JournalDir, operationID+".json")
}

func (manager Manager) readJournalDirectory() ([]os.DirEntry, error) {
	root, err := manager.receiptRoot()
	if err != nil {
		return nil, err
	}
	if root == nil {
		return os.ReadDir(manager.JournalDir)
	}
	directory, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	entries, readErr := directory.ReadDir(-1)
	if err := errors.Join(readErr, directory.Close()); err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	return entries, nil
}
