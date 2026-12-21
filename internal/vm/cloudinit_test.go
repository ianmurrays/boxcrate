package vm

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestUserData(t *testing.T) {
	script := "#!/bin/sh\necho 'a: b' \"#x\"\n"
	ud := UserData([]string{"ssh-ed25519 AAAA1", "ssh-ed25519 AAAA2"}, script, false)

	doc, ok := strings.CutPrefix(ud, "#cloud-config\n")
	if !ok {
		t.Fatalf("not #cloud-config: %q", ud)
	}
	var c struct {
		Packages []string `json:"packages"`
		Users    []struct {
			Name, Sudo        string
			SSHAuthorizedKeys []string `json:"ssh_authorized_keys"`
		} `json:"users"`
		WriteFiles []struct{ Path, Content, Encoding string } `json:"write_files"`
		Runcmd     [][]string                                 `json:"runcmd"`
	}
	if err := json.Unmarshal([]byte(doc), &c); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(c.Packages, "openssh-server") {
		t.Errorf("packages %v", c.Packages)
	}
	if len(c.Users) != 1 || c.Users[0].Name != "ubuntu" || c.Users[0].Sudo != "ALL=(ALL) NOPASSWD:ALL" ||
		!slices.Equal(c.Users[0].SSHAuthorizedKeys, []string{"ssh-ed25519 AAAA1", "ssh-ed25519 AAAA2"}) {
		t.Errorf("users %+v", c.Users)
	}
	if len(c.WriteFiles) != 1 || c.WriteFiles[0].Path != "/var/lib/boxcrate/setup-script" || c.WriteFiles[0].Encoding != "b64" {
		t.Fatalf("write_files %+v", c.WriteFiles)
	}
	if b, _ := base64.StdEncoding.DecodeString(c.WriteFiles[0].Content); string(b) != script {
		t.Errorf("script %q", b)
	}
	if len(c.Runcmd) != 1 || !slices.Equal(c.Runcmd[0], []string{"/var/lib/boxcrate/setup-script"}) {
		t.Errorf("runcmd %v", c.Runcmd)
	}

	if ud := UserData(nil, "", false); strings.Contains(ud, "runcmd") || strings.Contains(ud, "write_files") || strings.Contains(ud, "docker") {
		t.Errorf("no script, but %q", ud)
	}
}

func TestUserDataDocker(t *testing.T) {
	doc, _ := strings.CutPrefix(UserData(nil, "#!/bin/sh\n", true), "#cloud-config\n")
	var c struct {
		Packages []string   `json:"packages"`
		Runcmd   [][]string `json:"runcmd"`
	}
	if err := json.Unmarshal([]byte(doc), &c); err != nil {
		t.Fatal(err)
	}
	// sshd alone, so a failed Docker install can't take it down.
	if !slices.Equal(c.Packages, []string{"openssh-server"}) {
		t.Errorf("packages %v", c.Packages)
	}
	// Docker first, so the setup script can already use it as ubuntu.
	want := [][]string{{"sh", "-c", DockerInstall}, {"/var/lib/boxcrate/setup-script"}}
	if !slices.EqualFunc(c.Runcmd, want, slices.Equal) {
		t.Errorf("runcmd %v", c.Runcmd)
	}
}
