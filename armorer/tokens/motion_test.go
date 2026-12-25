// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Tables of signed values are the specification.
package tokens

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

type dose struct{ still, moving dtcg.Value }

func TestLessMotionIsTheDoseOfEvidence(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		evidence := view{shown.theme, "evidence", "wide", "full"}
		shown.motion = "reduced"

		got, want := motionsOf(t, shown), motionsOf(t, evidence)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%+v moves by %+v, want %+v", shown, got, want)
		}
	}
}

func TestLessMotionHoldsOnAMediumThatMoves(t *testing.T) {
	t.Parallel()

	const slide = "medium/slide.tokens.json"

	file := readFile(t, slide)
	file["motion"] = readFile(t, "motion/moving.tokens.json")["motion"]

	content, failed := json.Marshal(file)
	dir := t.TempDir()

	err := errors.Join(
		failed,
		os.CopyFS(dir, os.DirFS(".")),
		os.WriteFile(filepath.Join(dir, slide), content, 0o600),
	)
	if err != nil {
		t.Fatal(err)
	}

	document, err := dtcg.Load(dir, documentName)
	if err != nil {
		t.Fatal(err)
	}

	for motion, twin := range map[string]view{
		"full":    {"light", "product", "wide", "full"},
		"reduced": {"light", "evidence", "wide", "full"},
	} {
		tokens, fault := document.Resolve(view{"light", "evidence", "slide", motion}.input())
		if got, want := motionsAmong(tokens), motionsOf(t, twin); fault != nil ||
			!reflect.DeepEqual(got, want) {
			t.Errorf("a slide that moves, with motion %s: %+v and %v, want %+v",
				motion, got, fault, want)
		}
	}
}

func TestMotionsStartAtOnceAndEndInTime(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		for path, token := range motionsOf(t, shown) {
			if motion := timeOf(token.Value); !isInTime(motion, shown.motion) {
				t.Errorf("%s in %+v waits %v ms and lasts %v",
					path, shown, motion.Delay, motion.Duration)
			}
		}
	}
}

func TestEachMotionStandsInItsOwnFile(t *testing.T) {
	t.Parallel()

	dose := []string{
		"motion.arrive", "motion.leave",
		"motion.line.start.1", "motion.line.start.2", "motion.line.start.3",
	}
	want := map[string][]string{
		"motion/constant.tokens.json": {
			"motion.fade", "motion.line.clearance",
			"motion.line.rest.1", "motion.line.rest.2", "motion.line.rest.3", "motion.line.width",
		},
		"motion/moving.tokens.json": dose,
		"motion/still.tokens.json":  dose,
	}

	for _, name := range namedFiles(t) {
		if !strings.HasPrefix(name, "motion/") {
			continue
		}

		got := pathsIn(readFile(t, name))
		slices.Sort(got)

		if !slices.Equal(got, want[name]) {
			t.Errorf("%s holds %v, want %v", name, got, want[name])
		}
	}
}

func TestStillMotionsAreCutsAndAShortFadeStays(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		motions := motionsOf(t, shown)

		for path, isCut := range map[string]bool{
			"motion.arrive": shown.isStill(), "motion.fade": false, "motion.leave": shown.isStill(),
		} {
			if lasts := timeOf(motions[path].Value).Duration; !isDosed(lasts, isCut) {
				t.Errorf("%s in %+v lasts %v ms", path, shown, lasts)
			}
		}
	}
}

func TestWhatLeavesIsNeverSlowerThanWhatArrives(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		motions := motionsOf(t, shown)

		arrive := timeOf(motions["motion.arrive"].Value)
		leave := timeOf(motions["motion.leave"].Value)

		if !isNoSlower(leave.Duration, arrive.Duration) {
			t.Errorf("in %+v what arrives has %+v, what leaves %+v", shown, arrive, leave)
		}
	}
}

func TestLinesCloseOnTheEdge(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		motions := motionsOf(t, shown)

		near, width := linesOf(t, motions, "rest")[0], pixelsOf(t, motions, "width")
		if !isOnTheEdge(near, width) {
			t.Errorf("the nearest line in %+v rests at %v, and is %v wide", shown, near, width)
		}

		for _, place := range []string{"rest", "start"} {
			if lines := linesOf(t, motions, place); !isClosing(lines) {
				t.Errorf("the %s of the lines in %+v, %v, does not narrow towards the edge",
					place, shown, lines)
			}
		}
	}
}

