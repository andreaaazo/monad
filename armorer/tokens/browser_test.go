// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package tokens

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/armorer/internal/browser"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const claimGroup = "type.claim."

type (
	choice struct {
		Context string `json:"context"`
		Theme   string `json:"theme"`
	}
	drawing struct {
		Ground string `json:"ground"`
		Ink    string `json:"ink"`
	}
	look struct {
		Colors  map[string]string `json:"colors"`
		Lengths map[string]string `json:"lengths"`
		Drawn   drawing           `json:"drawn"`
		Field   drawing           `json:"field"`
		Page    choice            `json:"page"`
		Paper   string            `json:"paper"`
		Product string            `json:"product"`
		Section choice            `json:"section"`
		Title   string            `json:"title"`
	}
	dress struct {
		Parts   map[string]string `json:"parts"`
		Section choice            `json:"section"`
	}
	report struct {
		Products       map[string]drawing `json:"products"`
		System         map[string]string  `json:"system"`
		Dressed        []*dress           `json:"dressed"`
		DressedOnPaper []*dress           `json:"dressedOnPaper"`
		InkedOnPaper   []*look            `json:"inkedOnPaper"`
		KeptOnPaper    []*look            `json:"keptOnPaper"`
		Looks          []*look            `json:"looks"`
		NativeRings    []*dress           `json:"nativeRings"`
		Printed        []*look            `json:"printed"`
		Rings          []*dress           `json:"rings"`
		PrefersDark    bool               `json:"prefersDark"`
	}
	system struct {
		settings string
		unchosen string
		freed    string
		window   string
		width    int
	}
)

func TestBrowserReadsThePageOfThisCheckoutWhateverItsFolder(t *testing.T) {
	t.Parallel()

	got := fileAddress(t, "/a#b/c%20d?e")
	if want := "file:///a%23b/c%2520d%3Fe"; got != want {
		t.Errorf("opens %s, want %s", got, want)
	}
}

func TestBrowserGivesTheSignedColorsInEveryCombination(t *testing.T) {
	t.Parallel()

	for name, chosen := range map[string]system{
		"dark": {
			settings: "preferredColorScheme=0", unchosen: "dark", freed: "dark",
			window: "narrow", width: 895,
		},
		"dark, where the browser imposes dark": {
			settings: "preferredColorScheme=0,forceDarkModeEnabled=true",
			unchosen: "dark", freed: "dark", window: "wide", width: 1200,
		},
		"light": {
			settings: "preferredColorScheme=1", unchosen: "light", freed: "light",
			window: "wide", width: 1200,
		},
		"light, where the browser imposes dark": {
			settings: "preferredColorScheme=1,forceDarkModeEnabled=true",
			unchosen: "light", freed: "dark", window: "narrow", width: 1199,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			seen := browse(t, chosen.settings, chosen.width)
			if seen.PrefersDark != (chosen.unchosen == "dark") {
				t.Fatalf("%s does not give a %s system", chosen.settings, name)
			}

			seen.check(t, chosen)
		})
	}
}

func TestBrowserKeepsTheRulesOfTheWebPageInForcedColors(t *testing.T) {
	t.Parallel()

	seen := browse(t, "preferredColorScheme=1,inForcedColors=true", 1200)
	if len(seen.Dressed) != 12 {
		t.Errorf("got %d combinations, want 12", len(seen.Dressed))
	}

	for _, shown := range seen.Dressed {
		shown.check(t, "on screen", forcedParts(), seen.System)
	}

	if len(seen.Printed) != 117 {
		t.Errorf("got %d combinations on paper, want 117", len(seen.Printed))
	}

	for _, shown := range seen.Printed {
		shown.checkRoles(t, "on paper", shown.onPaper())
	}

	onPaper := paperParts()
	onPaper["input accent-color"] = "auto"
	onPaper["progress accent-color"] = "auto"

	seen.checkRulesOnPaper(t, onPaper)
	seen.checkRings(t, "Highlight", func(*dress) map[string]string { return seen.System })
}

func (chosen system) claims() string {
	if chosen.width < 896 {
		return "narrow"
	}

	return "wide"
}

