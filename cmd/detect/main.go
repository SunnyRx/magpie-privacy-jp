package main

import (
	"os"

	"magpie-privacy-jp/internal/detector"
	"magpie-privacy-jp/internal/wire"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, scan))
}

func scan(text string) []wire.Span {
	hits := detector.Scan(text)
	spans := make([]wire.Span, len(hits))
	for i, hit := range hits {
		spans[i] = wire.Span(hit)
	}
	return spans
}