func TestLinesTravelInTheMovingDoseAlone(t *testing.T) {
	t.Parallel()

	for _, shown := range views() {
		motions := motionsOf(t, shown)
		start, rest := linesOf(t, motions, "start"), linesOf(t, motions, "rest")

		for line := range rest {
			if !isTravel(start[line], rest[line], shown.isStill()) {
				t.Errorf("line %d in %+v goes from %v to %v",
					line+1, shown, start[line], rest[line])
			}
		}
	}
}

func TestTheFarthestLineStartsOneLineOfTheTextAway(t *testing.T) {
	t.Parallel()

	for _, medium := range []string{"narrow", "wide"} {
		shown := view{"light", "product", medium, "full"}
		far := linesOf(t, motionsOf(t, shown), "start")[2]

		if line := stylesOf(t, shown)["type.body"].line; math.Abs(far-line) > 0.01 {
			t.Errorf("the farthest line starts at %v, a line of the text is %v", far, line)
		}
	}
}

func TestEachMotionNamesItsCurve(t *testing.T) {
	t.Parallel()

	for _, name := range namedFiles(t) {
		for _, object := range objectsOf(readFile(t, name)) {
			if curve, isMotion := object["timingFunction"]; isMotion && !isCurveName(curve) {
				t.Errorf("%s writes the curve %v, and names none", name, curve)
			}
		}
	}
}

func TestPromisesOfTheMotionAreBrokenJustPastTheirEdge(t *testing.T) {
	t.Parallel()

	bare, typed := members{"$value": 1}, members{"$type": "", "$value": 1}
	held := map[string]dtcg.Token{"motion.fade": {}, "motion.rest.1": {}, "motion.rest.2": {}}

	for name, got := range map[string][2]bool{
		"0 ms":                    {isInTime(dtcg.Transition{Duration: 0}, "full"), true},
		"300 ms":                  {isInTime(dtcg.Transition{Duration: 300}, "full"), true},
		"under zero":              {isInTime(dtcg.Transition{Duration: -0.1}, "full"), false},
		"over 300 ms":             {isInTime(dtcg.Transition{Duration: 300.1}, "full"), false},
		"200 ms with less motion": {isInTime(dtcg.Transition{Duration: 200}, "reduced"), true},
		"over 200 with less":      {isInTime(dtcg.Transition{Duration: 200.1}, "reduced"), false},
		"a wait":                  {isInTime(dtcg.Transition{Delay: 0.1}, "full"), false},
		"a wait under zero":       {isInTime(dtcg.Transition{Delay: -0.1}, "full"), false},
		"a time alone":            {timeOf(dtcg.Duration(-1)).Duration == -1, true},
		"a cut":                   {isDosed(0, true), true},
		"no cut":                  {isDosed(0.1, true), false},
		"a fade":                  {isDosed(0.1, false), true},
		"no fade":                 {isDosed(0, false), false},
		"a leave as long":         {isNoSlower(240, 240), true},
		"a slower leave":          {isNoSlower(240.1, 240), false},
		"narrowing":               {isClosing([3]float64{1, 2, 4}), true},
		"even gaps":               {isClosing([3]float64{1, 4, 7}), false},
		"two lines in one":        {isClosing([3]float64{1, 1, 8}), false},
		"two lines crossed":       {isClosing([3]float64{4, 1, 8}), false},
		"a line on the edge":      {isOnTheEdge(1, 1), true},
		"a line off the edge":     {isOnTheEdge(1.1, 1), false},
		"a line over the edge":    {isOnTheEdge(1, 1.1), false},
		"a travel":                {isTravel(8, 1, false), true},
		"a line at rest":          {isTravel(1, 1, true), true},
		"no travel":               {isTravel(1, 1, false), false},
		"a travel when still":     {isTravel(8, 1, true), false},
		"a travel outwards":       {isTravel(1, 8, false), false},
		"over a line of text":     {isTravel(28.1, 1, false), false},
		"a curve":                 {isCurveName("{primitive.curve.arrive}"), true},
		"another primitive":       {isCurveName("{primitive.neutral.50}"), false},
		"almost a curve":          {isCurveName("{primitive.curves.arrive}"), false},
		"a curve written":         {isCurveName([]any{0.2, 0.7, 0.2, 1.0}), false},
		"1 px":                    {isLength(dtcg.Dimension{Value: 1, Unit: "px"}), true},
		"0 px":                    {isLength(dtcg.Dimension{Value: 0, Unit: "px"}), false},
		"under 0 px":              {isLength(dtcg.Dimension{Value: -1, Unit: "px"}), false},
		"1 rem":                   {isLength(dtcg.Dimension{Value: 1, Unit: "rem"}), false},
		"a type on the group":     {untyped(members{"$type": "", "a": bare}) == nil, true},
		"no type on one token":    {len(untyped(members{"a": typed, "b": bare})) == 1, true},
		"a token by its name":     {len(tokensNamed(held, "motion.fade")) == 1, true},
		"tokens by their group":   {len(tokensNamed(held, "motion.rest.*")) == 2, true},
		"a name cut short":        {len(tokensNamed(held, "motion.fad")) == 0, true},
		"a group with no star":    {len(tokensNamed(held, "motion.rest.")) == 0, true},
	} {
		if got[0] != got[1] {
			t.Errorf("%s: got %t, want %t", name, got[0], got[1])
		}
	}
}

