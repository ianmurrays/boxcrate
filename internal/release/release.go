// Package release knows boxcrate's own version, finds the latest GitHub release and downloads
// a release's binary after checking it against the release's signed checksums.
package release

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// Version is the running boxcrate's release tag, set by the release workflow with
// -ldflags "-X github.com/ianmurrays/boxcrate/internal/release.Version=vX.Y.Z". Local builds are "dev".
var Version = "dev"

// Repo is where releases are published.
const Repo = "ianmurrays/boxcrate"

// PublicKeys are the ed25519 keys, base64 of the raw 32 bytes, that may sign checksums.txt. The
// private key is the RELEASE_SIGNING_KEY secret. To rotate, add the new key in a release signed
// with the old one, then drop the old key in the next.
var PublicKeys = []string{
	"/dYyzAHluMllUj/UyeNC/9s+xaTbP/Pjh2USBLBSHiw=",
}

// The URLs releases are read from; tests point them at a fake server.
var (
	APIURL      = "https://api.github.com/repos/" + Repo
	DownloadURL = "https://github.com/" + Repo + "/releases/download"
)

// Asset is the binary's file name in a release for a GOARCH.
func Asset(arch string) string { return "boxcrate-linux-" + arch }

// Latest returns the tag of the newest published release.
func Latest(ctx context.Context, c *http.Client) (string, error) {
	b, err := get(ctx, c, APIURL+"/releases/latest")
	if err != nil {
		return "", err
	}
	var r struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return "", fmt.Errorf("latest release: %w", err)
	}
	if _, ok := parse(r.TagName); !ok {
		return "", fmt.Errorf("latest release has tag %q, not vX.Y.Z", r.TagName)
	}
	return r.TagName, nil
}

// Newer reports whether tag is a later release than current. A "dev" or malformed current is
// never older than anything: a local build is not offered upgrades.
func Newer(tag, current string) bool {
	t, ok1 := parse(tag)
	c, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range t {
		if t[i] != c[i] {
			return t[i] > c[i]
		}
	}
	return false
}

func parse(tag string) ([3]int, bool) {
	var v [3]int
	parts := strings.Split(strings.TrimPrefix(tag, "v"), ".")
	if !strings.HasPrefix(tag, "v") || len(parts) != 3 {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// Download returns the binary of release tag for arch, once checksums.txt verifies against one
// of PublicKeys and the binary's sha256 matches its line in it.
func Download(ctx context.Context, c *http.Client, tag, arch string) ([]byte, error) {
	base := DownloadURL + "/" + tag + "/"
	sums, err := get(ctx, c, base+"checksums.txt")
	if err != nil {
		return nil, err
	}
	sig, err := get(ctx, c, base+"checksums.txt.sig")
	if err != nil {
		return nil, err
	}
	if err := Verify(Signed(tag, sums), sig); err != nil {
		return nil, err
	}
	want, err := checksum(sums, Asset(arch))
	if err != nil {
		return nil, err
	}
	bin, err := get(ctx, c, base+Asset(arch))
	if err != nil {
		return nil, err
	}
	if got := sha256.Sum256(bin); hex.EncodeToString(got[:]) != want {
		return nil, fmt.Errorf("%s does not match its checksum in %s", Asset(arch), tag)
	}
	return bin, nil
}

// Signed is what a release's checksums.txt.sig signs: the tag on a line, then checksums.txt.
// The tag is in it so an old release's files can't be passed off under a newer tag.
func Signed(tag string, sums []byte) []byte { return append([]byte(tag+"\n"), sums...) }

// Verify checks sig, a raw 64-byte ed25519 signature, over msg against PublicKeys.
func Verify(msg, sig []byte) error {
	for _, k := range PublicKeys {
		pub, err := base64.StdEncoding.DecodeString(k)
		if err == nil && len(pub) == ed25519.PublicKeySize && ed25519.Verify(pub, msg, sig) {
			return nil
		}
	}
	return errors.New("checksums.txt is not signed by a boxcrate release key")
}

// checksum finds name's hash in sha256sum output.
func checksum(sums []byte, name string) (string, error) {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			return f[0], nil
		}
	}
	return "", fmt.Errorf("checksums.txt has no line for %s", name)
}

func get(ctx context.Context, c *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 256<<20))
}
