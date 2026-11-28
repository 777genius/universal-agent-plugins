package gemini

import (
	"encoding/binary"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Restart enumeration on the held handle; never rely on an exhausted cursor.
func emptyGeminiInventoryDirectory(file *os.File) error {
	var words [8192]uint64
	body := unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), 65536)
	class := uint32(11) // FileIdBothDirectoryRestartInfo
	for round := 0; round < 4; round++ {
		err := windows.GetFileInformationByHandleEx(windows.Handle(file.Fd()), class, &body[0], uint32(len(body)))
		if err == windows.ERROR_FILE_NOT_FOUND && round == 0 {
			info, statErr := file.Stat()
			if statErr == nil && info.IsDir() {
				return nil
			}
		}
		if err == windows.ERROR_NO_MORE_FILES {
			return nil
		}
		if err != nil {
			return err
		}
		if err := geminiInventoryOnlyDotEntries(body); err != nil {
			return err
		}
		class = 10 // FileIdBothDirectoryInfo
	}
	return fmt.Errorf("Gemini registry lease enumeration exceeded bound")
}

func geminiInventoryOnlyDotEntries(body []byte) error {
	for offset := 0; ; {
		if offset%8 != 0 || offset+104 > len(body) {
			return fmt.Errorf("Gemini registry lease directory record is invalid")
		}
		next := int(binary.LittleEndian.Uint32(body[offset:]))
		length := int(binary.LittleEndian.Uint32(body[offset+60:]))
		end := len(body)
		if next != 0 {
			if next < 104 || next%8 != 0 || next > len(body)-offset {
				return fmt.Errorf("Gemini registry lease directory record is invalid")
			}
			end = offset + next
		}
		if (length != 2 && length != 4) || offset+104+length > end ||
			binary.LittleEndian.Uint16(body[offset+104:]) != '.' ||
			length == 4 && binary.LittleEndian.Uint16(body[offset+106:]) != '.' {
			return fmt.Errorf("Gemini registry lease is not empty")
		}
		if next == 0 {
			return nil
		}
		offset = end
	}
}

func unlinkedGeminiInventoryDirectory(file *os.File) error {
	var words [3]uint64
	body := unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), 24)
	if err := windows.GetFileInformationByHandleEx(windows.Handle(file.Fd()), 1, &body[0], uint32(len(body))); err != nil {
		return err
	}
	// FILE_STANDARD_INFO: DeletePending and Directory follow NumberOfLinks.
	if body[20] != 1 || body[21] != 1 {
		return fmt.Errorf("Gemini registry lease was renamed instead of removed")
	}
	return nil
}

func emptyRemovedGeminiInventoryDirectory(file *os.File) error {
	return emptyGeminiInventoryDirectory(file)
}

func observeGeminiInventoryRemoval(file *os.File) (func() error, func(), error) {
	return func() error { return unlinkedGeminiInventoryDirectory(file) }, func() {}, nil
}
