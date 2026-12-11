package dirswap

import (
	"context"
	"fmt"
)

func (manager Manager) activate(ctx context.Context, input Input, receipt Receipt) error {
	if err := manager.validateReceipt(receipt); err != nil {
		return err
	}
	if receipt.HadActive {
		if err := matchesBackup(receipt, receipt.BackupPath); err != nil {
			return err
		}
		if err := input.VerifyActive(ctx, receipt.BackupPath); err != nil {
			return fmt.Errorf("verify moved backup: %w", err)
		}
		if err := matchesBackup(receipt, receipt.BackupPath); err != nil {
			return err
		}
	}
	if err := manager.validateReceipt(receipt); err != nil {
		return err
	}
	if receipt.Operation == OperationSwap {
		if err := matchesPublication(receipt, receipt.StagingPath); err != nil {
			return err
		}
		if input.ExpectedPublication.parentIdentity != "" {
			if err := manager.inject(FaultPublicationVerified); err != nil {
				return err
			}
			if err := renamePreparedDirectory(input.ExpectedPublication, receipt.StagingPath, receipt.ActivePath); err != nil {
				return fmt.Errorf("activate prepared staging directory: %w", err)
			}
		} else if err := renameDirectoryExclusive(receipt.StagingPath, receipt.ActivePath); err != nil {
			return fmt.Errorf("activate staged directory: %w", err)
		}
	}
	if err := syncReceiptParents(receipt, receipt.Operation == OperationSwap); err != nil {
		return fmt.Errorf("sync directory swap parents after activation rename: %w", err)
	}
	return nil
}
