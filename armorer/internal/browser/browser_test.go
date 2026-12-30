// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Test names and literals are the specification.
package browser_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/andreaaazo/monad/armorer/internal/browser"
)

func TestBrowserNamesTheTaskThatInstallsIt(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	_, err := browser.Start(t.Context(), t.TempDir(), nil)
	if err == nil || !strings.Contains(err.Error(), "run task bootstrap: ") {
		t.Errorf("says %v, want the task that installs the browser", err)
	}
}

func TestBrowserSaysThatItCannotStart(t *testing.T) {
	programs := t.TempDir()
	t.Setenv("PATH", programs)
	standIn(t, programs, "no program")

	_, err := browser.Start(t.Context(), t.TempDir(), nil)
	if err == nil || !strings.Contains(err.Error(), "start the browser: ") {
		t.Errorf("says %v, want that it does not start", err)
	}
}

func TestBrowserKeepsItsFilesInItsFolderAndSaysWhyItStops(t *testing.T) {
	programs, folder := t.TempDir(), t.TempDir()
	t.Setenv("PATH", programs)
	standIn(t, programs, `#!/bin/sh
printf '%s\n' "$@" "bus ${DBUS_SESSION_BUS_ADDRESS}" "runtime ${XDG_RUNTIME_DIR}" >&2
exit 1
`)

	_, err := browser.Start(t.Context(), folder, map[string]string{
		"blink-settings": "defaultFontSize=32", "user-data-dir": "/elsewhere",
	})
	if err == nil {
		t.Fatal("starts a program that stops at once")
	}

	for _, want := range []string{
		"\n--blink-settings=defaultFontSize=32\n",
		"\n--user-data-dir=" + folder + "/profile\n",
		"\nbus unix:path=" + folder + "/bus\n",
		"\nruntime " + folder + "\n",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("says %v, want %q", err, want)
		}
	}
}

func TestBrowserEndsWithItsContextAndStillSaysWhatItKnows(t *testing.T) {
	t.Parallel()

	limited, cancel := context.WithCancel(t.Context())
	defer cancel()

	opened, err := browser.Start(limited, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}

	faulty := open(t, opened, "<script>throw 'known';</script>")

	time.AfterFunc(100*time.Millisecond, cancel)

	endless := open(t, opened, "<script>for (;;);</script>")
	for want, err := range map[string]error{
		`the page fails: Uncaught "known"`:      faulty,
		`Uncaught "known"`:                      endless,
		"context canceled":                      endless,
		"/page.html, line 1)\ncontext canceled": opened.Evaluate("0", nil),
		"end the browser: context canceled":     opened.Close(),
	} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("says %v once its context ends, want %q", err, want)
		}
	}
}

func TestBrowserOpensAPageAsAPhoneDoes(t *testing.T) {
	t.Parallel()

	const asked = `<meta name="viewport" content="width=device-width">`

	opened := start(t)

	for _, phone := range []struct {
		open func(address string, width int) error
		page string
		want int
	}{
		{page: asked, open: opened.OpenOnPhone, want: 390},
		{page: "", open: opened.OpenOnPhone, want: 980},
		{page: "", open: opened.Open, want: 390},
	} {
		var got int

		err := errors.Join(
			phone.open(write(t, "<!doctype html>"+phone.page), 390),
			opened.Evaluate("document.documentElement.clientWidth", &got),
		)
		if err != nil || got != phone.want {
			t.Errorf("a page with %q is %d px wide: %v, want %d", phone.page, got, err, phone.want)
		}
	}
}

func TestBrowserAsksNothingOfTheNetwork(t *testing.T) {
	t.Parallel()

	var asked atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(writer http.ResponseWriter, _ *http.Request) {
			asked.Add(1)
			writer.Header().Set("Content-Type", "text/css")
		},
	))
	defer server.Close()

	named := strings.Replace(server.URL, "127.0.0.1", "localhost", 1)

	err := open(t, start(t), `
		<link rel="stylesheet" href="`+server.URL+`/a.css">
		<link rel="stylesheet" href="`+named+`/b.css">
	`)
	for _, address := range []string{server.URL + "/a.css", named + "/b.css"} {
		if err == nil || !strings.Contains(err.Error(), address) {
			t.Errorf("says %v, want the address that it does not reach: %s", err, address)
		}
	}

	if asked.Load() > 0 {
		t.Errorf("asks a server %d times", asked.Load())
	}
}

