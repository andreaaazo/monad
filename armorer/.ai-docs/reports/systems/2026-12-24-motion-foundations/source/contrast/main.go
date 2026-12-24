// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

func main() {
	document, err := dtcg.Load(os.Args[1], "armorer.resolver.json")
	if err != nil {
		panic(err)
	}
	for _, context := range []string{"evidence", "product", "brand"} {
		for _, theme := range []string{"light", "dark"} {
			tokens, err := document.Resolve(dtcg.Input{"context": context, "theme": theme})
			if err != nil {
				panic(err)
			}
			seen := map[string]oklch.RGB{}
			for _, token := range tokens {
				if rgb, ok := oklch.ToRGB(token.Color); ok && strings.HasPrefix(token.Path, "color.") {
					seen[token.Path] = rgb
				}
			}
			for _, shape := range []string{"color.mark.change", "color.border.structure"} {
				for _, ground := range []string{"color.surface.page", "color.surface.raised", "color.surface.pressed"} {
					lc := contrast.Lc(seen[shape], seen[ground])
					mark := "ok"
					if lc < 45 && lc > -45 {
						mark = "UNDER 45"
					}
					fmt.Printf("%-9s %-5s %-23s on %-22s %7.2f %s\n", context, theme, shape, ground, lc, mark)
				}
			}
		}
	}
}
