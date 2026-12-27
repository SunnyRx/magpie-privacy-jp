package main

import (
	"bytes"
	"strings"
	"testing"

	"magpie-privacy-jp/internal/wire"
)

func TestModes(t *testing.T) {
	const emptyFrame = "\x00\x00\x00\x00"
	var defaultReply bytes.Buffer
	if code := run(nil, strings.NewReader(emptyFrame), &defaultReply, nil); code != 0 || !strings.HasSuffix(defaultReply.String(), "\n"+emptyFrame) {
		t.Fatal("default mode must speak pf-serve")
	}
	var rulesReply bytes.Buffer
	if code := run([]string{"--rules"}, strings.NewReader(emptyFrame), &rulesReply, nil); code != 0 || !bytes.Equal(defaultReply.Bytes(), rulesReply.Bytes()) {
		t.Fatal("--rules should be identical to default mode")
	}
	var v bytes.Buffer
	if code := run([]string{"--version"}, nil, &v, nil); code != 0 || v.String() != "magpie-privacy-jp "+version+"\n" {
		t.Fatal("version output must contain only the program name and version")
	}
	var preview bytes.Buffer
	scan := func(string) []wire.Span { return []wire.Span{{Start: 3, End: 6, Label: "JP_PHONE", Score: 1}} }
	if code := run([]string{"--preview"}, strings.NewReader("日123本"), &preview, scan); code != 0 || preview.String() != "日[JP_PHONE]本" {
		t.Fatal("preview must contain only the masked text")
	}
}

func TestRejectsTextArguments(t *testing.T) {
	for _, args := range [][]string{{""}, {"secret"}, {"--secret"}, {"--preview=secret"}, {"--preview", "secret"}, {"--rules", "secret"}, {"--version", "secret"}} {
		var out bytes.Buffer
		if code := run(args, nil, &out, nil); code != 2 || out.Len() != 0 {
			t.Fatal("bad arguments must return 2 without reading stdin or writing output")
		}
	}
}

func TestFailureExitCodes(t *testing.T) {
	var out bytes.Buffer
	if code := run([]string{"--preview"}, strings.NewReader("secret\xff"), &out, nil); code != 1 || out.Len() != 0 {
		t.Fatal("invalid preview must fail silently")
	}
	if code := run(nil, strings.NewReader("secret"), &out, nil); code != 1 || strings.Contains(out.String(), "secret") {
		t.Fatal("bad frame must fail without echoing input")
	}
}
