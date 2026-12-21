package lobby

import (
	"fmt"
	"io"

	"github.com/ianmurrays/boxcrate/internal/release"
)

func init() {
	register(Command{Name: "version", Summary: "show boxcrate's version and whether a newer release exists", Run: runVersion})
}

type versionView struct {
	Running         string `json:"running"`
	Latest          string `json:"latest"` // "" until the daemon has checked, or with update_check off
	UpdateAvailable bool   `json:"update_available"`
}

func (c *Call) version() versionView {
	v := versionView{Running: release.Version}
	if c.LatestVersion != nil {
		v.Latest = c.LatestVersion()
	}
	v.UpdateAvailable = release.Newer(v.Latest, v.Running)
	return v
}

func runVersion(c *Call) error {
	v := c.version()
	return c.Print(v, func(w io.Writer) {
		fmt.Fprintf(w, "boxcrate %s\n", v.Running)
		c.updateNotice()
	})
}

// updateNotice tells the Owner on stderr that a newer release exists, so stdout stays the same for scripts.
func (c *Call) updateNotice() {
	if v := c.version(); v.UpdateAvailable {
		fmt.Fprintf(c.Err, "boxcrate %s is available (running %s). On the Host: sudo boxcrate upgrade\n", v.Latest, v.Running)
	}
}
