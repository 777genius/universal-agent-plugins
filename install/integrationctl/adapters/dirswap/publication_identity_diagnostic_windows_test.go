//go:build windows

package dirswap

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Private diagnostic only. It exercises publicationProof from the current checkout;
// actual publicationProof failure remains a failing test, never a capability PASS.
func TestPublicationIdentityWindowsDiagnostic(t *testing.T) {
	if runtime.Version() != "go1.26.11" || os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted" {
		t.Fatal("requires exact Go 1.26.11 on a disposable GitHub-hosted Windows runner")
	}
	report := map[string]any{
		"schema": "private-publication-identity-diagnostic/v1",
		"go":     runtime.Version(), "goos": runtime.GOOS, "goarch": runtime.GOARCH,
		"source_sha":                        os.Getenv("GITHUB_SHA"),
		"original_hermes_stat_fields_known": false,
		"image_os":                          os.Getenv("ImageOS"), "image_version": os.Getenv("ImageVersion"),
		"windows_build": windows.RtlGetVersion().BuildNumber,
	}
	var observations []map[string]any
	defer func() {
		report["observations"], report["test_failed"] = observations, t.Failed()
		body, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			t.Error(err)
			return
		}
		t.Log("PRIVATE_DIAGNOSTIC_JSON=" + string(body))
		if path := os.Getenv("PUBLICATION_DIAGNOSTIC_REPORT"); path != "" {
			if err := os.WriteFile(path, append(body, '\n'), 0o600); err != nil {
				t.Error(err)
			}
		}
	}()
	locations := []struct{ label, base string }{
		{"user-profile", os.Getenv("USERPROFILE")},
		{"runner-temp", os.Getenv("RUNNER_TEMP")},
		{"workspace", os.Getenv("GITHUB_WORKSPACE")},
	}
	seen := map[string]bool{}
	for _, location := range locations {
		base := location.base
		if base == "" || !filepath.IsAbs(base) {
			t.Errorf("%s: missing absolute owned fixture location", location.label)
			continue
		}
		seen[strings.ToUpper(filepath.VolumeName(base))] = true
		observations = append(observations, diagnosticOwnedFixture(t, location.label, base))
	}
	// Cover any additional writable fixed drive without touching existing files.
	// Inability to create this optional fixture is recorded as not-tested, not PASS.
	drives, err := windows.GetLogicalDrives()
	report["drive_inventory_error"] = diagnosticError(err)
	if err == nil {
		for letter := byte('C'); letter <= 'Z'; letter++ {
			if drives&(1<<uint(letter-'A')) == 0 {
				continue
			}
			base := string(letter) + ":\\"
			ptr, pointerErr := windows.UTF16PtrFromString(base)
			if pointerErr != nil || windows.GetDriveType(ptr) != windows.DRIVE_FIXED ||
				seen[strings.ToUpper(filepath.VolumeName(base))] {
				continue
			}
			observations = append(observations, diagnosticOwnedFixture(t, "additional-fixed-drive", base))
		}
	}
}

