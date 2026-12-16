package mesh

import (
	"net"
	"sync"
)

// HTTPSPort reports whether a Mesh Device serves HTTPS on port: 443 for the Private URL, and
// 3000 to 9999 for the VM's other ports.
func HTTPSPort(port uint16) bool { return port == 443 || port >= 3000 && port <= 9999 }

// ConnListener is a net.Listener fed by Push, for Meshes whose connections arrive from several
// places, such as a listener on port 443 and a handler for ports 3000 to 9999.
type ConnListener struct {
	addr  net.Addr
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
}

func NewConnListener(addr net.Addr) *ConnListener {
	return &ConnListener{addr: addr, conns: make(chan net.Conn), done: make(chan struct{})}
}

// Push hands c to Accept, or closes it if the listener is closed.
func (l *ConnListener) Push(c net.Conn) {
	select {
	case l.conns <- c:
	case <-l.done:
		c.Close()
	}
}

func (l *ConnListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *ConnListener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

func (l *ConnListener) Addr() net.Addr { return l.addr }

// Done is closed when the listener is closed.
func (l *ConnListener) Done() <-chan struct{} { return l.done }

// PortConn is a connection whose LocalAddr reports the port it arrived on.
type PortConn struct {
	net.Conn
	Local net.Addr
}

func (c PortConn) LocalAddr() net.Addr { return c.Local }
