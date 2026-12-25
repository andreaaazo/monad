// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package browser opens a page in the pinned browser, reads what it holds and prints it.
//
// It speaks to the browser through a pipe, so no port is open. No name or address resolves, and no
// packet is sent, so nothing comes from the network or goes to it.
// What a page lacks or throws is an error that names it.
//
//nolint:maintidx,wrapcheck // The protocol stays linear; every error here already names its cause.
package browser

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const (
	program = "chrome-headless-shell"

	millimetersInAnInch = 25.4
	paperHeight         = 297 / millimetersInAnInch
	paperWidth          = 210 / millimetersInAnInch
)

var (
	errAnswer = errors.New("the browser refuses")
	errBroken = errors.New("it breaks the browser, or takes too much memory")
	errPage   = errors.New("the page fails")
)

type (
	// Browser is one run of the pinned browser, with one page.
	Browser struct {
		answers *bufio.Reader
		command *exec.Cmd
		input   *os.File
		output  *os.File
		said    *bytes.Buffer
		session string
		loaded  string
		faults  []error
		last    int
	}

	// Window is the size of a window in CSS pixels, and how many pixels of a screen each takes.
	Window struct {
		Width  int `json:"width"`
		Height int `json:"height"`
		Scale  int `json:"deviceScaleFactor"`
	}

	given map[string]any

	target struct {
		URL string `json:"url"`
	}

	message struct {
		Error  refusal        `json:"error"`
		Method string         `json:"method"`
		Params jsontext.Value `json:"params"`
		Result jsontext.Value `json:"result"`
		ID     int            `json:"id"`
	}

	refusal struct {
		Message string `json:"message"`
	}

	event struct {
		Entry            entry  `json:"entry"`
		LoaderID         string `json:"loaderId"`
		Name             string `json:"name"`
		ExceptionDetails thrown `json:"exceptionDetails"`
	}

	entry struct {
		Level string `json:"level"`
		Text  string `json:"text"`
		URL   string `json:"url"`
	}

	thrown struct {
		Text      string `json:"text"`
		URL       string `json:"url"`
		Exception value  `json:"exception"`
		Line      int    `json:"lineNumber"`
	}

	value struct {
		Description string         `json:"description"`
		Value       jsontext.Value `json:"value"`
	}
)

// Start runs the pinned browser until its context ends. It keeps its files in the folder, and
// the settings are those of its switch blink-settings.
func Start(ctx context.Context, folder, settings string) (*Browser, error) {
	path, err := exec.LookPath(program)
	if err != nil {
		return nil, fmt.Errorf("run task bootstrap: %w", err)
	}

	itsInput, input, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("make a pipe to the browser: %w", err)
	}

	output, itsOutput, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("make a pipe from the browser: %w", err)
	}

	//nolint:gosec // The program is the pinned browser, and its switches are ours.
	command := exec.CommandContext(
		ctx, path,
		"--no-sandbox",
		"--remote-debugging-pipe",
		"--host-resolver-rules=MAP * ~NOTFOUND",
		"--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
		"--user-data-dir="+filepath.Join(folder, "profile"),
		"--blink-settings="+settings,
	)

	said := new(bytes.Buffer)
	command.Stderr = said
	command.ExtraFiles = []*os.File{itsInput, itsOutput}
	command.WaitDelay = time.Second
	command.Env = append(
		command.Environ(),
		"DBUS_SESSION_BUS_ADDRESS=unix:path="+filepath.Join(folder, "bus"),
		"XDG_RUNTIME_DIR="+folder,
	)

	err = errors.Join(command.Start(), itsInput.Close(), itsOutput.Close())
	if err != nil {
		return nil, fmt.Errorf("start the browser: %w", err)
	}

	browser := &Browser{
		answers: bufio.NewReader(output), command: command,
		input: input, output: output, said: said,
	}

	err = browser.attach()
	if err != nil {
		return nil, errors.Join(err, browser.Close())
	}

	return browser, nil
}

// Close ends the browser, with what it said when it ends badly.
func (browser *Browser) Close() error {
	err := errors.Join(browser.input.Close(), browser.command.Wait(), browser.output.Close())
	if err != nil {
		return fmt.Errorf("end the browser: %w: %s", err, browser.said)
	}

	return nil
}

// Evaluate runs a script in the page, and reads what it gives into the result, unless nil.
func (browser *Browser) Evaluate(script string, result any) error {
	var evaluated struct {
		ExceptionDetails *thrown `json:"exceptionDetails"`
		Result           value   `json:"result"`
	}

	err := browser.call("Runtime.evaluate", given{
		"expression": script, "awaitPromise": true, "returnByValue": true,
	}, &evaluated)

	switch {
	case err != nil:
		return err
	case evaluated.ExceptionDetails != nil:
		return evaluated.ExceptionDetails.fault()
	case result == nil:
		return nil
	}

	err = json.Unmarshal(evaluated.Result.Value, result, jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return fmt.Errorf("read what the page gives: %w", err)
	}

	return nil
}

