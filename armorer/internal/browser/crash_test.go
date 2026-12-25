// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package browser

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBrowserSaysThatAPageBreaksIt(t *testing.T) {
	t.Parallel()

	limited, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	opened, err := Start(limited, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}

	want := "wait for Page.crash: it breaks the browser, or takes too much memory"

	err = opened.call("Page.crash", nil, nil)
	if err == nil || err.Error() != want {
		t.Errorf("says %v, want %s", err, want)
	}

	err = opened.Open("about:blank", Window{Width: 1440, Height: 900, Scale: 1})
	if err != nil {
		t.Errorf("does not open the page after the one that breaks it: %v", err)
	}

	err = opened.Close()
	if err != nil {
		t.Error(err)
	}
}

func TestBrowserIsThePinnedOne(t *testing.T) {
	t.Parallel()

	limited, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	opened, err := Start(limited, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}

	var running struct {
		Product string `json:"product"`
	}

	err = opened.call("Browser.getVersion", nil, &running)
	if err != nil {
		t.Fatal(err)
	}

	pins, err := os.ReadFile("../../mise.toml")
	if err != nil {
		t.Fatal(err)
	}

	version := strings.TrimPrefix(running.Product, "HeadlessChrome/")
	if !strings.Contains(string(pins), "\nversion = \""+version+"\"\n") {
		t.Errorf("is %s, which mise.toml does not pin", running.Product)
	}

	err = opened.Close()
	if err != nil {
		t.Error(err)
	}
}
