// Command release builds agyuse for every supported platform and lays out the files to
// publish: archives for a GitHub Release and npm packages, all from the same binaries.
//
//	go run ./scripts/release -version 0.1.0
//
// It only writes to dist/; publishing stays a manual step.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type target struct {
	goos, goarch, npmOS, npmCPU string
	npm                         bool // publish an npm platform package
}

// npm blocked the name agyuse-win32-arm64 by spam detection; until npm allows it,
// Windows arm64 is only released as an archive.
var targets = []target{
	{"darwin", "arm64", "darwin", "arm64", true},
	{"darwin", "amd64", "darwin", "x64", true},
	{"linux", "amd64", "linux", "x64", true},
	{"linux", "arm64", "linux", "arm64", true},
	{"windows", "amd64", "win32", "x64", true},
	{"windows", "arm64", "win32", "arm64", false},
}

const (
	description = "Switch Antigravity (agy CLI and desktop app) accounts and see their quota"
	homepage    = "https://superyang006.github.io/agyuse/"
)

var repository = repo{Type: "git", URL: "git+https://github.com/SuperYang006/agyuse.git"}

type repo struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

// The package.json layouts, as structs so the fields keep npm's usual order.
type platformPackage struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	License     string   `json:"license"`
	Repository  repo     `json:"repository"`
	OS          []string `json:"os"`
	CPU         []string `json:"cpu"`
	Files       []string `json:"files"`
}

type mainPackage struct {
	Name                 string            `json:"name"`
	Version              string            `json:"version"`
	Description          string            `json:"description"`
	Homepage             string            `json:"homepage"`
	License              string            `json:"license"`
	Repository           repo              `json:"repository"`
	Keywords             []string          `json:"keywords"`
	Bin                  map[string]string `json:"bin"`
	Files                []string          `json:"files"`
	Engines              map[string]string `json:"engines"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
}

func main() {
	version := flag.String("version", "", "version to build, such as 0.1.0")
	allowDirty := flag.Bool("allow-dirty", false, "build from a working tree with uncommitted changes (for rehearsal only)")
	flag.Parse()
	if !regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$`).MatchString(*version) {
		fail("usage: go run ./scripts/release -version 0.1.0")
	}
	if out, err := exec.Command("git", "status", "--porcelain").Output(); err != nil {
		fail("git status: %v", err)
	} else if len(out) > 0 && !*allowDirty {
		fail("the working tree has uncommitted changes; published versions must come from a commit")
	}

	must(os.RemoveAll("dist"))
	releaseDir := filepath.Join("dist", "release")
	npmDir := filepath.Join("dist", "npm")
	must(os.MkdirAll(releaseDir, 0o755))

	var checksums []string
	optional := map[string]string{}
	for _, t := range targets {
		exe := "agyuse"
		if t.goos == "windows" {
			exe += ".exe"
		}
		pkgName := fmt.Sprintf("agyuse-%s-%s", t.npmOS, t.npmCPU)
		binary := filepath.Join(npmDir, pkgName, "bin", exe)
		if !t.npm {
			binary = filepath.Join("dist", "bin", t.goos+"-"+t.goarch, exe)
		}
		build(t, *version, binary)

		if t.npm {
			writePackageJSON(filepath.Join(npmDir, pkgName), platformPackage{
				Name:        pkgName,
				Version:     *version,
				Description: fmt.Sprintf("The %s/%s binary of agyuse", t.npmOS, t.npmCPU),
				License:     "MIT",
				Repository:  repository,
				OS:          []string{t.npmOS},
				CPU:         []string{t.npmCPU},
				Files:       []string{"bin/"},
			})
			optional[pkgName] = *version
		}

		name := fmt.Sprintf("agyuse_%s_%s_%s", *version, t.goos, t.goarch)
		archive := filepath.Join(releaseDir, name+".tar.gz")
		if t.goos == "windows" {
			archive = filepath.Join(releaseDir, name+".zip")
			writeZip(archive, binary, exe)
		} else {
			writeTarGz(archive, binary, exe)
		}
		checksums = append(checksums, sha256File(archive)+"  "+filepath.Base(archive))
	}
	must(os.WriteFile(filepath.Join(releaseDir, "checksums.txt"), []byte(strings.Join(checksums, "\n")+"\n"), 0o644))

	mainDir := filepath.Join(npmDir, "agyuse")
	copyFile("npm/agyuse.js", filepath.Join(mainDir, "bin", "agyuse.js"), 0o755)
	for _, f := range []string{"README.md", "README.en.md", "LICENSE"} {
		copyFile(f, filepath.Join(mainDir, f), 0o644)
	}
	writePackageJSON(mainDir, mainPackage{
		Name:                 "agyuse",
		Version:              *version,
		Description:          description,
		Homepage:             homepage,
		License:              "MIT",
		Repository:           repository,
		Keywords:             []string{"antigravity", "agy", "account", "switch", "quota", "cli"},
		Bin:                  map[string]string{"agyuse": "bin/agyuse.js"},
		Files:                []string{"bin/", "README.en.md"},
		Engines:              map[string]string{"node": ">=16"},
		OptionalDependencies: optional,
	})

	fmt.Printf(`Built agyuse %[1]s into dist/.

GitHub Release v%[1]s: upload every file in dist/release/.

npm: publish the platform packages first, then agyuse:
`, *version)
	for _, t := range targets {
		if t.npm {
			fmt.Printf("  (cd dist/npm/agyuse-%s-%s && npm publish --access public)\n", t.npmOS, t.npmCPU)
		}
	}
	fmt.Println("  (cd dist/npm/agyuse && npm publish --access public)")
}

func build(t target, version, out string) {
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w -X main.version="+version, "-o", out, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+t.goos, "GOARCH="+t.goarch)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fail("build %s/%s: %v", t.goos, t.goarch, err)
	}
}

func writePackageJSON(dir string, pkg any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	must(enc.Encode(pkg))
	must(os.MkdirAll(dir, 0o755))
	must(os.WriteFile(filepath.Join(dir, "package.json"), buf.Bytes(), 0o644))
}

func writeTarGz(path, binary, name string) {
	f, err := os.Create(path)
	must(err)
	defer f.Close()
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	data, err := os.ReadFile(binary)
	must(err)
	must(tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(data))}))
	_, err = tw.Write(data)
	must(err)
	must(tw.Close())
	must(gz.Close())
}

func writeZip(path, binary, name string) {
	f, err := os.Create(path)
	must(err)
	defer f.Close()
	zw := zip.NewWriter(f)
	w, err := zw.Create(name)
	must(err)
	src, err := os.Open(binary)
	must(err)
	defer src.Close()
	_, err = io.Copy(w, src)
	must(err)
	must(zw.Close())
}

func copyFile(src, dst string, mode os.FileMode) {
	data, err := os.ReadFile(src)
	must(err)
	must(os.MkdirAll(filepath.Dir(dst), 0o755))
	must(os.WriteFile(dst, data, mode))
}

func sha256File(path string) string {
	data, err := os.ReadFile(path)
	must(err)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func must(err error) {
	if err != nil {
		fail("%v", err)
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "release: "+format+"\n", args...)
	os.Exit(1)
}
