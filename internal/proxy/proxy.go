// Package proxy is the HTTP reverse proxy from a VM's Mesh Device to the VM.
package proxy

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
)

// New returns the handler for one VM's Private URL. A request that arrived on port 443, or 80 for
// a plain-HTTP Private URL, goes to
// the VM's proxied port, read from port on every request so `share port` applies at once; one
// that arrived on any other port goes to the same port in the VM. dial connects to a port in
// the VM.
func New(vm string, port func(context.Context) (int, error), dial func(ctx context.Context, port int) (net.Conn, error)) http.Handler {
	rp := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			p := r.In.Context().Value(targetPort{}).(int)
			// The Host header becomes 127.0.0.1:<port>, which dev servers such as Vite accept; the
			// original is in X-Forwarded-Host.
			r.SetURL(&url.URL{Scheme: "http", Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(p))})
			// As on exe.dev: any prior X-Forwarded-For value plus the client's address.
			r.Out.Header["X-Forwarded-For"] = r.In.Header["X-Forwarded-For"]
			r.SetXForwarded()
			// Plain HTTP arrives only on NetBird, where NetBird's proxy service sends the browser's
			// https and public host: pass them through so apps build https URLs.
			if r.In.TLS == nil {
				for _, h := range []string{"X-Forwarded-Proto", "X-Forwarded-Host"} {
					if v := r.In.Header.Get(h); v != "" {
						r.Out.Header.Set(h, v)
					}
				}
			}
		},
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
				_, p, _ := net.SplitHostPort(addr)
				n, err := strconv.Atoi(p)
				if err != nil {
					return nil, err
				}
				return dial(ctx, n)
			},
		},
		FlushInterval: -1, // flush every write, for server-sent events
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			http.Error(w, fmt.Sprintf("boxcrate: nothing answered on port %d in %s: %v", r.Context().Value(targetPort{}), vm, err), http.StatusBadGateway)
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := 443
		if a, ok := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr); ok {
			p = a.Port
		}
		if p == 443 || p == 80 {
			var err error
			if p, err = port(r.Context()); err != nil {
				http.Error(w, "boxcrate: "+err.Error(), http.StatusBadGateway)
				return
			}
		}
		rp.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), targetPort{}, p)))
	})
}

type targetPort struct{}
