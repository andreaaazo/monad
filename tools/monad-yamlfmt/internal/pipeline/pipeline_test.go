// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package pipeline

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

var errTestPipelineFailure = errors.New("failure")

type formatterFunc func(context.Context, []byte) ([]byte, error)

func (function formatterFunc) Format(ctx context.Context, source []byte) ([]byte, error) {
	result, formatErr := function(ctx, source)
	if formatErr != nil {
		return nil, fmt.Errorf("format fixture: %w", formatErr)
	}

	return result, nil
}

type stageStub struct {
	apply func(context.Context, []byte) ([]byte, error)
	name  string
}

func (stub stageStub) Apply(ctx context.Context, source []byte) ([]byte, error) {
	result, applyErr := stub.apply(ctx, source)
	if applyErr != nil {
		return nil, fmt.Errorf("apply stage fixture: %w", applyErr)
	}

	return result, nil
}

func (stub stageStub) Name() string {
	return stub.name
}

func TestNewRejectsInvalidContracts(t *testing.T) {
	t.Parallel()

	_, nilFormatterErr := New(nil)
	if !errors.Is(nilFormatterErr, errNilFormatter) {
		t.Errorf("New(nil) error = %v", nilFormatterErr)
	}

	testCases := []struct {
		stage  Stage
		target error
		name   string
	}{
		{name: "nil stage", stage: nil, target: errNilStage},
		{name: "empty name", stage: passthroughStage(""), target: errEmptyStageName},
	}
	for _, testCase := range testCases {
		_, creationErr := New(formatterFunc(passthroughFormatter), testCase.stage)
		if !errors.Is(creationErr, testCase.target) {
			t.Errorf("New() %s error = %v", testCase.name, creationErr)
		}
	}

	duplicate := passthroughStage("same")
	_, duplicateErr := New(formatterFunc(passthroughFormatter), duplicate, duplicate)
	if !errors.Is(duplicateErr, errDuplicateStage) {
		t.Errorf("New() duplicate error = %v", duplicateErr)
	}
}

func TestNewDefensivelyCopiesStages(t *testing.T) {
	t.Parallel()

	stages := []Stage{passthroughStage("original")}
	created, creationErr := New(formatterFunc(passthroughFormatter), stages...)
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	stages[0] = passthroughStage("replacement")
	if created.stages[0].Name() != "original" {
		t.Errorf("pipeline stage = %q", created.stages[0].Name())
	}
}

func TestFormatRunsOrderedStagesWithoutMutatingInput(t *testing.T) {
	t.Parallel()

	operations := make([]string, 0, 3)
	base := formatterFunc(func(_ context.Context, source []byte) ([]byte, error) {
		operations = append(operations, "base")
		source[0] = 'B'

		return append(source, '0'), nil
	})
	stage := func(name string, suffix byte) stageStub {
		return stageStub{name: name, apply: func(_ context.Context, source []byte) ([]byte, error) {
			operations = append(operations, name)

			return append(source, suffix), nil
		}}
	}
	created, creationErr := New(base, stage("first", '1'), stage("second", '2'))
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	source := []byte("a")
	result, formatErr := created.Format(context.Background(), source)
	if formatErr != nil {
		t.Fatalf("Format() error = %v", formatErr)
	}
	if string(result) != "B012" || string(source) != "a" {
		t.Errorf("result = %q, source = %q", result, source)
	}
	if !reflect.DeepEqual(operations, []string{"base", "first", "second"}) {
		t.Errorf("operations = %#v", operations)
	}
}

func TestFormatPropagatesFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		want      string
		formatter Formatter
		target    error
		stages    []Stage
	}{
		{
			name:      "base error",
			formatter: formatterFunc(failingFormatter),
			target:    errTestPipelineFailure,
			want:      "base formatter",
		},
		{
			name:      "base nil",
			formatter: formatterFunc(nilFormatter),
			target:    errNilOutput,
			want:      errNilOutput.Error(),
		},
		{
			name:      "stage error",
			formatter: formatterFunc(passthroughFormatter),
			stages:    []Stage{stageStub{name: "broken", apply: failingFormatter}},
			target:    errTestPipelineFailure,
			want:      "pipeline: broken",
		},
		{
			name:      "stage nil",
			formatter: formatterFunc(passthroughFormatter),
			stages:    []Stage{stageStub{name: "nil-output", apply: nilFormatter}},
			target:    errNilOutput,
			want:      "stage nil-output",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			created, creationErr := New(testCase.formatter, testCase.stages...)
			if creationErr != nil {
				t.Fatalf("New() error = %v", creationErr)
			}
			_, formatErr := created.Format(context.Background(), []byte("source"))
			if !errors.Is(formatErr, testCase.target) ||
				!strings.Contains(formatErr.Error(), testCase.want) {
				t.Errorf("Format() error = %v, want %q", formatErr, testCase.want)
			}
		})
	}
}

func TestFormatRejectsCanceledContextBeforeDelegation(t *testing.T) {
	t.Parallel()

	called := false
	created, creationErr := New(
		formatterFunc(func(_ context.Context, source []byte) ([]byte, error) {
			called = true

			return source, nil
		}),
	)
	if creationErr != nil {
		t.Fatalf("New() error = %v", creationErr)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, formatErr := created.Format(ctx, []byte("source"))
	if !errors.Is(formatErr, context.Canceled) || called {
		t.Errorf("Format() error = %v, called = %t", formatErr, called)
	}
}

func failingFormatter(context.Context, []byte) ([]byte, error) {
	return nil, errTestPipelineFailure
}

func nilFormatter(context.Context, []byte) ([]byte, error) {
	return nil, nil
}

func passthroughFormatter(_ context.Context, source []byte) ([]byte, error) {
	return append([]byte(nil), source...), nil
}

func passthroughStage(name string) stageStub {
	return stageStub{
		name: name,
		apply: func(_ context.Context, source []byte) ([]byte, error) {
			return append([]byte(nil), source...), nil
		},
	}
}
