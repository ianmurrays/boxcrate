package e2e

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestSetPublicOpensTheURLToTheInternetAndSetPrivateClosesIt(t *testing.T) {
	h := Start(t, WithFunnel())
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)
	if _, err := h.Outside().Get("https://vm1.tailscale.test/"); err == nil {
		t.Fatal("reachable from outside before set-public")
	}

	r := h.SSH("share", "set-public", "vm1")

	if r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if status, body := h.GetOutside("https://vm1.tailscale.test/hi"); status != 200 || body != "port 8000 /hi" {
		t.Errorf("outside after set-public: %d %q", status, body)
	}
	if r := h.SSH("share", "set-public", "vm1"); r.Exit != 0 {
		t.Errorf("set-public again: exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if status, _ := h.GetOutside("https://vm1.tailscale.test/"); status != 200 {
		t.Errorf("outside after a second set-public: %d", status)
	}

	r = h.SSH("share", "set-private", "vm1")

	if r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if _, err := h.Outside().Get("https://vm1.tailscale.test/"); err == nil {
		t.Error("reachable from outside after set-private")
	}
	if _, body := h.Get("https://vm1.tailscale.test/"); body != "port 8000 /" {
		t.Errorf("Private URL after set-private: %q", body)
	}
}

func TestSetPublicWithoutPublisherIsRefused(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	r := h.SSH("share", "set-public", "vm1")

	if r.Exit == 0 || !strings.Contains(r.Stderr, "no Publisher") {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	var show struct{ Visibility string }
	h.SSH("share", "show", "vm1", "--json").JSON(t, &show)
	if show.Visibility != "private" {
		t.Errorf("visibility %q", show.Visibility)
	}
}

// shown is what share show --json says about who can reach a VM.
type shown struct {
	Visibility string `json:"visibility"`
	PublicURL  string `json:"public_url"`
}

func TestVisibilitySurvivesRestart(t *testing.T) {
	h := Start(t, WithFunnel())
	h.SSH("new", "vm1")
	h.SSH("new", "vm2")
	serve(h, "vm1", 8000)
	h.SSH("share", "set-public", "vm1")
	h.SSH("share", "set-public", "vm2")
	h.SSH("share", "set-private", "vm2")

	h.Restart(t)

	if status, body := h.GetOutside("https://vm1.tailscale.test/"); status != 200 || body != "port 8000 /" {
		t.Errorf("vm1 after restart: %d %q", status, body)
	}
	if _, err := h.Outside().Get("https://vm2.tailscale.test/"); err == nil {
		t.Error("vm2 reachable from outside after restart")
	}
	var got shown
	h.SSH("share", "show", "vm1", "--json").JSON(t, &got)
	if got != (shown{"public", "https://vm1.tailscale.test"}) {
		t.Errorf("vm1 share show: %+v", got)
	}
}

func TestOnlyTheProxiedPortIsPublic(t *testing.T) {
	h := Start(t, WithFunnel())
	h.SSH("new", "vm1")
	serve(h, "vm1", 3000)
	serve(h, "vm1", 5173)
	h.SSH("share", "set-public", "vm1")

	h.SSH("share", "port", "vm1", "5173")

	if _, body := h.GetOutside("https://vm1.tailscale.test/"); body != "port 5173 /" {
		t.Errorf("after share port: %q", body)
	}
	if _, err := h.Outside().Get("https://vm1.tailscale.test:3000/"); err == nil {
		t.Error("port 3000 reachable from outside")
	}
	var got shown
	h.SSH("share", "show", "vm1", "--json").JSON(t, &got)
	if got.Visibility != "public" {
		t.Errorf("share port changed visibility: %+v", got)
	}
}

func TestPublicURLDropsForgedForwardedFor(t *testing.T) {
	h := Start(t, WithFunnel())
	h.SSH("new", "vm1")
	s := h.VMs.Serve("vm1", 8000, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "proto=%s host=%s for=%s", r.Header.Get("X-Forwarded-Proto"), r.Header.Get("X-Forwarded-Host"), r.Header.Get("X-Forwarded-For"))
	}))
	t.Cleanup(s.Close)
	h.SSH("share", "set-public", "vm1")

	req, _ := http.NewRequest("GET", "https://vm1.tailscale.test/", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.7")
	resp, err := h.Outside().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)

	// The client's internet address, not the Funnel relay's.
	if want := "proto=https host=vm1.tailscale.test for=203.0.113.9"; string(b) != want {
		t.Errorf("got  %q\nwant %q", b, want)
	}
}

