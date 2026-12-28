package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	defaultEpoch      = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	minArchiveModTime = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
	maxArchiveModTime = time.Date(2099, 12, 31, 23, 59, 59, 0, time.UTC)
	isoDatePattern    = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)
)

// resolveArchiveModTime returns a deterministic archive timestamp so clean
// rebuilds from Git and source.zip produce identical hashes while preserving
// a real release date instead of 2000-01-01.
//
// Precedence: SOURCE_DATE_EPOCH -> matching CHANGELOG.md release heading ->
// git HEAD commit time -> defaultEpoch.
func resolveArchiveModTime(version string, changelog []byte) (time.Time, error) {
	return resolveArchiveModTimeWith(version, changelog, os.LookupEnv, gitHeadModTime)
}

func resolveArchiveModTimeWith(
	version string,
	changelog []byte,
	lookupEnv func(string) (string, bool),
	gitTime func() (time.Time, bool),
) (time.Time, error) {
	if raw, ok := lookupEnv("SOURCE_DATE_EPOCH"); ok && strings.TrimSpace(raw) != "" {
		t, err := parseUnixSeconds(raw)
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid SOURCE_DATE_EPOCH: %w", err)
		}
		return t, nil
	}
	if t, ok := changelogReleaseModTime(version, changelog); ok {
		return t, nil
	}
	if gitTime != nil {
		if t, ok := gitTime(); ok && validArchiveModTime(t) {
			return t.UTC(), nil
		}
	}
	return defaultEpoch, nil
}

func parseUnixSeconds(raw string) (time.Time, error) {
	sec, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	t := time.Unix(sec, 0).UTC()
	if !validArchiveModTime(t) {
		return time.Time{}, fmt.Errorf("timestamp %s out of ZIP range [%s, %s]",
			t.Format(time.RFC3339),
			minArchiveModTime.Format("2006-01-02"),
			maxArchiveModTime.Format("2006-01-02"))
	}
	return t, nil
}

func validArchiveModTime(t time.Time) bool {
	u := t.UTC()
	return !u.Before(minArchiveModTime) && !u.After(maxArchiveModTime)
}

func changelogReleaseModTime(version string, changelog []byte) (time.Time, bool) {
	want := normalizeVersionToken(version)
	if want == "" {
		return time.Time{}, false
	}
	text := strings.ReplaceAll(string(changelog), "\r\n", "\n")
	for _, line := range strings.Split(text, "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "## ")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 2 {
			continue
		}
		if normalizeVersionToken(fields[0]) != want {
			continue
		}
		dateStr := isoDatePattern.FindString(rest[len(fields[0]):])
		if dateStr == "" {
			continue
		}
		d, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}
		// Use UTC noon so date-only release stamps format as the same calendar
		// day across UTC-11 through UTC+11.
		t := time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, time.UTC)
		if validArchiveModTime(t) {
			return t, true
		}
	}
	return time.Time{}, false
}

func normalizeVersionToken(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	s = strings.TrimPrefix(s, "v")
	return s
}

func gitHeadModTime() (time.Time, bool) {
	out, err := exec.Command("git", "log", "-1", "--format=%ct").Output()
	if err != nil {
		return time.Time{}, false
	}
	t, err := parseUnixSeconds(string(bytes.TrimSpace(out)))
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}
