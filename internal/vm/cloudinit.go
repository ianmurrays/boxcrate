package vm

import (
	"encoding/base64"
	"encoding/json"
)

// SetupScriptPath is where a VM's setup script is written before cloud-init runs it.
const SetupScriptPath = "/var/lib/boxcrate/setup-script"

// DockerInstall is the shell command that installs Docker for --docker and lets ubuntu use it.
const DockerInstall = "DEBIAN_FRONTEND=noninteractive apt-get install -y docker.io && usermod -aG docker ubuntu || echo 'boxcrate: Docker install failed' >&2"

// UserData returns the cloud-init user-data every VM gets: sshd, which the default image lacks;
// the user ubuntu with passwordless sudo and keys (authorized_keys lines); and, when script is not
// empty, the setup script, which cloud-init runs once, as root, at the VM's first boot. With docker
// it also installs Docker and adds ubuntu to the docker group, before the setup script runs.
func UserData(keys []string, script string, docker bool) string {
	var runcmd [][]string
	if docker {
		// Not in packages: cloud-init installs those in one transaction, so a failure here (no
		// docker.io in a non-Debian image's archive) would also lose sshd, and sshd would wait for
		// the whole Docker install. docker.io is in both Ubuntu's and Debian's archives.
		runcmd = append(runcmd, []string{"sh", "-c", DockerInstall})
	}
	cfg := map[string]any{
		"package_update": true,
		"packages":       []string{"openssh-server"},
		// Declared in full, because images other than Ubuntu's have a different default user.
		"users": []map[string]any{{
			"name":                "ubuntu",
			"groups":              []string{"sudo"},
			"shell":               "/bin/bash",
			"sudo":                "ALL=(ALL) NOPASSWD:ALL",
			"lock_passwd":         true,
			"ssh_authorized_keys": keys,
		}},
	}
	if script != "" {
		// base64, so no byte of the script is read as YAML.
		cfg["write_files"] = []map[string]any{{
			"path":        SetupScriptPath,
			"permissions": "0755",
			"encoding":    "b64",
			"content":     base64.StdEncoding.EncodeToString([]byte(script)),
		}}
		runcmd = append(runcmd, []string{SetupScriptPath})
	}
	if runcmd != nil {
		// runcmd runs once per instance, at first boot, after packages are installed.
		cfg["runcmd"] = runcmd
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		panic(err) // only strings and maps
	}
	// JSON is YAML, so this is a valid #cloud-config document.
	return "#cloud-config\n" + string(b) + "\n"
}
