package e2e

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// serve runs a dev server on port in vm that answers with its port and the request path.
func serve(h *H, vm string, port int) {
	s := h.VMs.Serve(vm, port, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "port %d %s", port, r.URL.Path)
	}))
	h.t.Cleanup(s.Close)
}

func TestPrivateURLServesPort8000(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	serve(h, "vm1", 8000)

	status, body := h.Get("https://vm1.tailscale.test/hello")

	if status != 200 || body != "port 8000 /hello" {
		t.Errorf("got %d %q", status, body)
	}
}

func TestPortsFrom3000To9999AreReachable(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	serve(h, "vm1", 3000)
	serve(h, "vm1", 9999)
	h.SSH("share", "port", "vm1", "3000") // must not affect the other ports

	for port, want := range map[int]string{3000: "port 3000 /x", 9999: "port 9999 /x"} {
		if _, body := h.Get(fmt.Sprintf("https://vm1.tailscale.test:%d/x", port)); body != want {
			t.Errorf("port %d: %q", port, body)
		}
	}
	for _, port := range []int{22, 2999, 10000} {
		if _, err := h.HTTP().Get(fmt.Sprintf("https://vm1.tailscale.test:%d/", port)); err == nil {
			t.Errorf("port %d answered", port)
		}
	}
}

func TestNothingListeningGives502(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	status, body := h.Get("https://vm1.tailscale.test/")

	if status != 502 || !strings.Contains(body, "port 8000 in vm1") {
		t.Errorf("got %d %q", status, body)
	}
}

func TestForwardedHeaders(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	s := h.VMs.Serve("vm1", 4000, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Host=%s proto=%s host=%s for=%s", r.Host, r.Header.Get("X-Forwarded-Proto"), r.Header.Get("X-Forwarded-Host"), r.Header.Get("X-Forwarded-For"))
	}))
	t.Cleanup(s.Close)

	req, _ := http.NewRequest("GET", "https://vm1.tailscale.test:4000/", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.7")
	req.Header.Set("X-Forwarded-Proto", "http")
	resp, err := h.HTTP().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)

	// As on exe.dev: the full Host with its port, and prior X-Forwarded-For plus the client.
	// The Host header itself is the target's, which dev servers such as Vite accept.
	want := "Host=127.0.0.1:4000 proto=https host=vm1.tailscale.test:4000 for=203.0.113.7, 127.0.0.1"
	if string(b) != want {
		t.Errorf("got  %q\nwant %q", b, want)
	}
}

func TestWebSocketsAndServerSentEvents(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")
	release := make(chan struct{})
	s := h.VMs.Serve("vm1", 8000, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ws":
			c, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			_, msg, _ := c.Read(r.Context())
			c.Write(r.Context(), websocket.MessageText, append([]byte("echo:"), msg...))
			c.Close(websocket.StatusNormalClosure, "")
		case "/sse":
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: one\n\n")
			w.(http.Flusher).Flush()
			<-release // the first event must arrive before the response ends
			fmt.Fprint(w, "data: two\n\n")
		}
	}))
	t.Cleanup(s.Close)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	ws, _, err := websocket.Dial(ctx, "wss://vm1.tailscale.test/ws", &websocket.DialOptions{HTTPClient: h.HTTP()})
	if err != nil {
		t.Fatal(err)
	}
	ws.Write(ctx, websocket.MessageText, []byte("hi"))
	if _, msg, err := ws.Read(ctx); err != nil || string(msg) != "echo:hi" {
		t.Errorf("websocket: %q, %v", msg, err)
	}
	ws.Close(websocket.StatusNormalClosure, "")

	req, _ := http.NewRequestWithContext(ctx, "GET", "https://vm1.tailscale.test/sse", nil)
	resp, err := h.HTTP().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if line, err := bufio.NewReader(resp.Body).ReadString('\n'); line != "data: one\n" {
		t.Errorf("first event: %q, %v", line, err)
	}
	close(release)
}
