// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,goconst,maintidx,wrapcheck // Test names are the executable specification.
package browser

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

func TestBrowserSaysThatAPageBreaksItAndOpensTheNext(t *testing.T) {
	t.Parallel()

	limited, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	opened, err := Start(limited, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}

	err = opened.Open("about:blank", 0)
	if err != nil {
		t.Fatal(err)
	}

	broken := chromedp.Do(opened.tab, chromedp.Func(
		func(ctx context.Context, tab *chromedp.Target) error {
			_, refused := cdp.Call(ctx, tab, page.Crash, cdp.Empty{})

			return refused
		},
	))

	for _, said := range []error{opened.explain(broken), opened.Evaluate("0", nil)} {
		if want := "it breaks the browser, or takes too much memory"; said == nil ||
			said.Error() != want {
			t.Errorf("says %v, want %s", said, want)
		}
	}

	err = errors.Join(opened.Open("about:blank", 0), opened.Evaluate("0", nil), opened.Close())
	if err != nil {
		t.Errorf("does not open the page after the one that breaks it: %v", err)
	}
}
