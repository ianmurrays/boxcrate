package e2e

import (
	"errors"
	"strings"

	gossh "golang.org/x/crypto/ssh"
)

// SSHWithStdin runs a Lobby command as the Owner with stdin as its input, like
// `ssh boxcrate <args...> < file`.
func (h *H) SSHWithStdin(stdin string, args ...string) Result {
	h.t.Helper()
	c, err := gossh.Dial("tcp", h.Mesh.Addr("boxcrate", ":22"), &gossh.ClientConfig{
		User:            "boxcrate",
		Auth:            []gossh.AuthMethod{gossh.PublicKeys(h.OwnerKey)},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	defer c.Close()
	s, err := c.NewSession()
	if err != nil {
		h.t.Fatal(err)
	}
	defer s.Close()
	var out, errb strings.Builder
	s.Stdin, s.Stdout, s.Stderr = strings.NewReader(stdin), &out, &errb
	err = s.Run(strings.Join(args, " "))
	r := Result{Stdout: out.String(), Stderr: errb.String()}
	var ee *gossh.ExitError
	if errors.As(err, &ee) {
		r.Exit = ee.ExitStatus()
	} else if err != nil {
		h.t.Fatal(err)
	}
	return r
}
