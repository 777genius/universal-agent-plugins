package gemini

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	legacyports "github.com/777genius/plugin-kit-ai/install/integrationctl/ports"
)

// Only the official client may settle its startup lease. UAP never removes it.
func runGeminiInventoryCommand(ctx context.Context, env clients.Env, root string, command legacyports.Command) (legacyports.CommandResult, error) {
	selected := len(command.Argv) == 4 && command.Argv[1] == "skills" && command.Argv[2] == "list" && command.Argv[3] == "--all"
	var profile, cwd *geminiInventoryProfile
	if selected {
		var err error
		profile, err = openGeminiInventoryProfile(root)
		if err != nil {
			return legacyports.CommandResult{}, err
		}
		defer func() { _ = profile.root.Close() }()
		cwd, err = openGeminiInventoryProfile(command.Dir)
		if err != nil {
			return legacyports.CommandResult{}, err
		}
		defer func() { _ = cwd.root.Close() }()
	}
	first, err := runGeminiInventoryOnce(ctx, env, command)
	if err != nil {
		return first, err
	}
	if !selected {
		return first, nil
	}
	if err := cwd.validate(); err != nil {
		return first, err
	}
	lease, err := profile.openLease()
	if err != nil || lease == nil {
		return first, err
	}
	defer lease.Close()
	if !first.CleanupComplete {
		return first, &domain.UnclosedClientProbe{Operation: "Gemini registry settlement", Err: fmt.Errorf("native process closure is unproven")}
	}
	return runGeminiSettlement(ctx, env, command, first, profile, cwd, lease)
}

func runGeminiInventoryOnce(ctx context.Context, env clients.Env, command legacyports.Command) (legacyports.CommandResult, error) {
	result, err := shared.RunNativeRegistry(ctx, env.Runner, command)
	if err != nil {
		return result, err
	}
	if result.ExitCode != 0 || len(result.Stdout) > 1<<20 || len(result.Stderr) > 1<<20 {
		return result, fmt.Errorf("gemini native inventory did not complete cleanly")
	}
	return result, nil
}

func runGeminiSettlement(ctx context.Context, env clients.Env, command legacyports.Command, first legacyports.CommandResult, profile, cwd *geminiInventoryProfile, lease *os.File) (legacyports.CommandResult, error) {
	removed, closeObservation, err := observeGeminiInventoryRemoval(lease)
	if err != nil {
		return first, err
	}
	defer closeObservation()
	if err := profile.validateLease(lease); err != nil {
		return first, err
	}
	if err := cwd.validate(); err != nil {
		return first, err
	}
	if err := ctx.Err(); err != nil {
		return first, err
	}
	// Both commands use the original total deadline, executable and environment.
	last, err := shared.RunNativeRegistry(ctx, env.Runner, command)
	if err != nil {
		return last, err
	}
	if !last.CleanupComplete {
		return last, &domain.UnclosedClientProbe{Operation: "Gemini registry settlement", Err: fmt.Errorf("native process closure is unproven")}
	}
	if last.ExitCode != 0 || len(last.Stdout) > 1<<20 || len(last.Stderr) > 1<<20 {
		return last, fmt.Errorf("Gemini registry settlement did not complete cleanly")
	}
	if err := ctx.Err(); err != nil {
		return last, err
	}
	if err := cwd.validate(); err != nil {
		return last, err
	}
	return last, profile.settled(lease, removed)
}

const geminiInventoryLease = "projects.json.lock"

type geminiInventoryProfile struct {
	root      *os.Root
	path      string
	anchor    string
	missing   []string
	ancestors map[string]os.FileInfo
	leaseInfo os.FileInfo
}

func openGeminiInventoryProfile(path string) (*geminiInventoryProfile, error) {
	canonical, err := clients.CanonicalDirectory(path, os.Lstat, filepath.EvalSymlinks)
	if err != nil || canonical != path {
		return nil, fmt.Errorf("Gemini inventory profile is not canonical")
	}
	profile := &geminiInventoryProfile{path: path, anchor: path, ancestors: map[string]os.FileInfo{}}
	for {
		_, err := os.Lstat(profile.anchor)
		if err == nil {
			break
		}
		if !os.IsNotExist(err) || filepath.Dir(profile.anchor) == profile.anchor {
			return nil, fmt.Errorf("Gemini inventory ancestor is unavailable")
		}
		profile.missing = append([]string{filepath.Base(profile.anchor)}, profile.missing...)
		profile.anchor = filepath.Dir(profile.anchor)
	}
	for current := profile.anchor; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("Gemini inventory ancestor is not ordinary")
		}
		profile.ancestors[current] = info
		if filepath.Dir(current) == current {
			break
		}
	}
	profile.root, err = os.OpenRoot(profile.anchor)
	if err != nil {
		return nil, err
	}
	if err := profile.validate(); err != nil {
		profile.root.Close()
		return nil, err
	}
	return profile, nil
}

