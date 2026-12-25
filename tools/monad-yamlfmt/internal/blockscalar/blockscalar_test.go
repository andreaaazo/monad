// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package blockscalar

import (
	"testing"

	"github.com/google/yamlfmt/pkg/yaml"
)

func TestDoubleFirstBreakChangesOnlyWhatTheEncoderDrops(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "literal", source: "- |\n\n  one\n", want: "\n\none\n"},
		{name: "folded", source: "- >\n\n  one\n", want: "\n\none\n"},
		{name: "text first", source: "- |\n  one\n\n  two\n", want: "one\n\ntwo\n"},
		{name: "commented header", source: "- | # why\n\n  one\n", want: "\none\n"},
		{name: "double quotes", source: "- \"\\none\"\n", want: "\none"},
		{name: "single quotes", source: "- '\n\n  one'\n", want: "\none"},
	}
	for _, testCase := range testCases {
		document := new(yaml.Node)
		if decodeErr := yaml.Unmarshal([]byte(testCase.source), document); decodeErr != nil {
			t.Fatalf("Unmarshal() %s error = %v", testCase.name, decodeErr)
		}
		DoubleFirstBreak(document)
		if got := document.Content[0].Content[0].Value; got != testCase.want {
			t.Errorf("DoubleFirstBreak() %s = %q, want %q", testCase.name, got, testCase.want)
		}
	}
}
