package nativeconfig

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tailscale/hujson"
)

type resolvedFile struct {
	path          string
	body          []byte
	mode          os.FileMode
	exists        bool
	jsonc         bool
	alternatePath string
}

func (kernel Kernel) Apply(req Request) (Receipt, error) {
	receipts, err := kernel.ApplyBatch([]Request{req})
	if err != nil && !IsCommittedCleanup(err) {
		return Receipt{}, err
	}
	if len(receipts) == 0 {
		return Receipt{}, err
	}
	return receipts[0], err
}

// RequireFileIO reports that this kernel can Inspect and Apply. A zero Kernel
// has no FileIO and must not be used as a hide-default on skill-only native
// paths that never call ApplyBatch.
func (kernel Kernel) RequireFileIO() error {
	if kernel.files == nil {
		return fmt.Errorf("native config file IO is required")
	}
	return nil
}

// ApplyBatch validates and renders related MCP entry mutations into one atomic
// replacement. The batch is all-or-none for cooperating agentplugins writers.
// See conditionalFileIO for the unavoidable portable race with clients that do
// not honor the same locks.
func (kernel Kernel) ApplyBatch(requests []Request) (receipts []Receipt, err error) {
	if err := kernel.RequireFileIO(); err != nil {
		return nil, err
	}
	if len(requests) == 0 {
		return nil, nil
	}
	for _, req := range requests {
		if err := validateRequest(req); err != nil {
			return nil, err
		}
		if req.Paths != requests[0].Paths || req.Codec != requests[0].Codec {
			return nil, fmt.Errorf("batched native config requests must share paths and codec")
		}
	}
	if err := kernel.requireDocumentParser(requests[0].Codec); err != nil {
		return nil, err
	}
	acquireLocks := kernel.acquireLocks
	if acquireLocks == nil {
		acquireLocks = kernel.acquireCandidateLocks
	}
	release, err := acquireLocks(requests[0].Paths, requests[0].Codec)
	if err != nil {
		return nil, err
	}
	if release == nil {
		return nil, fmt.Errorf("native config lock acquirer returned no release operation")
	}
	committed := false
	defer func() {
		releaseErr := release()
		if releaseErr == nil {
			return
		}
		cleanupErr := fmt.Errorf("unlock native config: %w", releaseErr)
		if err != nil {
			err = errors.Join(err, cleanupErr)
			return
		}
		if committed {
			err = &CommittedCleanupError{Err: cleanupErr}
			return
		}
		err = cleanupErr
	}()
	file, err := kernel.resolveForCodec(requests[0].Paths, requests[0].Codec)
	if err != nil {
		return nil, err
	}
	var doc *document
	if file.exists {
		doc, err = kernel.parseDocument(file.body, file.jsonc, requests[0].Codec)
	} else {
		doc, err = kernel.newDocument(file.jsonc, requests[0].Codec)
	}
	if err != nil {
		return nil, err
	}
	create := false
	for _, req := range requests {
		create = create || req.Action == ActionAdd
	}
	if requests[0].Codec == CodecOpenCodeV2 {
		for _, req := range requests {
			if req.Action != ActionRemove {
				if err := requireOpenCodeV2Root(doc); err != nil {
					return nil, err
				}
				break
			}
		}
	}
	entries, err := codecCollection(doc, requests[0].Codec, create)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	for _, req := range requests {
		if _, duplicate := seen[req.Name]; duplicate {
			return nil, fmt.Errorf("duplicate native MCP batch entry %q", req.Name)
		}
		seen[req.Name] = struct{}{}
		var current *hujson.ObjectMember
		if entries != nil {
			current, _ = objectMember(entries, req.Name)
		}
		switch req.Action {
		case ActionAdd:
			if current != nil {
				return nil, fmt.Errorf("%w: %s", ErrCollision, req.Name)
			}
			projected, err := projectServer(req.Codec, req.Server, req.Placeholders)
			if err != nil {
				return nil, err
			}
			value, err := jsonValue(projected)
			if err != nil {
				return nil, err
			}
			if req.Codec == CodecZed {
				addZedEntry(entries, req.Name, value)
			} else {
				setEntry(entries, req.Name, value)
			}
		case ActionUpdate:
			if current == nil || verifyReceipt(req.Owned, file.path, req.Codec, req.Name, current) != nil {
				return nil, fmt.Errorf("%w: %s", ErrNotOwned, req.Name)
			}
			projected, err := projectServer(req.Codec, req.Server, req.Placeholders)
			if err != nil {
				return nil, err
			}
			value, err := jsonValue(projected)
			if err != nil {
				return nil, err
			}
			setEntry(entries, req.Name, value)
		case ActionRemove:
			if current == nil || verifyReceipt(req.Owned, file.path, req.Codec, req.Name, current) != nil {
				return nil, fmt.Errorf("%w: %s", ErrNotOwned, req.Name)
			}
			if req.Codec == CodecZed {
				removeZedEntry(entries, req.Name)
			} else {
				removeEntry(entries, req.Name)
			}
		}
	}
	pruneCreatedOpenCodeCollections(doc, requests)
	if requests[0].Codec == CodecOpenCode || requests[0].Codec == CodecOpenCodeV2 {
		proposed := make([]string, 0, len(requests))
		for _, req := range requests {
			if req.Action == ActionAdd || req.Action == ActionUpdate {
				proposed = append(proposed, req.Name)
			}
		}
		if len(proposed) > 0 {
			active, namesErr := openCodeActiveMCPNamesForCodec(entries, requests[0].Codec)
			if namesErr != nil {
				return nil, namesErr
			}
			if requests[0].Codec == CodecOpenCodeV2 {
				activeSet := make(map[string]bool, len(active))
				for _, name := range active {
					activeSet[name] = true
				}
				activeProposed := proposed[:0]
				for _, name := range proposed {
					if activeSet[name] {
						activeProposed = append(activeProposed, name)
					}
				}
				proposed = activeProposed
			}
			proposedSet := make(map[string]bool, len(proposed))
			for _, name := range proposed {
				proposedSet[name] = true
			}
			remaining := active[:0]
			for _, name := range active {
				if !proposedSet[name] {
					remaining = append(remaining, name)
				}
			}
			if err := checkOpenCodeNamespace(remaining, proposed); err != nil {
				return nil, err
			}
		}
	}

	receipts = make([]Receipt, len(requests))
	for index, req := range requests {
		if req.Action == ActionRemove {
			continue
		}
		desired, err := DesiredReceipt(file.path, req.Codec, req.Name, req.Server, req.Placeholders)
		if err != nil {
			return nil, err
		}
		if req.Desired != nil && *req.Desired != desired {
			return nil, fmt.Errorf("native config desired receipt changed before write: %w", ErrConcurrentChange)
		}
		member, _ := objectMember(entries, req.Name)
		actualDigest, err := entryDigest(req.Codec, req.Name, member)
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(actualDigest, desired.Digest) {
			return nil, fmt.Errorf("native config projection differs from desired receipt")
		}
		receipts[index] = desired
	}
	next, err := doc.render()
	if err != nil {
		return nil, err
	}
	if err := kernel.writeVerified(file, requests[0].Codec, next); err != nil {
		return nil, err
	}
	committed = true
	return receipts, nil
}