func TestReadmeNamesEachMotion(t *testing.T) {
	t.Parallel()

	motions := motionsOf(t, view{"light", "evidence", "wide", "full"})
	named := map[string]bool{"motion": false, "reduced": false}

	for token := range motions {
		named[token] = false
	}

	for _, name := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(
		motionOfTheReadme(t), -1,
	) {
		held := tokensNamed(motions, name[1])
		maps.Copy(named, held)

		if _, isChoice := named[name[1]]; len(held) == 0 && !isChoice {
			t.Errorf("README.md names %s, which is no motion and no choice of one", name[1])
		}

		named[name[1]] = true
	}

	for name, isNamed := range named {
		if !isNamed {
			t.Errorf("README.md does not name %s", name)
		}
	}
}

func TestReadmeListsWhoMoves(t *testing.T) {
	t.Parallel()

	contexts := make(map[bool][]string)

	for _, context := range []string{"Evidence", "Product", "Brand"} {
		full := motionsOf(t, view{"light", strings.ToLower(context), "wide", "full"})
		reduced := motionsOf(t, view{"light", strings.ToLower(context), "wide", "reduced"})

		isStill := reflect.DeepEqual(full, reduced)
		contexts[isStill] = append(contexts[isStill], context)
	}

	for isStill, names := range contexts {
		if list := strings.Join(names, " and "); !strings.Contains(motionOfTheReadme(t), list) {
			t.Errorf("README.md does not list %s, still: %t", list, isStill)
		}
	}
}

func TestDocumentNamesTheDoseOfLessMotion(t *testing.T) {
	t.Parallel()

	document := new(struct {
		Modifiers map[string]struct {
			Contexts    map[string][]any `json:"contexts"`
			Description string           `json:"description"`
		} `json:"modifiers"`
	})
	decodeFile(t, documentName, document)

	motion := document.Modifiers["motion"]
	taken := fmt.Sprint(motion.Contexts["reduced"])

	for name, want := range map[string]bool{
		"reduced": true,
		"still":   strings.Contains(taken, "motion/still."),
		"moving":  strings.Contains(taken, "motion/moving."),
	} {
		if got := strings.Contains(motion.Description, name); got != want {
			t.Errorf("the words of motion name %s: %t, want %t", name, got, want)
		}
	}
}

func (shown view) isStill() bool {
	return shown.context == "evidence" || shown.motion == "reduced"
}

func (shown view) signedMotions() map[string]dtcg.Token {
	tokens := make(map[string]dtcg.Token)

	for path, signed := range signedDoses() {
		token := dtcg.Token{Path: path, Value: signed.moving}
		line, isStart := strings.CutPrefix(path, "motion.line.start.")

		if shown.isStill() {
			token.Value = signed.still
		}

		if shown.isStill() && isStart {
			token.Alias = "motion.line.rest." + line
		}

		tokens[path] = token
	}

	return tokens
}

func isClosing(lines [3]float64) bool {
	near, far := lines[1]-lines[0], lines[2]-lines[1]

	return near > 0 && far > near
}

func isCurveName(curve any) bool {
	alias, isAlias := curve.(string)

	return isAlias && strings.HasPrefix(alias, "{primitive.curve.")
}

