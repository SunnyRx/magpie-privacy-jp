package wire

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestPreview(t *testing.T) {
	for _, tc := range []struct {
		name, text, want string
		spans            []Span
	}{
		{"empty", "", "", nil},
		{"no hits", "日本語\r\nX", "日本語\r\nX", nil},
		{"UTF-8", "電話123\r\n次", "電話[JP_PHONE]\r\n次", []Span{{6, 9, "JP_PHONE", 1}}},
		{"adjacent", "A東京", "[A][CITY]", []Span{{1, 7, "CITY", 1}, {0, 1, "A", 1}}},
		{"overlap", "x123456y", "x[LEFT]y", []Span{{3, 7, "RIGHT", 1}, {1, 5, "LEFT", 1}, {2, 4, "INNER", 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := Preview(strings.NewReader(tc.text), &out, func(string) []Span { return tc.spans })
			if err != nil || out.String() != tc.want {
				t.Fatalf("got %q, err=%v", out.String(), err)
			}
		})
	}
}

func TestPreviewLimit(t *testing.T) {
	text := strings.Repeat("a", maxTextBytes)
	if err := Preview(strings.NewReader(text), io.Discard, noHits); err != nil {
		t.Fatal(err)
	}
	in := strings.NewReader(text + "ab")
	var out bytes.Buffer
	if err := Preview(in, &out, noHits); err != errRequest || out.Len() != 0 || in.Len() != 1 {
		t.Fatal("oversized preview should stop after one extra byte and write nothing")
	}
}

func TestPreviewRejectsWithoutEcho(t *testing.T) {
	for _, tc := range []struct {
		in   io.Reader
		scan Scanner
		want error
	}{
		{strings.NewReader("secret\xff"), noHits, errRequest},
		{iotest.ErrReader(errors.New("secret")), noHits, errRequest},
		{strings.NewReader("secret"), func(s string) []Span { panic(s) }, errScan},
		{strings.NewReader("secret"), func(string) []Span { return []Span{{0, 9, "X", 1}} }, errScan},
	} {
		var out bytes.Buffer
		if err := Preview(tc.in, &out, tc.scan); err != tc.want || out.Len() != 0 {
			t.Fatal("preview must fail without output or sensitive diagnostics")
		}
	}
}