func TestSetPrivateClosesOpenConnections(t *testing.T) {
	h := Start(t, WithFunnel())
	h.SSH("new", "vm1")
	s := h.VMs.Serve("vm1", 8000, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws" {
			fmt.Fprint(w, "ok")
			return
		}
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		for {
			typ, msg, err := c.Read(r.Context())
			if err != nil {
				return
			}
			c.Write(r.Context(), typ, msg)
		}
	}))
	t.Cleanup(s.Close)
	h.SSH("share", "set-public", "vm1")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	client := h.Outside() // one client, so a kept-alive connection would be reused
	if _, err := client.Get("https://vm1.tailscale.test/"); err != nil {
		t.Fatal(err)
	}
	ws, _, err := websocket.Dial(ctx, "wss://vm1.tailscale.test/ws", &websocket.DialOptions{HTTPClient: h.Outside()})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()

	h.SSH("share", "set-private", "vm1")

	if _, err := client.Get("https://vm1.tailscale.test/"); err == nil {
		t.Error("kept-alive connection still answers after set-private")
	}
	ws.Write(ctx, websocket.MessageText, []byte("hi"))
	if _, _, err := ws.Read(ctx); err == nil {
		t.Error("websocket still open after set-private")
	}
}

func TestRmTakesAPublicVMOffTheInternet(t *testing.T) {
	h := Start(t, WithFunnel())
	h.SSH("new", "vm1")
	h.SSH("share", "set-public", "vm1")

	h.SSH("rm", "vm1")

	if _, err := h.Outside().Get("https://vm1.tailscale.test/"); err == nil {
		t.Error("reachable from outside after rm")
	}
	h.SSH("new", "vm1")
	var got shown
	h.SSH("share", "show", "vm1", "--json").JSON(t, &got)
	if got.Visibility != "private" {
		t.Errorf("a new vm with the old name: %+v", got)
	}
	if _, err := h.Outside().Get("https://vm1.tailscale.test/"); err == nil {
		t.Error("a new vm with the old name is reachable from outside")
	}
}

func TestLsAndShareShowShowVisibility(t *testing.T) {
	h := Start(t, WithFunnel())
	h.SSH("new", "vm1")
	h.SSH("new", "vm2")
	h.SSH("share", "set-public", "vm1")

	var ls []struct {
		Name string `json:"name"`
		shown
	}
	h.SSH("ls", "--json").JSON(t, &ls)
	text := h.SSH("ls").Stdout
	show := h.SSH("share", "show", "vm1").Stdout

	if len(ls) != 2 || ls[0].shown != (shown{"public", "https://vm1.tailscale.test"}) || ls[1].shown != (shown{"private", ""}) {
		t.Errorf("ls --json: %+v", ls)
	}
	for _, want := range []string{"VISIBILITY", "public", "private", "public:https://vm1.tailscale.test"} {
		if !strings.Contains(text, want) {
			t.Errorf("ls: missing %q in\n%s", want, text)
		}
	}
	for _, want := range []string{"is public", "public\thttps://vm1.tailscale.test"} {
		if !strings.Contains(show, want) {
			t.Errorf("share show: missing %q in\n%s", want, show)
		}
	}
}

func TestSetPublicAndSetPrivateRefuseBadInput(t *testing.T) {
	h := Start(t, WithFunnel())
	for _, args := range [][]string{
		{"share", "set-public", "nope"},
		{"share", "set-private", "nope"},
	} {
		if r := h.SSH(args...); r.Exit == 0 || !strings.Contains(r.Stderr, `no vm "nope"`) {
			t.Errorf("%v: exit %d, stderr %q", args, r.Exit, r.Stderr)
		}
	}
	if r := h.SSH("share", "set-public"); r.Exit == 0 || !strings.Contains(r.Stderr, "usage: share") {
		t.Errorf("no vm: exit %d, stderr %q", r.Exit, r.Stderr)
	}
}

func TestCopyOfAPublicVMStartsPrivate(t *testing.T) {
	h := Start(t, WithFunnel())
	h.SSH("new", "vm1")
	h.SSH("share", "set-public", "vm1")

	if r := h.SSH("cp", "vm1", "vm2"); r.Exit != 0 {
		t.Fatalf("cp: exit %d, stderr %q", r.Exit, r.Stderr)
	}

	var got shown
	h.SSH("share", "show", "vm2", "--json").JSON(t, &got)
	if got != (shown{"private", ""}) {
		t.Errorf("copy: %+v", got)
	}
	if _, err := h.Outside().Get("https://vm2.tailscale.test/"); err == nil {
		t.Error("copy reachable from outside")
	}
}

func TestConcurrentSetPublicAndSetPrivateAgreeWithWhatIsPublished(t *testing.T) {
	h := Start(t, WithFunnel())
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)

	for i := range 30 {
		done := make(chan struct{})
		go func() { h.SSH("share", "set-public", "vm1"); close(done) }()
		h.SSH("share", "set-private", "vm1")
		<-done

		var got shown
		h.SSH("share", "show", "vm1", "--json").JSON(t, &got)
		_, err := h.Outside().Get("https://vm1.tailscale.test/")
		if published := err == nil; published != (got.Visibility == "public") {
			t.Fatalf("round %d: visibility %q but published %v", i, got.Visibility, published)
		}
	}
}
