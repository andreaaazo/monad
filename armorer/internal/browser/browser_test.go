// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Test names and literals are the specification.
package browser_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/andreaaazo/monad/armorer/internal/browser"
)

func TestBrowserNamesTheTaskThatInstallsIt(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	_, err := browser.Start(t.Context(), t.TempDir(), "")
	if err == nil || !strings.Contains(err.Error(), "run task bootstrap: ") {
		t.Errorf("says %v, want the task that installs the browser", err)
	}
}

func TestBrowserSaysThatItCannotStart(t *testing.T) {
	programs := t.TempDir()
	t.Setenv("PATH", programs)
	standIn(t, programs, "no program")

	_, err := browser.Start(t.Context(), t.TempDir(), "")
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

	_, err := browser.Start(t.Context(), folder, "")
	if err == nil {
		t.Fatal("starts a program that stops at once")
	}

	for _, want := range []string{
		"\n--user-data-dir=" + folder + "/profile\n",
		"\nbus unix:path=" + folder + "/bus\n",
		"\nruntime " + folder + "\n",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("says %v, want %q", err, want)
		}
	}
}

func TestBrowserSaysAllThatItKnowsWhenItCannotGoOn(t *testing.T) {
	programs := t.TempDir()
	t.Setenv("PATH", programs)

	known := `{"method":"Runtime.exceptionThrown","params":{"exceptionDetails":{"text":"known"}}}`

	for answers, want := range map[string]string{
		"words":                            "wait for %s: read a message of the browser: ",
		`{"id":1,"result":{"targetId":7}}`: "read the answer to %s: ",
		`{"method":"Log.none","params":7}`: "wait for %s: read Log.none: ",
		known: "the page fails: known \n" +
			"wait for %s: read the browser: EOF",
		known + `' '{"id":1,"error":{"message":"no"}}`: "" +
			"the page fails: known \nthe browser refuses %s: no",
		`{"id":1,"result":{}}' '{"id":2,"result":{}}' '{"id":3}' '{"id":4}' '{"id":5}' ` +
			`'{"id":6}' '{"id":7}' '{"id":8,"result":{"loaderId":"asked"}}' '` + known: "" +
			"the page fails: known \nopen about:blank: read the browser: EOF",
	} {
		standIn(t, programs, `#!/bin/sh
printf '%s\000' '`+answers+`' >&4
exec /usr/bin/cat <&3 4>&- >/dev/null
`)

		opened, err := browser.Start(t.Context(), t.TempDir(), "")
		if err == nil {
			err = errors.Join(opened.Open("about:blank", browser.Window{}), opened.Close())
		}

		want = strings.Replace(want, "%s", "Target.createTarget", 1)
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("says %v of %s, want %q", err, answers, want)
		}
	}
}

func TestBrowserEndsWithItsContext(t *testing.T) {
	t.Parallel()

	limited, cancel := context.WithCancel(t.Context())
	defer cancel()

	opened, err := browser.Start(limited, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}

	time.AfterFunc(100*time.Millisecond, cancel)

	for _, stopped := range []struct {
		err  error
		want string
	}{
		{open(t, opened, "<script>for (;;);</script>"), ""},
		{opened.Evaluate("0", nil), "ask Runtime.evaluate: "},
		{opened.Close(), "end the browser: signal: killed"},
	} {
		if stopped.err == nil || !strings.HasPrefix(stopped.err.Error(), stopped.want) {
			t.Errorf("says %v once its context ends, want %q", stopped.err, stopped.want)
		}
	}

	if limited.Err() == nil {
		t.Error("ends before its context")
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

func TestBrowserOpensAWindowOfTheSizeAsked(t *testing.T) {
	t.Parallel()

	opened := start(t)

	err := opened.Open(write(t, ""), browser.Window{Width: 320, Height: 700, Scale: 2})
	if err != nil {
		t.Fatal(err)
	}

	var got [3]int

	err = opened.Evaluate("[innerWidth, innerHeight, devicePixelRatio]", &got)
	if err != nil {
		t.Fatal(err)
	}

	if want := [3]int{320, 700, 2}; got != want {
		t.Errorf("opens a window of %v, want %v", got, want)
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

	err := start(t).Evaluate("new Promise((ok) => setTimeout(ok, 100, '\\ud83d\U0001f600'))", &got)
	if err != nil {
		t.Fatal(err)
	}

	if want := "\ufffd\U0001f600"; got != want {
		t.Errorf("gives %q before the promise is kept, want %q", got, want)
	}
}

func TestBrowserPrintsOnA4UnlessThePageAsksForAnotherSheet(t *testing.T) {
	t.Parallel()

	opened := start(t)

	for content, sheet := range map[string]string{
		"": `595\.\d+ 841\.\d+`,
		"<style>@page { size: 4in 5in; }</style>": "288 360",
	} {
		err := open(t, opened, content)
		if err != nil {
			t.Fatal(err)
		}

		printed, err := opened.Print()
		if err != nil {
			t.Fatal(err)
		}

		if !regexp.MustCompile(`/MediaBox \[0 0 ` + sheet + `\]`).Match(printed) {
			got := regexp.MustCompile(`/MediaBox [^\n]*`).Find(printed)
			t.Errorf("prints %q on %s, want %s", content, got, sheet)
		}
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
		"<script src='gone.js'></script><script>gone();</script>": "" +
			"/gone.js\nthe page fails: Uncaught ReferenceError: gone is not defined\n",
	} {
		opened := start(t)

		for command, err := range map[string]error{
			"the first command": open(t, opened, content),
			"a later one":       opened.Evaluate("0", nil),
		} {
			if err == nil || !strings.Contains(err.Error(), "the page fails: ") ||
				!strings.Contains(err.Error(), want) {
				t.Errorf("%s says %v of %q, want %q", command, err, content, want)
			}
		}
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

	small := browser.Window{Width: 1, Height: 1, Scale: 1}

	for want, got := range map[string]error{
		"the page fails: net::ERR_FILE_NOT_FOUND: file:///gone": opened.Open("file:///gone", small),
		"the page fails: net::ERR_ABORTED: data:a/b,":           opened.Open("data:a/b,", small),

		`the page fails: Uncaught "half \ud83d"`: opened.Evaluate(`throw "half \ud83d"`, nil),
		"the browser refuses Page.navigate: ":    opened.Open("no address", small),
		"read what the page gives: ":             opened.Evaluate("'words'", &number),
		"the page fails: Uncaught 0":             opened.Evaluate("reportError(0)", nil),
		"the page fails: Uncaught 0\nthe browser refuses Emulation.setDeviceMetrics": opened.Open(
			"about:blank", browser.Window{Width: -1, Height: 1, Scale: 1},
		),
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

	return opened.Open(write(t, content), browser.Window{Width: 1440, Height: 900, Scale: 1})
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

	opened, err := browser.Start(limited, t.TempDir(), "")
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
