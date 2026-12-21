package meshfake

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// ProxyServices is a fake NetBird API for proxy services, and the proxy cluster that serves
// them: Fetch gets a service's HTTPS URL as a browser outside the Mesh does.
type ProxyServices struct {
	m *Mesh

	mu       sync.Mutex
	services map[string]mesh.ProxyService
	peers    map[string]int // device name → generation of its peer ID
	next     int
	updates  int
	// Fail, when set, makes Create fail with it, as an API that is down does.
	Fail error
	// FailDelete, when set, makes Delete fail with it.
	FailDelete error
	// FailUpdate, when set, makes Update fail with it.
	FailUpdate error
}

// Recover makes the API work again while a daemon is running.
func (p *ProxyServices) Recover() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Fail, p.FailDelete, p.FailUpdate = nil, nil, nil
}

// NewProxyServices returns a fake whose peers are the devices on m.
func NewProxyServices(m *Mesh) *ProxyServices {
	return &ProxyServices{m: m, services: map[string]mesh.ProxyService{}, peers: map[string]int{}}
}

func (p *ProxyServices) PeerID(_ context.Context, name string) (string, error) {
	if !p.m.has(name) {
		return "", fmt.Errorf("no peer named %q", name)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return fmt.Sprintf("peer-%s-%d", name, p.peers[name]), nil
}

// Repeer gives the device's peer a new ID, as NetBird does when it deletes an ephemeral peer
// that was offline and the device joins again.
func (p *ProxyServices) Repeer(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.peers[name]++
}

func (p *ProxyServices) Create(_ context.Context, s mesh.ProxyService) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Fail != nil {
		return "", p.Fail
	}
	p.next++
	s.ID = "svc" + strconv.Itoa(p.next)
	p.services[s.ID] = s
	return s.ID, nil
}

func (p *ProxyServices) Get(_ context.Context, id string) (mesh.ProxyService, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s, ok := p.services[id]
	if !ok {
		return s, mesh.ErrNoService
	}
	return s, nil
}

func (p *ProxyServices) Update(_ context.Context, s mesh.ProxyService) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.FailUpdate != nil {
		return p.FailUpdate
	}
	if _, ok := p.services[s.ID]; !ok {
		return mesh.ErrNoService
	}
	p.updates++
	p.services[s.ID] = s
	return nil
}

func (p *ProxyServices) Delete(_ context.Context, id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.FailDelete != nil {
		return p.FailDelete
	}
	if _, ok := p.services[id]; !ok {
		return mesh.ErrNoService
	}
	delete(p.services, id)
	return nil
}

// Services returns every service, by ID.
func (p *ProxyServices) Services() []mesh.ProxyService {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := []mesh.ProxyService{}
	for _, s := range p.services {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Updates counts the calls to Update that succeeded.
func (p *ProxyServices) Updates() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.updates
}

// LoginURL is where the fake sends a browser that has not logged in to NetBird.
const LoginURL = "https://login.netbird.test/"

// Fetch fetches rawURL through the proxy cluster, logged in to NetBird or not, and returns the
// status, the Location header and the body. It does not follow redirects.
func (p *ProxyServices) Fetch(t interface{ Fatal(...any) }, rawURL string, loggedIn bool) (status int, location, body string) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.serve(w, r, loggedIn)
	}))
	srv.StartTLS()
	defer srv.Close()
	c := &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return net.Dial("tcp", srv.Listener.Addr().String())
			},
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := c.Get(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header.Get("Location"), string(b)
}

// serve does what NetBird's proxy does: SSO, then a reverse proxy to the target peer that sets
// X-Forwarded-For, -Host and -Proto and rewrites Host to the target.
func (p *ProxyServices) serve(w http.ResponseWriter, r *http.Request, loggedIn bool) {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	var s mesh.ProxyService
	var found bool
	p.mu.Lock()
	for _, x := range p.services {
		if x.Domain == host {
			s, found = x, true
		}
	}
	// A peer ID is "peer-<device>-<generation>"; an old generation is a deleted peer.
	rest := strings.TrimPrefix(s.PeerID, "peer-")
	device, gen := rest, ""
	if i := strings.LastIndex(rest, "-"); i >= 0 {
		device, gen = rest[:i], rest[i+1:]
	}
	if gen != strconv.Itoa(p.peers[device]) || !p.m.has(device) {
		device = ""
	}
	p.mu.Unlock()
	switch {
	case !found:
		http.Error(w, "no service", http.StatusNotFound)
	case s.SSO && !loggedIn:
		http.Redirect(w, r, LoginURL+"?redirect="+url.QueryEscape("https://"+host+r.URL.Path), http.StatusFound)
	case device == "":
		http.Error(w, "target peer is gone", http.StatusBadGateway)
	default:
		target := &url.URL{Scheme: "http", Host: net.JoinHostPort(device+"."+p.m.name+".test", strconv.Itoa(s.Port))}
		rp := &httputil.ReverseProxy{
			Rewrite: func(pr *httputil.ProxyRequest) {
				pr.SetURL(target)
				pr.Out.Header.Set("X-Forwarded-For", "203.0.113.7") // the browser's address
				pr.Out.Header.Set("X-Forwarded-Host", host)
				pr.Out.Header.Set("X-Forwarded-Proto", "https")
			},
			Transport: &http.Transport{DialContext: p.m.DialContext},
		}
		rp.ServeHTTP(w, r)
	}
}

// has reports whether a device named name is on the Mesh.
func (m *Mesh) has(name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.devices[name]
	return ok
}
