package agentpluginscli

import (
	"bytes"
	"context"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
)

type progressLinePanicWriter struct {
	bytes.Buffer
	panics int
}

func (writer *progressLinePanicWriter) Write(value []byte) (int, error) {
	if bytes.Equal(value, []byte("\n")) {
		writer.panics++
		panic("presentation newline failed")
	}
	return writer.Buffer.Write(value)
}

func (writer *progressLinePanicWriter) WriteString(value string) (int, error) {
	return writer.Write([]byte(value))
}

// Diagnostic output itself succeeded. A failure of the additional presentation
// separator must neither escape through the work hook nor replace final facts.
func TestDependencyProgressAddedNewlinePanicIsPresentationOnly(t *testing.T) {
	for _, finishing := range []bool{false, true} {
		writer := &progressLinePanicWriter{}
		actions := []dependencyAction{{Alias: "demo", ClientID: "codex", Action: environment.ActionInstall}}
		board := startSkillsProgressBoard(App{Terminal: true, ErrorOutput: writer}, &options{format: "human", plain: true}, dependencyProgressActions(actions))
		progress := newDependencyProgress(board)
		t.Cleanup(func() { pauseDependencyProgress(progress) })
		guard := dependencyProgressWriter{writer, progress}
		if _, err := guard.Write([]byte("Unterminated diagnostic")); err != nil {
			t.Fatal(err)
		}
		if finishing {
			finishDependencyProgress(progress, actions, nil, context.Canceled)
		} else {
			adapter := &dependencyInstaller{}
			attachDependencyProgress(adapter, progress)
			adapter.onPreparationWork()
		}
		if writer.panics == 0 {
			t.Fatal("writer did not exercise separator failure")
		}
		if !board.board.forcePlain || board.board.live {
			t.Fatal("newline panic did not disable animation")
		}
		pauseDependencyProgress(progress)
		if !bytes.Contains(writer.Bytes(), []byte("Unterminated diagnostic")) {
			t.Fatal("original diagnostic lost")
		}
	}
}
