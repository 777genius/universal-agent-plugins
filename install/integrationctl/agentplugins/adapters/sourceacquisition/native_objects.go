package sourceacquisition

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"path/filepath"
	"sort"

	"golang.org/x/sync/errgroup"
)

func (a Acquirer) checkoutGitPackage(ctx context.Context, root, endpoint, repository, revision, subpath string, tree []byte, native bool, run func(...string) ([]byte, error)) error {
	if native && subpath != "" {
		if err := a.hydrateNativeCheckout(ctx, root, endpoint, revision, subpath, tree, run); err != nil {
			return gitReadFailure(err, repository, revision, "read selected Git objects")
		}
	}
	if _, err := run("-C", root, "checkout", "--quiet", "--detach", revision); err != nil {
		return gitReadFailure(err, repository, revision, "checkout immutable revision")
	}
	return nil
}

// hydrateNativeCheckout fetches object bytes under native authentication, not
// worktree filters. The subsequent checkout keeps its isolated configuration.
func (a Acquirer) hydrateNativeCheckout(ctx context.Context, root, endpoint, revision, subpath string, selected []byte, run func(...string) ([]byte, error)) error {
	objects, err := nativeCheckoutObjects(root, revision, subpath, selected, run)
	if err != nil {
		return err
	}
	pending, child := errgroup.WithContext(ctx)
	pending.SetLimit(6)
	for _, object := range objects {
		pending.Go(func() error {
			if err := child.Err(); err != nil {
				return err
			}
			_, err := a.runner().Run(child, Command{
				Dir: filepath.Dir(root), Args: []string{"-C", root, "cat-file", "-s", object},
				MaxOutputBytes: 128, NativeCredentials: true, mappedLocal: a.mappedLocalEndpoint(endpoint),
			})
			return err
		})
	}
	return pending.Wait()
}

// Cone checkout also materializes files directly in the root and each ancestor
// of the selected directory. Include those objects without fetching sibling
// subtrees. Git still owns checkout, attributes, modes and symlink semantics.
func nativeCheckoutObjects(root, revision, subpath string, selected []byte, run func(...string) ([]byte, error)) ([]string, error) {
	objects := make(map[string]bool)
	if err := addCheckoutBlobObjects(objects, selected); err != nil {
		return nil, err
	}
	if subpath != "" {
		for directory := path.Dir(subpath); ; directory = path.Dir(directory) {
			object := revision
			if directory != "." {
				object += ":" + directory
			}
			tree, err := run("-C", root, "ls-tree", "-z", object)
			if err != nil {
				return nil, err
			}
			if err = addCheckoutBlobObjects(objects, tree); err != nil {
				return nil, err
			}
			if directory == "." {
				break
			}
		}
	}
	result := make([]string, 0, len(objects))
	for object := range objects {
		result = append(result, object)
	}
	sort.Strings(result)
	return result, nil
}

func addCheckoutBlobObjects(objects map[string]bool, tree []byte) error {
	for _, record := range bytes.Split(tree, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		metadata, _, ok := bytes.Cut(record, []byte{'\t'})
		fields := bytes.Fields(metadata)
		if !ok || len(fields) != 3 || !fullSHA.Match(fields[2]) {
			return fmt.Errorf("invalid checkout object metadata")
		}
		if string(fields[1]) == "blob" {
			objects[string(fields[2])] = true
		}
	}
	return nil
}
