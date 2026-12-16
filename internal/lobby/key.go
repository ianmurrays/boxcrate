package lobby

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	gossh "golang.org/x/crypto/ssh"

	"github.com/ianmurrays/boxcrate/internal/store"
)

var keyCmd = Command{Name: "key", Args: "add <public key> | rm <fingerprint> | ls", Summary: "manage the Owner's SSH keys; add reads stdin when no key is given"}

func init() {
	keyCmd.Run = runKey
	register(keyCmd)
}

// keyView is a key as the key commands print it. Its JSON form is part of the Lobby's contract.
type keyView struct {
	Fingerprint string `json:"fingerprint"`
	Comment     string `json:"comment"`
}

// ParseKey parses one authorized_keys line, such as "ssh-ed25519 AAAA... me@laptop".
func ParseKey(line string) (store.Key, error) {
	pub, comment, _, rest, err := gossh.ParseAuthorizedKey([]byte(line))
	if err != nil {
		return store.Key{}, err
	}
	if strings.TrimSpace(string(rest)) != "" {
		return store.Key{}, errors.New("give one key at a time")
	}
	return store.Key{
		Fingerprint: gossh.FingerprintSHA256(pub),
		Key:         strings.TrimSpace(string(gossh.MarshalAuthorizedKey(pub))),
		Comment:     comment,
	}, nil
}

func runKey(c *Call) error {
	if len(c.Args) == 0 {
		return usageError(keyCmd)
	}
	switch sub, args := c.Args[0], c.Args[1:]; {
	case sub == "ls" && len(args) == 0:
		return runKeyLs(c)
	case sub == "add":
		return runKeyAdd(c, args)
	case sub == "rm" && len(args) == 1:
		return runKeyRm(c, args[0])
	}
	return usageError(keyCmd)
}

func runKeyLs(c *Call) error {
	keys, err := c.Store.Keys(c.Ctx)
	if err != nil {
		return err
	}
	views := []keyView{}
	for _, k := range keys {
		views = append(views, keyView{k.Fingerprint, k.Comment})
	}
	return c.Print(views, func(w io.Writer) {
		tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
		fmt.Fprintln(tw, "FINGERPRINT\tCOMMENT")
		for _, v := range views {
			fmt.Fprintf(tw, "%s\t%s\n", v.Fingerprint, v.Comment)
		}
		tw.Flush()
	})
}

func runKeyAdd(c *Call, args []string) error {
	line := strings.Join(args, " ")
	if line == "" {
		b, err := io.ReadAll(io.LimitReader(c.In, 64<<10))
		if err != nil {
			return err
		}
		line = string(b)
	}
	k, err := ParseKey(line)
	if err != nil {
		return fmt.Errorf("not an SSH public key: %w", err)
	}
	if err := c.Store.AddKey(c.Ctx, k); errors.Is(err, store.ErrExists) {
		return fmt.Errorf("key %s is already added", k.Fingerprint)
	} else if err != nil {
		return err
	}
	return c.Print(keyView{k.Fingerprint, k.Comment}, func(w io.Writer) {
		fmt.Fprintf(w, "added %s %s\n", k.Fingerprint, k.Comment)
	})
}

func runKeyRm(c *Call, fingerprint string) error {
	switch err := c.Store.DeleteKey(c.Ctx, fingerprint); {
	case errors.Is(err, store.ErrNotFound):
		return fmt.Errorf("no key %q; run: ssh boxcrate key ls", fingerprint)
	case errors.Is(err, store.ErrLastKey):
		return fmt.Errorf("%s is the last key; add another before removing it", fingerprint)
	case err != nil:
		return err
	}
	return c.Print(map[string][]string{"removed": {fingerprint}}, func(w io.Writer) {
		fmt.Fprintf(w, "removed %s\n", fingerprint)
	})
}
