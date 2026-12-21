package setup

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Run prints the notes, then shows each step and asks before applying it. Anything but "y" or
// "yes" stops setup with nothing more changed.
func Run(steps []Step, notes []string, in io.Reader, out io.Writer, apply func(Step) error) error {
	for _, n := range notes {
		fmt.Fprintln(out, "Note:", n)
	}
	if len(steps) == 0 {
		fmt.Fprintln(out, "The Host is set up: nothing to change.")
		return nil
	}
	r := bufio.NewReader(in)
	for i, s := range steps {
		fmt.Fprintf(out, "\nStep %d of %d: %s\n", i+1, len(steps), s.Title)
		for _, f := range s.Files {
			if f.Secret {
				fmt.Fprintf(out, "  write %s (root only, content not shown)\n", f.Path)
			} else {
				fmt.Fprintf(out, "  write %s:\n%s", f.Path, indent(f.Content))
			}
		}
		for _, c := range s.Commands {
			if c.Stdin == "" {
				fmt.Fprintf(out, "  $ %s\n", strings.Join(c.Args, " "))
			} else {
				fmt.Fprintf(out, "  $ %s <<EOF\n%s    EOF\n", strings.Join(c.Args, " "), indent(c.Stdin))
			}
		}
		fmt.Fprint(out, "Make this change? [y/N] ")
		line, _ := r.ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
			return errors.New("stopped: nothing more was changed")
		}
		if err := apply(s); err != nil {
			return fmt.Errorf("%s: %w", s.Title, err)
		}
	}
	fmt.Fprintln(out, "\nThe Host is set up.")
	return nil
}

func indent(s string) string {
	var b strings.Builder
	for _, l := range strings.SplitAfter(s, "\n") {
		if l != "" {
			b.WriteString("    " + l)
		}
	}
	return b.String()
}
