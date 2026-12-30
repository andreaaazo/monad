// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/andreaaazo/monad/armorer/internal/browser"
)

func main() {
	limited, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	folder, err := os.MkdirTemp(os.Args[1], "browser")
	check(err)

	opened, err := browser.Start(limited, folder, nil)
	check(err)

	all := make(map[string]string)

	for _, width := range []int{1400, 1000, 600} {
		check(opened.Open(os.Args[2], width))

		screen, paper := make(map[string]string), make(map[string]string)

		check(opened.Evaluate("read()", &screen))
		check(opened.Print())
		check(opened.Evaluate("window.printed", &paper))

		for name, value := range screen {
			all[fmt.Sprint(width, " screen ", name)] = value
			all[fmt.Sprint(width, " paper ", name)] = paper[name]
		}
	}

	check(opened.Close())
	check(json.MarshalWrite(os.Stdout, all))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
