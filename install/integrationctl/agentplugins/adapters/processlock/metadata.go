package processlock

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type metadata struct {
	PID        int    `json:"pid"`
	AcquiredAt string `json:"acquired_at"`
}

func (lock Lock) writeMetadata(file *os.File, path string, opened os.FileInfo) error {
	now := time.Now().UTC()
	if lock.Now != nil {
		now = lock.Now().UTC()
	}
	body, err := json.Marshal(metadata{PID: os.Getpid(), AcquiredAt: now.Format(time.RFC3339Nano)})
	if err != nil {
		return err
	}
	body = append(body, '\n')
	if _, err := verifyLockFile(file, path, opened); err != nil {
		return err
	}
	if err := file.Truncate(0); err != nil {
		return fmt.Errorf("truncate mutation lock metadata: %w", err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		return fmt.Errorf("seek mutation lock metadata: %w", err)
	}
	if _, err := file.Write(body); err != nil {
		return fmt.Errorf("write mutation lock metadata: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync mutation lock metadata: %w", err)
	}
	return nil
}