func (shown *dress) check(t *testing.T, medium string, parts, colors map[string]string) {
	t.Helper()

	for part, want := range parts {
		if color, isNamed := colors[want]; isNamed {
			want = color
		}

		if got := shown.Parts[part]; got != want {
			t.Errorf(
				"by docs/web.md %s, section %+v: %s is %q, want %q",
				medium, shown.Section, part, got, want,
			)
		}
	}
}

func (shown *look) check(t *testing.T, medium string, want view, claims string) {
	t.Helper()

	shown.checkRoles(t, medium, want)

	place := shown.place(medium)

	lengths := make(map[string]string)
	for _, name := range lengthNames() {
		lengths[name] = want.readLength(name)
	}

	lengths["--page-claims"] = claims

	if !maps.Equal(shown.Lengths, lengths) {
		t.Errorf("%s: the lengths are %v, want %v", place, shown.Lengths, lengths)
	}

	if shown.Drawn != want.drawn() {
		t.Errorf("%s: draws %+v, want %+v", place, shown.Drawn, want.drawn())
	}

	nestedInBrand := shown.Page.Context == "brand" && shown.Section != (choice{})
	if !nestedInBrand && shown.hasDarkField(t) != want.isDark() {
		t.Errorf("%s: a native field is %+v", place, shown.Field)
	}

	if title := want.drawnTitle(t); shown.Title != title {
		t.Errorf("%s: a title is %s, want %s", place, shown.Title, title)
	}

	if (shown.Paper == "exact") != (want.context == "brand") {
		t.Errorf("%s: its grounds on paper are %q", place, shown.Paper)
	}
}

func (shown *look) checkRoles(t *testing.T, medium string, want view) {
	t.Helper()

	signed := want.signed()

	for _, path := range signedRolePaths() {
		got, signedColor := shown.Colors[propertyName(path)], computed(signed[path].Value)
		if got != signedColor {
			t.Errorf("%s: %s is %s, want %s", shown.place(medium), path, got, signedColor)
		}
	}
}

func (shown *look) expected(chosen system) view {
	theme := chosen.unchosen
	if shown.Product != "" {
		theme = chosen.freed
	}

	for _, chosen := range []string{shown.Page.Theme, shown.Section.Theme} {
		if chosen != "" {
			theme = chosen
		}
	}

	want := view{
		theme:   theme,
		context: cmp.Or(shown.Section.Context, shown.Page.Context, "evidence"),
		medium:  chosen.window,
	}
	if shown.Page.Context == "brand" {
		want.context = "brand"
	}

	return want
}

func (shown *look) hasDarkField(t *testing.T) bool {
	t.Helper()

	return brightness(t, shown.Field.Ground) < brightness(t, shown.Field.Ink)
}

func (shown *look) onPaper() view {
	want := shown.expected(system{})
	want.theme, want.medium = "light", "sheet"

	return want
}

func (shown *look) ownClaims(signed string) string {
	if shown.Page.Context == "product" || shown.Section.Context == "product" {
		return "25rem"
	}

	return signed
}

func (shown *look) place(medium string) string {
	return fmt.Sprintf(
		"%s, page %+v, section %+v %s", medium, shown.Page, shown.Section, shown.Product,
	)
}

func (seen *report) check(t *testing.T, chosen system) {
	t.Helper()

	if len(seen.Looks) != 123 || len(seen.Printed) != 117 || len(seen.Dressed) != 12 {
		t.Errorf(
			"got %d combinations, %d on paper and %d by docs/web.md, want 123, 117 and 12",
			len(seen.Looks), len(seen.Printed), len(seen.Dressed),
		)
	}

	product := drawing{Ground: "rgb(1, 2, 3)", Ink: "rgb(4, 5, 6)"}
	want := map[string]drawing{
		"none": product, "ordered": product,
		"unordered": view{theme: "dark", context: "brand", medium: "wide"}.drawn(),
	}

	if !maps.Equal(seen.Products, want) {
		t.Errorf("a rule of a product, by its layer, draws %+v, want %+v", seen.Products, want)
	}

	for _, shown := range seen.Looks {
		want := shown.expected(chosen)
		shown.check(t, "on screen", want, want.readLength("--page-claims"))
	}

	for _, shown := range seen.Printed {
		want := shown.onPaper()
		shown.check(t, "on paper", want, shown.ownClaims(want.readLength("--page-claims")))
	}

	for _, shown := range seen.Dressed {
		inside := look{Section: shown.Section}
		want := inside.expected(chosen)
		parts := webPageParts()
		maps.Copy(parts, want.styleParts(t, chosen.claims()))
		parts["a --page-claims"] = inside.ownClaims("--page-claims")
		shown.check(t, "on screen", parts, want.colors())
	}

	seen.checkInksOnPaper(t)
	seen.checkStatesKeptOnPaper(t)
	seen.checkRulesOnPaper(t, paperParts())
	seen.checkRings(t, "--color-focus-ring", func(shown *dress) map[string]string {
		return (&look{Section: shown.Section}).expected(chosen).colors()
	})
}

