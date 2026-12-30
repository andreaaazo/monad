// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names are the executable specification.
package fonts

import (
	"context"
	"errors"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/armorer/internal/browser"
)

func TestAPageDrawsWithEachFile(t *testing.T) {
	t.Parallel()

	opened := startBrowser(t)
	openPage(t, opened)

	err := opened.Evaluate(pageCheck(t), nil)
	if err != nil {
		t.Fatalf("the check of docs/web.md stops a page that has every face: %v", err)
	}

	var got map[string][2]int

	err = opened.Evaluate(`(() => {
		const pen = document.createElement("canvas").getContext("2d");
		const loaded = [...document.fonts].filter((face) => face.status === "loaded");
		return Object.fromEntries(loaded.map(({ family }) => {
			pen.font = "1000px " + family;
			const { actualBoundingBoxRight, width } = pen.measureText("&");
			return [family.replaceAll('"', ""), [width, actualBoundingBoxRight].map(Math.round)];
		}));
	})()`, &got)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string][2]int{
		"Barlow": {675, 625}, "Inter": {608, 610}, "JetBrains Mono": {600, 625},
		"Literata": {799, 782},
	}
	if !maps.Equal(got, want) {
		t.Errorf("a page draws an & of the width and the right edge %v, want %v: "+
			"a face has the file of another font", got, want)
	}
}

func TestThePageCheckStopsWithoutAFace(t *testing.T) {
	t.Parallel()

	opened := startBrowser(t)

	for _, family := range []string{"Barlow", "Inter", "JetBrains Mono", "Literata"} {
		openPage(t, opened, `"`+family+`";`, `"No face";`)

		err := opened.Evaluate(pageCheck(t), nil)
		if err == nil || !strings.Contains(err.Error(), "Error: no fonts/fonts.css") {
			t.Errorf("the check of docs/web.md says %v of a page with no %s", err, family)
		}
	}

	openPage(t, opened, `url("`, `url("data:,`)

	err := opened.Evaluate(pageCheck(t), nil)
	if err == nil || !strings.Contains(err.Error(), "NetworkError") {
		t.Errorf("the check of docs/web.md says %v of a page where no file arrives", err)
	}
}

func TestTheFacesAreTheseAlone(t *testing.T) {
	t.Parallel()

	const header = `/*
 * SPDX-FileCopyrightText: 2026 Andrea Zorzi
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 */
`

	faces := []string{
		`font-family: "Barlow"; font-weight: 500; font-display: swap; ` +
			`src: url("barlow/Barlow-Medium.woff2") format("woff2");`,
		`font-family: "Barlow fallback"; size-adjust: 97%; ascent-override: 103.1%; ` +
			`descent-override: 20.6%; line-gap-override: 0%; ` +
			`src: local("Arial"), local("Liberation Sans");`,
		`font-family: "Inter"; font-weight: 100 900; font-display: swap; ` +
			`src: url("inter/InterVariable.woff2") format("woff2");`,
		`font-family: "Inter fallback"; font-weight: 100 599; size-adjust: 105%; ` +
			`ascent-override: 92.3%; descent-override: 23%; line-gap-override: 0%; ` +
			`src: local("Arial"), local("Liberation Sans");`,
		`font-family: "Inter fallback"; font-weight: 600 900; ` +
			`ascent-override: 96.9%; descent-override: 24.1%; line-gap-override: 0%; ` +
			`src: local("Arial Bold"), local("Liberation Sans Bold");`,
		`font-family: "JetBrains Mono"; font-weight: 100 800; font-display: swap; ` +
			`src: url("jetbrains-mono/JetBrainsMono%5Bwght%5D.ttf") format("truetype");`,
		`font-family: "JetBrains Mono fallback"; ` +
			`ascent-override: 102%; descent-override: 30%; line-gap-override: 0%; ` +
			`src: local("Courier New"), local("Liberation Mono");`,
		`font-family: "Literata"; font-weight: 200 900; font-display: swap; ` +
			`src: url("literata/Literata%5Bopsz,wght%5D.woff2") format("woff2");`,
		`font-family: "Literata fallback"; size-adjust: 117%; ` +
			`ascent-override: 100.6%; descent-override: 26.3%; line-gap-override: 0%; ` +
			`src: local("Times New Roman"), local("Liberation Serif");`,
	}
	rules := append(make([]string, 0, len(faces)+1), header)

	for _, face := range faces {
		rules = append(rules, "@font-face {\n  "+strings.ReplaceAll(face, "; ", ";\n  ")+"\n}\n")
	}

	got := strings.Split(string(readFile(t, "fonts.css")), "\n")
	want := strings.Split(strings.Join(rules, "\n"), "\n")

	if !slices.Equal(got, want) {
		t.Errorf("armorer/fonts/fonts.css has the lines %q, want %q", got, want)
	}
}

func TestTheFacesTakeTheFilesOfTheList(t *testing.T) {
	t.Parallel()

	digests := placeDigests(readFamilies(t))
	listed := make([]string, 0, len(digests))

	for name := range digests {
		address := url.URL{Path: name}
		listed = append(listed, address.String())
	}

	for _, address := range regexp.MustCompile(`url\("([^"]*)"\)`).
		FindAllStringSubmatch(string(readFile(t, "fonts.css")), -1) {
		if !slices.Contains(listed, address[1]) {
			t.Errorf("armorer/fonts/fonts.css takes %s, which is the address of no file of "+
				"armorer/fonts/fonts.json: a page would draw the substitute", address[1])
		}
	}
}

func openPage(t *testing.T, opened *browser.Browser, changes ...string) {
	t.Helper()

	site := t.TempDir()

	err := os.CopyFS(filepath.Join(site, "fonts"), os.DirFS("."))
	if err != nil {
		t.Fatal(err)
	}

	sheet := strings.NewReplacer(changes...).Replace(string(readFile(t, "fonts.css")))
	write(t, site, "fonts/fonts.css", sheet)
	write(t, site, "page.html", "<!doctype html>"+webPageBlock(t, "html"))

	page := url.URL{Scheme: "file", Path: filepath.Join(site, "page.html")}

	err = opened.Open(page.String(), 0)
	if err != nil {
		t.Fatal(err)
	}
}

func pageCheck(t *testing.T) string {
	t.Helper()

	module := "data:text/javascript," + url.PathEscape(webPageBlock(t, "js"))

	return `import("` + module + `").then(() => {})`
}

func webPageBlock(t *testing.T, language string) string {
	t.Helper()

	section := regexp.MustCompile("(?s)\n## Fonts\n.*?\n## ").
		FindString(string(readFile(t, "../docs/web.md")))

	blocks := regexp.MustCompile("(?s)```"+language+"\n(.*?)```").FindAllStringSubmatch(section, -1)
	if len(blocks) != 1 {
		t.Fatalf(
			"docs/web.md has %d blocks of %s, want the one of the faces",
			len(blocks),
			language,
		)
	}

	return blocks[0][1]
}

func startBrowser(t *testing.T) *browser.Browser {
	t.Helper()

	limited, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)

	opened, err := browser.Start(limited, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		closed := errors.Join(opened.Close(), limited.Err())
		if closed != nil {
			t.Error(closed)
		}
	})

	return opened
}
