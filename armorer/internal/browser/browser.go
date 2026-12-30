// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package browser opens a page in the pinned browser, reads what it holds, draws it and prints it.
//
// It speaks to the browser through a pipe, so no port is open. No name or address resolves, and no
// packet is sent, so nothing comes from the network or goes to it.
// What a page lacks or throws is an error that names it.
//
//nolint:maintidx,wrapcheck // The code stays linear; the errors of the library name their cause.
package browser

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"sync"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/inspector"
	"github.com/chromedp/cdproto/log"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

const (
	lossless = 100
	program  = "chrome-headless-shell"
)

var (
	errBroken = errors.New("it breaks the browser, or takes too much memory")
	errPage   = errors.New("the page fails")
)

// Browser is one run of the pinned browser.
type Browser struct {
	given  context.Context //nolint:containedctx // Its end is the reason that a command says.
	first  context.Context //nolint:containedctx // A tab of the library is a context.
	tab    context.Context //nolint:containedctx // A tab of the library is a context.
	leave  context.CancelCauseFunc
	end    context.CancelFunc
	shown  string
	faults []error
	noting sync.Mutex
}

// Start runs the pinned browser until its context ends. It keeps its files in the folder. The
// switches are those of the browser, by name, and change none that this package gives.
func Start(
	ctx context.Context, folder string, switches map[string]string,
) (*Browser, error) {
	path, err := exec.LookPath(program)
	if err != nil {
		return nil, fmt.Errorf("run task bootstrap: %w", err)
	}

	options := make([]chromedp.ExecAllocatorOption, 0, len(switches))
	for name, value := range switches {
		options = append(options, chromedp.Flag(name, value))
	}

	started, end := chromedp.NewExecAllocator(ctx, append(
		options,
		chromedp.ExecPath(path),
		chromedp.NoSandbox,
		chromedp.Flag("host-resolver-rules", "MAP * ~NOTFOUND"),
		chromedp.Flag("force-webrtc-ip-handling-policy", "disable_non_proxied_udp"),
		chromedp.UserDataDir(filepath.Join(folder, "profile")),
		chromedp.Env(
			"DBUS_SESSION_BUS_ADDRESS=unix:path="+filepath.Join(folder, "bus"),
			"XDG_RUNTIME_DIR="+folder,
		),
	)...)
	browser := &Browser{given: ctx, end: end}
	browser.attach(started)
	browser.first = browser.tab //nolint:fatcontext // The tab of each page is beside the first.

	err = chromedp.Do(browser.tab) //nolint:contextcheck // The tab is made from the context given.
	if err != nil {
		end()

		return nil, fmt.Errorf("start the browser: %w", err)
	}

	return browser, nil
}

// Capture draws the whole page, what its window does not show too, as a PNG.
func (browser *Browser) Capture() ([]byte, error) {
	drawn, err := chromedp.Run(browser.tab, chromedp.FullScreenshot(lossless))

	return drawn, browser.explain(err)
}

// Close ends the browser, and says when it ends badly.
func (browser *Browser) Close() error {
	defer browser.end()

	err := chromedp.Cancel(browser.first)
	if err != nil {
		return fmt.Errorf("end the browser: %w", err)
	}

	return nil
}

// Evaluate runs a script in the page, and reads what it gives into the result, unless nil.
func (browser *Browser) Evaluate(script string, result any) error {
	given, err := chromedp.Run(
		browser.tab, chromedp.Evaluate[[]byte](script, chromedp.EvalAwaitPromise),
	)

	err = browser.explain(err)
	if err != nil || result == nil {
		return err
	}

	err = json.Unmarshal(given, result)
	if err != nil {
		return fmt.Errorf("read what the page gives: %w", err)
	}

	return nil
}

// Open loads the page at an address in a new tab, with all that it links and its fonts, and leaves
// the last page. A width of 0 leaves the window to the browser.
func (browser *Browser) Open(address string, width int) error {
	return browser.load(address, width)
}

// OpenOnPhone loads a page as Open does, on a phone of that width: the page is as wide as its
// viewport asks, and wider than the phone when it asks nothing.
func (browser *Browser) OpenOnPhone(address string, width int) error {
	return browser.load(address, width, chromedp.EmulateMobile)
}

// Print prints the page, which can then say what it saw as it was printed.
func (browser *Browser) Print() error {
	_, err := chromedp.Run(browser.tab, chromedp.PrintToPDF())

	return browser.explain(err)
}

func (browser *Browser) attach(beside context.Context) {
	limited, leave := context.WithCancelCause(beside)
	tab, _ := chromedp.NewContext(limited, chromedp.WithListener(func(event any) {
		browser.note(limited, event)
	}))

	browser.noting.Lock()
	defer browser.noting.Unlock()

	browser.leave, browser.shown = leave, ""
	browser.tab = tab //nolint:fatcontext // The tab of each page is beside the first.
}

func (browser *Browser) explain(err error) error {
	thrown, isThrown := errors.AsType[*chromedp.ExceptionError](err)
	if isThrown {
		err = fault(thrown.ExceptionDetails)
	}

	if ended := browser.given.Err(); ended != nil && errors.Is(err, context.Canceled) {
		err = ended
	}

	if errors.Is(context.Cause(browser.tab), errBroken) {
		err = errBroken
	}

	browser.noting.Lock()
	defer browser.noting.Unlock()

	return errors.Join(errors.Join(browser.faults...), err)
}

func (browser *Browser) follow(frame *cdp.Frame) {
	switch {
	case frame.ParentID != "":
	case browser.shown == "" && frame.URL != "about:blank":
		browser.shown = frame.URL
	case browser.shown != "" && browser.shown != frame.URL:
		browser.faults = append(browser.faults, fmt.Errorf("%w: it goes to %s", errPage, frame.URL))
	default:
	}
}

func (browser *Browser) load(
	address string, width int, options ...chromedp.EmulateViewportOption,
) error {
	if browser.tab != browser.first {
		browser.leave(nil)
	}

	browser.attach(browser.first)

	err := browser.explain(chromedp.Do(
		browser.tab,
		chromedp.EmulateViewport(int64(width), 0, options...),
		chromedp.Navigate(address),
	))
	if err == nil {
		err = browser.Evaluate("document.fonts.ready.then(() => {})", nil)
	}

	if err != nil {
		return fmt.Errorf("open %s: %w", address, err)
	}

	return nil
}

func (browser *Browser) note(shown context.Context, event any) {
	browser.noting.Lock()
	defer browser.noting.Unlock()

	if shown.Err() != nil {
		return
	}

	switch told := event.(type) {
	case *inspector.EventTargetCrashed:
		browser.leave(errBroken)
	case *log.EventEntryAdded:
		if told.Entry.Level == log.EntryLevelError {
			browser.faults = append(
				browser.faults, fmt.Errorf("%w: %s: %s", errPage, told.Entry.Text, told.Entry.URL),
			)
		}
	case *runtime.EventExceptionThrown:
		browser.faults = append(browser.faults, fault(told.ExceptionDetails))
	case *page.EventFrameNavigated:
		browser.follow(told.Frame)
	default:
	}
}

func fault(exception *runtime.ExceptionDetails) error {
	said := ""
	if thrown := exception.Exception; thrown != nil {
		said = cmp.Or(thrown.Description, string(thrown.Value))
	}

	if exception.URL != "" {
		said += fmt.Sprintf(" (%s, line %d)", exception.URL, exception.LineNumber+1)
	}

	return fmt.Errorf("%w: %s %s", errPage, exception.Text, said)
}