func (seen *report) checkInksOnPaper(t *testing.T) {
	t.Helper()

	checkEachWay(t, seen.InkedOnPaper)

	for _, shown := range seen.InkedOnPaper {
		ownError := "rgb(1, 2, 3)"
		if shown.Section.Context == "brand" {
			ownError = "rgb(7, 8, 9)"
		}

		for name, want := range map[string]string{
			"--color-state-error":   ownError,
			"--color-state-info":    "rgb(4, 5, 6)",
			"--color-state-success": "rgb(4, 5, 6)",
			"--color-state-warning": "rgb(4, 5, 6)",
		} {
			if got := shown.Colors[name]; got != want {
				t.Errorf("%s: %s is %s, want %s", shown.place("on paper"), name, got, want)
			}
		}
	}
}

func (seen *report) checkRings(
	t *testing.T, ring string, colors func(*dress) map[string]string,
) {
	t.Helper()

	if len(seen.Rings) != 12 || len(seen.NativeRings) != 12 {
		t.Fatalf(
			"got the rings of focus in %d combinations, and those of the browser in %d, want 12",
			len(seen.Rings), len(seen.NativeRings),
		)
	}

	for index, shown := range seen.Rings {
		want := seen.NativeRings[index].Parts
		for _, control := range focusedControls() {
			if style := want[control+" outline-style"]; style != "auto" {
				t.Errorf("the ring of the browser on a focused %s is %q", control, style)
			}
		}

		want["button.filled outline-color"] = ring
		want["button.filled outline-offset"] = "2px"
		want["button.filled outline-style"] = "solid"
		want["button.filled outline-width"] = "2px"

		shown.check(t, "in focus", want, colors(shown))
	}
}

func (seen *report) checkRulesOnPaper(t *testing.T, parts map[string]string) {
	t.Helper()

	if len(seen.DressedOnPaper) != 12 {
		t.Errorf("got %d combinations on paper, want 12", len(seen.DressedOnPaper))
	}

	for _, shown := range seen.DressedOnPaper {
		inside := look{Section: shown.Section}
		want := inside.onPaper()
		maps.Copy(parts, want.styleParts(t, want.medium))
		parts["a --page-claims"] = inside.ownClaims("--page-claims")
		shown.check(t, "on paper", parts, want.colors())
	}
}

func (seen *report) checkStatesKeptOnPaper(t *testing.T) {
	t.Helper()

	checkEachWay(t, seen.KeptOnPaper)

	for _, shown := range seen.KeptOnPaper {
		signed := shown.onPaper()
		signed.medium = "wide"

		colors := signed.colors()
		if shown.Section.Context != "brand" {
			colors["--color-state-error"] = "rgb(1, 2, 3)"
		}

		for _, name := range propertyNames() {
			if got := shown.Colors[name]; got != colors[name] {
				t.Errorf("%s: %s is %s, want %s", shown.place("on paper"), name, got, colors[name])
			}
		}
	}
}

func checkEachWay(t *testing.T, looks []*look) {
	t.Helper()

	places := make(map[string]bool)
	for _, shown := range looks {
		places[shown.place("on paper")] = strings.Contains(shown.Product, "@layer app {")
	}

	layered := maps.Clone(places)
	maps.DeleteFunc(layered, func(_ string, inLayer bool) bool { return !inLayer })

	if len(places) != 24 || len(layered) != 12 {
		t.Errorf(
			"got %d combinations with a rule of a product, %d of them in a layer, want 24 and 12",
			len(places), len(layered),
		)
	}
}

