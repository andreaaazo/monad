// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Tables of fixtures are the specification.
package dtcg

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	curveValue = `[0.68,-0.55,0.265,1.55]`
	delayValue = `{"value":260,"unit":"ms"}`
	timeValue  = `{"value":1560,"unit":"ms"}`
)

func TestResolveReadsEachTypeOfATransition(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		want  Value
		name  string
		kind  string
		value string
	}{
		{
			name: "curve that goes over its ends", kind: "cubicBezier", value: curveValue,
			want: CubicBezier{X1: 0.68, Y1: -0.55, X2: 0.265, Y2: 1.55},
		},
		{
			name: "curve with the least and the most x", kind: "cubicBezier", value: `[0,-7,1,9]`,
			want: CubicBezier{X1: 0, Y1: -7, X2: 1, Y2: 9},
		},
		{
			name: "curve with the most and the least x", kind: "cubicBezier", value: `[1,0,0,1]`,
			want: CubicBezier{X1: 1, Y1: 0, X2: 0, Y2: 1},
		},
		{name: "time", kind: "duration", value: timeValue, want: Duration(1560)},
		{
			name: "part of a time", kind: "duration", value: `{"value":0.5,"unit":"ms"}`,
			want: Duration(0.5),
		},
		{
			name: "no time", kind: "duration", value: `{"value":0,"unit":"ms"}`,
			want: Duration(0),
		},
		{
			name: "time under 0", kind: "duration", value: `{"value":-80,"unit":"ms"}`,
			want: Duration(-80),
		},
		{
			name: "transition", kind: "transition", value: transitionWith(nil),
			want: wholeTransition(),
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := oneFile(oneOf(testCase.kind, testCase.value))
			checkTokens(t, files, nil, []Token{{Path: "one", Value: testCase.want}})
		})
	}
}

func TestResolveFillsTheNamedPartsOfATransition(t *testing.T) {
	t.Parallel()

	content := `{` + timeTokens() + `,"change":` + tokenOf("transition", transitionWith(
		map[string]string{
			"delay": `"{wait}"`, "duration": `"{time.first}"`, "timingFunction": `"{curve}"`,
		},
	)) + `,"mark":` + tokenOf("transition", `"{change}"`) + `,"role":{"$value":"{mark}"}}`

	checkTokens(t, oneFile(content), nil, []Token{
		{Path: "change", Value: wholeTransition()},
		{Path: "curve", Value: CubicBezier{X1: 0.68, Y1: -0.55, X2: 0.265, Y2: 1.55}},
		{Path: "mark", Alias: "change", Value: wholeTransition()},
		{Path: "role", Alias: "mark", Value: wholeTransition()},
		{Path: "time.first", Alias: "time.own", Value: Duration(1560)},
		{Path: "time.own", Value: Duration(1560)},
		{Path: "wait", Value: Duration(260)},
	})
}

func TestResolveFillsThePartsOfATransitionAfterTheMerge(t *testing.T) {
	t.Parallel()

	change := tokenOf("transition", transitionWith(map[string]string{"duration": `"{time}"`}))
	files := themed(
		`{"change":`+change+`,"time":`+tokenOf("duration", timeValue)+`}`,
		`{"time":`+tokenOf("duration", `{"value":0,"unit":"ms"}`)+`}`,
	)

	still := wholeTransition()
	still.Duration = 0

	checkTokens(t, files, Input{"theme": "light"}, []Token{
		{Path: "change", Value: wholeTransition()},
		{Path: "time", Value: Duration(1560)},
	})
	checkTokens(t, files, Input{"theme": "dark"}, []Token{
		{Path: "change", Value: still},
		{Path: "time", Value: Duration(0)},
	})
}

