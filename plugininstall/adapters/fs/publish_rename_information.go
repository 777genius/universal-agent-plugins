// This is the native FILE_RENAME_INFORMATION_EX layout from MS-FSCC.
// RootDirectory is always 8 bytes; keeping it as uint64 avoids the 32-bit
// HANDLE layout shifting FileNameLength and FileName four bytes earlier.
package fs

import "unsafe"

type fileRenameInformation struct {
	flags          uint32
	reserved       uint32
	rootDirectory  uint64
	fileNameLength uint32
	fileName       [1]uint16
}

// Keep the wire layout fixed across Windows amd64/arm64/386 and every host
// used for compile-time qualification.
var (
	_ [unsafe.Offsetof(fileRenameInformation{}.rootDirectory) - 8]byte
	_ [8 - unsafe.Offsetof(fileRenameInformation{}.rootDirectory)]byte
	_ [unsafe.Offsetof(fileRenameInformation{}.fileNameLength) - 16]byte
	_ [16 - unsafe.Offsetof(fileRenameInformation{}.fileNameLength)]byte
	_ [unsafe.Offsetof(fileRenameInformation{}.fileName) - 20]byte
	_ [20 - unsafe.Offsetof(fileRenameInformation{}.fileName)]byte
	_ [unsafe.Sizeof(fileRenameInformation{}) - 24]byte
	_ [24 - unsafe.Sizeof(fileRenameInformation{})]byte
)
