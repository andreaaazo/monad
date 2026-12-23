// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Tables of faults are the specification.
package fonts

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestTheRepositoryHoldsNoFont(t *testing.T) {
	t.Parallel()

	for _, name := range findFonts(t, ".") {
		t.Errorf("%s holds a font: take it out before you push, "+
			"since what is public cannot be called back", name)
	}
}

func TestEachFontIsFound(t *testing.T) {
	t.Parallel()

	const font, text = "wOF2\x00\x01\x00\x00\x00\x00\x00\x00", "text"

	page := strings.Repeat(" ", 512) + base64.StdEncoding.EncodeToString([]byte(font))
	root := t.TempDir()
	runGit(t, root, "init", "--quiet")

	write(t, root, ".gitignore", "ignored.woff2")
	write(t, root, "folder/tracked.woff2", font)
	write(t, root, "removed.woff2", font)
	write(t, root, "replaced/font.woff2", font)
	write(t, root, "tracked.txt", text)
	runGit(t, root, "add", ".")

	err := errors.Join(
		os.Remove(filepath.Join(root, "removed.woff2")),
		os.RemoveAll(filepath.Join(root, "replaced")),
		os.Symlink("ignored.woff2", filepath.Join(root, "link.woff2")),
	)
	if err != nil {
		t.Fatal(err)
	}

	write(t, root, "ignored.woff2", font)
	write(t, root, "long page.css", page)
	write(t, root, "new folder/font.bin", font)
	write(t, root, "replaced", text)
	runGit(t, root, "init", "--quiet", "nested")

	got := findFonts(t, filepath.Join(root, "folder"))
	slices.Sort(got)

	want := []string{
		"folder/tracked.woff2", "long page.css", "new folder/font.bin", "removed.woff2",
		"replaced/font.woff2",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestGitSeesNothingOfTheMachine(t *testing.T) {
	decoy, home, root := t.TempDir(), t.TempDir(), t.TempDir()

	runGit(t, decoy, "init", "--quiet")
	write(t, home, ".config/git/ignore", "*")
	write(t, home, "config", "[core]\n\texcludesFile = "+home+"/.config/git/ignore")

	index := filepath.Join(decoy, ".git", "index")

	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "config"))
	t.Setenv("GIT_DIR", filepath.Join(decoy, ".git"))
	t.Setenv("GIT_INDEX_FILE", index)
	t.Setenv("HOME", home)

	runGit(t, root, "init", "--quiet")
	write(t, root, "new.woff2", "wOF2\x00")

	if got := findFonts(t, root); !slices.Equal(got, []string{"new.woff2"}) {
		t.Errorf("got %q, want the new font alone", got)
	}

	runGit(t, root, "add", ".")

	_, err := os.Stat(index)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("another repository got the files of this one: %v", err)
	}
}

func TestFontsAreKnownByTheirContent(t *testing.T) {
	t.Parallel()

	encode := func(start string) string {
		header := start + strings.Repeat("\x00", 12-len(start))

		return base64.StdEncoding.EncodeToString([]byte(header))
	}

	image, woff2 := encode("\x89PNG\r\n\x1a\n"), encode("wOF2\x00\x01")

	for content, want := range map[string]bool{
		"\x00" + strings.Repeat("a", 33) + "LP":    true,
		"\x01" + strings.Repeat("\x00", 33) + "LP": true,
		"OTTO\x00":         true,
		"\x00\x01\x00\x00": true,
		"wOFF\x00":         true,
		"wOF2\x00":         true,
		"ttcf\x00":         true,

		"":                             false,
		"OTTO is eight in Italian":     false,
		"\x1f\x8b\x08\x00":             false,
		"\x89PNG\r\n\x1a\n\x00":        false,
		strings.Repeat("a", 34) + "LP": false,

		encode("OTTO\x00\x3f"):             true,
		encode("\x00\x01\x00\x00\x00\x3e"): true,
		encode("wOFF\x00\x01"):             true,
		encode("wOFFOTTO"):                 true,
		encode("wOF2OTTO"):                 true,
		encode("ttcf\x00\x01"):             true,
		woff2:                              true,
		image:                              false,
		"0" + woff2 + "\n" + "A" + woff2 + "\n" + "a" + woff2: false,
		"+" + woff2 + "\n" + "/" + woff2:                      false,
		woff2[:15]:                                            false,

		`{"font":"` + woff2 + `"}`:                            true,
		`{"text":"font:\n` + woff2 + `"}`:                     true,
		"FONT=" + woff2:                                       true,
		image + "\n" + woff2:                                  true,
		`url("data:font/woff2;base64,` + woff2 + `")`:         true,
		`url("data:font/woff2;base64, ` + woff2 + `")`:        true,
		`url("data:image/svg+xml,...base64%2C` + woff2 + `")`: true,
		`url("data:image/svg+xml,...base64%2c` + woff2 + `")`: true,
		`url("data:image/png;base64,` + image + `")`:          false,
	} {
		if got := holdsFont([]byte(content)); got != want {
			t.Errorf("%q: got %t, want %t", content, got, want)
		}
	}
}

func findFonts(t *testing.T, folder string) []string {
	t.Helper()

	root := strings.TrimSuffix(runGit(t, folder, "rev-parse", "--show-toplevel"), "\n")
	listed := runGit(t, root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")

	return slices.DeleteFunc(strings.Split(listed, "\x00"), func(name string) bool {
		return !holdsFont(readListed(t, root, name))
	})
}

func holdsFont(content []byte) bool {
	starts := []string{"AAEAA", "T1RUT", "d09GM", "d09GR", "dHRjZ"}

	return isFont(content) || slices.ContainsFunc(starts, func(start string) bool {
		inText := `(?:^|[^0-9A-Za-z+/]|\\n|%[0-9A-Fa-f]{2})` + start + `[0-9A-Za-z+/]{11}`

		return bytes.Contains(content, []byte(start)) && regexp.MustCompile(inText).Match(content)
	})
}

func isFont(content []byte) bool {
	kind := http.DetectContentType(content)

	return (strings.HasPrefix(kind, "font/") || kind == "application/vnd.ms-fontobject") &&
		bytes.IndexByte(content, 0) >= 0
}

func readListed(t *testing.T, root, name string) []byte {
	t.Helper()

	file := filepath.Join(root, name)

	entry, err := os.Lstat(file)
	if err != nil {
		return []byte(runGit(t, root, "show", ":"+name))
	}

	if !entry.Mode().IsRegular() {
		return nil
	}

	content, err := os.ReadFile(file) //nolint:gosec // Git lists the names.
	if err != nil {
		t.Fatal(err)
	}

	return content
}

func runGit(t *testing.T, folder string, arguments ...string) string {
	t.Helper()

	//nolint:gosec // The arguments are those of these tests.
	command := exec.CommandContext(t.Context(), "git", arguments...)
	command.Dir = folder
	command.Env = []string{"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}

	output, err := command.Output()
	if err != nil {
		t.Fatalf("git %v: %v", arguments, err)
	}

	return string(output)
}

func write(t *testing.T, root, name, content string) {
	t.Helper()

	file := filepath.Join(root, name)

	err := errors.Join(
		os.MkdirAll(filepath.Dir(file), 0o700),
		os.WriteFile(file, []byte(content), 0o600),
	)
	if err != nil {
		t.Fatal(err)
	}
}
