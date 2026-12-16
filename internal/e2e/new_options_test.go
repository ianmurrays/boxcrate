package e2e

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	gossh "golang.org/x/crypto/ssh"
)

var dnsLabel = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`)

func TestNewWithoutNameGeneratesOne(t *testing.T) {
	h := Start(t)

	var a, b struct{ Name string }
	h.SSH("new", "--json").JSON(t, &a)
	h.SSH("new", "--json").JSON(t, &b)

	for _, n := range []string{a.Name, b.Name} {
		if !dnsLabel.MatchString(n) {
			t.Errorf("generated name %q is not a DNS label", n)
		}
	}
	if a.Name == b.Name {
		t.Errorf("both VMs got %q", a.Name)
	}
	if got := h.VMs.Names(); !slices.Contains(got, a.Name) || !slices.Contains(got, b.Name) {
		t.Errorf("backend VMs %v", got)
	}
}

type sized struct {
	Name      string `json:"name"`
	CPU       int    `json:"cpu"`
	MemoryGiB int    `json:"memory_gib"`
	DiskGiB   int    `json:"disk_gib"`
}

func TestNewSizeDefaults(t *testing.T) {
	h := Start(t)

	var got sized
	h.SSH("new", "vm1", "--json").JSON(t, &got)

	if want := (sized{"vm1", 2, 4, 20}); got != want {
		t.Errorf("new: got %+v, want %+v", got, want)
	}
	if s := h.VMs.Spec("vm1"); s.CPU != 2 || s.MemoryGiB != 4 || s.DiskGiB != 20 {
		t.Errorf("backend spec %+v", s)
	}
}

func TestNewSizeFlagsReachVMAndLs(t *testing.T) {
	h := Start(t)

	// Flags may come before or after the name.
	h.SSH("new", "--cpu", "4", "vm1", "--memory", "8G", "--disk=50GiB")
	h.SSH("new", "vm2", "--memory", "16GB", "--disk", "30")

	var list []sized
	h.SSH("ls", "--json").JSON(t, &list)
	want := []sized{{"vm1", 4, 8, 50}, {"vm2", 2, 16, 30}}
	if !slices.Equal(list, want) {
		t.Errorf("ls: got %+v, want %+v", list, want)
	}
	if s := h.VMs.Spec("vm1"); s.CPU != 4 || s.MemoryGiB != 8 || s.DiskGiB != 50 {
		t.Errorf("backend spec %+v", s)
	}
	text := h.SSH("ls").Stdout
	for _, s := range []string{"CPU", "MEMORY", "DISK", "8GiB", "50GiB"} {
		if !strings.Contains(text, s) {
			t.Errorf("ls text is missing %q:\n%s", s, text)
		}
	}
}

func TestNewRefusesBadFlags(t *testing.T) {
	h := Start(t)

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--cpu", "0"}, "-cpu"},
		{[]string{"--cpu", "two"}, "-cpu"},
		{[]string{"--memory", "0"}, "-memory"},
		{[]string{"--memory", "4MB"}, "-memory"},
		{[]string{"--memory", "8B"}, "-memory"},
		{[]string{"--memory", "8Gi"}, "-memory"},
		{[]string{"--disk", "-5"}, "-disk"},
		{[]string{"--disk", "1.5G"}, "-disk"},
		{[]string{"--bogus"}, "bogus"},
	} {
		r := h.SSH(append([]string{"new", "vm1"}, tc.args...)...)
		if r.Exit == 0 || !strings.Contains(r.Stderr, tc.want) {
			t.Errorf("%v: exit %d, stderr %q", tc.args, r.Exit, r.Stderr)
		}
	}
	if got := h.VMs.Names(); len(got) != 0 {
		t.Errorf("backend VMs %v", got)
	}
	var list []any
	h.SSH("ls", "--json").JSON(t, &list)
	if len(list) != 0 {
		t.Errorf("ls %v", list)
	}
}

func TestNewImage(t *testing.T) {
	h := Start(t)

	if r := h.SSH("new", "vm1", "--image", "images:debian/12/cloud"); r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if got := h.VMs.Spec("vm1").Image; got != "images:debian/12/cloud" {
		t.Errorf("backend image %q", got)
	}

	r := h.SSH("new", "vm2", "--image", "images:nope/1")
	if r.Exit == 0 || !strings.Contains(r.Stderr, `unknown image "images:nope/1"`) {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	var list []lsVM
	h.SSH("ls", "--json").JSON(t, &list)
	if len(list) != 1 || list[0].Name != "vm1" {
		t.Errorf("ls %v", list)
	}
}

// cloudConfig is the part of a VM's cloud-init user-data the Owner relies on.
type cloudConfig struct {
	Users []struct {
		Name              string   `json:"name"`
		Sudo              string   `json:"sudo"`
		SSHAuthorizedKeys []string `json:"ssh_authorized_keys"`
	} `json:"users"`
	WriteFiles []struct {
		Path, Content, Encoding string
	} `json:"write_files"`
	Runcmd [][]string `json:"runcmd"`
}

func (h *H) cloudConfig(name string) cloudConfig {
	h.t.Helper()
	ud := h.VMs.Spec(name).UserData
	doc, ok := strings.CutPrefix(ud, "#cloud-config\n")
	if !ok {
		h.t.Fatalf("user-data is not #cloud-config: %q", ud)
	}
	var c cloudConfig
	if err := json.Unmarshal([]byte(doc), &c); err != nil {
		h.t.Fatalf("user-data: %v\n%s", err, doc)
	}
	return c
}

// setupScript returns the script cloud-init runs at first boot, or "" if none.
func (c cloudConfig) setupScript(t *testing.T) string {
	t.Helper()
	if len(c.Runcmd) == 0 {
		return ""
	}
	if len(c.Runcmd) != 1 || len(c.Runcmd[0]) != 1 {
		t.Fatalf("runcmd %v", c.Runcmd)
	}
	for _, f := range c.WriteFiles {
		if f.Path == c.Runcmd[0][0] && f.Encoding == "b64" {
			b, err := base64.StdEncoding.DecodeString(f.Content)
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
	}
	t.Fatalf("runcmd %v runs no written file", c.Runcmd)
	return ""
}

func TestNewVMHasUbuntuWithOwnerKeysAndSudo(t *testing.T) {
	h := Start(t)
	h.SSH("new", "vm1")

	c := h.cloudConfig("vm1")

	want := strings.TrimSpace(string(gossh.MarshalAuthorizedKey(h.OwnerKey.PublicKey())))
	if len(c.Users) != 1 || c.Users[0].Name != "ubuntu" || c.Users[0].Sudo != "ALL=(ALL) NOPASSWD:ALL" ||
		!slices.Equal(c.Users[0].SSHAuthorizedKeys, []string{want}) {
		t.Errorf("users %+v", c.Users)
	}
	if s := c.setupScript(t); s != "" {
		t.Errorf("setup script %q without --setup-script", s)
	}
}

func TestNewSetupScriptInline(t *testing.T) {
	h := Start(t)
	script := "#!/bin/sh\necho \"hi there\" >> /root/setup.log\n"

	// The Lobby gets one command line and splits it like a shell, so the script is quoted.
	h.SSH("new", "vm1", "--setup-script", "'"+script+"'")

	if got := h.cloudConfig("vm1").setupScript(t); got != script {
		t.Errorf("setup script %q, want %q", got, script)
	}
}

func TestNewSetupScriptFromStdin(t *testing.T) {
	h := Start(t)
	script := "#!/bin/bash\nset -e\napt-get install -y 'jq'\n"

	r := h.SSHWithStdin(script, "new", "vm1", "--setup-script", "/dev/stdin")

	if r.Exit != 0 {
		t.Fatalf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if got := h.cloudConfig("vm1").setupScript(t); got != script {
		t.Errorf("setup script %q, want %q", got, script)
	}
}

func TestNewRefusesHugeSetupScript(t *testing.T) {
	h := Start(t)

	r := h.SSHWithStdin(strings.Repeat("#", 65<<10), "new", "vm1", "--setup-script", "/dev/stdin")

	if r.Exit == 0 || !strings.Contains(r.Stderr, "setup script is over 64 KiB") {
		t.Errorf("exit %d, stderr %q", r.Exit, r.Stderr)
	}
	if got := h.VMs.Names(); len(got) != 0 {
		t.Errorf("backend VMs %v", got)
	}
}
