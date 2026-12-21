package lobby

import (
	"fmt"
	"io"
	"text/tabwriter"
)

func init() {
	register(Command{Name: "help", Summary: "show this help", Run: runHelp})
}

func runHelp(c *Call) error {
	type entry struct {
		Usage   string `json:"usage"`
		Summary string `json:"summary"`
	}
	var entries []entry
	for _, cmd := range sortedCommands() {
		u := cmd.Name
		if cmd.Args != "" {
			u += " " + cmd.Args
		}
		entries = append(entries, entry{u, cmd.Summary})
	}
	return c.Print(entries, func(w io.Writer) {
		fmt.Fprintln(w, "Usage: ssh boxcrate <command> [--json]")
		fmt.Fprintln(w)
		tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
		for _, e := range entries {
			fmt.Fprintf(tw, "  %s\t%s\n", e.Usage, e.Summary)
		}
		tw.Flush()
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Every command accepts --json.")
		fmt.Fprintln(w, "ssh <vm>@boxcrate opens a shell in a VM. ssh boxcrate@boxcrate always reaches the Lobby, even when")
		fmt.Fprintln(w, "a VM is named after your local user name, which plain `ssh boxcrate` sends.")
		c.updateNotice()
	})
}
