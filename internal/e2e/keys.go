package e2e

import (
	"strings"

	gossh "golang.org/x/crypto/ssh"
)

// AuthorizedLine is key as an authorized_keys line with comment.
func AuthorizedLine(key gossh.Signer, comment string) string {
	return strings.TrimSpace(string(gossh.MarshalAuthorizedKey(key.PublicKey()))) + " " + comment
}

// SSHWith runs a Lobby command like SSH, but with key and with stdin as the session's input.
func (h *H) SSHWith(key gossh.Signer, stdin string, args ...string) (Result, error) {
	return h.dial(key, "boxcrate", strings.Join(args, " "), strings.NewReader(stdin))
}
