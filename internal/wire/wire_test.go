package wire

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
	"testing/iotest"
)

func request(texts ...string) []byte {
	b := binary.LittleEndian.AppendUint32(nil, uint32(len(texts)))
	for _, s := range texts {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(s)))
		b = append(b, s...)
	}
	return b
}

func noHits(string) []Span { return nil }

func TestServeMultiFrame(t *testing.T) {
	// Deliberately hand-encoded, independent of the implementation. The
	// first hit starts at byte 3 (rune index 1). The second ends at EOF.
	const input = "\x02\x00\x00\x00\x09\x00\x00\x00東123京\x00\x00\x00\x00" +
		"\x00\x00\x00\x00" + // an empty batch still gets a status
		"\x01\x00\x00\x00\x06\x00\x00\x00X\n\x00京"
	const zero = "\x00\x00\x00\x00"
	const expected = zero + "\x01\x00\x00\x00" +
		"\x03\x00\x00\x00\x06\x00\x00\x00\x00\x00\x40\x3f\x08JP_PHONE" + zero +
		zero +
		zero + "\x02\x00\x00\x00" +
		zero + "\x01\x00\x00\x00\x00\x00\x80\x3f\x01X" +
		"\x03\x00\x00\x00\x06\x00\x00\x00" + zero + "\x04CITY"
	var out bytes.Buffer
	scan := func(s string) []Span {
		switch s {
		case "東123京":
			return []Span{{3, 6, "JP_PHONE", .75}}
		case "X\n\x00京":
			return []Span{{0, 1, "X", 1}, {3, 6, "CITY", 0}}
		default:
			t.Fatal("unexpected scan, empty strings should be skipped")
			return nil
		}
	}
	if err := Serve(iotest.OneByteReader(strings.NewReader(input)), &out, scan); err != nil {
		t.Fatal(err)
	}
	line, body, ok := bytes.Cut(out.Bytes(), []byte{'\n'})
	var hello struct {
		Device string `json:"device"`
		Error  string `json:"error"`
		GPU    bool   `json:"gpu"`
	}
	if !ok || len(line)+1 > 64<<10 || json.Unmarshal(line, &hello) != nil || hello.Device == "" || hello.Error != "" || hello.GPU {
		t.Fatal("invalid CPU greeting")
	}
	if string(body) != expected {
		t.Fatalf("got %x, want %x", body, expected)
	}
}

