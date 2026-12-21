package release

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		tag, current string
		want         bool
	}{
		{"v0.10.0", "v0.9.0", true}, // numeric, not string order
		{"v1.0.0", "v0.99.99", true},
		{"v0.9.1", "v0.9.0", true},
		{"v0.9.0", "v0.9.0", false},
		{"v0.8.0", "v0.9.0", false},
		{"v0.9.0", "dev", false},
		{"garbage", "v0.1.0", false},
	} {
		if got := Newer(c.tag, c.current); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.tag, c.current, got, c.want)
		}
	}
}

// fakeRelease serves a release v1.2.3 signed with a fresh key, which it makes the only trusted one.
func fakeRelease(t *testing.T, bin []byte) {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(nil)
	sum := sha256.Sum256(bin)
	sums := []byte(hex.EncodeToString(sum[:]) + "  " + Asset("amd64") + "\n0000  " + Asset("arm64") + "\n")
	files := map[string][]byte{
		"/releases/latest":             []byte(`{"tag_name":"v1.2.3"}`),
		"/dl/v1.2.3/checksums.txt":     sums,
		"/dl/v1.2.3/checksums.txt.sig": ed25519.Sign(priv, Signed("v1.2.3", sums)),
		"/dl/v1.2.3/" + Asset("amd64"): bin,
	}
	// v1.2.4 serves v1.2.3's files unchanged.
	for _, f := range []string{"checksums.txt", "checksums.txt.sig", Asset("amd64")} {
		files["/dl/v1.2.4/"+f] = files["/dl/v1.2.3/"+f]
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	}))
	t.Cleanup(srv.Close)
	oldKeys, oldAPI, oldDL := PublicKeys, APIURL, DownloadURL
	PublicKeys, APIURL, DownloadURL = []string{base64.StdEncoding.EncodeToString(pub)}, srv.URL, srv.URL+"/dl"
	t.Cleanup(func() { PublicKeys, APIURL, DownloadURL = oldKeys, oldAPI, oldDL })
}

func TestDownload(t *testing.T) {
	fakeRelease(t, []byte("binary"))
	ctx := context.Background()
	tag, err := Latest(ctx, http.DefaultClient)
	if err != nil || tag != "v1.2.3" {
		t.Fatalf("Latest = %q, %v", tag, err)
	}
	bin, err := Download(ctx, http.DefaultClient, tag, "amd64")
	if err != nil || string(bin) != "binary" {
		t.Fatalf("Download = %q, %v", bin, err)
	}
}

func TestDownloadRefusesUntrustedKey(t *testing.T) {
	fakeRelease(t, []byte("binary"))
	other, _, _ := ed25519.GenerateKey(nil)
	PublicKeys = []string{base64.StdEncoding.EncodeToString(other)}
	_, err := Download(context.Background(), http.DefaultClient, "v1.2.3", "amd64")
	if err == nil || !strings.Contains(err.Error(), "not signed") {
		t.Fatalf("err = %v, want a signature error", err)
	}
}

func TestDownloadRefusesAnOldReleaseUnderANewTag(t *testing.T) {
	fakeRelease(t, []byte("binary"))
	if _, err := Download(context.Background(), http.DefaultClient, "v1.2.4", "amd64"); err == nil || !strings.Contains(err.Error(), "not signed") {
		t.Fatalf("err = %v, want a signature error", err)
	}
}

func TestDownloadRefusesWrongChecksum(t *testing.T) {
	fakeRelease(t, []byte("binary"))
	// arm64's line says 0000, and the server has no arm64 binary either way.
	if _, err := Download(context.Background(), http.DefaultClient, "v1.2.3", "arm64"); err == nil {
		t.Fatal("Download of an asset whose checksum cannot match succeeded")
	}
}

// TestReleaseSignature checks a real release's dist directory and tag against the embedded PublicKeys.
// The release workflow runs it before publishing, so a key that does not match never ships.
func TestReleaseSignature(t *testing.T) {
	dir, tag := os.Getenv("BOXCRATE_DIST"), os.Getenv("BOXCRATE_TAG")
	if dir == "" || tag == "" {
		t.Skip("BOXCRATE_DIST and BOXCRATE_TAG are not set")
	}
	sums, err := os.ReadFile(filepath.Join(dir, "checksums.txt"))
	if err != nil {
		t.Fatal(err)
	}
	sig, err := os.ReadFile(filepath.Join(dir, "checksums.txt.sig"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(Signed(tag, sums), sig); err != nil {
		t.Fatal(err)
	}
	for _, arch := range []string{"amd64", "arm64"} {
		want, err := checksum(sums, Asset(arch))
		if err != nil {
			t.Fatal(err)
		}
		bin, err := os.ReadFile(filepath.Join(dir, Asset(arch)))
		if err != nil {
			t.Fatal(err)
		}
		if got := sha256.Sum256(bin); hex.EncodeToString(got[:]) != want {
			t.Errorf("%s does not match checksums.txt", Asset(arch))
		}
	}
}