func TestResolveRefusesAnotherTypeInATransition(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name    string
		content string
		want    Error
	}{
		{
			name: "time that names a size",
			content: `"a":` + tokenOf("duration", `"{size}"`) + `,"size":` +
				tokenOf("dimension", sizeValue),
			want: Error{Kind: TypeMismatch, Path: "a", Detail: "size is a dimension"},
		},
		{
			name:    "size that names a time",
			content: `"a":` + tokenOf("dimension", `"{wait}"`),
			want:    Error{Kind: TypeMismatch, Path: "a", Detail: "wait is a duration"},
		},
		{
			name:    "curve that names a time",
			content: `"a":` + tokenOf("cubicBezier", `"{wait}"`),
			want:    Error{Kind: TypeMismatch, Path: "a", Detail: "wait is a duration"},
		},
		{
			name:    "time that names a curve",
			content: `"a":` + tokenOf("duration", `"{curve}"`),
			want:    Error{Kind: TypeMismatch, Path: "a", Detail: "curve is a cubicBezier"},
		},
		{
			name:    "transition that names a curve",
			content: `"a":` + tokenOf("transition", `"{curve}"`),
			want:    Error{Kind: TypeMismatch, Path: "a", Detail: "curve is a cubicBezier"},
		},
		{
			name: "time that names a transition",
			content: `"a":` + tokenOf("duration", `"{change}"`) + `,"change":` +
				tokenOf("transition", transitionWith(nil)),
			want: Error{Kind: TypeMismatch, Path: "a", Detail: "change is a transition"},
		},
		{
			name: "transition that names a style",
			content: `"a":` + tokenOf("transition", `"{text}"`) + `,"text":` +
				tokenOf("typography", styleWith(nil)),
			want: Error{Kind: TypeMismatch, Path: "a", Detail: "text is a typography"},
		},
		{
			name:    "type of the group",
			content: `"times":{"$type":"duration","one":{"$value":"{curve}"}}`,
			want: Error{
				Kind: TypeMismatch, Path: "times.one", Detail: "curve is a cubicBezier",
			},
		},
		{
			name:    "wait that is a curve",
			content: transitionNaming("delay", "curve"),
			want: Error{
				Kind: TypeMismatch, Path: "change.delay", Detail: "curve is a cubicBezier",
			},
		},
		{
			name:    "time that is a curve",
			content: transitionNaming("duration", "curve"),
			want: Error{
				Kind: TypeMismatch, Path: "change.duration", Detail: "curve is a cubicBezier",
			},
		},
		{
			name:    "curve that is a time",
			content: transitionNaming("timingFunction", "time.own"),
			want: Error{
				Kind: TypeMismatch, Path: "change.timingFunction",
				Detail: "time.own is a duration",
			},
		},
		{
			name:    "part that names a transition",
			content: transitionNaming("delay", "change"),
			want: Error{
				Kind: TypeMismatch, Path: "change.delay", Detail: "change is a transition",
			},
		},
		{
			name:    "part with no target",
			content: transitionNaming("timingFunction", "absent"),
			want: Error{
				Kind: MissingTarget, Path: "change.timingFunction", Detail: "absent",
			},
		},
		{
			name: "part of a style that names a time",
			content: `"text":` + tokenOf(
				"typography", styleWith(map[string]string{"fontSize": `"{wait}"`}),
			),
			want: Error{
				Kind: TypeMismatch, Path: "text.fontSize", Detail: "wait is a duration",
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testCase.want.File = "base.json"

			files := oneFile(`{` + timeTokens() + `,` + testCase.content + `}`)
			checkResolveRefusal(t, files, nil, &testCase.want)
		})
	}
}

func TestLoadRefusesEachPartOfATransitionByItsFault(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(curveCases(), timeCases(), transitionCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := loadFrom(oneFile(testCase.content).open(), documentName)

			want := testCase.want
			want.File = "base.json"
			checkRefusal(t, err, &want)
		})
	}
}