func diagnosticOwnedFixture(t *testing.T, label, base string) map[string]any {
	t.Helper()
	out := map[string]any{"location": label, "drive": filepath.VolumeName(base)}
	root, err := os.MkdirTemp(base, "uap-file-identity-TEST-")
	if err != nil {
		out["fixture_status"], out["error"] = "not-tested", diagnosticError(err)
		if label != "additional-fixed-drive" {
			t.Errorf("%s: fresh fixture unavailable: %v", label, err)
		}
		return out
	}
	defer func() {
		if err := os.RemoveAll(root); err != nil {
			t.Errorf("%s: owned fixture cleanup: %v", label, err)
		}
	}()
	out["fixture_status"] = "created-owned-fresh"
	path := filepath.Join(root, "ordinary.txt")
	if err := os.WriteFile(path, []byte("private identity diagnostic\n"), 0o600); err != nil {
		t.Errorf("%s: write owned fixture: %v", label, err)
		out["write_error"] = diagnosticError(err)
		return out
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 {
		t.Errorf("%s: read owned fixture: %v", label, err)
		return out
	}
	enumerated, err := entries[0].Info()
	if err != nil {
		t.Errorf("%s: DirEntry.Info: %v", label, err)
		return out
	}
	out["direntry_info_before_open"] = diagnosticGoInfo(enumerated)
	out["separate_pre_reader_enumeration_witness_join"] = diagnosticPreReaderJoin(t, root, path)
	file, err := os.Open(path)
	if err != nil {
		t.Errorf("%s: open ordinary file: %v", label, err)
		return out
	}
	opened, statErr := file.Stat()
	if statErr != nil {
		_ = file.Close()
		t.Errorf("%s: held f.Stat: %v", label, statErr)
		return out
	}
	out["held_fstat_before_comparison"] = diagnosticGoInfo(opened)
	out["volume"] = diagnosticVolume(windows.Handle(file.Fd()))
	heldNative := diagnosticNativeInfo(windows.Handle(file.Fd()))
	exclusive := diagnosticPathIdentity(path, 0)
	shared := diagnosticPathIdentity(path, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE)
	out["held_native_identity"], out["go_loadFileId_exact_exclusive_open"] = heldNative, exclusive
	out["compatible_shared_metadata_open"] = shared
	heldSame := os.SameFile(enumerated, opened)
	out["samefile_with_reader_open"] = heldSame
	out["old_primitive_counterfactual"] = diagnosticCounterfactual("direntry-info-enumeration", heldNative, exclusive, shared, heldSame)
	out["direntry_info_after_comparison"] = diagnosticGoInfo(enumerated)
	if err := file.Close(); err != nil {
		t.Errorf("%s: close reader: %v", label, err)
	}
	closedSame := os.SameFile(enumerated, opened)
	out["samefile_after_reader_close"] = closedSame
	out["direntry_info_after_reader_close"] = diagnosticGoInfo(enumerated)
	out["lstat_fallback_counterfactual"] = diagnosticLstatCounterfactual(t, path)
	if !closedSame {
		t.Errorf("%s: ordinary file identity unavailable even after closing own reader", label)
	}
	identity, digest, proofErr := publicationProof(root)
	out["current_checkout_publication_proof"] = map[string]any{
		"root_identity": identity, "digest": digest, "error": diagnosticError(proofErr),
	}
	if proofErr != nil {
		t.Errorf("%s: current-checkout ordinary-file publicationProof: %v", label, proofErr)
	}
	if !heldSame {
		out["observation"] = "ordinary-file-samefile-false-with-own-reader"
	} else {
		out["observation"] = "ordinary-file-samefile-true-on-this-volume"
	}

	// Prime the ORIGINAL identity with no reader, then actually replace its name
	// using a new inode containing the same bytes. A constant-true comparison
	// must not pass this negative control.
	original, err := os.Stat(path)
	if err != nil || !os.SameFile(original, original) {
		t.Errorf("%s: cannot seal original identity before negative control: %v", label, err)
		return out
	}
	out["negative_original_identity"] = diagnosticGoInfo(original)
	replacement := filepath.Join(root, "replacement.txt")
	if err := os.WriteFile(replacement, []byte("private identity diagnostic\n"), 0o600); err != nil {
		t.Errorf("%s: create negative replacement: %v", label, err)
		return out
	}
	if err := os.Rename(path, filepath.Join(root, "original-held-name.txt")); err != nil {
		t.Errorf("%s: move original in negative control: %v", label, err)
		return out
	}
	if err := os.Rename(replacement, path); err != nil {
		t.Errorf("%s: activate actual negative replacement: %v", label, err)
		return out
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Errorf("%s: stat actual replacement: %v", label, err)
		return out
	}
	replacedSame := os.SameFile(original, after)
	out["actual_replacement_detected"] = !replacedSame
	out["negative_replacement_identity"] = diagnosticGoInfo(after)
	out["negative_replacement_native_identity"] = diagnosticPathIdentity(path,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE)
	if replacedSame {
		t.Errorf("%s: actual same-byte replacement was NOT detected", label)
	}
	return out
}

func diagnosticGoInfo(info os.FileInfo) map[string]any {
	out := map[string]any{
		"size": info.Size(), "mode": fmt.Sprint(info.Mode()), "regular": info.Mode().IsRegular(),
	}
	value := reflect.ValueOf(info)
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	// Numeric-only Go implementation state explains whether enumeration supplied
	// IDs. Never print fileStat.path, arbitrary structs, file contents or profiles.
	if value.Kind() == reflect.Struct {
		for _, name := range []string{"vol", "idxhi", "idxlo", "filetype"} {
			field := value.FieldByName(name)
			if field.IsValid() && field.CanUint() {
				out[name] = field.Uint()
			}
		}
		path := value.FieldByName("path")
		if path.IsValid() && path.Kind() == reflect.String {
			out["lazy_path_present"] = path.Len() != 0
		}
	}
	return out
}

func diagnosticError(err error) any {
	if err == nil {
		return nil
	}
	var errno syscall.Errno
	out := map[string]any{"message": err.Error()}
	if errors.As(err, &errno) {
		out["errno"] = uint64(errno)
	}
	return out
}

func diagnosticPathIdentity(path string, share uint32) map[string]any {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return map[string]any{"error": diagnosticError(err)}
	}
	handle, err := windows.CreateFile(ptr, 0, share, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return map[string]any{"share_mode": share, "error": diagnosticError(err)}
	}
	defer windows.CloseHandle(handle)
	out := diagnosticNativeInfo(handle)
	out["share_mode"] = share
	return out
}

