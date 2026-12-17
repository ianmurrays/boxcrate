package e2e

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/daemon"
	"github.com/ianmurrays/boxcrate/internal/mesh/meshfake"
	"github.com/ianmurrays/boxcrate/internal/vm"
)

func withRetry(_ *H, o *daemon.Options) { o.RetryAfter = 5 * time.Millisecond }

// eventually waits for ok, which the daemon's retry makes true.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("never: %s", what)
		}
	}
}

func TestAMeshThatWasDownAtStartComesBackWithoutARestart(t *testing.T) {
	h := Start(t, WithNetBirdProxy(), withRetry, func(h *H, _ *daemon.Options) { h.NetBird.Fail = errors.New("overflow") })
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)

	h.NetBird.Recover()

	eventually(t, "vm1's NetBird URLs in ls", func() bool {
		out := h.SSH("ls").Stdout
		return strings.Contains(out, "http://vm1.netbird.test") && strings.Contains(out, "https://vm1."+ProxyDomain)
	})
	if devs := h.NetBird.Devices(); !slices.Equal(devs, []string{"boxcrate", "vm1"}) {
		t.Errorf("netbird devices %v", devs)
	}
	if _, body := h.GetOn(h.NetBird, "http://vm1.netbird.test/"); body != "port 8000 /" {
		t.Errorf("NetBird URL: %q", body)
	}
	if h.NetBird.Addr("boxcrate", ":22") == "" {
		t.Error("the Lobby does not listen on NetBird")
	}
	if r := h.SSH("rm", "vm1"); r.Exit != 0 {
		t.Fatalf("rm: %+v", r)
	}
	if devs := h.NetBird.Devices(); !slices.Equal(devs, []string{"boxcrate"}) {
		t.Errorf("netbird devices after rm %v", devs)
	}
}

func TestAPublicVMWhoseMeshWasDownAtStartIsPublishedAgain(t *testing.T) {
	h := Start(t, WithNetBird(), WithFunnel(), withRetry)
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)
	if r := h.SSH("share", "set-public", "vm1"); r.Exit != 0 {
		t.Fatalf("set-public: %+v", r)
	}
	h.Mesh.Fail = errors.New("tailscale is down")
	if err := h.RestartWith(t, h.Mesh, h.NetBird); err != nil {
		t.Fatal(err)
	}

	h.Mesh.Recover()

	eventually(t, "vm1's Public URL", func() bool {
		resp, err := h.Outside().Get("https://vm1.tailscale.test/")
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
}

func TestAVMsDeviceThatFailedAtStartIsJoinedLater(t *testing.T) {
	h := Start(t, WithNetBird(), withRetry)
	h.SSH("new", "vm1")
	h.NetBird.Taken("vm1")
	if err := h.RestartWith(t, h.Mesh, h.NetBird); err != nil {
		t.Fatal(err)
	}

	h.NetBird.Recover()

	eventually(t, "vm1 on NetBird", func() bool { return slices.Contains(h.NetBird.Devices(), "vm1") })
}

func TestCloseWaitsForARetryInProgress(t *testing.T) {
	h := Start(t, WithNetBird(), withRetry, func(h *H, _ *daemon.Options) { h.NetBird.Fail = errors.New("overflow") })
	reached, release := h.NetBird.Hold("boxcrate")
	h.NetBird.Recover()
	<-reached

	closed := make(chan error)
	go func() { closed <- h.daemon.Close() }()
	release()
	if err := <-closed; err != nil {
		t.Error(err)
	}
	h.daemon = nil
	if devs := h.NetBird.Devices(); len(devs) != 0 {
		t.Errorf("left on NetBird: %v", devs)
	}
}

func TestSetPrivateThatFailedOnTheNetBirdAPIIsFinishedLater(t *testing.T) {
	h := Start(t, WithNetBirdProxy(), WithNetBirdPublisher(), withRetry)
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)
	h.SSH("share", "set-public", "vm1")
	h.NetBirdAPI.FailUpdate = errors.New("api down")
	if r := h.SSH("share", "set-private", "vm1"); r.Exit == 0 {
		t.Fatalf("set-private with the API down: %+v", r)
	}

	h.NetBirdAPI.Recover()

	eventually(t, "the NetBird login on vm1's URL", func() bool {
		status, _, _ := h.NetBirdAPI.Fetch(t, "https://vm1."+ProxyDomain+"/", false)
		return status == http.StatusFound
	})
}

