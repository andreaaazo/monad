// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package composition

import (
	"errors"
	"reflect"
	"testing"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/adapters/yamlfmtadapter"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/config"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/pipeline"
)

func TestBuildRejectsNilConfiguration(t *testing.T) {
	t.Parallel()

	_, buildErr := Build(nil)
	if !errors.Is(buildErr, errNilConfiguration) {
		t.Errorf("Build(nil) error = %v", buildErr)
	}
}

func TestBuildCreatesCompleteService(t *testing.T) {
	t.Parallel()

	service, buildErr := Build(compositionConfig())
	if buildErr != nil {
		t.Fatalf("Build() error = %v", buildErr)
	}
	if service == nil {
		t.Fatal("Build() service = nil")
	}
}

func TestBuildNodeFixersSelectsEveryConfiguredRuleInOrder(t *testing.T) {
	t.Parallel()

	configuration := compositionConfig()
	configuration.Rules.Custom = config.CustomRulesConfig{
		DocumentEnd:   true,
		EmptyValues:   true,
		KeyOrdering:   true,
		QuotedStrings: true,
		ScalarLayout:  true,
	}
	fixers := buildNodeFixers(configuration)
	want := []string{"empty-values", "quoted-strings", "scalar-layout-style", "key-ordering"}
	if len(fixers) != len(want) {
		t.Fatalf("buildNodeFixers() count = %d", len(fixers))
	}
	for index, name := range want {
		if fixers[index].Name() != name {
			t.Errorf("fixer[%d] = %q, want %q", index, fixers[index].Name(), name)
		}
	}

	configuration.Rules.Custom = config.CustomRulesConfig{}
	if got := buildNodeFixers(configuration); len(got) != 0 {
		t.Errorf("buildNodeFixers(disabled) = %#v", got)
	}
}

func TestBuildStagesReflectsEnabledPipelineStages(t *testing.T) {
	t.Parallel()

	configuration := compositionConfig()
	base, creationErr := yamlfmtadapter.New(&configuration.Rules.YAMLFmt)
	if creationErr != nil {
		t.Fatalf("yamlfmtadapter.New() error = %v", creationErr)
	}

	stages, stageErr := buildStages(configuration, base)
	if stageErr != nil {
		t.Fatalf("buildStages() error = %v", stageErr)
	}
	if len(stages) != 1 || stages[0].Name() != "document_end" {
		t.Errorf("buildStages(minimal) = %#v", stageNames(stages))
	}

	configuration.Rules.Custom.EmptyValues = true
	configuration.Rules.Custom.ScalarLayout = true
	stages, stageErr = buildStages(configuration, base)
	if stageErr != nil {
		t.Fatalf("buildStages(enabled) error = %v", stageErr)
	}
	want := []string{"structural-yaml", "scalar-layout", "document_end"}
	if got := stageNames(stages); !reflect.DeepEqual(got, want) {
		t.Errorf("buildStages(enabled) = %#v, want %#v", got, want)
	}
}

func compositionConfig() *config.Config {
	return &config.Config{
		Version: 2,
		Rules: config.RulesConfig{
			YAMLFmt: config.YAMLFmtRulesConfig{
				ArrayIndent:            2,
				EOFNewline:             true,
				ForceArrayStyle:        "block",
				ForceQuoteStyle:        "double",
				IncludeDocumentStart:   true,
				Indent:                 2,
				LineEnding:             "lf",
				MaxLineLength:          80,
				PadLineComments:        1,
				ScanFoldedAsLiteral:    true,
				TrimTrailingWhitespace: true,
				Type:                   "basic",
			},
			Custom: config.CustomRulesConfig{DocumentEnd: true},
		},
	}
}

func stageNames(stages []pipeline.Stage) []string {
	names := make([]string, len(stages))
	for index, stage := range stages {
		names[index] = stage.Name()
	}

	return names
}
