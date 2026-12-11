// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/application"
)

const commandConfiguration = `---
rules:
  array_indent: 2
  document_end: true
  eof_newline: true
  force_array_style: block
  force_quote_style: double
  include_document_start: true
  indent: 2
  line_ending: lf
  max_line_length: 80
  pad_line_comments: 1
  trim_trailing_whitespace: true
  type: basic
version: 2
...
`

var (
	errOutputFailure = errors.New("output failure")
	errReportFailure = errors.New("failure")
	errWriteFailure  = errors.New("write failure")
)

type errorWriter struct {
	err error
}

func (writer errorWriter) Write([]byte) (int, error) {
	return 0, writer.err
}

func TestRunFormatsInputAndReportsChangedPath(t *testing.T) {
	t.Parallel()

	configPath, inputPath := commandFixtures(t, "key:   value\n")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	status := run(
		context.Background(),
		[]string{"--config", configPath, inputPath},
		&stdout,
		&stderr,
	)
	if status != exitSuccess {
		t.Fatalf("run() status = %d, stderr = %q", status, stderr.String())
	}
	if stdout.String() != "formatted: "+inputPath+"\n" || stderr.Len() != 0 {
		t.Errorf("stdout = %q, stderr = %q", stdout.String(), stderr.String())
	}
	//nolint:gosec // inputPath is created inside the test-owned temporary directory.
	content, readErr := os.ReadFile(inputPath)
	if readErr != nil {
		t.Fatalf("ReadFile() error = %v", readErr)
	}
	if !strings.HasPrefix(string(content), "---\n") ||
		!strings.HasSuffix(string(content), "...\n") {
		t.Errorf("formatted content = %q", content)
	}
}

func TestRunProducesNoOutputForIdempotentInput(t *testing.T) {
	t.Parallel()

	configPath, inputPath := commandFixtures(t, "---\nkey: value\n...\n")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	status := run(
		context.Background(),
		[]string{"--config", configPath, inputPath},
		&stdout,
		&stderr,
	)
	if status != exitSuccess || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("status = %d, stdout = %q, stderr = %q", status, stdout.String(), stderr.String())
	}
}

func TestRunCheckReportsUnformattedInputWithoutRewriting(t *testing.T) {
	t.Parallel()

	const source = "key:   value\n"
	configPath, inputPath := commandFixtures(t, source)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	status := run(
		context.Background(),
		[]string{"--check", "--config", configPath, inputPath},
		&stdout,
		&stderr,
	)
	if status != exitUnformatted || stdout.String() != "not formatted: "+inputPath+"\n" ||
		stderr.Len() != 0 {
		t.Errorf("status = %d, stdout = %q, stderr = %q", status, stdout.String(), stderr.String())
	}
	//nolint:gosec // inputPath is created inside the test-owned temporary directory.
	content, readErr := os.ReadFile(inputPath)
	if readErr != nil {
		t.Fatalf("ReadFile() error = %v", readErr)
	}
	if string(content) != source {
		t.Errorf("check rewrote the input: %q", content)
	}
}

func TestRunCheckSucceedsForFormattedInput(t *testing.T) {
	t.Parallel()

	configPath, inputPath := commandFixtures(t, "---\nkey: value\n...\n")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	status := run(
		context.Background(),
		[]string{"--check", "--config", configPath, inputPath},
		&stdout,
		&stderr,
	)
	if status != exitSuccess || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("status = %d, stdout = %q, stderr = %q", status, stdout.String(), stderr.String())
	}
}

func TestRunRefusesDirectoryInput(t *testing.T) {
	t.Parallel()

	configPath, inputPath := commandFixtures(t, "key:   value\n")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	status := run(
		context.Background(),
		[]string{"--config", configPath, filepath.Dir(inputPath)},
		&stdout,
		&stderr,
	)
	if status != exitFailure || stdout.Len() != 0 ||
		!strings.Contains(stderr.String(), "path is a directory") {
		t.Errorf("status = %d, stdout = %q, stderr = %q", status, stdout.String(), stderr.String())
	}
}

func TestRunTreatsHelpAsSuccess(t *testing.T) {
	t.Parallel()

	status := run(context.Background(), []string{"--help"}, io.Discard, io.Discard)
	if status != exitSuccess {
		t.Errorf("run(--help) status = %d", status)
	}
}

