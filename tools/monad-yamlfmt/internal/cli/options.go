// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package cli defines and parses the monad-yamlfmt command-line contract.
//
//nolint:maintidx // Parsing and contract validation remain explicit.
package cli

import (
	"errors"
	"flag"
	"fmt"
)

var (
	errMissingConfig = errors.New("CLI: --config is required")
	errMissingInputs = errors.New("CLI: at least one input path is required")
)

// Options contains validated command-line values.
type Options struct {
	ConfigPath string
	Inputs     []string
	Check      bool
}

type rawOptions struct {
	configPath string
	inputs     []string
	check      bool
}

// Parse strictly parses and validates command-line arguments.
func Parse(arguments []string) (Options, error) {
	raw, parseErr := parseArguments(arguments)
	if parseErr != nil {
		return Options{}, fmt.Errorf("parse CLI options: %w", parseErr)
	}

	options, validationErr := raw.validate()
	if validationErr != nil {
		return Options{}, fmt.Errorf("validate CLI options: %w", validationErr)
	}

	return options, nil
}

func parseArguments(arguments []string) (rawOptions, error) {
	flags := flag.NewFlagSet("monad-yamlfmt", flag.ContinueOnError)
	configPath := flags.String("config", "", "composite formatter configuration path")
	check := flags.Bool("check", false, "report files that need formatting without rewriting them")

	if parseErr := flags.Parse(arguments); parseErr != nil {
		return rawOptions{}, fmt.Errorf("parse flags: %w", parseErr)
	}

	return rawOptions{
		configPath: *configPath,
		inputs:     append([]string(nil), flags.Args()...),
		check:      *check,
	}, nil
}

func (raw rawOptions) validate() (Options, error) {
	validationErr := errors.Join(
		requireValue(raw.configPath != "", errMissingConfig),
		requireValue(len(raw.inputs) > 0, errMissingInputs),
	)
	if validationErr != nil {
		return Options{}, validationErr
	}

	return Options{ConfigPath: raw.configPath, Inputs: raw.inputs, Check: raw.check}, nil
}

func requireValue(valid bool, violation error) error {
	if !valid {
		return violation
	}

	return nil
}
