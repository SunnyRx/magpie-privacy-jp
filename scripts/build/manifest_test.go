package main

import (
	"encoding/json"
	"testing"
)

func TestWindowsManifest(t *testing.T) {
	const before = `{
  "command": "bin/detect",
  "description": "日本語",
  "magpie": {"other": {"command":"bin/detect"}, "privacyRules": {
    "args": ["bin/detect"], "command" : `
	const after = `, "categories": []
  }},
  "files": ["bin/detect"]
}
`
	const source = before + `"bin\/detect"` + after
	const want = before + `"bin/detect.exe"` + after
	manifest := []byte(source)
	for i := 0; i < 2; i++ {
		got, err := windowsManifest(manifest)
		if err != nil || !json.Valid(got) || string(got) != want {
			t.Fatalf("unexpected Windows manifest: %s, err=%v", got, err)
		}
		if string(manifest) != source {
			t.Fatal("modified the source manifest")
		}
	}
}

func TestWindowsManifestRejectsInvalidCommand(t *testing.T) {
	for _, source := range []string{
		`{"magpie":`, `{"command":"bin/detect"}`, `{"magpie":{"privacyRules":[]}}`,
		`{"magpie":{"privacyRules":{"args":["bin/detect"]}}}`,
		`{"magpie":{"privacyRules":{"command":1}}}`,
		`{"magpie":{"privacyRules":{"command":"bin/other"}}}`,
		`{"magpie":{"privacyRules":{"command":"bin/detect","command":"bin/detect"}}}`,
	} {
		if _, err := windowsManifest([]byte(source)); err == nil {
			t.Errorf("accepted %s", source)
		}
	}
}
