package proxy

import (
	"context"
	"net"
	"net/http"
)

// Public wraps a VM's handler from New for its Public URL. Every request goes to the proxied
// port, the only public one, whatever port the Publisher's connection reports. An inbound
// X-Forwarded-For is dropped: anyone on the internet could forge it.
func Public(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-Forwarded-For")
		ctx := context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{Port: 443})
		h.ServeHTTP(w, r.WithContext(ctx))
	})
}
