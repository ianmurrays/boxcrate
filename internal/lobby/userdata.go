package lobby

import (
	"fmt"
	"io"

	"github.com/ianmurrays/boxcrate/internal/vm"
)

// maxSetupScript caps --setup-script, which ends up in an Incus config key.
const maxSetupScript = 64 << 10

// userData returns a new VM's cloud-init user-data. A setup script of "/dev/stdin" is read from
// the session's input.
func (c *Call) userData(script string) (string, error) {
	if script == "/dev/stdin" {
		b, err := io.ReadAll(io.LimitReader(c.In, maxSetupScript+1))
		if err != nil {
			return "", fmt.Errorf("read setup script: %w", err)
		}
		script = string(b)
	}
	if len(script) > maxSetupScript {
		return "", fmt.Errorf("setup script is over %d KiB", maxSetupScript>>10)
	}
	keys, err := c.Store.Keys(c.Ctx)
	if err != nil {
		return "", err
	}
	var lines []string
	for _, k := range keys {
		lines = append(lines, k.Key)
	}
	return vm.UserData(lines, script), nil
}
