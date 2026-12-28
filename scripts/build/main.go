// Command build produces deterministic, dependency-free native plugin archives
// and a portable npm-layout tarball. It never publishes or installs anything.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type entry struct {
	name string
	data []byte
	mode fs.FileMode
}

var sums []string

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func read(name string) []byte { b, e := os.ReadFile(name); check(e); return b }
func save(name string, data []byte) {
	check(os.WriteFile(filepath.Join("dist", name), data, 0644))
	sums = append(sums, fmt.Sprintf("%x  %s\n", sha256.Sum256(data), name))
	fmt.Printf("%s  %d bytes\n", name, len(data))
}
func nativeZip(files []entry, modTime time.Time) []byte {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range files {
		h := zip.FileHeader{Name: "magpie-privacy-jp/" + f.name, Method: zip.Deflate, Modified: modTime}
		h.SetMode(f.mode)
		w, err := z.CreateHeader(&h)
		check(err)
		_, err = w.Write(f.data)
		check(err)
	}
	check(z.Close())
	return buf.Bytes()
}
func npmTar(files []entry, modTime time.Time) []byte {
	var buf bytes.Buffer
	gzipper := gzip.NewWriter(&buf)
	w := tar.NewWriter(gzipper)
	for _, f := range files {
		h := tar.Header{Name: "package/" + f.name, Mode: int64(f.mode), Size: int64(len(f.data)), ModTime: modTime, Typeflag: tar.TypeReg, Format: tar.FormatUSTAR}
		check(w.WriteHeader(&h))
		_, err := w.Write(f.data)
		check(err)
	}
	check(w.Close())
	check(gzipper.Close())
	return buf.Bytes()
}
func compile(osName, arch, ver, out string) {
	cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w -buildid= -X main.version="+ver, "-o", out, "./cmd/detect")
	cmd.Env = append(cmd.Environ(), "CGO_ENABLED=0", "GOOS="+osName, "GOARCH="+arch, "GOWORK=off", "GOPROXY=off", "GOTOOLCHAIN=local", "GOFLAGS=")
	cmd.Stderr = os.Stderr
	check(cmd.Run())
	check(os.Chmod(out, 0755))
}
func main() {
	var meta struct{ Name, Version string }
	manifest := read("package.json")
	check(json.Unmarshal(manifest, &meta))
	if meta.Name != "magpie-privacy-jp" || meta.Version == "" || strings.ContainsAny(meta.Version, "/\\ \t\n") {
		panic("invalid manifest")
	}
	windowsHeader, err := windowsManifest(manifest)
	check(err)
	modTime, err := resolveArchiveModTime(meta.Version, read("CHANGELOG.md"))
	check(err)
	check(os.MkdirAll("dist", 0755))
	var docs []entry
	for _, name := range []string{"README.md", "README.ja.md", "README.zh-CN.md", "CHANGELOG.md", "LICENSE", "icon.svg"} {
		docs = append(docs, entry{name, read(name), 0644})
	}
	// Never include the whole working folder or files outside the allowlist.
	launcher := bytes.ReplaceAll(read(defaultCommand), []byte("\r\n"), []byte("\n"))
	check(os.Chmod(defaultCommand, 0755))
	multi := append([]entry{{"package.json", manifest, 0644}, {defaultCommand, launcher, 0755}}, docs...)
	stem := meta.Name + "-" + meta.Version
	// Keep the source bundle independent from locally compiled binaries.
	source := append([]entry(nil), multi...)
	for _, name := range []string{"go.mod", ".gitattributes", ".gitignore", ".github/workflows/ci.yml", ".github/workflows/release.yml", "scripts/smoke-magpie.ps1"} {
		source = append(source, entry{name, read(name), 0644})
	}
	for _, dir := range []string{"cmd/detect", "internal/detector", "internal/wire", "scripts/build"} {
		names, err := os.ReadDir(dir)
		check(err)
		for _, file := range names {
			if file.Type().IsRegular() && strings.HasSuffix(file.Name(), ".go") {
				name := dir + "/" + file.Name()
				source = append(source, entry{name, read(name), 0644})
			}
		}
	}
	save(stem+"-source.zip", nativeZip(source, modTime))
	for _, target := range []string{"windows-amd64", "windows-arm64", "darwin-amd64", "darwin-arm64", "linux-amd64", "linux-arm64"} {
		osName, arch, _ := strings.Cut(target, "-")
		universalName := defaultCommand + "-" + target
		nativeName := defaultCommand
		header := manifest
		if osName == "windows" {
			header = windowsHeader
			nativeName = windowsCommand
			universalName = windowsCommand
		}
		buildOut := universalName
		if target == "windows-arm64" {
			// Native ZIP only. The universal package ships the x64 executable.
			universalName = ""
			buildOut = "dist/detect-windows-arm64.exe"
		}
		compile(osName, arch, meta.Version, buildOut)
		binary := read(buildOut)
		if universalName == "" {
			check(os.Remove(buildOut))
		} else {
			multi = append(multi, entry{universalName, binary, 0755})
		}
		native := append([]entry{{"package.json", header, 0644}, {nativeName, binary, 0755}}, docs...)
		save(stem+"-"+target+".zip", nativeZip(native, modTime))
	}
	var binHashes []string
	for _, f := range multi {
		if strings.HasPrefix(f.name, "bin/") {
			binHashes = append(binHashes, fmt.Sprintf("%x  %s\n", sha256.Sum256(f.data), f.name))
		}
	}
	sort.Strings(binHashes)
	hashes := []byte(strings.Join(binHashes, ""))
	check(os.WriteFile("bin/SHA256SUMS", hashes, 0644))
	multi = append(multi, entry{"bin/SHA256SUMS", hashes, 0644})
	save(stem+".tgz", npmTar(multi, modTime))
	sort.Strings(sums)
	check(os.WriteFile("dist/SHA256SUMS", []byte(strings.Join(sums, "")), 0644))
}