// Open loads the page at an address in a window, with all that it links and its fonts.
func (browser *Browser) Open(address string, window Window) error {
	err := browser.call("Emulation.setDeviceMetricsOverride", struct {
		Window

		Mobile bool `json:"mobile"`
	}{Window: window}, nil)
	if err != nil {
		return err
	}

	var opened struct {
		ErrorText string `json:"errorText"`
		LoaderID  string `json:"loaderId"`
	}

	err = browser.call("Page.navigate", target{URL: address}, &opened)
	if err != nil {
		return err
	}

	if opened.ErrorText != "" {
		return fmt.Errorf("%w: %s", errPage, opened.ErrorText+": "+address)
	}

	for browser.loaded != opened.LoaderID {
		_, err = browser.next()
		if err != nil {
			return browser.afterFaults(fmt.Errorf("open %s: %w", address, err))
		}
	}

	return browser.Evaluate("document.fonts.ready.then(() => {})", nil)
}

// Print prints the page on A4 as a PDF, without its grounds, as a reader who changes nothing.
func (browser *Browser) Print() ([]byte, error) {
	return browser.draw("Page.printToPDF", given{
		"paperHeight": paperHeight, "paperWidth": paperWidth, "preferCSSPageSize": true,
	})
}

func (browser *Browser) afterFaults(err error) error {
	return errors.Join(errors.Join(browser.faults...), err)
}

func (browser *Browser) ask(method string, params, result any) error {
	browser.last++

	asked, err := json.Marshal(struct {
		Params    any    `json:"params,omitzero"`
		Method    string `json:"method"`
		SessionID string `json:"sessionId,omitempty"`
		ID        int    `json:"id"`
	}{Params: params, Method: method, SessionID: browser.session, ID: browser.last})
	if err != nil {
		return fmt.Errorf("write %s: %w", method, err)
	}

	_, err = browser.input.Write(append(asked, 0))
	if err != nil {
		return fmt.Errorf("ask %s: %w", method, err)
	}

	answer := new(message)
	for answer.ID != browser.last {
		answer, err = browser.next()
		if err != nil {
			return fmt.Errorf("wait for %s: %w", method, err)
		}
	}

	switch {
	case answer.Error.Message != "":
		return fmt.Errorf("%w %s: %s", errAnswer, method, answer.Error.Message)
	case result == nil:
		return nil
	}

	err = json.Unmarshal(answer.Result, result, jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return fmt.Errorf("read the answer to %s: %w", method, err)
	}

	return nil
}

func (browser *Browser) attach() error {
	var made struct {
		ID string `json:"targetId"`
	}

	err := browser.call("Target.createTarget", target{URL: "about:blank"}, &made)
	if err != nil {
		return err
	}

	var attached struct {
		SessionID string `json:"sessionId"`
	}

	err = browser.call("Target.attachToTarget", given{
		"targetId": made.ID, "flatten": true,
	}, &attached)
	if err != nil {
		return err
	}

	browser.session = attached.SessionID

	for _, domain := range []string{"Page", "Runtime", "Log"} {
		err = browser.call(domain+".enable", nil, nil)
		if err != nil {
			return err
		}
	}

	return browser.call("Page.setLifecycleEventsEnabled", given{"enabled": true}, nil)
}

func (browser *Browser) call(method string, params, result any) error {
	return browser.afterFaults(browser.ask(method, params, result))
}

func (browser *Browser) draw(method string, params given) ([]byte, error) {
	var drawn struct {
		Data []byte `json:"data"`
	}

	err := browser.call(method, params, &drawn)

	return drawn.Data, err
}

func (browser *Browser) next() (*message, error) {
	content, err := browser.answers.ReadBytes(0)
	if err != nil {
		return nil, fmt.Errorf("read the browser: %w", err)
	}

	received := new(message)

	err = json.Unmarshal(content[:len(content)-1], received, jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return nil, fmt.Errorf("read a message of the browser: %w", err)
	}

	if received.Method == "" {
		return received, nil
	}

	return received, browser.note(received)
}

func (browser *Browser) note(received *message) error {
	var told event

	err := json.Unmarshal(received.Params, &told, jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return fmt.Errorf("read %s: %w", received.Method, err)
	}

	switch {
	case received.Method == "Log.entryAdded" && told.Entry.Level == "error":
		browser.faults = append(
			browser.faults, fmt.Errorf("%w: %s: %s", errPage, told.Entry.Text, told.Entry.URL),
		)
	case received.Method == "Runtime.exceptionThrown":
		browser.faults = append(browser.faults, told.ExceptionDetails.fault())
	case received.Method == "Page.lifecycleEvent" && told.Name == "load":
		browser.loaded = told.LoaderID
	case received.Method == "Inspector.targetCrashed":
		return errBroken
	default:
	}

	return nil
}

func (exception *thrown) fault() error {
	said := exception.Exception.Description
	if said == "" {
		said = string(exception.Exception.Value)
	}

	if exception.URL != "" {
		said += fmt.Sprintf(" (%s, line %d)", exception.URL, exception.Line+1)
	}

	return fmt.Errorf("%w: %s %s", errPage, exception.Text, said)
}
