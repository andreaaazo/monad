// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package browser

import (
	"context"
	"regexp"
	"sync"
	"testing"
	"time"
)

func TestTrialLoad(t *testing.T) {
	var noting sync.Mutex
	said := map[string]int{}
	place := regexp.MustCompile(`open about:blank: |unable to execute [A-Za-z.]*: `)
	stop := time.Now().Add(40 * time.Second)
	var all sync.WaitGroup
	for worker := range 6 {
		all.Go(func() {
			for turn := 0; time.Now().Before(stop); turn++ {
				given, cancel := context.WithCancel(t.Context())
				opened, err := Start(given, t.TempDir(), nil)
				if err != nil {
					cancel()
					continue
				}
				time.AfterFunc(time.Duration(2+(worker*7+turn)%30)*time.Millisecond, cancel)
				first := opened.Open("about:blank", 0)
				for first == nil {
					first = opened.Evaluate("0", nil)
				}
				next := opened.Evaluate("0", nil)
				noting.Lock()
				said[place.ReplaceAllString(first.Error(), "")+" | "+next.Error()]++
				noting.Unlock()
				_ = opened.Close()
				cancel()
			}
		})
	}
	all.Wait()
	for words, times := range said {
		t.Logf("%5d %s", times, words)
	}
}
