package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	for _, c := range []struct {
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{nil, 2, "", "Usage:"},
		{[]string{"help"}, 0, "Usage:", ""},
		{[]string{"version"}, 0, "gotsx ", ""},
		{[]string{"generate", "no-such-project"}, 1, "", "does not exist"},
		{[]string{"generate", "a", "b"}, 2, "", "Usage:"},
		{[]string{"nope"}, 2, "", `unknown command "nope"`},
	} {
		var out, err bytes.Buffer
		if code := run(c.args, &out, &err); code != c.code {
			t.Errorf("%v: exit %d, want %d", c.args, code, c.code)
		}
		if !strings.Contains(out.String(), c.stdout) || !strings.Contains(err.String(), c.stderr) {
			t.Errorf("%v: stdout %q, stderr %q", c.args, out.String(), err.String())
		}
	}
}
