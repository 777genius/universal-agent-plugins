package claude

import (
	"path/filepath"
	"testing"
)

func TestListingSkipsUnloadedSkillsDirRowWithEmptyPath(t *testing.T) {
	active := filepath.Join(t.TempDir(), "claude-config", "skills", "demo-managed")
	managed := `{"id":"demo@skills-dir","version":"1.0.0","scope":"user","enabled":true,"installPath":"` + active + `"}`
	unloaded := `{"id":"other-11ab@skills-dir","version":"unknown","scope":"user","enabled":false,"installPath":"","errors":["Not loaded"]}`
	noErrors := `{"id":"other-11ab@skills-dir","version":"unknown","scope":"user","enabled":false,"installPath":""}`
	for name, test := range map[string]struct {
		body string
		want ListStatus
	}{
		"unloaded row alongside managed": {"[" + unloaded + "," + managed + "]", StatusInstalled},
		"unloaded row only":              {"[" + unloaded + "]", StatusAbsent},
		"duplicate unloaded row":         {"[" + unloaded + "," + unloaded + "]", StatusUnknown},
		"empty path without errors":      {"[" + noErrors + "]", StatusUnknown},
	} {
		t.Run(name, func(t *testing.T) {
			if got := PluginStatusFromList([]byte(test.body), "demo", active); got != test.want {
				t.Fatalf("status=%d want=%d", got, test.want)
			}
		})
	}
}
