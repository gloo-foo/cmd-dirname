// Package command provides dirname, which removes the last part of each path.
package command

import (
	"bytes"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// separator is the text between two parts of a path.
const separator = "/"

// Dirname outputs the directory part of each input path, as GNU dirname does.
//
//   - D1: The last part and the slashes around it are removed.
//   - D2: The directory part of a path in the root directory, or of the root
//     itself, is "/".
//   - D3: The directory part of a path without a slash before its last part is
//     ".". An empty path has the same result.
//   - D4: The rest of the path is unchanged: repeated slashes, "." and ".."
//     stay.
func Dirname() gloo.Command[[]byte, []byte] {
	return patterns.Map(func(path []byte) ([]byte, error) { return directory(path), nil })
}

// directory returns the directory part of path.
func directory(path []byte) []byte {
	name := bytes.TrimRight(path, separator)
	parent := name[:bytes.LastIndex(name, []byte(separator))+1]
	switch {
	case len(name) == 0 && len(path) > 0:
		return []byte(separator)
	case len(parent) == 0:
		return []byte(".")
	}
	if parent = bytes.TrimRight(parent, separator); len(parent) == 0 {
		return []byte(separator)
	}
	return parent
}
