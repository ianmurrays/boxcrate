package e2e

import gossh "golang.org/x/crypto/ssh"

// Client opens an SSH connection to the Lobby's Mesh Device as user with key, closed when the
// test ends, for tests that need more than one command (PTYs, subsystems, port forwarding).
func (h *H) Client(key gossh.Signer, user string) *gossh.Client {
	h.t.Helper()
	c, err := gossh.Dial("tcp", h.Mesh.Addr("boxcrate", ":22"), &gossh.ClientConfig{
		User:            user,
		Auth:            []gossh.AuthMethod{gossh.PublicKeys(key)},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { c.Close() })
	return c
}