func TestBrowserSendsNoPacket(t *testing.T) {
	t.Parallel()

	heard, err := new(net.ListenConfig).ListenPacket(t.Context(), "udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	opened := start(t)

	err = open(t, opened, "")
	if err != nil {
		t.Fatal(err)
	}

	err = opened.Evaluate(`new Promise((done) => {
		const peer = new RTCPeerConnection({
			iceServers: [{ urls: "stun:`+heard.LocalAddr().String()+`" }],
		});
		peer.onicegatheringstatechange = () => peer.iceGatheringState === "complete" && done();
		peer.createDataChannel("");
		peer.createOffer().then((offer) => peer.setLocalDescription(offer));
		setTimeout(done, 1000);
	})`, nil)

	err = errors.Join(err, heard.SetReadDeadline(time.Now().Add(100*time.Millisecond)))
	if err != nil {
		t.Fatal(err)
	}

	_, sender, err := heard.ReadFrom(make([]byte, 1))
	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("%v sends a packet past the pipe: %v", sender, err)
	}

	err = heard.Close()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBrowserOpensAWindowOfTheWidthAsked(t *testing.T) {
	t.Parallel()

	opened := start(t)

	for asked, want := range map[int]int{320: 320, 0: 800} {
		err := opened.Open(write(t, ""), asked)
		if err != nil {
			t.Fatal(err)
		}

		var got int

		err = opened.Evaluate("innerWidth", &got)
		if err != nil {
			t.Fatal(err)
		}

		if got != want {
			t.Errorf("opens a window %d wide when asked for %d, want %d", got, asked, want)
		}
	}
}

func TestBrowserWaitsForWhatThePageLinks(t *testing.T) {
	t.Parallel()

	opened := start(t)
	late := emptyAfter(t, 300*time.Millisecond)

	err := open(t, opened, `
		<style>@font-face { font-family: early; src: url("data:,"); }</style>
		<p style="font-family: early">Words</p>
		<iframe srcdoc=""></iframe>
		<iframe src="`+late+`"></iframe>
	`)
	if err != nil {
		t.Fatal(err)
	}

	var got string

	err = opened.Evaluate("document.readyState", &got)
	if err != nil {
		t.Fatal(err)
	}

	if got != "complete" {
		t.Errorf("opens a page that is still %s", got)
	}
}

func TestBrowserWaitsForAFontAskedForAtTheLoad(t *testing.T) {
	t.Parallel()

	emptyAfter(t, 0)

	opened := start(t)
	font := emptyAfter(t, 300*time.Millisecond)

	err := open(t, opened, `
		<style>@font-face { font-family: late; src: url("`+font+`"); }</style>
		<body><p>Words</p></body>
		<script>onload = () => { document.body.style.fontFamily = "late"; };</script>
	`)
	if err == nil || !strings.Contains(err.Error(), font) {
		t.Errorf("says %v, want the font that comes late and is none: %s", err, font)
	}
}

func TestBrowserWaitsForThePromiseOfAScript(t *testing.T) {
	t.Parallel()

	var got string

	opened := start(t)

	err := opened.Evaluate("new Promise((ok) => setTimeout(ok, 100, 'kept'))", &got)
	if err != nil {
		t.Fatal(err)
	}

	if got != "kept" {
		t.Errorf("gives %q before the promise is kept", got)
	}

	if opened.Evaluate("reportError(0)", nil) == nil {
		t.Error("says nothing of a fault before a page is opened")
	}
}

func TestBrowserDrawsAllThePage(t *testing.T) {
	t.Parallel()

	opened := start(t)

	err := open(t, opened, `<body style="margin: 0; background: #123456">
		<div style="width: 1200px; height: 900px"></div>
		<div style="width: 1200px; height: 1px; background: #fedcba"></div>`)
	if err != nil {
		t.Fatal(err)
	}

	content, err := opened.Capture()
	if err != nil {
		t.Fatal(err)
	}

	drawn, err := png.Decode(bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}

	if got, want := drawn.Bounds(), image.Rect(0, 0, 1200, 901); got != want {
		t.Errorf("draws %v of the page, want %v", got, want)
	}

	for y, want := range map[int]color.Color{
		0: color.RGBA{0x12, 0x34, 0x56, 0xff}, 899: color.RGBA{0x12, 0x34, 0x56, 0xff},
		900: color.RGBA{0xfe, 0xdc, 0xba, 0xff},
	} {
		if got := drawn.At(1199, y); got != want {
			t.Errorf("draws %v at the end of line %d, want %v", got, y, want)
		}
	}
}

func TestBrowserPrintsThePage(t *testing.T) {
	t.Parallel()

	opened := start(t)

	err := open(t, opened, `<script>
		matchMedia("print").onchange = ({ matches }) => { document.title ||= matches; };
	</script>`)
	if err != nil {
		t.Fatal(err)
	}

	err = opened.Print()
	if err != nil {
		t.Fatal(err)
	}

	var title string

	err = opened.Evaluate("document.title", &title)
	if err != nil {
		t.Fatal(err)
	}

	if title != "true" {
		t.Errorf("the page saw %q as it was printed", title)
	}
}

func TestBrowserNeverReadsAnotherPageForTheOneAsked(t *testing.T) {
	t.Parallel()

	other := write(t, "<title>other</title>")

	for _, going := range []string{
		`<script>location = "` + other + `";</script>`,
		`<script>setTimeout(() => { location = "` + other + `"; }, 0);</script>`,
		`<meta http-equiv="refresh" content="0;url=` + other + `">`,
	} {
		opened := start(t)
		title := ""

		err := open(t, opened, going)
		for asked := 0; err == nil && title == "" && asked < 50; asked++ {
			err = opened.Evaluate(
				"new Promise((ok) => setTimeout(() => { ok(document.title); }, 100))", &title,
			)
		}

		after := opened.Evaluate("0", nil)
		if err == nil || after == nil || !strings.HasSuffix(after.Error(), "it goes to "+other) {
			t.Errorf("says %v, then %v of a page that goes elsewhere: %s", err, after, going)
		}
	}
}

func TestBrowserOpensAPageThatGoesToItself(t *testing.T) {
	t.Parallel()

	for _, going := range []string{
		`<script>location = "#here";</script>`,
		`<script>if (!location.hash) { location.hash = "a"; location.reload(); }</script>`,
	} {
		opened := start(t)

		err := errors.Join(
			open(t, opened, going),
			opened.Evaluate("new Promise((ok) => setTimeout(ok, 200))", nil),
		)
		if err != nil {
			t.Errorf("says %v of %s", err, going)
		}
	}
}

func TestBrowserLeavesTheLastPage(t *testing.T) {
	t.Parallel()

	opened := start(t)

	err := errors.Join(
		open(t, opened, "<script>setTimeout(() => { throw 'the last page'; }, 300);</script>"),
		open(t, opened, ""),
		opened.Evaluate("new Promise((ok) => setTimeout(ok, 600))", nil),
	)
	if err != nil {
		t.Error(err)
	}
}

func TestBrowserIsThePinnedOne(t *testing.T) {
	t.Parallel()

	said, err := exec.CommandContext(t.Context(), "chrome-headless-shell", "--version").Output()
	if err != nil {
		t.Fatal(err)
	}

	pins, err := os.ReadFile("../../mise.toml")
	if err != nil {
		t.Fatal(err)
	}

	words := strings.Fields(string(said))
	if !strings.Contains(string(pins), "\nversion = \""+words[len(words)-1]+"\"\n") {
		t.Errorf("is %s, which mise.toml does not pin", said)
	}
}

func TestBrowserNamesWhatFailsInAPage(t *testing.T) {
	t.Parallel()

	for content, want := range map[string]string{
		"<script>\nthrow new Error('broken');\n</script>":      "Uncaught Error: broken\n",
		"<script>\nthrow 'words';\n</script>":                  `Uncaught "words" (file://`,
		"<script>\n\nthrow 0;\n</script>":                      "/page.html, line 3)",
		`<img alt="" src="gone.png">`:                          ": net::ERR_FILE_NOT_FOUND: file:",
		"<script>throw 'half \\ud83d';</script>":               `Uncaught "half \ud83d" (file://`,
		"<script>throw 0;</script><iframe srcdoc=''></iframe>": "Uncaught 0 (file://",

		`<script src="` + write(t, "throw 'apart';") + `"></script>`: "Uncaught apart  (file://",

		"<script src='gone.js'></script><script>gone();</script>": "" +
			"/gone.js\nthe page fails: Uncaught ReferenceError: gone is not defined\n",
	} {
		opened := start(t)
		first := open(t, opened, content)
		_, drawn := opened.Capture()

		for command, err := range map[string]error{
			"the first command": first,
			"a drawing":         drawn,
			"a later one":       opened.Evaluate("0", nil),
		} {
			if err == nil || !strings.Contains(err.Error(), "the page fails: ") ||
				!strings.Contains(err.Error(), want) {
				t.Errorf("%s says %v of %q, want %q", command, err, content, want)
			}
		}
	}
}

func TestBrowserSaysWhatAWorkerThrowsAtALaterCommand(t *testing.T) {
	t.Parallel()

	opened := start(t)

	err := open(t, opened, `<script>new Worker("data:text/javascript,throw 'a fault'");</script>`)
	for asked := 0; err == nil && asked < 50; asked++ {
		err = opened.Evaluate("new Promise((ok) => setTimeout(ok, 100))", nil)
	}

	if err == nil || !strings.Contains(err.Error(), "the page fails: Uncaught a fault: data:") {
		t.Errorf("says %v, want what the worker throws", err)
	}
}

func TestBrowserNamesWhatItCannotDo(t *testing.T) {
	t.Parallel()

	opened := start(t)

	err := open(t, opened, `
		<meta name="viewport" content="words=1">
		<script>console.log("half \ud83d");</script>
	`)
	if err != nil {
		t.Fatalf("refuses a page for a warning, or for what it logs: %v", err)
	}

	var number int

	invalid := opened.Open("about:blank", -1)

	for want, got := range map[string]error{
		"open file:///a: page load error net::ERR_FILE_NOT_FOUND":    opened.Open("file:///a", 0),
		"open data:a/b,: page load error net::ERR_ABORTED":           opened.Open("data:a/b,", 0),
		"open no address: Cannot navigate to invalid URL":            opened.Open("no address", 0),
		"open about:blank: Width and height values must be positive": invalid,

		"the page fails: Uncaught 1":                opened.Evaluate("throw 1", nil),
		"the page fails: Uncaught Error: a\n    at": opened.Evaluate("throw Error('a')", nil),
		"read what the page gives: ":                opened.Evaluate("'words'", &number),
		"the page fails: Uncaught 0":                opened.Evaluate("reportError(0)", nil),

		"the page fails: Uncaught 0\nthe page fails: Uncaught 2": opened.Evaluate("throw 2", nil),
	} {
		if got == nil || !strings.HasPrefix(got.Error(), want) ||
			strings.HasSuffix(got.Error(), ", line 1)") {
			t.Errorf("says %v, want %q, and no line of a file", got, want)
		}
	}
}

func emptyAfter(t *testing.T, wait time.Duration) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "late")

	err := syscall.Mkfifo(path, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	written := make(chan error, 1)

	time.AfterFunc(wait, func() { written <- os.WriteFile(path, nil, 0o600) })
	t.Cleanup(func() {
		reader, opened := os.OpenFile(filepath.Clean(path), os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if opened != nil {
			t.Fatal(opened)
		}

		ended := errors.Join(<-written, reader.Close())
		if ended != nil {
			t.Error(ended)
		}
	})

	return fileAddress(path)
}

func fileAddress(path string) string {
	address := url.URL{Scheme: "file", Path: path}

	return address.String()
}

func open(t *testing.T, opened *browser.Browser, content string) error {
	t.Helper()

	return opened.Open(write(t, content), 0)
}

func standIn(t *testing.T, programs, program string) {
	t.Helper()

	//nolint:gosec // A program runs only when its mode says so.
	err := os.WriteFile(filepath.Join(programs, "chrome-headless-shell"), []byte(program), 0o700)
	if err != nil {
		t.Fatal(err)
	}
}

func start(t *testing.T) *browser.Browser {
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

func write(t *testing.T, content string) string {
	t.Helper()

	page := filepath.Join(t.TempDir(), "page.html")

	err := os.WriteFile(page, []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	return fileAddress(page)
}
