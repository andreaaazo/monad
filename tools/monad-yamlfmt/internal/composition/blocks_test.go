// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package composition

import (
	"bytes"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/config"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/pipeline"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/verification"
)

type blockExample struct {
	name   string
	source string
	want   string
}

type blockPlace struct {
	name   string
	before string
	header string
	after  string
	indent int
}

type blockBody struct {
	lines    []string
	indented bool
}

func TestFormatWritesLiteralBlocksAsTheirAuthorDid(t *testing.T) {
	t.Parallel()

	assertExamples(t, []blockExample{
		{
			name:   "literal at the end",
			source: "a: |\n    one\n    two\n",
			want:   "---\na: |\n  one\n  two\n...\n",
		},
		{
			name:   "literal with no final line break",
			source: "a: |\n  one\n  two",
			want:   "---\na: |-\n  one\n  two\n...\n",
		},
		{
			name:   "kept blank lines",
			source: "a: |+\n  one\n\n\n",
			want:   "---\na: |+\n  one\n\n\n...\n",
		},
		{
			name:   "kept blank lines before another document",
			source: "---\na: >+\n  one\n\n---\nb: >\n  two\n\n",
			want:   "---\na: >+\n  one\n\n...\n---\nb: >\n  two\n...\n",
		},
		{
			name:   "first line blank",
			source: "a: |\n\n  one\n",
			want:   "---\na: |2\n\n  one\n...\n",
		},
		{
			name:   "first line blank under a comment",
			source: "a: |  # why\n\n  one\n",
			want:   "---\na: |2  # why\n\n  one\n...\n",
		},
		{
			name:   "written indentation in a sequence",
			source: "a:\n  - |2\n        one\n      two\n",
			want:   "---\na:\n  - |2\n        one\n      two\n...\n",
		},
		{
			name:   "literal that holds YAML",
			source: "a: |\n  b: >-\n    one\n    two\n",
			want:   "---\na: |\n  b: >-\n    one\n    two\n...\n",
		},
	})
}

func TestFormatWritesFoldedBlocksAsTheirAuthorDid(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("word ", 20) + "end"
	assertExamples(t, []blockExample{
		{
			name:   "folded before another key",
			source: "a: >\n  one\n  two\nb: z\n",
			want:   "---\na: >\n  one two\nb: z\n...\n",
		},
		{
			name:   "folded paragraphs",
			source: "a: >\n  one\n  two\n\n  three\n",
			want:   "---\na: >\n  one\n  two\n\n  three\n...\n",
		},
		{
			name:   "folded paragraphs past the width",
			source: "a: >\n  one\n\n  " + long + "\n",
			want:   "---\na: >\n  one\n\n  " + long + "\n...\n",
		},
		{
			name:   "folded with a tab in a sequence",
			source: "- >\n  one\n  \ttwo\n",
			want:   "---\n- >\n  one\n  \ttwo\n...\n",
		},
		{
			name:   "folded with an indented line",
			source: "a: >\n    one\n      two\n    three\n",
			want:   "---\na: >\n  one\n    two\n  three\n...\n",
		},
		{
			name:   "folded with an indented line past the width",
			source: "a: >-\n  one\n    " + long + "\n",
			want:   "---\na: >-\n  one\n    " + long + "\n...\n",
		},
	})
}

func TestFormatKeepsTheDataOfEveryBlock(t *testing.T) {
	t.Parallel()

	places := []blockPlace{
		{name: "last value", before: "---\na: ", indent: 2},
		{name: "commented header", before: "---\na: ", header: " # why", indent: 2},
		{name: "last element", before: "---\n- ", indent: 2},
		{name: "sequence in a mapping", before: "---\na:\n  - ", indent: 4},
		{name: "mapping in a sequence", before: "---\na:\n  - b: ", indent: 6},
		{name: "root", before: "--- ", indent: 2},
		{name: "before a key", before: "---\na: ", after: "b: z\n", indent: 2},
		{name: "before an element", before: "---\n- ", after: "- z\n", indent: 2},
		{name: "before a document", before: "---\na: ", after: "---\nb: z\n", indent: 2},
		{name: "before an end marker", before: "---\na: ", after: "...\n", indent: 2},
	}

	formatter := everyRulePipeline(t)
	for _, place := range places {
		t.Run(place.name, func(t *testing.T) {
			t.Parallel()

			for _, source := range blockDocuments(&place) {
				assertStableData(t, formatter, []byte(source))
			}
		})
	}
}

