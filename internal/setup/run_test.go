package setup

import (
	"bytes"
	"strings"
	"testing"
)

var twoSteps = []Step{
	{Title: "Add rules", Commands: []Command{cmd("ufw", "allow", "in", "on", "incusbr0", "to", "any", "port", "53")}},
	{Title: "Write unit", Files: []File{{Path: "/etc/systemd/system/x.service", Content: "[Unit]\nDescription=x\n"}}, Commands: []Command{{Args: []string{"incus", "admin", "init", "--preseed"}, Stdin: "networks: []\n"}}},
}

func TestRunShowsEachStepAndMakesItOnlyAfterYes(t *testing.T) {
	var out bytes.Buffer
	var applied []string
	err := Run(twoSteps, []string{"Docker is not installed"}, strings.NewReader("y\nyes\n"), &out, func(s Step) error {
		applied = append(applied, s.Title)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(applied, ",") != "Add rules,Write unit" {
		t.Fatalf("applied %q", applied)
	}
	o := out.String()
	for _, want := range []string{
		"Docker is not installed",
		"Add rules",
		"  $ ufw allow in on incusbr0 to any port 53",
		"  write /etc/systemd/system/x.service:\n    [Unit]\n    Description=x\n",
		"  $ incus admin init --preseed <<EOF\n    networks: []\n    EOF\n",
		"Make this change? [y/N]",
	} {
		if !strings.Contains(o, want) {
			t.Errorf("output lacks %q:\n%s", want, o)
		}
	}
}

func TestRunStopsAtTheFirstNo(t *testing.T) {
	for _, answer := range []string{"y\nn\n", "y\n", "y\nmaybe\n"} {
		var applied []string
		err := Run(twoSteps, nil, strings.NewReader(answer), &bytes.Buffer{}, func(s Step) error {
			applied = append(applied, s.Title)
			return nil
		})
		if err == nil || len(applied) != 1 {
			t.Fatalf("answers %q: applied %q, err %v; want only the first step and an error", answer, applied, err)
		}
	}
}

func TestRunWithNothingToDoSaysSo(t *testing.T) {
	var out bytes.Buffer
	if err := Run(nil, nil, strings.NewReader(""), &out, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "nothing to change") {
		t.Fatalf("got %q", out.String())
	}
}