func (shown view) colors() map[string]string {
	colors := make(map[string]string)
	for path, token := range shown.signed() {
		colors[propertyName(path)] = computed(token.Value)
	}

	colors["--page-claims"] = shown.readLength("--page-claims")

	return colors
}

func (shown view) drawn() drawing {
	signed := shown.signed()

	return drawing{
		Ground: computed(signed["color.surface.page"].Value),
		Ink:    computed(signed["color.text.primary"].Value),
	}
}

func (shown view) drawnStyle(t *testing.T, path string) map[string]string {
	t.Helper()

	token := shown.signedStyles()[path]
	style, isStyle := token.Value.(dtcg.Typography)

	var held map[string]map[string]string

	err := json.Unmarshal(token.Extensions, &held)
	if err != nil || !isStyle {
		t.Fatalf("%s is signed as %+v: %v", path, token.Value, err)
	}

	asked, size, tracking := held[extensionsName], pixels(style.FontSize), "normal"
	trim := asked["trim"]

	if style.LetterSpacing.Value != 0 {
		tracking = fmt.Sprintf("%.6gpx", pixels(style.LetterSpacing))
	}

	drawn := map[string]string{
		"color":                  propertyName(asked["ink"]),
		"font-family":            quoted(style.FontFamily),
		"font-size":              fmt.Sprintf("%.6gpx", size),
		"font-style":             "normal",
		"font-variant-ligatures": cmp.Or(asked["ligatures"], "normal"),
		"font-variant-numeric": map[string]string{
			"": "normal", "proportional": "proportional-nums", "tabular": "tabular-nums",
		}[asked["figures"]],
		"font-weight":     strconv.Itoa(int(style.FontWeight)),
		"letter-spacing":  tracking,
		"line-height":     fmt.Sprintf("%.6gpx", size*style.LineHeight),
		"overflow-wrap":   cmp.Or(map[string]string{"type.code": "anywhere"}[path], "break-word"),
		"text-box-edge":   cmp.Or(trim, "auto"),
		"text-box-trim":   map[string]string{"": "none", "cap alphabetic": "trim-both"}[trim],
		"text-fit":        "none",
		"text-wrap-style": cmp.Or(asked["wrap"], "auto"),
	}
	if strings.HasPrefix(path, claimGroup) {
		drawn["text-fit"], drawn["text-wrap-mode"] = "shrink per-line-all", "nowrap"
	}

	return drawn
}

func (shown view) drawnTitle(t *testing.T) string {
	t.Helper()

	title := shown.drawnStyle(t, "type.title")

	return title["font-size"] + " " + shown.colors()[title["color"]]
}

func (shown view) forClaims(path, medium string) view {
	if strings.HasPrefix(path, claimGroup) {
		shown.medium = medium
	}

	return shown
}

func (shown view) isDark() bool {
	return shown.theme == "dark" || shown.context == "brand"
}

func (shown view) readLength(property string) string {
	for path, length := range shown.lengths() {
		if propertyName(path) == property {
			if path == "page.margin" && shown.medium == "narrow" {
				return "max(1.125rem, 1.125rem + (100vw - 56rem) * (3.5 - 1.125) / (75 - 56))"
			}

			return length
		}
	}

	return ""
}

