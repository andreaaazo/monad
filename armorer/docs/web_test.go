// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package docs

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

const asked = "Passphrase asked after, median"

func TestThePageToCopyGivesTheNumbersOfItsStudy(t *testing.T) {
	t.Parallel()

	for _, wrong := range wrongNumbers(t, pageToCopy(t)) {
		t.Error("the page to copy of web.md " + wrong)
	}
}

func TestEachWrongNumberOfThePageToCopyIsSeen(t *testing.T) {
	t.Parallel()

	const (
		numbers   = "gives in order ["
		condition = "does not say that it measured in "
		title     = `has a title that says "in a fifth of the time", its study "51% less"`
		page      = `<h1>monados starts in half the time</h1>
			<h2>7.50&nbsp;s</h2>
			<p>with monados. Median of 3&nbsp;boots of a virtual machine.</p>
			<h2>15.20&nbsp;s</h2>
			<p>with the NixOS default, there too. Median of 3&nbsp;boots. Its menu would wait
			2&nbsp;seconds more.</p>
			<table>
			<tr><th>monados</th><td>7.50&nbsp;s</td></tr>
			<tr><th>NixOS default</th><td>15.20&nbsp;s</td></tr>
			</table>`
	)

	for _, one := range []struct {
		old, now string
		want     []string
	}{
		{"", "", nil},
		{"<h2>7.50&nbsp;s", "<h2>5.70&nbsp;s", []string{numbers}},
		{"<h2>7.50&nbsp;s", "<h2>7.50&nbsp;ms", []string{numbers}},
		{"<h2>7.50&nbsp;s", "<h2>−7.50&nbsp;s", []string{numbers}},
		{"<h2>15.20&nbsp;s", "<h2>7.50&nbsp;s", []string{numbers}},
		{"<td>7.50&nbsp;s", "<td>9.50&nbsp;s", []string{numbers}},
		{"<td>15.20&nbsp;s", "<td>15&nbsp;s", []string{numbers}},
		{"<th>NixOS default", "<th>monados", []string{numbers}},
		{"with the NixOS default, ", "with Windows, ", []string{numbers}},
		{"3&nbsp;boots of", "30&nbsp;boots of", []string{numbers}},
		{"3&nbsp;boots. Its", "5&nbsp;boots. Its", []string{numbers}},
		{"Median of 3&nbsp;boots of", "Best of 3&nbsp;boots of", []string{numbers}},
		{"Median of 3&nbsp;boots. Its", "Mean of 3&nbsp;boots. Its", []string{numbers}},
		{"2&nbsp;seconds", "20&nbsp;seconds", []string{numbers}},
		{"seconds more.", "seconds more, 99% of the time.", []string{numbers}},
		{" of a virtual machine", "", []string{condition}},
		{"half the time", "a fifth of the time", []string{title}},
		{"in half the time", "sooner", nil},
	} {
		if one.old != "" && strings.Count(page, one.old) != 1 {
			t.Fatalf("the page of this test does not have %q once", one.old)
		}

		got := wrongNumbers(t, strings.Replace(page, one.old, one.now, 1))
		if !slices.EqualFunc(got, one.want, strings.HasPrefix) {
			t.Errorf("with %q for %q the page %q, want %q", one.now, one.old, got, one.want)
		}
	}
}

func TestHalfTheTimeIsWithinFiveInAHundred(t *testing.T) {
	t.Parallel()

	for claim, want := range map[string]bool{
		"44% less": false, "45% less": true, "49% less": true, "50% less": true, "55% less": true,
		"56% less": false, "50% more": false, "150% less": false, "5% less": false,
	} {
		if isAboutHalf(claim) != want {
			t.Errorf("%q is half the time: %t, want %t", claim, !want, want)
		}
	}
}

// WrongNumbers says where the page to copy leaves what its study measured, in the words that the
// reader of a result gives a slide. The 2 seconds are those of the menu of GRUB, which the study
// does not count.
func wrongNumbers(t *testing.T, page string) []string {
	t.Helper()

	pieces, err := measured(t, asked).Pieces(result.Slide)
	if err != nil {
		t.Fatal(err)
	}

	said := pieces[0]

	values := regexp.MustCompile(`: ([0-9.]+)(\x{a0}s), not ([0-9.]+)\. `).
		FindStringSubmatch(said.Proof[0])
	if values == nil {
		t.Fatalf("the reader gives no two values in %q", said.Proof[0])
	}

	first, second := values[1]+values[2], values[3]+values[2]
	boots := fmt.Sprintf(
		"Median of %v\u00a0boots",
		numberIn(t, said.Label[0], `median of the (\d+)\.`),
	)
	text := strings.ReplaceAll(
		regexp.MustCompile(`<[^>]*>`).ReplaceAllString(page, ""), "&nbsp;", "\u00a0",
	)
	wrong := make([]string, 0)

	want := []string{
		"monados", first, "monados", boots, second, "NixOS default", boots, "2\u00a0seconds",
		"monados", first, "NixOS default", second,
	}

	got := regexp.MustCompile(`monados|NixOS default|(\w+ of )?\S*\d\S*`).FindAllString(text, -1)
	for index := range got {
		got[index] = strings.TrimRight(got[index], ".,:")
	}

	if !slices.Equal(got, want) {
		wrong = append(wrong, fmt.Sprintf("gives in order %q, its study %q", got, want))
	}

	where := strings.TrimSuffix(strings.TrimPrefix(said.Label[1], "In "), ".")
	if !strings.Contains(text, where) {
		wrong = append(wrong, "does not say that it measured in "+where)
	}

	for _, part := range regexp.MustCompile(`in (.+?) the time`).FindAllStringSubmatch(text, -1) {
		if part[1] != "half" || !isAboutHalf(said.Claim) {
			wrong = append(wrong, fmt.Sprintf("has a title that says %q, its study %q", part[0],
				said.Claim))
		}
	}

	return wrong
}

func isAboutHalf(claim string) bool {
	return regexp.MustCompile(`^(4[5-9]|5[0-5])% less$`).MatchString(claim)
}

func pageToCopy(t *testing.T) string {
	t.Helper()

	page := regexp.MustCompile("(?s)```html\n<!doctype html>.*?(<body.*?)```").
		FindStringSubmatch(read(t, "web.md"))
	if page == nil {
		t.Fatal("web.md gives no page to copy")
	}

	return page[1]
}