func TestRunReportsInitializationAndExecutionFailures(t *testing.T) {
	t.Parallel()

	configPath, inputPath := commandFixtures(t, "value: [")
	testCases := []struct {
		name      string
		want      string
		arguments []string
	}{
		{name: "CLI", arguments: nil, want: "initialize command"},
		{
			name:      "configuration",
			arguments: []string{"--config", filepath.Join(t.TempDir(), "missing.yml"), inputPath},
			want:      "load configuration",
		},
		{
			name:      "execution",
			arguments: []string{"--config", configPath, inputPath},
			want:      "format collected files",
		},
	}
	for _, testCase := range testCases {
		var stderr bytes.Buffer
		status := run(context.Background(), testCase.arguments, io.Discard, &stderr)
		if status != exitFailure || !strings.Contains(stderr.String(), testCase.want) {
			t.Errorf("run() %s status = %d, stderr = %q", testCase.name, status, stderr.String())
		}
	}
}

func TestRunReportsCanceledExecution(t *testing.T) {
	t.Parallel()

	configPath, inputPath := commandFixtures(t, "key: value\n")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stderr bytes.Buffer
	status := run(ctx, []string{"--config", configPath, inputPath}, io.Discard, &stderr)
	if status != exitFailure || !strings.Contains(stderr.String(), context.Canceled.Error()) {
		t.Errorf("status = %d, stderr = %q", status, stderr.String())
	}
}

func TestRunReportsOutputFailure(t *testing.T) {
	t.Parallel()

	configPath, inputPath := commandFixtures(t, "key:   value\n")
	var stderr bytes.Buffer
	status := run(
		context.Background(),
		[]string{"--config", configPath, inputPath},
		errorWriter{err: errOutputFailure},
		&stderr,
	)
	if status != exitFailure || !strings.Contains(stderr.String(), errOutputFailure.Error()) {
		t.Errorf("status = %d, stderr = %q", status, stderr.String())
	}
}

func TestPrepareReturnsServiceAndDefensiveRequest(t *testing.T) {
	t.Parallel()

	configPath, inputPath := commandFixtures(t, "key: value\n")
	service, request, prepareErr := prepare([]string{"--config", configPath, inputPath})
	if prepareErr != nil || service == nil {
		t.Fatalf("prepare() service = %v, error = %v", service, prepareErr)
	}
	if len(request.Inputs) != 1 || request.Inputs[0] != inputPath {
		t.Errorf("request = %#v", request)
	}
}

func TestPrepareCarriesCheckMode(t *testing.T) {
	t.Parallel()

	configPath, inputPath := commandFixtures(t, "key: value\n")
	_, request, prepareErr := prepare([]string{"--check", "--config", configPath, inputPath})
	if prepareErr != nil || !request.Check {
		t.Errorf("prepare() request = %#v, error = %v", request, prepareErr)
	}
}

func TestResultLabelNamesTheMode(t *testing.T) {
	t.Parallel()

	if label := resultLabel(application.Request{}); label != "formatted" {
		t.Errorf("resultLabel(write) = %q", label)
	}
	if label := resultLabel(application.Request{Check: true}); label != "not formatted" {
		t.Errorf("resultLabel(check) = %q", label)
	}
}

func TestWriteResultWritesEveryChangedPath(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	result := application.Result{ChangedPaths: []string{"one.yml", "two.yml"}}
	if writeErr := writeResult(&output, "formatted", result); writeErr != nil {
		t.Fatalf("writeResult() error = %v", writeErr)
	}
	if output.String() != "formatted: one.yml\nformatted: two.yml\n" {
		t.Errorf("writeResult() output = %q", output.String())
	}

	writeErr := writeResult(errorWriter{err: errWriteFailure}, "formatted", result)
	if !errors.Is(writeErr, errWriteFailure) {
		t.Errorf("writeResult() error = %v", writeErr)
	}
}

func TestReportFailureReturnsFailureWhenWriterFails(t *testing.T) {
	t.Parallel()

	status := reportFailure(errorWriter{err: errReportFailure}, errReportFailure)
	if status != exitFailure {
		t.Errorf("reportFailure() status = %d", status)
	}
}

func commandFixtures(t *testing.T, source string) (configPath, inputPath string) {
	t.Helper()

	root := t.TempDir()
	configPath = filepath.Join(root, "config.yml")
	inputPath = filepath.Join(root, "input.yml")
	for path, content := range map[string]string{
		configPath: commandConfiguration,
		inputPath:  source,
	} {
		if writeErr := os.WriteFile(path, []byte(content), 0o600); writeErr != nil {
			t.Fatalf("WriteFile() error = %v", writeErr)
		}
	}

	return configPath, inputPath
}