func TestAServiceThatCouldNotBeDeletedWhenNetBirdWasTurnedOffIsDeletedLater(t *testing.T) {
	h := Start(t, WithNetBirdProxy(), withRetry)
	h.SSH("new", "vm1")
	h.NetBirdAPI.FailDelete = errors.New("api down")
	if err := h.RestartWith(t, h.Mesh); err != nil {
		t.Fatal(err)
	}

	h.NetBirdAPI.Recover()

	eventually(t, "no service", func() bool { return len(h.NetBirdAPI.Services()) == 0 })
}

func TestRmDeletesTheServiceOfAVMMadeBeforeNetBirdWasTurnedOff(t *testing.T) {
	h := Start(t, WithNetBirdProxy())
	h.SSH("new", "vm1")
	h.NetBirdAPI.FailDelete = errors.New("api down")
	if err := h.RestartWith(t, h.Mesh); err != nil {
		t.Fatal(err)
	}

	if r := h.SSH("rm", "vm1"); r.Exit == 0 {
		t.Errorf("rm said it removed vm1, but its service is left: %+v", r)
	}
	h.NetBirdAPI.Recover()
	if r := h.SSH("rm", "vm1"); r.Exit != 0 {
		t.Errorf("rm again: %+v", r)
	}
	if s := h.NetBirdAPI.Services(); len(s) != 0 {
		t.Errorf("left: %+v", s)
	}
}

func TestRetryLeavesAHalfRemovedVMAlone(t *testing.T) {
	h := Start(t, WithNetBirdProxy(), WithFunnel(), withRetry)
	h.SSH("new", "vm1")
	h.SSH("share", "set-public", "vm1")
	h.NetBirdAPI.FailDelete = errors.New("api down")
	if r := h.SSH("rm", "vm1"); r.Exit == 0 {
		t.Fatalf("rm with the API down: %+v", r)
	}

	time.Sleep(100 * time.Millisecond) // 20 retries

	for _, m := range []*meshfake.Mesh{h.Mesh, h.NetBird} {
		if devs := m.Devices(); !slices.Equal(devs, []string{"boxcrate"}) {
			t.Errorf("%s devices %v", m.Name(), devs)
		}
	}
}

// slowCreate holds Create until release is closed, as a long image download does.
type slowCreate struct {
	vm.Backend
	reached, release chan struct{}
}

func (s *slowCreate) Create(ctx context.Context, sp vm.Spec) error {
	close(s.reached)
	<-s.release
	return s.Backend.Create(ctx, sp)
}

func TestALongNewHoldsUpNeitherTheRetryNorClose(t *testing.T) {
	sc := &slowCreate{reached: make(chan struct{}), release: make(chan struct{})}
	h := Start(t, WithNetBird(), withRetry, func(h *H, o *daemon.Options) {
		sc.Backend, o.VMs = o.VMs, sc
		h.NetBird.Fail = errors.New("overflow")
	})
	release := sync.OnceFunc(func() { close(sc.release) })
	defer release()
	done := make(chan struct{})
	go func() { h.Dial(h.OwnerKey, "boxcrate", "new vm1"); close(done) }() // Close cuts the connection
	<-sc.reached
	time.Sleep(50 * time.Millisecond) // a retry is at vm1 now

	h.NetBird.Recover()
	eventually(t, "the Lobby on NetBird", func() bool { return slices.Contains(h.NetBird.Devices(), "boxcrate") })
	closed := make(chan error, 1)
	go func() { closed <- h.daemon.Close() }()
	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Error("Close waits for new")
	}
	release()
	<-done
	h.daemon = nil
}

// slowDelete holds Delete until its context ends or a moment passes, and fails if the context ended.
type slowDelete struct {
	vm.Backend
	reached chan struct{}
}

func (s *slowDelete) Delete(ctx context.Context, name string) error {
	close(s.reached)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(200 * time.Millisecond):
		return s.Backend.Delete(ctx, name)
	}
}

func TestRmFinishesWhenTheOwnerDisconnects(t *testing.T) {
	sd := &slowDelete{reached: make(chan struct{})}
	h := Start(t, func(_ *H, o *daemon.Options) { sd.Backend, o.VMs = o.VMs, sd })
	h.SSH("new", "vm1")
	c, err := gossh.Dial("tcp", h.Mesh.Addr("boxcrate", ":22"), &gossh.ClientConfig{
		User: "boxcrate", Auth: []gossh.AuthMethod{gossh.PublicKeys(h.OwnerKey)}, HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Start("rm vm1"); err != nil {
		t.Fatal(err)
	}
	<-sd.reached
	c.Close()

	eventually(t, "vm1 gone from ls", func() bool { return !strings.Contains(h.SSH("ls").Stdout, "vm1") })
}
