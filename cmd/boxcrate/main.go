// Command boxcrate is both the daemon and, later, the Host setup tool.
// Each subcommand lives in its own file and registers itself from init.
package main

import (
	"fmt"
	"os"
	"sort"
)

var subcommands = map[string]func(args []string) error{}

func main() {
	if len(os.Args) < 2 || subcommands[os.Args[1]] == nil {
		var names []string
		for n := range subcommands {
			names = append(names, n)
		}
		sort.Strings(names)
		fmt.Fprintf(os.Stderr, "usage: boxcrate <%s> [flags]\n", joinNames(names))
		os.Exit(2)
	}
	if err := subcommands[os.Args[1]](os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "boxcrate:", err)
		os.Exit(1)
	}
}

func joinNames(names []string) string {
	s := ""
	for i, n := range names {
		if i > 0 {
			s += "|"
		}
		s += n
	}
	return s
}
