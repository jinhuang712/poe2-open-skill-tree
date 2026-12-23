// Package assets holds the files that the program carries inside itself, so that one file is all that a user needs.
package assets

import "embed"

// Files holds data/, web/ and skills/.
//
//go:embed data web skills
var Files embed.FS

// Read returns a file. A missing one is an error of the program, because the files are part of it.
func Read(name string) []byte {
	body, err := Files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return body
}