func isDosed(lasts dtcg.Duration, isCut bool) bool {
	return (lasts == 0) == isCut
}

func isInTime(motion dtcg.Transition, choice string) bool {
	most := map[string]dtcg.Duration{"full": 300, "reduced": 200}[choice]

	return motion.Delay == 0 && motion.Duration >= 0 && motion.Duration <= most
}

func isLength(length dtcg.Dimension) bool {
	return length.Unit == "px" && length.Value > 0
}

func isNoSlower(leave, arrive dtcg.Duration) bool {
	return leave <= arrive
}

func isOnTheEdge(near, width float64) bool {
	return near == width
}

func isTravel(start, rest float64, isStill bool) bool {
	return start >= rest && start <= 28 && (start == rest) == isStill
}

func tokensNamed(motions map[string]dtcg.Token, name string) map[string]bool {
	held := make(map[string]bool)

	for token := range motions {
		if group, isGroup := strings.CutSuffix(name, "*"); token == name ||
			isGroup && strings.HasPrefix(token, group) {
			held[token] = true
		}
	}

	return held
}

func timeOf(value dtcg.Value) dtcg.Transition {
	if length, isLength := value.(dtcg.Duration); isLength {
		return dtcg.Transition{Duration: length}
	}

	if motion, isTransition := value.(dtcg.Transition); isTransition {
		return motion
	}

	return dtcg.Transition{}
}

func linesOf(t *testing.T, motions map[string]dtcg.Token, place string) [3]float64 {
	t.Helper()

	return [3]float64{
		pixelsOf(t, motions, place+".1"),
		pixelsOf(t, motions, place+".2"),
		pixelsOf(t, motions, place+".3"),
	}
}

func motionOfTheReadme(t *testing.T) string {
	t.Helper()

	items := slices.DeleteFunc(strings.Split(readReadme(t), "\n- "), func(item string) bool {
		return !strings.Contains(item, "`motion.")
	})

	return strings.Join(strings.Fields(strings.Join(items, " ")), " ")
}

func motionsAmong(tokens []dtcg.Token) map[string]dtcg.Token {
	motions := make(map[string]dtcg.Token)

	for _, token := range tokens {
		if strings.HasPrefix(token.Path, "motion.") {
			motions[token.Path] = token
		}
	}

	return motions
}

func motionsOf(t *testing.T, shown view) map[string]dtcg.Token {
	t.Helper()

	return motionsAmong(resolve(t, shown.input()))
}

func pixelsOf(t *testing.T, motions map[string]dtcg.Token, part string) float64 {
	t.Helper()

	length, isDimension := motions["motion.line."+part].Value.(dtcg.Dimension)
	if !isDimension || !isLength(length) {
		t.Fatalf("motion.line.%s holds %+v, want pixels over 0", part, length)
	}

	return length.Value
}

func signedCurves() map[string]dtcg.CubicBezier {
	return map[string]dtcg.CubicBezier{
		"primitive.curve.arrive": {X1: 0.2, Y1: 0.7, X2: 0.2, Y2: 1},
	}
}

func signedDoses() map[string]dose {
	lasting := func(milliseconds dtcg.Duration) dtcg.Transition {
		return dtcg.Transition{
			Duration:       milliseconds,
			TimingFunction: signedCurves()["primitive.curve.arrive"],
		}
	}
	pixels := func(value float64) dtcg.Dimension { return dtcg.Dimension{Value: value, Unit: "px"} }

	return map[string]dose{
		"motion.arrive":         {still: lasting(0), moving: lasting(240)},
		"motion.fade":           {still: lasting(100), moving: lasting(100)},
		"motion.leave":          {still: lasting(0), moving: lasting(160)},
		"motion.line.clearance": {still: pixels(4), moving: pixels(4)},
		"motion.line.rest.1":    {still: pixels(1), moving: pixels(1)},
		"motion.line.rest.2":    {still: pixels(4), moving: pixels(4)},
		"motion.line.rest.3":    {still: pixels(10), moving: pixels(10)},
		"motion.line.start.1":   {still: pixels(1), moving: pixels(8)},
		"motion.line.start.2":   {still: pixels(4), moving: pixels(17)},
		"motion.line.start.3":   {still: pixels(10), moving: pixels(28)},
		"motion.line.width":     {still: pixels(1), moving: pixels(1)},
	}
}
