package lobby

import (
	"fmt"
	"io"
	"text/tabwriter"
)

func init() {
	register(Command{Name: "ls", Summary: "list VMs", Run: runLs})
}

func runLs(c *Call) error {
	vms, err := c.Store.VMs(c.Ctx)
	if err != nil {
		return err
	}
	views := []vmView{} // [] and not null in JSON when there are no VMs
	for _, v := range vms {
		view, err := c.viewVM(c.Ctx, v.Name)
		if err != nil {
			return err
		}
		views = append(views, view)
	}
	return c.Print(views, func(w io.Writer) {
		tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
		fmt.Fprintln(tw, "NAME\tSTATE\tCPU\tMEMORY\tDISK")
		for _, v := range views {
			fmt.Fprintf(tw, "%s\t%s\t%d\t%dGiB\t%dGiB\n", v.Name, v.State, v.CPU, v.MemoryGiB, v.DiskGiB)
		}
		tw.Flush()
	})
}