func assertExamples(t *testing.T, examples []blockExample) {
	t.Helper()

	formatter := everyRulePipeline(t)
	for _, example := range examples {
		result, formatErr := formatter.Format(t.Context(), []byte(example.source))
		if formatErr != nil {
			t.Errorf("Format() %s error = %v", example.name, formatErr)
		}
		if string(result) != example.want {
			t.Errorf("Format() %s = %q, want %q", example.name, result, example.want)
		}
	}
}

func assertStableData(t *testing.T, formatter *pipeline.Pipeline, source []byte) {
	t.Helper()

	once, onceErr := formatter.Format(t.Context(), source)
	if onceErr != nil {
		t.Errorf("Format(%q) error = %v", source, onceErr)

		return
	}
	if verifyErr := verification.NewSemantic().Verify(t.Context(), source, once); verifyErr != nil {
		t.Errorf("Format(%q) = %q, error %v", source, once, verifyErr)

		return
	}
	twice, twiceErr := formatter.Format(t.Context(), once)
	if twiceErr != nil || !bytes.Equal(once, twice) {
		t.Errorf("Format(%q) = %q, then %q, error %v", source, once, twice, twiceErr)
	}
}

func blockBodies() []blockBody {
	long := strings.Repeat("word ", 20) + "end"

	return []blockBody{
		{},
		{lines: []string{"one", "two"}},
		{lines: []string{"one", "two", "", "three", "four"}},
		{lines: []string{"one", "  two", "three"}},
		{lines: []string{"  one", "two", "", "three"}, indented: true},
		{lines: []string{"", "one", "two"}},
		{lines: []string{long, "two"}},
		{lines: []string{"one", "", long}},
		{lines: []string{"one", "\ttwo"}},
		{lines: []string{"one", "  " + long, "two"}},
		{lines: []string{"one" + strings.Repeat("  word", 20), "two"}},
		{lines: []string{"b: >-", "  one", "  two", "# c", "d: |+"}},
	}
}

func blockDocuments(place *blockPlace) []string {
	var documents []string
	for _, body := range blockBodies() {
		indentations := []string{"", "2"}
		if body.indented {
			indentations = []string{"2"}
		}
		for _, header := range blockHeaders(indentations) {
			text := place.before + header + place.header + "\n" + indentBody(
				body.lines,
				place.indent,
			)
			documents = append(documents, text+place.after, text+"\n\n"+place.after)
			if place.after == "" {
				documents = append(documents, strings.TrimSuffix(text, "\n"))
			}
		}
	}

	return documents
}

func blockHeaders(indentations []string) []string {
	headers := make([]string, 0, 6*len(indentations))
	for _, style := range []string{"|", ">"} {
		for _, indentation := range indentations {
			for _, chomping := range []string{"", "-", "+"} {
				headers = append(headers, style+indentation+chomping)
			}
		}
	}

	return headers
}

func everyRulePipeline(t *testing.T) *pipeline.Pipeline {
	t.Helper()

	configuration := compositionConfig()
	configuration.Rules.YAMLFmt.PadLineComments = 2
	configuration.Rules.Custom = config.CustomRulesConfig{
		DocumentEnd:   true,
		EmptyValues:   true,
		KeyOrdering:   true,
		QuotedStrings: true,
		ScalarLayout:  true,
	}
	formatter, buildErr := buildPipeline(configuration)
	if buildErr != nil {
		t.Fatalf("buildPipeline() error = %v", buildErr)
	}

	return formatter
}

func indentBody(lines []string, indent int) string {
	indented := make([]string, 0, len(lines)+1)
	for _, line := range lines {
		if line != "" {
			line = strings.Repeat(" ", indent) + line
		}
		indented = append(indented, line)
	}

	return strings.Join(append(indented, ""), "\n")
}