func diagnosticNativeInfo(handle windows.Handle) map[string]any {
	var info windows.ByHandleFileInformation
	err := windows.GetFileInformationByHandle(handle, &info)
	out := map[string]any{"by_handle_error": diagnosticError(err)}
	if err == nil {
		out["volume_serial"] = info.VolumeSerialNumber
		out["file_index_high"], out["file_index_low"] = info.FileIndexHigh, info.FileIndexLow
		out["attributes"], out["links"] = info.FileAttributes, info.NumberOfLinks
	}
	var extended struct {
		VolumeSerial uint64
		FileID       [16]byte
	}
	err = windows.GetFileInformationByHandleEx(handle, windows.FileIdInfo,
		(*byte)(unsafe.Pointer(&extended)), uint32(unsafe.Sizeof(extended)))
	out["file_id_info_error"] = diagnosticError(err)
	if err == nil {
		out["volume_serial_64"] = extended.VolumeSerial
		out["file_id_128"] = hex.EncodeToString(extended.FileID[:])
	}
	return out
}

func diagnosticVolume(handle windows.Handle) map[string]any {
	var serial, maxComponent, flags uint32
	var name [256]uint16
	err := windows.GetVolumeInformationByHandle(handle, nil, 0,
		&serial, &maxComponent, &flags, &name[0], uint32(len(name)))
	return map[string]any{
		"error": diagnosticError(err), "filesystem": windows.UTF16ToString(name[:]),
		"serial": serial, "flags": flags, "max_component": maxComponent,
		"supports_open_by_file_id_flag": flags&windows.FILE_SUPPORTS_OPEN_BY_FILE_ID != 0,
	}
}

// Use a SEPARATE enumeration so this counterfactual never primes the baseline.
func diagnosticPreReaderJoin(t *testing.T, root, path string) map[string]any {
	t.Helper()
	out := map[string]any{}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 {
		t.Errorf("fresh counterfactual enumeration: %v", err)
		return out
	}
	info, err := entries[0].Info()
	if err != nil {
		t.Errorf("fresh counterfactual entry.Info: %v", err)
		return out
	}
	out["enumerated_before_join"] = diagnosticGoInfo(info)
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Error(err)
		return out
	}
	handle, err := windows.CreateFile(ptr, 0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	out["open_error"] = diagnosticError(err)
	if err != nil {
		t.Errorf("pre-reader metadata handle: %v", err)
		return out
	}
	file := os.NewFile(uintptr(handle), path)
	defer file.Close()
	witness, err := file.Stat()
	out["stat_error"] = diagnosticError(err)
	if err != nil {
		t.Errorf("pre-reader metadata stat: %v", err)
		return out
	}
	out["witness_before_join"] = diagnosticGoInfo(witness)
	out["native_witness"] = diagnosticNativeInfo(handle)
	out["samefile_before_reader"] = os.SameFile(info, witness)
	out["enumerated_after_join"] = diagnosticGoInfo(info)
	return out
}

