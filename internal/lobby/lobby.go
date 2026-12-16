// Package lobby is the SSH server where the Owner runs commands such as new, ls and rm.
package lobby

import (
	"fmt"
	"net"

	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"
)

// Name is the Lobby's name on every Mesh: `ssh boxcrate` reaches it, and no VM may take it.
const Name = "boxcrate"

// Server is the Lobby. One Server can serve the listeners of several Mesh Devices.
type Server struct {
	srv  *ssh.Server
	deps Deps
}

// New returns a Lobby that accepts only keys for which authorized returns true.
// An SSH user that names a VM is passed through to the VM (see passthrough.go).
func New(hostKey gossh.Signer, authorized func(ssh.PublicKey) bool, deps Deps) *Server {
	l := &Server{deps: deps}
	l.srv = &ssh.Server{
		Handler: l.handle,
		// Never leave this nil: with no auth handlers gliderlabs accepts everyone.
		PublicKeyHandler: func(_ ssh.Context, key ssh.PublicKey) bool { return authorized(key) },
		// Every subsystem reaches run, so scp to a stopped VM still says why it failed.
		SubsystemHandlers: map[string]ssh.SubsystemHandler{"default": l.handle},
		ChannelHandlers: map[string]ssh.ChannelHandler{
			"session":      l.sessionChannel,
			"direct-tcpip": l.directTCPIPChannel,
		},
	}
	l.srv.AddHostKey(hostKey)
	return l
}

// Serve accepts SSH connections on ln until Close.
func (l *Server) Serve(ln net.Listener) error { return l.srv.Serve(ln) }

// Close stops every listener and connection.
func (l *Server) Close() error { return l.srv.Close() }

func (l *Server) handle(s ssh.Session) {
	s.Exit(l.run(s))
}

func (l *Server) run(s ssh.Session) int {
	if u := l.upstream(s.Context()); u.err != nil {
		fmt.Fprintf(s.Stderr(), "error: %v\n", u.err)
		return 1
	}
	if s.Subsystem() != "" {
		fmt.Fprintf(s.Stderr(), "error: subsystem %q works only through <vm>@boxcrate\n", s.Subsystem())
		return 1
	}
	argv := s.Command()
	if len(argv) == 0 {
		argv = []string{"help"}
	}
	cmd, ok := commands[argv[0]]
	if !ok {
		fmt.Fprintf(s.Stderr(), "error: unknown command %q; run: ssh boxcrate help\n", argv[0])
		if s.User() != Name {
			// The Owner may have meant a VM: the user name was not one.
			fmt.Fprintf(s.Stderr(), "no vm is named %q; run: ssh boxcrate ls\n", s.User())
		}
		return 1
	}
	c := &Call{Deps: l.deps, Ctx: s.Context(), In: s, Out: s, Err: s.Stderr()}
	for _, a := range argv[1:] {
		if a == "--json" || a == "-json" {
			c.JSON = true
		} else {
			c.Args = append(c.Args, a)
		}
	}
	if err := cmd.Run(c); err != nil {
		fmt.Fprintf(s.Stderr(), "error: %v\n", err)
		return 1
	}
	return 0
}