// Inspect performs a strict read-only ownership check for one native entry.
func (kernel Kernel) Inspect(paths Paths, codec Codec, name string, owned *Receipt) (present bool, exactlyOwned bool, err error) {
	if err := kernel.RequireFileIO(); err != nil {
		return false, false, err
	}
	if strings.TrimSpace(name) == "" {
		return false, false, fmt.Errorf("MCP entry name is required")
	}
	probe := Request{Paths: paths, Codec: codec, Action: ActionAdd, Name: name}
	if err := validateRequest(probe); err != nil {
		return false, false, err
	}
	if err := kernel.requireDocumentParser(codec); err != nil {
		return false, false, err
	}
	file, err := kernel.resolveForCodec(paths, codec)
	if err != nil || !file.exists {
		return false, false, err
	}
	doc, err := kernel.parseDocument(file.body, file.jsonc, codec)
	if err != nil {
		return false, false, err
	}
	entries, err := codecCollection(doc, codec, false)
	if err != nil || entries == nil {
		return false, false, err
	}
	member, _ := objectMember(entries, name)
	if member == nil {
		return false, false, nil
	}
	return true, verifyReceipt(owned, file.path, codec, name, member) == nil, nil
}

func (kernel Kernel) resolve(paths Paths) (resolvedFile, error) {
	jsonPath := filepath.Clean(paths.JSON)
	jsonBody, jsonMode, jsonExists, err := kernel.files.ReadNoFollow(jsonPath)
	if err != nil {
		return resolvedFile{}, err
	}
	var jsoncBody []byte
	var jsoncMode os.FileMode
	var jsoncExists bool
	jsoncPath := ""
	if paths.JSONC != "" {
		jsoncPath = filepath.Clean(paths.JSONC)
		jsoncBody, jsoncMode, jsoncExists, err = kernel.files.ReadNoFollow(jsoncPath)
		if err != nil {
			return resolvedFile{}, err
		}
	}
	if jsonExists && jsoncExists {
		return resolvedFile{}, ErrAmbiguousConfig
	}
	if jsoncExists {
		return resolvedFile{path: jsoncPath, body: jsoncBody, mode: jsoncMode, exists: true, jsonc: true, alternatePath: jsonPath}, nil
	}
	return resolvedFile{path: jsonPath, body: jsonBody, mode: jsonMode, exists: jsonExists, alternatePath: jsoncPath}, nil
}

