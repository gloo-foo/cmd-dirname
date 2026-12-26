package command_test

import (
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-dirname"
)

func TestDirname(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input run.Input
		want  string
	}{
		{name: "D1 an absolute path", input: "/usr/lib/a.so\n", want: "/usr/lib\n"},
		{name: "D1 a relative path", input: "a/b\n", want: "a\n"},
		{name: "D1 slashes at the end", input: "a/b//\n", want: "a\n"},
		{name: "D1 slashes before the last part", input: "a//b\n", want: "a\n"},
		{name: "D1 a directory", input: "/a/b/\n", want: "/a\n"},
		{name: "D2 in the root", input: "/a\n", want: "/\n"},
		{name: "D2 in the root with slashes", input: "///a//\n", want: "/\n"},
		{name: "D2 the root", input: "/\n", want: "/\n"},
		{name: "D2 the root with slashes", input: "///\n", want: "/\n"},
		{name: "D3 a name", input: "a\n", want: ".\n"},
		{name: "D3 a directory", input: "a/\n", want: ".\n"},
		{name: "D3 a dot", input: ".\n", want: ".\n"},
		{name: "D3 two dots", input: "..\n", want: ".\n"},
		{name: "D3 an empty path", input: "\n", want: ".\n"},
		{name: "D4 repeated slashes", input: "a//b//c\n", want: "a//b\n"},
		{name: "D4 dots", input: "./a/../b\n", want: "./a/..\n"},
		{name: "D4 a dot in the root", input: "/..\n", want: "/\n"},
		{name: "D4 a space", input: "a b/c d\n", want: "a b\n"},
		{name: "several paths", input: "a/b\nc\n", want: "a\n.\n"},
		{name: "no input", input: ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(command.Dirname(), tt.input)
			if err != nil || got != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}
