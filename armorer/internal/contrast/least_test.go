// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package contrast

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestTableIsTheOneOfThePage(t *testing.T) {
	t.Parallel()

	const page = `
		16 ⊘  ⊘  ®© 90 75 70 60 60 ⊘
		18 ⊘  ®© 100 75 70 60 55 55 55
		21 ⊘  ®© 90  70 60 55 50 50 50
		24 ⊘  ®© 75  60 55 50 45 45 45
		28 ⊘  100 70 55 50 45 43 43 43
		32 ⊘  90  65 50 45 43 40 40 40
		36 ⊘  75  60 45 43 40 38 38 38
		48 90 60  55 43 40 38 35 35 35
		60 75 55  50 40 38 35 33 33 33
		72 60 50  45 38 35 33 30 30 30
		96 50 45  40 35 33 30 25 25 25`

	want := make(map[[2]int]float64)
	above := make([]float64, 9)

	rows := strings.Split(strings.TrimSpace(page), "\n")
	for _, row := range rows {
		cells := strings.Fields(row)

		for column, cell := range cells[1:] {
			size, weight := int(number(cells[0])), (column+1)*100
			want[[2]int{size - 1, weight}] = above[column]
			above[column] = number(cell)
			want[[2]int{size, weight}] = above[column]
		}
	}

	if len(table()) != len(rows) || len(want) != 198 {
		t.Errorf(
			"the table has %d rows, the page %d with %d values",
			len(table()),
			len(rows),
			len(want),
		)
	}

	for text, least := range want {
		if got := inTable(text[0], text[1]); got != least {
			t.Errorf("%d px at %d is %v, want %v", text[0], text[1], got, least)
		}
	}
}

func TestTextTakesTheRulesOfTheLevel(t *testing.T) {
	t.Parallel()

	none := math.Inf(1)

	for _, testCase := range []struct {
		use         Use
		size        int
		weight      int
		least, most float64
	}{
		{use: Text, size: 18, weight: 500, least: 70, most: none},
		{use: Text, size: 20, weight: 500, least: 70, most: none},
		{use: Text, size: 21, weight: 500, least: 60, most: none},
		{use: Text, size: 36, weight: 400, least: 45, most: none},
		{use: Text, size: 37, weight: 400, least: 45, most: 90},
		{use: Text, size: 200, weight: 900, least: 25, most: 90},
		{use: Body, size: 18, weight: 300, least: 100, most: none},
		{use: Body, size: 18, weight: 400, least: 75, most: none},
		{use: Body, size: 18, weight: 500, least: 85, most: none},
		{use: Body, size: 18, weight: 600, least: 75, most: none},
		{use: Body, size: 18, weight: 700, least: 75, most: none},
		{use: Body, size: 32, weight: 300, least: 80, most: none},
		{use: Body, size: 48, weight: 700, least: 75, most: 90},
		{use: Spot, size: 18, weight: 300, least: 80, most: none},
		{use: Spot, size: 18, weight: 500, least: 50, most: none},
		{use: Spot, size: 21, weight: 700, least: 30, most: none},
		{use: Spot, size: 24, weight: 700, least: 30, most: none},
		{use: Spot, size: 40, weight: 200, least: 55, most: 90},
	} {
		rule := &Rule{Use: testCase.use, Size: testCase.size, Weight: testCase.weight}

		least, most, err := rule.limits(new(Pairs))
		if err != nil || least != testCase.least || most != testCase.most {
			t.Errorf("%+v gives %v, %v and %v", testCase, least, most, err)
		}
	}
}

func TestWhatIsNoTextTakesTheContrastOfTheFile(t *testing.T) {
	t.Parallel()

	pairs := &Pairs{Nontext: 51, Dim: Limits{Least: 23, Most: 37}}

	least, most, err := (&Rule{Use: Nontext}).limits(pairs)
	if err != nil || least != 51 || !math.IsInf(most, 1) {
		t.Errorf("got %v, %v and %v, want 51, no most and no error", least, most, err)
	}

	least, most, err = (&Rule{Use: Dim}).limits(pairs)
	if err != nil || least != 23 || most != 37 {
		t.Errorf("what is dim has %v, %v and %v, want 23, 37 and no error", least, most, err)
	}
}

func TestTextThatNoContrastMakesFitIsRefused(t *testing.T) {
	t.Parallel()

	const reason = "contrast: text that no contrast makes fit to read: "

	for text, want := range map[[2]int]string{
		{0, 400}:   `"ink", 0 px at weight 400`,
		{15, 400}:  `"ink", 15 px at weight 400`,
		{17, 300}:  `"ink", 17 px at weight 300`,
		{17, 900}:  `"ink", 17 px at weight 900`,
		{18, 0}:    `"ink", 18 px at weight 0`,
		{18, 100}:  `"ink", 18 px at weight 100`,
		{18, 200}:  `"ink", 18 px at weight 200`,
		{18, 450}:  `"ink", 18 px at weight 450`,
		{18, 1000}: `"ink", 18 px at weight 1000`,
		{18, -400}: `"ink", 18 px at weight -400`,
		{27, 200}:  `"ink", 27 px at weight 200`,
		{47, 100}:  `"ink", 47 px at weight 100`,
	} {
		for _, use := range []Use{Body, Spot, Text} {
			_, _, err := (&Rule{Token: "ink", Use: use, Size: text[0], Weight: text[1]}).
				limits(new(Pairs))
			if !errors.Is(err, ErrText) || err.Error() != reason+want {
				t.Errorf("%s of %v gives %v, want %s%s", use, text, err, reason, want)
			}
		}
	}
}

func number(cell string) float64 {
	value, err := strconv.ParseFloat(cell, 64)
	if err != nil {
		return 0
	}

	return value
}
