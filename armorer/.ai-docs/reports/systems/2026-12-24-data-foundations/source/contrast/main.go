// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Command data prints the contrast of each mark of a chart on each ground, in each view.
package main

import (
	"fmt"
	"math"
	"os"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

func main() {
	document, err := dtcg.Load(os.Args[1], "armorer.resolver.json")
	if err != nil {
		panic(err)
	}
	pairs := [][3]string{
		{"run", "color.data.series.$root", "45"},
		{"step", "color.data.step", "45"},
		{"zero and grid", "color.border.structure", "30"},
		{"node", "color.mark.node", "45"},
		{"node on its ring", "color.mark.node", "0"},
		{"names and values", "color.text.primary", "75"},
		{"ranges in a table", "color.text.secondary", "75"},
	}
	for _, view := range [][2]string{{"light", "evidence"}, {"dark", "evidence"}, {"light", "product"}, {"dark", "product"}, {"light", "brand"}} {
		tokens, err := document.Resolve(dtcg.Input{"theme": view[0], "context": view[1]})
		if err != nil {
			panic(err)
		}
		color := map[string]oklch.RGB{}
		for _, token := range tokens {
			value, ok := oklch.ToRGB(token.Color)
			if !ok {
				panic(token.Path + " is outside sRGB")
			}
			color[token.Path] = value
		}
		get := func(path string) oklch.RGB {
			value, ok := color[path]
			if !ok {
				panic("no token " + path)
			}
			return value
		}
		for _, ground := range []string{"color.surface.page", "color.surface.raised"} {
			for _, pair := range pairs {
				under := get(ground)
				if pair[0] == "node on its ring" {
					under = get("color.mark.ring")
				}
				lc := contrast.Lc(get(pair[1]), under)
				verdict := "ok"
				var least float64
				fmt.Sscan(pair[2], &least)
				if math.Abs(lc) < least {
					verdict = "UNDER"
				}
				fmt.Printf("%s %s | %s | %s | %.1f | %s | %s\n", view[0], view[1], ground, pair[0], lc, pair[2], verdict)
			}
			fmt.Printf("%s %s | %s | run against step | %.1f | |\n", view[0], view[1], ground, contrast.Lc(get("color.data.series.$root"), get("color.text.primary")))
		}
	}
}