func TestDeclaredGivesNoValueToATransitionThatNamesATokenInAPart(t *testing.T) {
	t.Parallel()

	files := themed(
		`{"named":`+
			tokenOf("transition", transitionWith(map[string]string{"delay": `"{absent}"`}))+
			`,"whole":`+tokenOf("transition", transitionWith(nil))+`}`,
		`{}`,
	)

	got, err := Declared(writeFolder(t, files), documentName, "dark.json")
	if err != nil {
		t.Fatal(err)
	}

	want := []Token{{Path: "named"}, {Path: "whole", Value: wholeTransition()}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func curveCases() []refusalCase {
	curve := func(value string) string { return oneOf("cubicBezier", value) }

	return []refusalCase{
		{
			name: "first x under 0", content: curve(`[-0.001,0,1,1]`),
			want: Error{Kind: Range, Path: "one", Detail: "x1 -0.001"},
		},
		{
			name: "first x over 1", content: curve(`[1.001,0,1,1]`),
			want: Error{Kind: Range, Path: "one", Detail: "x1 1.001"},
		},
		{
			name: "second x under 0", content: curve(`[0,0,-0.001,1]`),
			want: Error{Kind: Range, Path: "one", Detail: "x2 -0.001"},
		},
		{
			name: "second x over 1", content: curve(`[0,0,1.001,1]`),
			want: Error{Kind: Range, Path: "one", Detail: "x2 1.001"},
		},
		{
			name: "first y no float holds", content: curve(`[0,1e999,1,1]`),
			want: Error{Kind: Range, Path: "one", Detail: "1e999"},
		},
		{
			name: "second y no float holds", content: curve(`[0,0,1,-1e999]`),
			want: Error{Kind: Range, Path: "one", Detail: "-1e999"},
		},
		{
			name: "curve with three numbers", content: curve(`[0,0,1]`),
			want: Error{Kind: InvalidValue, Path: "one", Detail: "3 numbers"},
		},
		{
			name: "curve with five numbers", content: curve(`[0,0,1,1,1]`),
			want: Error{Kind: InvalidValue, Path: "one", Detail: "5 numbers"},
		},
		{
			name: "curve with no numbers", content: curve(`[]`),
			want: Error{Kind: InvalidValue, Path: "one", Detail: "0 numbers"},
		},
		{
			name: "number of a curve as a text", content: curve(`[0,0,1,"1"]`),
			want: Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name: "number of a curve that names a token", content: curve(`["{two}",0,1,1]`),
			want: Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name: "number of a curve as null", content: curve(`[0,null,1,1]`),
			want: Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "number of a curve that points into the file",
			content: curve(`[0,0,{"$ref":"#/two"},1]`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "$ref"},
		},
		{
			name: "curve as a word of a style sheet", content: curve(`"ease-out"`),
			want: Error{Kind: InvalidAlias, Path: "one", Detail: "ease-out"},
		},
		{
			name: "curve as an object", content: curve(`{"x1":0,"y1":0,"x2":1,"y2":1}`),
			want: Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name: "curve that points into the file", content: curve(`{"$ref":"#/two"}`),
			want: Error{Kind: Unsupported, Path: "one", Detail: "$ref"},
		},
	}
}

func timeCases() []refusalCase {
	timeOf := func(value string) string { return oneOf("duration", value) }

	return []refusalCase{
		{
			name: "time in seconds", content: timeOf(`{"value":1.5,"unit":"s"}`),
			want: Error{Kind: Unsupported, Path: "one.unit", Detail: "s"},
		},
		{
			name: "time in minutes", content: timeOf(`{"value":1,"unit":"min"}`),
			want: Error{Kind: InvalidValue, Path: "one.unit", Detail: "min"},
		},
		{
			name: "time in capitals", content: timeOf(`{"value":1,"unit":"MS"}`),
			want: Error{Kind: InvalidValue, Path: "one.unit", Detail: "MS"},
		},
		{
			name: "time in a unit with a space", content: timeOf(`{"value":1,"unit":"ms "}`),
			want: Error{Kind: InvalidValue, Path: "one.unit", Detail: "ms "},
		},
		{
			name: "time in the unit of a size", content: timeOf(`{"value":1,"unit":"px"}`),
			want: Error{Kind: InvalidValue, Path: "one.unit", Detail: "px"},
		},
		{
			name:    "size in the unit of a time",
			content: oneOf("dimension", `{"value":1,"unit":"ms"}`),
			want:    Error{Kind: InvalidValue, Path: "one.unit", Detail: "ms"},
		},
		{
			name: "time as a number", content: timeOf(`240`),
			want: Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name: "time as a text", content: timeOf(`"240ms"`),
			want: Error{Kind: InvalidAlias, Path: "one", Detail: "240ms"},
		},
		{
			name: "time with no members", content: timeOf(`{}`),
			want: Error{Kind: MissingMember, Path: "one", Detail: "value"},
		},
		{
			name: "time with no value", content: timeOf(`{"unit":"ms"}`),
			want: Error{Kind: MissingMember, Path: "one", Detail: "value"},
		},
		{
			name: "time with no unit", content: timeOf(`{"value":0}`),
			want: Error{Kind: MissingMember, Path: "one", Detail: "unit"},
		},
		{
			name:    "time with one more member",
			content: timeOf(`{"value":1,"unit":"ms","delay":0}`),
			want:    Error{Kind: UnknownMember, Path: "one", Detail: "delay"},
		},
		{
			name: "value of a time as null", content: timeOf(`{"value":null,"unit":"ms"}`),
			want: Error{Kind: MemberType, Path: "one", Detail: "value"},
		},
		{
			name: "unit of a time as null", content: timeOf(`{"value":1,"unit":null}`),
			want: Error{Kind: MemberType, Path: "one", Detail: "unit"},
		},
		{
			name:    "value of a time that names a token",
			content: timeOf(`{"value":"{two}","unit":"ms"}`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "value"},
		},
		{
			name:    "value of a time no float holds",
			content: timeOf(`{"value":1e999,"unit":"ms"}`),
			want:    Error{Kind: Range, Path: "one.value", Detail: "1e999"},
		},
		{
			name: "time that points into the file", content: timeOf(`{"$ref":"#/two"}`),
			want: Error{Kind: Unsupported, Path: "one", Detail: "$ref"},
		},
	}
}

func transitionCases() []refusalCase {
	changed := func(member, value string) string {
		return oneOf("transition", transitionWith(map[string]string{member: value}))
	}

	return []refusalCase{
		{
			name: "transition with no wait", content: changed("delay", ""),
			want: Error{Kind: MissingMember, Path: "one", Detail: "delay"},
		},
		{
			name: "transition with no time", content: changed("duration", ""),
			want: Error{Kind: MissingMember, Path: "one", Detail: "duration"},
		},
		{
			name: "transition with no curve", content: changed("timingFunction", ""),
			want: Error{Kind: MissingMember, Path: "one", Detail: "timingFunction"},
		},
		{
			name: "transition with no members", content: oneOf("transition", `{}`),
			want: Error{Kind: MissingMember, Path: "one", Detail: "delay"},
		},
		{
			name: "transition with one more member", content: changed("property", `"opacity"`),
			want: Error{Kind: UnknownMember, Path: "one", Detail: "property"},
		},
		{
			name: "transition as a text", content: oneOf("transition", `"two"`),
			want: Error{Kind: InvalidAlias, Path: "one", Detail: "two"},
		},
		{
			name: "transition as a list", content: oneOf("transition", `[]`),
			want: Error{Kind: MemberType, Path: "one", Detail: "$value"},
		},
		{
			name:    "transition that points into the file",
			content: oneOf("transition", `{"$ref":"#/two"}`),
			want:    Error{Kind: Unsupported, Path: "one", Detail: "$ref"},
		},
		{
			name: "wait as null", content: changed("delay", `null`),
			want: Error{Kind: MemberType, Path: "one", Detail: "delay"},
		},
		{
			name: "wait in seconds", content: changed("delay", `{"value":0,"unit":"s"}`),
			want: Error{Kind: Unsupported, Path: "one.delay.unit", Detail: "s"},
		},
		{
			name: "time of a transition as null", content: changed("duration", `null`),
			want: Error{Kind: MemberType, Path: "one", Detail: "duration"},
		},
		{
			name: "time of a transition as a number", content: changed("duration", `240`),
			want: Error{Kind: MemberType, Path: "one", Detail: "duration"},
		},
		{
			name:    "time of a transition with no unit",
			content: changed("duration", `{"value":240}`),
			want:    Error{Kind: MissingMember, Path: "one.duration", Detail: "unit"},
		},
		{
			name: "time of a transition as a text", content: changed("duration", `"240ms"`),
			want: Error{Kind: InvalidAlias, Path: "one.duration", Detail: "240ms"},
		},
		{
			name:    "time of a transition that points into the file",
			content: changed("duration", `{"$ref":"#/two"}`),
			want:    Error{Kind: Unsupported, Path: "one.duration", Detail: "$ref"},
		},
		{
			name: "curve of a transition as null", content: changed("timingFunction", `null`),
			want: Error{Kind: MemberType, Path: "one", Detail: "timingFunction"},
		},
		{
			name:    "curve of a transition with three numbers",
			content: changed("timingFunction", `[0,0,1]`),
			want: Error{
				Kind: InvalidValue, Path: "one.timingFunction", Detail: "3 numbers",
			},
		},
		{
			name:    "curve of a transition with its first x under 0",
			content: changed("timingFunction", `[-0.5,0,1,1]`),
			want:    Error{Kind: Range, Path: "one.timingFunction", Detail: "x1 -0.5"},
		},
		{
			name:    "curve of a transition with its second x over 1",
			content: changed("timingFunction", `[0,0,1.5,1]`),
			want:    Error{Kind: Range, Path: "one.timingFunction", Detail: "x2 1.5"},
		},
		{
			name:    "curve of a transition with a text in it",
			content: changed("timingFunction", `[0,0,"1",1]`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "timingFunction"},
		},
		{
			name:    "curve of a transition with a null in it",
			content: changed("timingFunction", `[0,0,null,1]`),
			want:    Error{Kind: MemberType, Path: "one", Detail: "timingFunction"},
		},
		{
			name:    "curve of a transition as a word of a style sheet",
			content: changed("timingFunction", `"linear"`),
			want: Error{
				Kind: InvalidAlias, Path: "one.timingFunction", Detail: "linear",
			},
		},
	}
}

func timeTokens() string {
	return `"curve":` + tokenOf("cubicBezier", curveValue) +
		`,"time":{"$type":"duration","first":{"$value":"{time.own}"},"own":{"$value":` +
		timeValue + `}},"wait":` + tokenOf("duration", delayValue)
}

func transitionNaming(member, target string) string {
	return `"change":` + tokenOf(
		"transition", transitionWith(map[string]string{member: `"{` + target + `}"`}),
	)
}

func transitionWith(changed map[string]string) string {
	members := map[string]string{
		"delay": delayValue, "duration": timeValue, "timingFunction": curveValue,
	}
	maps.Copy(members, changed)

	written := make([]string, 0, len(members))

	for _, name := range sortedKeys(members) {
		if members[name] != "" {
			written = append(written, `"`+name+`":`+members[name])
		}
	}

	return `{` + strings.Join(written, `,`) + `}`
}

func wholeTransition() Transition {
	return Transition{
		Delay:          260,
		Duration:       1560,
		TimingFunction: CubicBezier{X1: 0.68, Y1: -0.55, X2: 0.265, Y2: 1.55},
	}
}
