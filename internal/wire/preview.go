package wire

import (
	"io"
	"slices"
	"unicode/utf8"
)

// Preview reads a single bounded text and writes only its masked form.
// Unmatched bytes, including any line endings, are preserved exactly.
func Preview(in io.Reader, out io.Writer, scan Scanner) error {
	data, err := io.ReadAll(io.LimitReader(in, maxTextBytes+1))
	if err != nil || len(data) > maxTextBytes || !utf8.Valid(data) {
		return errRequest
	}
	spans, err := scan.checked(string(data), maxSpans)
	if err != nil {
		return err
	}
	// Mask the full union of overlapping ranges, using the first label.
	// Sort a copy so a scanner can reuse its results in their original order.
	spans = slices.Clone(spans)
	slices.SortStableFunc(spans, func(a, b Span) int { return a.Start - b.Start })
	masked := make([]byte, 0, len(data))
	at := 0
	for _, s := range spans {
		if s.Start >= at {
			masked = append(masked, data[at:s.Start]...)
			masked = append(masked, '[')
			masked = append(masked, s.Label...)
			masked = append(masked, ']')
		}
		at = max(at, s.End)
	}
	return write(out, append(masked, data[at:]...))
}
