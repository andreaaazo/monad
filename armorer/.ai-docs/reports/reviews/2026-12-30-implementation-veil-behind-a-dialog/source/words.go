// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Usage, from a copy of armorer with this file in cmd/words/: go run ./cmd/words <the folder of the pictures> <case>...
// Reads from the pixels the contrast of each word of each picture that dialog.mjs drew.
package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

func main() {
	folder := os.Args[1]
	for _, name := range os.Args[2:] {
		data, _ := os.ReadFile(folder + "/" + name + ".json")
		boxes := map[string]struct{ X, Y, Width, Height float64 }{}
		if json.Unmarshal(data, &boxes) != nil { panic(name) }
		for _, suffix := range []string{"-before", ""} {
			file, err := os.Open(folder + "/" + name + suffix + ".png")
			if err != nil { continue }
			picture, err := png.Decode(file)
			if err != nil { panic(err) }
			fmt.Printf("%-24s%-8s", name, suffix)
			for _, id := range []string{"words", "field", "filled", "highlight", "partwords", "partfield"} {
				box, isThere := boxes[id]
				if !isThere { continue }
				area := image.Rect(int(box.X)+4, int(box.Y)+4, int(box.X+box.Width)-4, int(box.Y+box.Height)-4)
				count := map[oklch.RGB]int{}
				for y := area.Min.Y; y < area.Max.Y; y++ {
					for x := area.Min.X; x < area.Max.X; x++ {
						r, g, b, _ := picture.At(x, y).RGBA()
						count[oklch.RGB{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}]++
					}
				}
				var ground, word oklch.RGB
				for color, times := range count { if times > count[ground] { ground = color } }
				for color := range count { if math.Abs(contrast.Lc(color, ground)) > math.Abs(contrast.Lc(word, ground)) || count[word] == 0 { word = color } }
				fmt.Printf("  %s %v on %v %.1f", id, word, ground, contrast.Lc(word, ground))
			}
			fmt.Println()
			file.Close()
		}
	}
}
