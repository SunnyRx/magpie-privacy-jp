package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

const (
	defaultCommand = "bin/detect"
	windowsCommand = defaultCommand + ".exe"
)

// Replace only the command token. Retain key order, whitespace, escapes and
// unrelated occurrences of the launcher path byte for byte.
func windowsManifest(manifest []byte) ([]byte, error) {
	if !json.Valid(manifest) {
		return nil, fmt.Errorf("invalid package.json")
	}
	start, end := 0, len(manifest)
	for _, key := range []string{"magpie", "privacyRules", "command"} {
		first, last, err := memberRange(manifest[start:end], key)
		if err != nil {
			return nil, err
		}
		start, end = start+first, start+last
	}
	var command string
	if json.Unmarshal(manifest[start:end], &command) != nil || command != defaultCommand {
		return nil, fmt.Errorf("expected magpie.privacyRules.command to be %q", defaultCommand)
	}
	replacement, err := json.Marshal(windowsCommand)
	if err != nil {
		return nil, err
	}
	return slices.Concat(manifest[:start], replacement, manifest[end:]), nil
}

// memberRange finds the unique direct member of a validated JSON object.
func memberRange(object []byte, key string) (int, int, error) {
	dec := json.NewDecoder(bytes.NewReader(object))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		return 0, 0, fmt.Errorf("expected object containing %q", key)
	}
	start, end := -1, 0
	for dec.More() {
		name, err := dec.Token()
		if err != nil {
			return 0, 0, err
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return 0, 0, err
		}
		if name == key {
			if start >= 0 {
				return 0, 0, fmt.Errorf("duplicate manifest key %q", key)
			}
			end = int(dec.InputOffset())
			start = end - len(value)
		}
	}
	if start < 0 {
		return 0, 0, fmt.Errorf("missing manifest key %q", key)
	}
	return start, end, nil
}
