package tailscale

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestGraceContextOutlivesItsParentByTheGrace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		parent, stop := context.WithCancel(t.Context())
		ctx, cancel := graceContext(parent, time.Minute, 10*time.Second)
		defer cancel()
		stop()
		time.Sleep(9 * time.Second)
		synctest.Wait()
		if ctx.Err() != nil {
			t.Error("ended before the grace was over")
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if ctx.Err() == nil {
			t.Error("still open after the grace")
		}
	})
}
