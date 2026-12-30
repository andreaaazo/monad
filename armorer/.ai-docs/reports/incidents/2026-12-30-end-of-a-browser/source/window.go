// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"time"
)

func main() {
	stop := time.Now().Add(30 * time.Second)
	ends, first, second := 0, 0, 0
	for time.Now().Before(stop) {
		given, cancel := context.WithCancel(context.Background())
		started, _ := context.WithCancel(given)
		limited, _ := context.WithCancelCause(started)
		browser, _ := context.WithCancel(limited)
		apart, _ := context.WithCancelCause(browser)
		tab, _ := context.WithCancel(apart)
		from, to, err := os.Pipe()
		if err != nil {
			panic(err)
		}
		lost := make(chan struct{})
		go func() { <-browser.Done(); from.Close(); to.Close() }()
		go func() { defer close(lost); from.Read(make([]byte, 1)) }()
		command := func() bool {
			select {
			case <-tab.Done():
			case <-lost:
			}
			return tab.Err() == nil
		}
		said := make(chan [2]bool)
		go func() { a := command(); said <- [2]bool{a, command()} }()
		runtime.Gosched()
		go cancel()
		got := <-said
		<-lost
		ends++
		if got[0] {
			first++
		}
		if got[1] {
			second++
		}
	}
	fmt.Printf("%d ends: the first command sees the loss alone %d times, the second too %d times\n", ends, first, second)
}