func (shown view) styleParts(t *testing.T, claims string) map[string]string {
	t.Helper()

	themed := shown
	if shown.medium != "sheet" {
		themed.theme = "dark"
	}

	parts := map[string]string{
		".marked color": "--color-text-inverse",
		".themed color": themed.colors()["--color-text-primary"],
	}

	for path := range shown.signedStyles() {
		for property, value := range shown.forClaims(path, claims).drawnStyle(t, path) {
			parts["."+className(path)+" "+property] = value
		}
	}

	for _, inner := range []struct{ name, own, around, taken string }{
		{".counted ", ".type-strong ", ".type-data ", "font-variant-numeric"},
		{".named ", ".type-code ", ".type-title ", "font-weight"},
		{".stressed ", ".type-strong ", ".type-voice ", "font-variant-numeric"},
		{".titled ", ".type-strong ", ".type-title ", "font-variant-numeric"},
		{".worded ", ".type-code ", ".type-strong ", "font-weight"},
	} {
		for _, property := range []string{"font-family", "font-variant-ligatures", "font-weight"} {
			parts[inner.name+property] = parts[inner.own+property]
		}

		for _, property := range []string{
			"color", "font-size", "letter-spacing", "line-height", inner.taken,
		} {
			parts[inner.name+property] = parts[inner.around+property]
		}
	}

	return parts
}

func brightness(t *testing.T, color string) int {
	t.Helper()

	var red, green, blue int

	_, err := fmt.Sscanf(color, "rgb(%d, %d, %d)", &red, &green, &blue)
	if err != nil {
		t.Fatalf("a native field is %s, not an rgb color: %v", color, err)
	}

	return red + green + blue
}

func browse(t *testing.T, settings string, width int) report {
	t.Helper()

	opened := openPage(t, pageAddress(t), map[string]string{"blink-settings": settings}, width)

	err := opened.Print()
	if err != nil {
		t.Fatal(err)
	}

	var seen report

	err = opened.Evaluate("report", &seen)
	if err != nil {
		t.Fatal(err)
	}

	return seen
}

func openPage(
	t *testing.T, address string, switches map[string]string, width int,
) *browser.Browser {
	t.Helper()

	limited, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)

	opened, err := browser.Start(limited, t.TempDir(), switches)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		closed := errors.Join(opened.Close(), limited.Err())
		if closed != nil {
			t.Error(closed)
		}
	})

	err = opened.Open(address, width)
	if err != nil {
		t.Fatal(err)
	}

	return opened
}

func computed(value dtcg.Value) string {
	color, isColor := dtcg.WithAlpha(value)
	if !isColor {
		return fmt.Sprintf("%+v, which is no color", value)
	}

	whole := fmt.Sprintf("oklch(%.6g %.6g %.6g", color.Lightness, color.Chroma, color.Hue)
	if color.Alpha == 1 {
		return whole + ")"
	}

	return fmt.Sprintf("%s / %.6g)", whole, color.Alpha)
}

func pageAddress(t *testing.T) string {
	t.Helper()

	parts := paperParts()
	maps.Copy(parts, forcedParts())
	maps.Copy(parts, view{context: "evidence", medium: "wide"}.styleParts(t, "wide"))

	asked := url.Values{
		"kept":   {webPageKeptStates(t)},
		"name":   propertyNames(),
		"order":  {webPageLayers(t)},
		"part":   slices.Sorted(maps.Keys(parts)),
		"ring":   ringParts(),
		"rules":  {webPageRules(t)},
		"system": {"CanvasText", "GrayText", "Highlight", "HighlightText"},
	}

	return fileAddress(t, "testdata/browser/page.html") + "?" + asked.Encode()
}

func fileAddress(t *testing.T, name string) string {
	t.Helper()

	path, err := filepath.Abs(name)
	if err != nil {
		t.Fatal(err)
	}

	address := url.URL{Scheme: "file", Path: path}

	return address.String()
}

func forcedParts() map[string]string {
	parts := map[string]string{
		".bar background-color":          "CanvasText",
		".highlighted background-color":  "Highlight",
		".highlighted color":             "HighlightText",
		".highlighted>a color":           "HighlightText",
		".marked color":                  "HighlightText",
		"a.hovered text-decoration-line": "underline",
		".node background-color":         "Highlight",
		".node border-color":             "CanvasText",
		".node border-style":             "solid",
		".node border-width":             "2px",
		"a text-decoration-line":         "underline",
	}

	for _, control := range disabledControls() {
		parts[control+":disabled border-color"] = "GrayText"
		parts[control+":disabled color"] = "GrayText"
	}

	return parts
}

func quoted(family dtcg.FontFamily) string {
	named := slices.Clone(family)

	for index, name := range named {
		if strings.Contains(name, " ") {
			named[index] = strconv.Quote(name)
		}
	}

	return strings.Join(named, ", ")
}