type readFunc func([]byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

func TestServeRepliesBeforeReadingAgain(t *testing.T) {
	var out bytes.Buffer
	reads := 0
	in := readFunc(func(p []byte) (int, error) {
		if out.Len() != len(hello)+reads*8 {
			t.Fatal("missing greeting or response before next request")
		}
		if reads == 2 {
			return 0, io.EOF
		}
		reads++
		return copy(p, request("text")), nil
	})
	if err := Serve(in, &out, noHits); err != nil || reads != 2 {
		t.Fatalf("reads=%d err=%v", reads, err)
	}
}

func TestServeCleanEOF(t *testing.T) {
	var out bytes.Buffer
	if err := Serve(strings.NewReader(""), &out, noHits); err != nil || out.String() != hello {
		t.Fatal("clean EOF should leave only the greeting")
	}
}

// A single static failure frame is the entire response, even on a late error.
func checkFailure(t *testing.T, in io.Reader, scan Scanner, want error) {
	t.Helper()
	var out bytes.Buffer
	err := Serve(in, &out, scan)
	if err != want {
		t.Fatalf("wrong failure, want %v", want)
	}
	expected := []byte(hello + "\x01\x00\x00\x00")
	expected = binary.LittleEndian.AppendUint32(expected, uint32(len(want.Error())))
	expected = append(expected, want.Error()...)
	if !bytes.Equal(out.Bytes(), expected) {
		t.Fatal("expected only a greeting and a sanitized error frame")
	}
}

func TestServeBadRequest(t *testing.T) {
	tooMany := binary.LittleEndian.AppendUint32(nil, maxTexts+1)
	tooLong := binary.LittleEndian.AppendUint32([]byte{1, 0, 0, 0}, maxTextBytes+1)
	for name, frame := range map[string][]byte{
		"partial count":  {1, 0, 0},
		"missing length": {1, 0, 0, 0},
		"short length":   {1, 0, 0, 0, 2, 0},
		"short body":     []byte("\x01\x00\x00\x00\x07\x00\x00\x00secret"),
		"invalid UTF-8":  request("secret", "\xff"),
		"too many":       tooMany,
		"large count":    {255, 255, 255, 255},
		"too long":       tooLong,
		"large length":   {1, 0, 0, 0, 255, 255, 255, 255},
	} {
		t.Run(name, func(t *testing.T) {
			checkFailure(t, bytes.NewReader(frame), func(string) []Span {
				t.Fatal("scanned a malformed request")
				return nil
			}, errRequest)
		})
	}
	checkFailure(t, iotest.ErrReader(errors.New("secret")), noHits, errRequest)
}

func TestServeStopsAtBadFrame(t *testing.T) {
	input := append(request("first"), request("secret\xff")...)
	input = append(input, request("last")...)
	var out bytes.Buffer
	calls := 0
	err := Serve(bytes.NewReader(input), &out, func(string) []Span {
		calls++
		return nil
	})
	// The first response is status 0 and count 0, followed immediately by
	// status 1. No success for the bad frame or the data following it.
	want := append([]byte(hello), make([]byte, 8)...)
	want = binary.LittleEndian.AppendUint32(want, 1)
	want = binary.LittleEndian.AppendUint32(want, uint32(len(errRequest.Error())))
	want = append(want, errRequest.Error()...)
	if err != errRequest || calls != 1 || !bytes.Equal(out.Bytes(), want) {
		t.Fatal("bad frame must end the stream without disturbing earlier responses")
	}
}

func TestServeFrameLimits(t *testing.T) {
	chunk := strings.Repeat("a", maxTextBytes)
	full := request(chunk, chunk, chunk, chunk)
	for _, frame := range [][]byte{full, request(make([]string, maxTexts)...)} {
		if err := Serve(bytes.NewReader(frame), io.Discard, noHits); err != nil {
			t.Fatal(err)
		}
	}
	checkFailure(t, bytes.NewReader(request(chunk, chunk, chunk, chunk, "a")), noHits, errRequest)
	// Each text is legal on its own. The second exhausts the shared budget.
	many := make([]Span, maxSpans)
	for i := range many {
		many[i] = Span{i, i + 1, "A12345678901234567890123", 1}
	}
	scan := func(s string) []Span { return many[:len(s)] }
	text := strings.Repeat("a", maxSpans)
	if err := Serve(bytes.NewReader(request(text)), io.Discard, scan); err != nil {
		t.Fatal(err)
	}
	checkFailure(t, bytes.NewReader(request(text, "a")), scan, errScan)
}

func TestServeRejectsInvalidResults(t *testing.T) {
	for name, hit := range map[string]Span{
		"negative":    {-1, 3, "OK", 1},
		"empty":       {3, 3, "OK", 1},
		"reversed":    {4, 3, "OK", 1},
		"past end":    {0, 5, "OK", 1},
		"split start": {1, 3, "OK", 1},
		"split end":   {0, 2, "OK", 1},
		"empty label": {0, 3, "", 1},
		"long label":  {0, 3, strings.Repeat("A", 25), 1},
		"label start": {0, 3, "2FA", 1},
		"label data":  {0, 3, "secret\n", 1},
		"negative p":  {0, 3, "OK", -.01},
		"high p":      {0, 3, "OK", 1.01},
		"NaN":         {0, 3, "OK", float32(math.NaN())},
		"infinite":    {0, 3, "OK", float32(math.Inf(1))},
	} {
		t.Run(name, func(t *testing.T) {
			checkFailure(t, bytes.NewReader(request("secret", "東X")), func(s string) []Span {
				if s == "secret" {
					return []Span{{0, 6, "SECRET", 1}}
				}
				return []Span{hit}
			}, errScan)
		})
	}
	checkFailure(t, bytes.NewReader(request("x")), func(string) []Span {
		hit := Span{0, 1, "X", 1}
		return []Span{hit, hit, hit}
	}, errScan)
	checkFailure(t, bytes.NewReader(request("secret")), func(s string) []Span { panic(s) }, errScan)
}

type writeFunc func([]byte) (int, error)

func (f writeFunc) Write(p []byte) (int, error) { return f(p) }

func TestServeWriteFailure(t *testing.T) {
	broken := writeFunc(func([]byte) (int, error) { return 0, errors.New("secret") })
	short := writeFunc(func(p []byte) (int, error) {
		if string(p) == hello {
			return len(p), nil
		}
		return len(p) - 1, nil
	})
	for _, w := range []io.Writer{broken, short} {
		if err := Serve(bytes.NewReader(request("test")), w, noHits); err != errWrite {
			t.Fatal("expected fixed output error")
		}
	}
}
