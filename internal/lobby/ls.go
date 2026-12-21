package lobby

import (
	"fmt"
	"io"
	"strings"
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
		fmt.Fprintln(tw, "NAME\tSTATE\tCPU\tMEMORY\tDISK\tPORT\tVISIBILITY\tSSH\tURLS")
		for _, v := range views {
			var urls []string
			for _, u := range v.PrivateURLs {
				if !u.Up {
					urls = append(urls, u.Mesh+":down")
					continue
				}
				urls = append(urls, u.URL)
			}
			if v.NetBirdHTTPSURL != "" {
				urls = append(urls, v.NetBirdHTTPSURL)
			}
			if v.PublicURL != "" {
				urls = append(urls, "public:"+v.PublicURL)
			}
			fmt.Fprintf(tw, "%s\t%s\t%d\t%dGiB\t%dGiB\t%d\t%s\t%s\t%s\n", v.Name, v.State, v.CPU, v.MemoryGiB, v.DiskGiB, v.Port, v.Visibility, v.SSH, strings.Join(urls, " "))
		}
		tw.Flush()
		c.updateNotice()
	})
}
