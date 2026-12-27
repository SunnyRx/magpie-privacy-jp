package main

import (
	"io"

	"magpie-privacy-jp/internal/wire"
)

// Override with -ldflags "-X main.version=...".
var version = "0.1.0"

func run(args []string, in io.Reader, out io.Writer, scan wire.Scanner) int {
	// Never accept text via argv or echo unrecognized arguments in errors.
	mode := "--rules"
	switch len(args) {
	case 0:
	case 1:
		mode = args[0]
	default:
		return 2
	}
	var err error
	switch mode {
	case "--rules":
		err = wire.Serve(in, out, scan)
	case "--preview":
		err = wire.Preview(in, out, scan)
	case "--version":
		_, err = io.WriteString(out, "magpie-privacy-jp "+version+"\n")
	default:
		return 2
	}
	if err != nil {
		return 1
	}
	return 0
}
