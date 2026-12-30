// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,goconst,maintidx // Test names are the executable specification.
package browser

import (
	"context"
	"fmt"
	"os/exec"
	"testing"
	"time"
)

func TestBrowserSaysTheEndOfItsContextBeforeItsPageKnowsIt(t *testing.T) {
	t.Parallel()

	limited, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	opened, err := Start(limited, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}

	err = opened.Open("about:blank", 0)
	if err != nil {
		t.Fatal(err)
	}

	unaware, leave := context.WithTimeout(context.WithoutCancel(opened.tab), time.Minute)
	defer leave()

	opened.tab = unaware //nolint:fatcontext // The page of this test knows no end.

	cancel()

	for want, said := range map[string]error{
		"context canceled":                  opened.Evaluate("new Promise(() => {})", nil),
		"end the browser: context canceled": opened.Close(),
	} {
		if said == nil || said.Error() != want {
			t.Errorf("says %v once its context ends, want %s", said, want)
		}
	}
}

func TestBrowserSaysTheEndOfItsContextForACancelAlone(t *testing.T) {
	t.Parallel()

	passed, leave := context.WithDeadline(t.Context(), time.Time{})
	defer leave()

	gone, end := context.WithCancel(t.Context())
	end()

	says := func(given context.Context, err error) error {
		return (&Browser{given: given, first: gone, tab: gone}).explain(err)
	}
	died := fmt.Errorf("the browser dies: %w: %w", &exec.ExitError{}, context.Canceled)

	for want, said := range map[error]error{
		context.DeadlineExceeded: says(passed, died),
		errPage:                  says(passed, errPage),
		died:                     says(t.Context(), died),
	} {
		if said == nil || said.Error() != want.Error() {
			t.Errorf("says %v, want %v", said, want)
		}
	}
}