func paperParts() map[string]string {
	parts := webPageParts()
	parts[".part border-color"] = "rgb(7, 8, 9)"
	parts[".part print-color-adjust"] = "exact"
	parts["dialog:modal::backdrop background-color"] = "rgba(0, 0, 0, 0)"

	for _, state := range []string{"error", "info", "success", "warning"} {
		parts[".part>."+state+" color"] = "rgb(7, 8, 9)"
	}

	return parts
}

func webPageParts() map[string]string {
	parts := map[string]string{
		".bar background-color":                    "--color-data-series",
		".filled.hovered:enabled background-color": "--color-action-primary-hover",
		".filled.hovered:enabled color":            "--color-text-inverse",
		".filled.pressed:enabled background-color": "--color-action-primary-pressed",
		".filled.pressed:enabled border-color":     "--color-border-control-pressed",
		".filled.pressed:enabled color":            "--color-text-inverse",
		".filled:enabled background-color":         "--color-action-primary",
		".filled:enabled border-color":             "--color-border-control",
		".filled:enabled border-style":             "solid",
		".filled:enabled border-width":             "1px",
		".filled:enabled color":                    "--color-text-inverse",
		".filled:enabled print-color-adjust":       "exact",
		".highlighted background-color":            "--color-surface-highlight",
		".highlighted>a color":                     "--color-text-inverse",
		".node background-color":                   "--color-mark-node",
		".own color":                               "rgb(1, 2, 3)",
		".part border-color":                       "--color-state-error",
		".part>.error color":                       "--color-state-error",
		".part>.info color":                        "--color-state-info",
		".part>.success color":                     "--color-state-success",
		".part>.warning color":                     "--color-state-warning",
		".wrong border-color":                      "rgb(1, 2, 3)",
		"a --page-claims":                          "--page-claims",
		"a color":                                  "--color-text-primary",
		"a text-decoration-color":                  "--color-text-primary",
		"a text-decoration-line":                   "underline",
		"a.hovered color":                          "--color-text-primary",
		"a.hovered text-decoration-line":           "underline",
		"a::selection background-color":            "--color-surface-highlight",
		"a::selection color":                       "--color-text-inverse",
		"button.pressed background-color":          "--color-surface-pressed",
		"button.pressed border-color":              "--color-border-control-pressed",
		"dialog:modal::backdrop background-color":  "--color-surface-veil",
		"dialog:modal::backdrop opacity":           "1",
		"dialog+dialog::backdrop background-color": "rgba(0, 0, 0, 0)",
		"input accent-color":                       "--color-action-primary",
		"input.field::placeholder color":           "--color-text-placeholder",
		"input.field::placeholder opacity":         "1",
		"progress accent-color":                    "--color-action-primary",
	}

	for _, control := range dressedControls() {
		parts[control+":enabled background-color"] = "--color-surface-raised"
		parts[control+":enabled border-color"] = "--color-border-control"
		parts[control+":enabled border-style"] = "solid"
		parts[control+":enabled border-width"] = "1px"
		parts[control+":enabled color"] = "--color-text-primary"
	}

	for _, control := range disabledControls() {
		parts[control+":disabled background-color"] = "rgba(0, 0, 0, 0)"
		parts[control+":disabled border-color"] = "--color-border-control-disabled"
		parts[control+":disabled border-style"] = "dashed"
		parts[control+":disabled border-width"] = "1px"
		parts[control+":disabled color"] = "--color-text-disabled"
		parts[control+":disabled opacity"] = "1"
	}

	return parts
}

func disabledControls() []string {
	return append(dressedControls(), "button.filled", "button.pressed")
}

func dressedControls() []string {
	return []string{"button.button", "input.button", "input.field", "select.field"}
}

func focusedControls() []string {
	return append(dressedControls(), "a", "button.filled")
}

func ringParts() []string {
	controls := focusedControls()
	parts := make([]string, 0, 4*len(controls))

	for _, control := range controls {
		for _, property := range []string{"color", "offset", "style", "width"} {
			parts = append(parts, control+" outline-"+property)
		}
	}

	return parts
}
