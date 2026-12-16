package lobby

import (
	"fmt"
	"io"
)

// maxSetupScript caps --setup-script, which ends up in an Incus config key.
const maxSetupScript = 64 << 10

// setupScriptAndKeys returns a new VM's setup script and the Owner's keys as authorized_keys
// lines. A setup script of "/dev/stdin" is read from the session's input.
func (c *Call) setupScriptAndKeys(script string) (string, []string, error) {
	if script == "/dev/stdin" {
		b, err := io.ReadAll(io.LimitReader(c.In, maxSetupScript+1))
		if err != nil {
			return "", nil, fmt.Errorf("read setup script: %w", err)
		}
		script = string(b)
	}
	if len(script) > maxSetupScript {
		return "", nil, fmt.Errorf("setup script is over %d KiB", maxSetupScript>>10)
	}
	keys, err := c.Store.Keys(c.Ctx)
	if err != nil {
		return "", nil, err
	}
	var lines []string
	for _, k := range keys {
		lines = append(lines, k.Key)
	}
	return script, lines, nil
}
