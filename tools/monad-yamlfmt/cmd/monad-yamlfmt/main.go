// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main provides the monad-yamlfmt command-line adapter.
//
//nolint:maintidx // Explicit command orchestration is kept linear and auditable.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/application"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/cli"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/composition"
	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/config"
)

const (
	exitFailure          = 2
	exitSuccess          = 0
	exitUnformatted      = 1
	initializationFormat = "initialize command: %w"
)

func main() {
	os.Exit(runMain())
}

func runMain() int {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	return run(ctx, os.Args[1:], os.Stdout, os.Stderr)
}

func run(
	ctx context.Context,
	arguments []string,
	stdout, stderr io.Writer,
) int {
	service, request, prepareErr := prepare(arguments)
	if errors.Is(prepareErr, flag.ErrHelp) {
		return exitSuccess
	}
	if prepareErr != nil {
		return reportFailure(stderr, prepareErr)
	}

	result, executeErr := service.Execute(ctx, request)
	if executeErr != nil {
		return reportFailure(stderr, executeErr)
	}
	if outputErr := writeResult(stdout, resultLabel(request), result); outputErr != nil {
		return reportFailure(stderr, outputErr)
	}
	if request.Check && len(result.ChangedPaths) > 0 {
		return exitUnformatted
	}

	return exitSuccess
}

func prepare(arguments []string) (*application.Service, application.Request, error) {
	options, parseErr := cli.Parse(arguments)
	if parseErr != nil {
		return nil, application.Request{}, fmt.Errorf(initializationFormat, parseErr)
	}

	configuration, loadErr := config.Load(options.ConfigPath)
	if loadErr != nil {
		return nil, application.Request{}, fmt.Errorf(initializationFormat, loadErr)
	}

	service, compositionErr := composition.Build(configuration)
	if compositionErr != nil {
		return nil, application.Request{}, fmt.Errorf(
			initializationFormat,
			compositionErr,
		)
	}

	return service, application.Request{Inputs: options.Inputs, Check: options.Check}, nil
}

func reportFailure(stderr io.Writer, cause error) int {
	if _, writeErr := fmt.Fprintln(stderr, cause); writeErr != nil {
		return exitFailure
	}

	return exitFailure
}

func resultLabel(request application.Request) string {
	if request.Check {
		return "not formatted"
	}

	return "formatted"
}

func writeResult(stdout io.Writer, label string, result application.Result) error {
	for _, path := range result.ChangedPaths {
		if _, writeErr := fmt.Fprintf(stdout, "%s: %s\n", label, path); writeErr != nil {
			return fmt.Errorf("write command output: %w", writeErr)
		}
	}

	return nil
}
