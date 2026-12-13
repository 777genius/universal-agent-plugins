package environmentapp

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

type continuationIntentFiles map[string][]byte

func (files continuationIntentFiles) Read(path string) ([]byte, error) {
	body, ok := files[path]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return body, nil
}

func (files continuationIntentFiles) Write(path string, body []byte) error {
	files[path] = body
	return nil
}

func TestContinuationGuardChecksPublishedInputsAroundHostPolicy(t *testing.T) {
	files := continuationIntentFiles{"manifest": []byte("old manifest"), "lock": []byte("old lock")}
	intent := &Intent{ManifestPath: "manifest", LockPath: "lock",
		ManifestBytes: []byte("old manifest"), LockBytes: []byte("old lock"),
		CandidateManifest: []byte("new manifest"), CandidateLock: []byte("new lock")}
	if err := intent.Publish(files); err != nil {
		t.Fatal(err)
	}
	calls := 0
	guard := continuationInputGuard(intent, files, func() error {
		calls++
		return nil
	})
	if err := guard(); err != nil || calls != 1 {
		t.Fatalf("published intent refused: calls=%d err=%v", calls, err)
	}
	files["lock"] = []byte("edited lock")
	if err := guard(); !errors.Is(err, installer.ErrPlanChanged) || calls != 1 {
		t.Fatalf("changed lock reached policy check: calls=%d err=%v", calls, err)
	}
	files["lock"] = intent.LockBytes
	guard = continuationInputGuard(intent, files, func() error {
		files["manifest"] = []byte("edited during policy")
		return nil
	})
	if err := guard(); !errors.Is(err, installer.ErrPlanChanged) {
		t.Fatalf("changed manifest accepted after policy check: %v", err)
	}
}
