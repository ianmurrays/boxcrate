package meshfake

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/ianmurrays/boxcrate/internal/mesh"
)

// certOnce is one self-signed certificate for "*.<mesh>.test", made on first use.
type certOnce struct {
	once sync.Once
	cert tls.Certificate
	pool *x509.CertPool
}

func (m *Mesh) certificate() *certOnce {
	m.cert.once.Do(func() {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			panic(err)
		}
		tmpl := &x509.Certificate{
			SerialNumber:          big.NewInt(1),
			Subject:               pkix.Name{CommonName: m.name},
			DNSNames:              []string{"*." + m.name + ".test"},
			NotBefore:             time.Now().Add(-time.Hour),
			NotAfter:              time.Now().Add(24 * time.Hour),
			IsCA:                  true,
			BasicConstraintsValid: true,
			KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
			ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
		if err != nil {
			panic(err)
		}
		leaf, _ := x509.ParseCertificate(der)
		m.cert.cert = tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}
		m.cert.pool = x509.NewCertPool()
		m.cert.pool.AddCert(leaf)
	})
	return &m.cert
}

// CertPool trusts the certificate of every device on the Mesh, as the Owner's devices trust
// Let's Encrypt.
func (m *Mesh) CertPool() *x509.CertPool { return m.certificate().pool }

func (d *Device) ListenHTTPS() (net.Listener, error) {
	d.m.mu.Lock()
	defer d.m.mu.Unlock()
	if d.https != nil {
		return nil, fmt.Errorf("%s: HTTPS listener already open", d.name)
	}
	port := 443
	if d.m.plain {
		port = 80
	}
	d.https = mesh.NewConnListener(&net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
	return d.https, nil
}

// DialContext connects to "<fqdn>:<port>" on the Mesh, as an Owner's device would. Only a
// device's HTTPS ports answer, or port 80 on a plain Mesh.
func (m *Mesh) DialContext(ctx context.Context, _, addr string) (net.Conn, error) {
	return m.dial(addr, ownerAddr, func(d *Device, port uint16) *mesh.ConnListener {
		if m.plain && port != 80 || !m.plain && !mesh.HTTPSPort(port) {
			return nil
		}
		return d.https
	})
}

// dial connects to the listener that pick returns for the device at addr, or is refused.
// m.mu is held while pick runs.
func (m *Mesh) dial(addr string, from *net.TCPAddr, pick func(d *Device, port uint16) *mesh.ConnListener) (net.Conn, error) {
	host, p, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	port, err := strconv.ParseUint(p, 10, 16)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	var ln *mesh.ConnListener
	for _, d := range m.devices {
		if d.FQDN() == host {
			ln = pick(d, uint16(port))
		}
	}
	m.mu.Unlock()
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: fmt.Errorf("%s: connection refused", addr)}
	if ln == nil {
		return nil, refused
	}
	client, server, err := tcpPair()
	if err != nil {
		return nil, err
	}
	var srv net.Conn = pipeConn{server, int(port), from}
	if !m.plain {
		srv = tls.Server(srv, &tls.Config{Certificates: []tls.Certificate{m.certificate().cert}})
	}
	select {
	case <-ln.Done():
		client.Close()
		server.Close()
		return nil, refused
	default:
	}
	go ln.Push(srv)
	return client, nil
}

// ownerAddr is the address of the Owner's device on the Mesh.
var ownerAddr = &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 50000}

// pipeConn is the device's side of a connection from the address from.
type pipeConn struct {
	net.Conn
	port int
	from *net.TCPAddr
}

func (c pipeConn) LocalAddr() net.Addr  { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: c.port} }
func (c pipeConn) RemoteAddr() net.Addr { return c.from }

// tcpPair returns both ends of a loopback TCP connection. Unlike net.Pipe it buffers writes, as a
// Mesh connection does, so a TLS close_notify to a client that isn't reading doesn't block for
// crypto/tls's 5 s close deadline.
func tcpPair() (client, server net.Conn, err error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	defer ln.Close()
	if client, err = net.Dial("tcp", ln.Addr().String()); err != nil {
		return nil, nil, err
	}
	if server, err = ln.Accept(); err != nil {
		client.Close()
		return nil, nil, err
	}
	return client, server, nil
}
