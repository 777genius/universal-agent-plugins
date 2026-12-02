//go:build windows

package dirswap

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// PRIVATE DIAGNOSTIC ONLY. This runs only AFTER the ORIGINAL SameFile oracle
// has returned false. Never prime a lazy FileInfo or change publication's
// original error/return path. No contents, credentials or environment are read.
func publicationIdentityDiagnostic(path string, named, opened os.FileInfo, file *os.File) {
	defer runtime.KeepAlive(file)
	// Capture concrete cached Go observations before any diagnostic native open.
	report := map[string]any{
		"schema": "private-hermes-original209-publication/v1",
		"path":   path, "path_bytes": len(path), "path_utf16_units": len(utf16.Encode([]rune(path))),
		"original_samefile": false, "named_type": fmt.Sprintf("%T", named),
		"named_cached": fmt.Sprintf("%#v", named), "opened_type": fmt.Sprintf("%T", opened),
		"opened_cached": fmt.Sprintf("%#v", opened), "go": runtime.Version(),
	}
	handle := windows.Handle(file.Fd())
	report["held_native"] = publicationDiagnosticNative(handle)
	report["volume"] = publicationDiagnosticVolume(handle)
	// Raw lookup diagnoses the exact caller path. Prepared lookup separately
	// records existing lexical long-path support; neither affects the oracle.
	raw, rawErr := windows.UTF16PtrFromString(path)
	report["named_raw"] = publicationDiagnosticPath(raw, rawErr)
	prepared, preparedErr := renamePathUTF16(path)
	report["named_existing_long_path_preparation"] = publicationDiagnosticPath(prepared, preparedErr)
	if err := json.NewEncoder(os.Stderr).Encode(report); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "PRIVATE_PUBLICATION_DIAGNOSTIC_ENCODING_ERROR: %v\n", err)
	}
}

func publicationDiagnosticError(err error) any {
	if err == nil {
		return nil
	}
	result := map[string]any{"message": err.Error()}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		result["errno"] = uint64(errno)
	}
	return result
}

func publicationDiagnosticPath(name *uint16, pathErr error) map[string]any {
	if pathErr != nil {
		return map[string]any{"path_error": publicationDiagnosticError(pathErr)}
	}
	handle, err := windows.CreateFile(name, 0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return map[string]any{"open_error": publicationDiagnosticError(err)}
	}
	result := publicationDiagnosticNative(handle)
	result["close_error"] = publicationDiagnosticError(windows.CloseHandle(handle))
	return result
}

func publicationDiagnosticNative(handle windows.Handle) map[string]any {
	var info windows.ByHandleFileInformation
	err := windows.GetFileInformationByHandle(handle, &info)
	result := map[string]any{"by_handle_error": publicationDiagnosticError(err)}
	if err == nil {
		result["volume_serial"] = info.VolumeSerialNumber
		result["file_index_high"], result["file_index_low"] = info.FileIndexHigh, info.FileIndexLow
		result["attributes"], result["links"] = info.FileAttributes, info.NumberOfLinks
	}
	var extended struct {
		VolumeSerial uint64
		FileID       [16]byte
	}
	err = windows.GetFileInformationByHandleEx(handle, windows.FileIdInfo,
		(*byte)(unsafe.Pointer(&extended)), uint32(unsafe.Sizeof(extended)))
	result["file_id_info_error"] = publicationDiagnosticError(err)
	if err == nil {
		result["volume_serial_64"] = extended.VolumeSerial
		result["file_id_128"] = hex.EncodeToString(extended.FileID[:])
	}
	return result
}

func publicationDiagnosticVolume(handle windows.Handle) map[string]any {
	var serial, maxComponent, flags uint32
	var name [256]uint16
	err := windows.GetVolumeInformationByHandle(handle, nil, 0,
		&serial, &maxComponent, &flags, &name[0], uint32(len(name)))
	return map[string]any{
		"error": publicationDiagnosticError(err), "filesystem": windows.UTF16ToString(name[:]),
		"serial": serial, "flags": flags, "max_component": maxComponent,
		"supports_object_ids":      flags&windows.FILE_SUPPORTS_OBJECT_IDS != 0,
		"supports_open_by_file_id": flags&windows.FILE_SUPPORTS_OPEN_BY_FILE_ID != 0,
	}
}
