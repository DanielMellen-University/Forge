package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestForgepackHelpAndRequiredArguments(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"-h"}, 0},
		{nil, 2},
		{[]string{"-binary", "fixture"}, 2},
	} {
		var out, errs bytes.Buffer
		if code := run(tc.args, &out, &errs); code != tc.code || out.Len() != 0 ||
			!strings.Contains(errs.String(), "Usage: forgepack") {
			t.Fatalf("%v: stdout=%q stderr=%q code=%d", tc.args, &out, &errs, code)
		}
	}
}
