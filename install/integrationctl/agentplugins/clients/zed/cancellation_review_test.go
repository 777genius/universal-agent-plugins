package zed

import (
	"context"
	"errors"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestCancelledRemovalReportsNoNativeEffect(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	outcome, err := New().Deactivate(ctx, clients.Env{}, domain.DeactivationRequest{Confirmed: true})
	if !errors.Is(err, context.Canceled) || outcome.NativeEffect != domain.NativeEffectUnchanged || outcome.ExternalRemovalComplete {
		t.Fatalf("pre-write cancellation must close as unchanged: %+v %v", outcome, err)
	}
}
