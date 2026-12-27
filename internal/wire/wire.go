// Package wire implements the offline pf-serve pipe used by Magpie privacyRules.
package wire

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"regexp"
	"unicode/utf8"
)

// Local resource limits, checked before allocating from a wire length.
const (
	maxTexts      = 1024
	maxTextBytes  = 1 << 20
	maxFrameBytes = 4 << 20 // sum of text payloads, excluding length fields
	maxSpans      = 1 << 16
)

const hello = `{"device":"cpu","gpu":false,"ms":0}` + "\n"

var (
	errRequest = errors.New("invalid or oversized request")
	errScan    = errors.New("detection failed")
	errWrite   = errors.New("output failed")
	// Magpie's privacyRules category syntax is stricter than the u8 length.
	labelPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,23}$`)
)

// Span identifies a half-open range [Start, End) in the original UTF-8 bytes.
type Span struct {
	Start, End int
	Label      string
	Score      float32
}

type Scanner func(string) []Span

// Serve writes one greeting, then answers one frame at a time until clean EOF.
// A bad frame ends the stream. There is no outer length for resynchronization.
func Serve(in io.Reader, out io.Writer, scan Scanner) error {
	if err := write(out, []byte(hello)); err != nil {
		return err
	}
	r := bufio.NewReader(in)
	for {
		texts, err := readFrame(r)
		if err == io.EOF {
			return nil
		}
		var reply []byte
		if err == nil {
			reply, err = detectFrame(texts, scan)
		}
		if err != nil {
			// Only fixed, local errors go onto the pipe. Never propagate an
			// underlying I/O error, panic value, label or request fragment.
			msg := err.Error()
			reply = binary.LittleEndian.AppendUint32(nil, 1)
			reply = binary.LittleEndian.AppendUint32(reply, uint32(len(msg)))
			reply = append(reply, msg...)
		}
		if writeErr := write(out, reply); writeErr != nil {
			return writeErr
		}
		if err != nil {
			return err
		}
	}
}

func readFrame(r io.Reader) ([]string, error) {
	var field [4]byte
	if _, err := io.ReadFull(r, field[:]); err != nil {
		if err == io.EOF { // EOF is clean only before the first byte of a frame.
			return nil, io.EOF
		}
		return nil, errRequest
	}
	count := binary.LittleEndian.Uint32(field[:])
	if count > maxTexts {
		return nil, errRequest
	}
	texts := make([]string, count)
	remaining := uint32(maxFrameBytes)
	for i := range texts {
		if _, err := io.ReadFull(r, field[:]); err != nil {
			return nil, errRequest
		}
		size := binary.LittleEndian.Uint32(field[:])
		if size > maxTextBytes || size > remaining {
			return nil, errRequest
		}
		remaining -= size
		data := make([]byte, size)
		if _, err := io.ReadFull(r, data); err != nil || !utf8.Valid(data) {
			return nil, errRequest
		}
		texts[i] = string(data)
	}
	return texts, nil
}

func detectFrame(texts []string, scan Scanner) ([]byte, error) {
	// Buffer the entire success reply so a late failure cannot leave a
	// partial success on stdout. Each span costs at most 13 + 24 bytes.
	reply := make([]byte, 4, 4+4*len(texts)) // status 0
	remaining := maxSpans
	for _, text := range texts {
		spans, err := scan.checked(text, remaining)
		if err != nil {
			return nil, err
		}
		remaining -= len(spans)
		reply = binary.LittleEndian.AppendUint32(reply, uint32(len(spans)))
		for _, s := range spans {
			reply = binary.LittleEndian.AppendUint32(reply, uint32(s.Start))
			reply = binary.LittleEndian.AppendUint32(reply, uint32(s.End))
			reply = binary.LittleEndian.AppendUint32(reply, math.Float32bits(s.Score))
			reply = append(reply, byte(len(s.Label)))
			reply = append(reply, s.Label...)
		}
	}
	return reply, nil
}

// The caller has already validated the complete UTF-8 input, so checking
// boundaries takes constant time even for overlapping spans.
func (scan Scanner) checked(text string, remaining int) (spans []Span, err error) {
	if text == "" {
		return nil, nil
	}
	defer func() {
		if recover() != nil {
			spans, err = nil, errScan
		}
	}()
	spans = scan(text)
	if len(spans) > remaining || len(spans) > len(text)+1 {
		return nil, errScan
	}
	for _, s := range spans {
		if s.Start < 0 || s.End <= s.Start || s.End > len(text) ||
			!utf8.RuneStart(text[s.Start]) || (s.End < len(text) && !utf8.RuneStart(text[s.End])) ||
			!(s.Score >= 0 && s.Score <= 1) || !labelPattern.MatchString(s.Label) {
			return nil, errScan
		}
	}
	return spans, nil
}

func write(out io.Writer, data []byte) error {
	if n, err := out.Write(data); err != nil || n != len(data) {
		return errWrite
	}
	return nil
}
