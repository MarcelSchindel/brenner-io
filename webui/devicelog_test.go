package main

import (
	"slices"
	"testing"
)

func TestLogLines(t *testing.T) {
	for in, want := range map[string][]string{
		"\x1b[0;35m[C][logger:410]: Logger:\n  Max Level: DEBUG\n  Baud: 1\x1b[0m": {"[C][logger:410]: Logger:", "[C][logger:410]:   Max Level: DEBUG", "[C][logger:410]:   Baud: 1"},
		"[W][ems_reader:169]: No valid telegram for 30 s\x1b[0m\n":                 {"[W][ems_reader:169]: No valid telegram for 30 s"},
		"plain\nsecond": {"plain", "second"},
		"\x1b[0m":       nil,
	} {
		if got := logLines(in); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