func diagnosticIdentity64(info map[string]any) (string, bool) {
	volume, volumeOK := info["volume_serial"].(uint32)
	high, highOK := info["file_index_high"].(uint32)
	low, lowOK := info["file_index_low"].(uint32)
	valid := volumeOK && highOK && lowOK && info["by_handle_error"] == nil && (high != 0 || low != 0)
	return fmt.Sprintf("%08x:%08x%08x", volume, high, low), valid
}

func diagnosticCounterfactual(primitive string, held, exclusive, shared map[string]any, goSame bool) map[string]any {
	heldID, heldValid := diagnosticIdentity64(held)
	sharedID, sharedValid := diagnosticIdentity64(shared)
	joined := heldValid && sharedValid && heldID == sharedID
	exclusiveError, _ := exclusive["error"].(map[string]any)
	sharingConflict := exclusiveError["errno"] == uint64(windows.ERROR_SHARING_VIOLATION)
	classification := "counterfactual-not-established"
	if joined && !goSame && sharingConflict {
		classification = "own-reader-exclusive-metadata-conflict-established"
	}
	return map[string]any{
		"primitive": primitive, "classification": classification,
		"native_identity_64_join_verified": joined, "go_samefile_false": !goSame,
		"exclusive_metadata_open_errno_32":  sharingConflict,
		"original_hermes_stat_fields_known": false,
	}
}

// Real Lstat observation, untouched until the ordinary data reader is open.
// This isolates Go's fallback class even when enumeration already supplies IDs.
// The observation is never represented as knowledge of the failed Hermes stat.
func diagnosticLstatCounterfactual(t *testing.T, path string) map[string]any {
	t.Helper()
	out := map[string]any{"primitive": "os.Lstat-real-Go-lazy-fallback-class",
		"original_hermes_stat_fields_known": false}
	lstat, err := os.Lstat(path)
	if err != nil {
		t.Errorf("owned Lstat counterfactual: %v", err)
		out["lstat_error"] = diagnosticError(err)
		return out
	}
	out["lstat_before_reader"] = diagnosticGoInfo(lstat)
	file, err := os.Open(path)
	if err != nil {
		t.Errorf("owned Lstat reader: %v", err)
		out["reader_error"] = diagnosticError(err)
		return out
	}
	opened, err := file.Stat()
	if err != nil {
		_ = file.Close()
		t.Errorf("owned Lstat held stat: %v", err)
		out["fstat_error"] = diagnosticError(err)
		return out
	}
	held := diagnosticNativeInfo(windows.Handle(file.Fd()))
	exclusive := diagnosticPathIdentity(path, 0)
	shared := diagnosticPathIdentity(path, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE)
	same := os.SameFile(lstat, opened)
	out["held_native_identity"], out["go_loadFileId_exact_exclusive_open"] = held, exclusive
	out["compatible_shared_metadata_open"] = shared
	out["samefile_with_reader_open"] = same
	out["lstat_after_comparison"] = diagnosticGoInfo(lstat)
	out["counterfactual"] = diagnosticCounterfactual("os.Lstat-real-Go-lazy-fallback-class", held, exclusive, shared, same)
	if err := file.Close(); err != nil {
		t.Errorf("close owned Lstat reader: %v", err)
	}
	out["samefile_after_reader_close"] = os.SameFile(lstat, opened)
	out["lstat_after_reader_close"] = diagnosticGoInfo(lstat)
	return out
}