func (kernel Kernel) writeVerified(file resolvedFile, _ Codec, next []byte) (resultErr error) {
	mode := file.mode
	if !file.exists {
		mode = 0o600
	}
	restore := func() error {
		if file.exists {
			return kernel.compareAndSwap(file.path, next, true, file.body, mode)
		}
		return kernel.removeIfUnchanged(file.path, next)
	}
	if err := kernel.verifyAlternateAbsent(file); err != nil {
		return err
	}
	if err := kernel.compareAndSwap(file.path, file.body, file.exists, next, mode); err != nil {
		if errors.Is(err, ErrConcurrentChange) {
			// A rejected CAS never authorized our write, even if the competing
			// writer chose next. Do not treat equal foreign output as rollback authority.
			return fmt.Errorf("write native config: %w", err)
		}
		return kernel.rollbackIfStillOurs(file, next, restore, fmt.Errorf("write native config: %w", err))
	}
	if err := kernel.verifyAlternateAbsent(file); err != nil {
		return kernel.rollbackIfStillOurs(file, next, restore, err)
	}
	written, _, exists, err := kernel.files.ReadNoFollow(file.path)
	if err != nil || !exists || !bytes.Equal(written, next) {
		verifyErr := err
		if verifyErr == nil {
			verifyErr = fmt.Errorf("written bytes differ from requested bytes")
		}
		return kernel.rollbackIfStillOurs(file, next, restore, fmt.Errorf("verify native config: %w", verifyErr))
	}
	return nil
}

func (kernel Kernel) compareAndSwap(path string, expected []byte, expectedExists bool, next []byte, mode os.FileMode) error {
	if files, ok := kernel.files.(conditionalFileIO); ok {
		return files.CompareAndSwap(path, expected, expectedExists, next, mode)
	}
	current, currentMode, exists, err := kernel.files.ReadNoFollow(path)
	if err != nil {
		return fmt.Errorf("re-read native config at replacement boundary: %w", err)
	}
	if exists != expectedExists || !bytes.Equal(current, expected) || expectedExists && currentMode.Perm() != mode.Perm() {
		return ErrConcurrentChange
	}
	return kernel.files.WriteAtomic(path, next, mode)
}

func (kernel Kernel) removeIfUnchanged(path string, expected []byte) error {
	if files, ok := kernel.files.(conditionalFileIO); ok {
		return files.RemoveIfUnchanged(path, expected)
	}
	current, _, exists, err := kernel.files.ReadNoFollow(path)
	if err != nil {
		return fmt.Errorf("re-read native config at removal boundary: %w", err)
	}
	if !exists || !bytes.Equal(current, expected) {
		return ErrConcurrentChange
	}
	return kernel.files.RemoveNoFollow(path)
}

func (kernel Kernel) verifyAlternateAbsent(file resolvedFile) error {
	if file.alternatePath == "" {
		return nil
	}
	_, _, exists, err := kernel.files.ReadNoFollow(file.alternatePath)
	if err != nil {
		return fmt.Errorf("verify alternate native config: %w", err)
	}
	if exists {
		return ErrAmbiguousConfig
	}
	return nil
}

func (kernel Kernel) rollbackIfStillOurs(file resolvedFile, writtenByUs []byte, restore func() error, primary error) error {
	current, _, exists, readErr := kernel.files.ReadNoFollow(file.path)
	if readErr != nil {
		return errors.Join(primary, fmt.Errorf("rollback skipped because current bytes could not be verified: %w", readErr))
	}
	if exists == file.exists && bytes.Equal(current, file.body) {
		return primary
	}
	if !exists || !bytes.Equal(current, writtenByUs) {
		return errors.Join(primary, fmt.Errorf("rollback skipped because native config is no longer our exact write: %w", ErrConcurrentChange))
	}
	if rollbackErr := restore(); rollbackErr != nil {
		return errors.Join(primary, fmt.Errorf("rollback native config: %w", rollbackErr))
	}
	return fmt.Errorf("native config original bytes restored after failure: %w", primary)
}