// Observe native-created directories relative to the original held ancestor.
// UAP does not create a missing profile or recapture authority through aliases.
func (profile *geminiInventoryProfile) observeCreated() error {
	if err := profile.validate(); err != nil {
		return err
	}
	for len(profile.missing) > 0 {
		name := profile.missing[0]
		before, err := profile.root.Lstat(name)
		if os.IsNotExist(err) {
			// An unchanged missing suffix proves there is no selected lease.
			if err := profile.validate(); err != nil {
				return err
			}
			if _, err := profile.root.Lstat(name); os.IsNotExist(err) {
				return nil
			}
			return fmt.Errorf("Gemini missing profile changed during observation")
		}
		if err != nil || !before.IsDir() || before.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("Gemini native-created profile is not ordinary")
		}
		child, err := profile.root.OpenRoot(name)
		if err != nil {
			return err
		}
		held, statErr := child.Stat(".")
		after, namedErr := profile.root.Lstat(name)
		if statErr != nil || namedErr != nil || !os.SameFile(before, held) || !os.SameFile(held, after) || before.Mode() != held.Mode() || held.Mode() != after.Mode() {
			child.Close()
			return fmt.Errorf("Gemini native-created profile changed during observation")
		}
		profile.root.Close()
		profile.root = child
		profile.anchor = filepath.Join(profile.anchor, name)
		profile.ancestors[profile.anchor] = held
		profile.missing = profile.missing[1:]
		if err := profile.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (profile *geminiInventoryProfile) validate() error {
	for path, before := range profile.ancestors {
		after, err := os.Lstat(path)
		if err != nil || !after.IsDir() || after.Mode()&os.ModeSymlink != 0 ||
			!os.SameFile(before, after) || before.Mode() != after.Mode() {
			return fmt.Errorf("Gemini inventory profile ancestry changed")
		}
	}
	held, err := profile.root.Stat(".")
	if err != nil || !os.SameFile(profile.ancestors[profile.anchor], held) || profile.ancestors[profile.anchor].Mode() != held.Mode() {
		return fmt.Errorf("Gemini held inventory profile changed")
	}
	return nil
}

func (profile *geminiInventoryProfile) openLease() (*os.File, error) {
	if err := profile.observeCreated(); err != nil {
		return nil, err
	}
	if len(profile.missing) > 0 {
		return nil, profile.validate()
	}
	before, err := profile.root.Lstat(geminiInventoryLease)
	if os.IsNotExist(err) {
		return nil, profile.validate()
	}
	if err != nil || !before.IsDir() || before.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("Gemini registry lease is not an ordinary directory")
	}
	// Root.Open uses delete sharing on Windows and anchors the lookup to this root.
	directory, err := profile.root.OpenRoot(geminiInventoryLease)
	if err != nil {
		return nil, err
	}
	held, err := directory.Open(".")
	closeErr := directory.Close()
	if err != nil || closeErr != nil {
		if held != nil {
			held.Close()
		}
		return nil, fmt.Errorf("Gemini registry directory acquisition failed")
	}
	opened, err := held.Stat()
	if err != nil || !os.SameFile(before, opened) || before.Mode() != opened.Mode() {
		held.Close()
		return nil, fmt.Errorf("Gemini registry lease changed while opening")
	}
	profile.leaseInfo = opened
	if err := profile.validateLease(held); err != nil {
		held.Close()
		return nil, err
	}
	return held, nil
}

func (profile *geminiInventoryProfile) validateLease(held *os.File) error {
	if err := profile.validate(); err != nil {
		return err
	}
	opened, err := held.Stat()
	named, namedErr := profile.root.Lstat(geminiInventoryLease)
	if err != nil || namedErr != nil || !named.IsDir() || named.Mode()&os.ModeSymlink != 0 ||
		!os.SameFile(opened, named) || opened.Mode() != named.Mode() ||
		profile.leaseInfo == nil || !os.SameFile(profile.leaseInfo, opened) || profile.leaseInfo.Mode() != opened.Mode() {
		return fmt.Errorf("Gemini registry lease namespace changed")
	}
	if err := emptyGeminiInventoryDirectory(held); err != nil {
		return err
	}
	return profile.validate()
}

func (profile *geminiInventoryProfile) settled(held *os.File, removed func() error) error {
	if err := profile.validate(); err != nil {
		return err
	}
	if _, err := profile.root.Lstat(geminiInventoryLease); !os.IsNotExist(err) {
		return fmt.Errorf("Gemini registry lease survives native settlement")
	}
	after, err := held.Stat()
	if err != nil || !os.SameFile(profile.leaseInfo, after) || profile.leaseInfo.Mode() != after.Mode() {
		return fmt.Errorf("Gemini held registry lease identity changed")
	}
	if err := removed(); err != nil {
		return err
	}
	if err := emptyRemovedGeminiInventoryDirectory(held); err != nil {
		return err
	}
	return profile.validate()
}
