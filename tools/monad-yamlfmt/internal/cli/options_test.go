// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and local fixtures are the executable specification; production metrics do not improve them.
package cli

import (
	"errors"
	"flag"
	"reflect"
	"testing"
)

var errTestViolation = errors.New("violation")

func TestParseAcceptsExplicitConfigurationAndInputs(t *testing.T) {
	t.Parallel()

	arguments := []string{"--config", "policy.yml", "one.yml", "two.yaml"}
	options, parseErr := Parse(arguments)
	if parseErr != nil {
		t.Fatalf("Parse() error = %v", parseErr)
	}

	if options.ConfigPath != "policy.yml" {
		t.Errorf("ConfigPath = %q, want %q", options.ConfigPath, "policy.yml")
	}
	if !reflect.DeepEqual(options.Inputs, []string{"one.yml", "two.yaml"}) {
		t.Errorf("Inputs = %#v", options.Inputs)
	}
	if options.Check {
		t.Error("Check = true, want false without --check")
	}
}

func TestParseAcceptsCheckMode(t *testing.T) {
	t.Parallel()

	options, parseErr := Parse([]string{"--check", "--config", "policy.yml", "one.yml"})
	if parseErr != nil {
		t.Fatalf("Parse() error = %v", parseErr)
	}
	if !options.Check {
		t.Error("Check = false, want true with --check")
	}
	if !reflect.DeepEqual(options.Inputs, []string{"one.yml"}) {
		t.Errorf("Inputs = %#v", options.Inputs)
	}
}

func TestParseHonorsFlagTerminator(t *testing.T) {
	t.Parallel()

	options, parseErr := Parse([]string{"--config=config.yml", "--", "-file.yml"})
	if parseErr != nil {
		t.Fatalf("Parse() error = %v", parseErr)
	}
	if !reflect.DeepEqual(options.Inputs, []string{"-file.yml"}) {
		t.Errorf("Inputs = %#v", options.Inputs)
	}
}

func TestParseRejectsInvalidContracts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		target    error
		arguments []string
	}{
		{name: "missing configuration", arguments: []string{"file.yml"}, target: errMissingConfig},
		{name: "missing inputs", arguments: []string{"--config", "config.yml"}, target: errMissingInputs},
		{name: "unknown option", arguments: []string{"--unknown"}, target: flag.ErrHelp},
		{name: "help", arguments: []string{"--help"}, target: flag.ErrHelp},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, parseErr := Parse(testCase.arguments)
			if parseErr == nil {
				t.Fatal("Parse() error = nil")
			}
			if testCase.name != "unknown option" && !errors.Is(parseErr, testCase.target) {
				t.Errorf("Parse() error = %v, want target %v", parseErr, testCase.target)
			}
		})
	}
}

func TestRawOptionsValidationReportsEveryMissingValue(t *testing.T) {
	t.Parallel()

	_, validationErr := (rawOptions{}).validate()
	if !errors.Is(validationErr, errMissingConfig) {
		t.Errorf("validate() error = %v, want missing config", validationErr)
	}
	if !errors.Is(validationErr, errMissingInputs) {
		t.Errorf("validate() error = %v, want missing inputs", validationErr)
	}
}

func TestRequireValue(t *testing.T) {
	t.Parallel()

	if validationErr := requireValue(true, errTestViolation); validationErr != nil {
		t.Errorf("requireValue(true) error = %v", validationErr)
	}
	if validationErr := requireValue(false, errTestViolation); !errors.Is(validationErr, errTestViolation) {
		t.Errorf("requireValue(false) error = %v", validationErr)
	}
}
