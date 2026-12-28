package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"testing"
	"time"
)

func TestResolveArchiveModTimePrecedence(t *testing.T) {
	changelog := []byte("# Changelog\n\n## 0.1.0-rc.1 · 2026-12-20\n\n## 0.1.0 · 2026-12-27\n")
	noEnv := func(string) (string, bool) { return "", false }
	gitFallback := func() (time.Time, bool) {
		return time.Date(2026, 12, 28, 3, 4, 5, 0, time.UTC), true
	}

	// 1. SOURCE_DATE_EPOCH takes precedence over CHANGELOG.md and git.
	got, err := resolveArchiveModTimeWith("0.1.0", changelog, func(k string) (string, bool) {
		if k == "SOURCE_DATE_EPOCH" {
			return "1766880000", true // 2025-12-28T00:00:00Z
		}
		return "", false
	}, gitFallback)
	if err != nil || !got.Equal(time.Unix(1766880000, 0).UTC()) {
		t.Fatalf("SOURCE_DATE_EPOCH: got=%v err=%v", got, err)
	}

	// 2. Empty/whitespace SOURCE_DATE_EPOCH falls through to CHANGELOG.md exact version match.
	got, err = resolveArchiveModTimeWith("0.1.0", changelog, func(k string) (string, bool) {
		return "   ", true
	}, gitFallback)
	wantChangelog := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	if err != nil || !got.Equal(wantChangelog) {
		t.Fatalf("CHANGELOG match: got=%v want=%v err=%v", got, wantChangelog, err)
	}

	// 3. Unlisted version falls back to git HEAD commit time.
	got, err = resolveArchiveModTimeWith("0.2.0", changelog, noEnv, gitFallback)
	wantGit := time.Date(2026, 12, 28, 3, 4, 5, 0, time.UTC)
	if err != nil || !got.Equal(wantGit) {
		t.Fatalf("git fallback: got=%v want=%v err=%v", got, wantGit, err)
	}

	// 4. Missing changelog entry and unavailable git falls back to defaultEpoch.
	got, err = resolveArchiveModTimeWith("0.2.0", changelog, noEnv, func() (time.Time, bool) {
		return time.Time{}, false
	})
	if err != nil || !got.Equal(defaultEpoch) {
		t.Fatalf("default fallback: got=%v want=%v err=%v", got, defaultEpoch, err)
	}
}

func TestResolveArchiveModTimeRejectsInvalidEnv(t *testing.T) {
	for _, raw := range []string{"not-a-number", "0", "315532799", "4102444800"} {
		_, err := resolveArchiveModTimeWith("0.1.0", nil, func(string) (string, bool) {
			return raw, true
		}, nil)
		if err == nil {
			t.Errorf("accepted invalid SOURCE_DATE_EPOCH=%q", raw)
		}
	}
}

func TestChangelogReleaseModTimeFormats(t *testing.T) {
	cases := []struct {
		name      string
		version   string
		changelog string
		want      time.Time
		wantOK    bool
	}{
		{
			name:      "dot separator",
			version:   "0.1.0",
			changelog: "# Changelog\r\n\r\n## 0.1.0 · 2026-12-27\r\n",
			want:      time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC),
			wantOK:    true,
		},
		{
			name:      "bracketed with dash",
			version:   "0.2.0",
			changelog: "## [0.2.0] - 2026-12-29\n",
			want:      time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC),
			wantOK:    true,
		},
		{
			name:      "v prefix with parens",
			version:   "0.3.0",
			changelog: "## v0.3.0 (2027-01-05)\n",
			want:      time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC),
			wantOK:    true,
		},
		{
			name:      "does not prefix-match prerelease",
			version:   "0.1.0",
			changelog: "## 0.1.0-rc.1 · 2026-12-20\n",
			wantOK:    false,
		},
		{
			name:      "rejects pre-1980 date",
			version:   "0.1.0",
			changelog: "## 0.1.0 · 1979-12-31\n",
			wantOK:    false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := changelogReleaseModTime(tc.version, []byte(tc.changelog))
			if ok != tc.wantOK || (tc.wantOK && !got.Equal(tc.want)) {
				t.Fatalf("got=(%v, %v), want=(%v, %v)", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestArchiveModTimeStamped(t *testing.T) {
	want := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	files := []entry{{name: "README.md", data: []byte("hello\n"), mode: 0644}}

	zipBytes := nativeZip(files, want)
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil || len(zr.File) != 1 {
		t.Fatalf("zip read failed: len=%d err=%v", len(zr.File), err)
	}
	if !zr.File[0].Modified.UTC().Equal(want) {
		t.Fatalf("zip Modified=%v want=%v", zr.File[0].Modified.UTC(), want)
	}

	tgzBytes := npmTar(files, want)
	gr, err := gzip.NewReader(bytes.NewReader(tgzBytes))
	if err != nil {
		t.Fatalf("gzip read failed: %v", err)
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	hdr, err := tr.Next()
	if err != nil {
		t.Fatalf("tar read failed: %v", err)
	}
	if !hdr.ModTime.UTC().Equal(want) {
		t.Fatalf("tar ModTime=%v want=%v", hdr.ModTime.UTC(), want)
	}
	if _, err := tr.Next(); err != io.EOF {
		t.Fatalf("expected EOF, got %v", err)
	}
}
