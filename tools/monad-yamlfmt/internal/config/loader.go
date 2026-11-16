// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Strict decode stages remain explicit and independently wrapped.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/google/yamlfmt/pkg/yaml"
)

const (
	decodeErrorFormat = "decode configuration: %w"
	loadErrorFormat   = "load configuration %q: %w"
)

var errMultipleDocuments = errors.New(
	"configuration: multiple YAML documents are not allowed",
)

// Load reads, strictly decodes, and validates one configuration document.
func Load(path string) (*Config, error) {
	content, readErr := readConfiguration(path)
	if readErr != nil {
		return nil, fmt.Errorf(loadErrorFormat, path, readErr)
	}

	configuration, decodeErr := decodeConfiguration(content)
	if decodeErr != nil {
		return nil, fmt.Errorf(loadErrorFormat, path, decodeErr)
	}

	if validationErr := configuration.Validate(); validationErr != nil {
		return nil, fmt.Errorf(loadErrorFormat, path, validationErr)
	}

	return configuration, nil
}

func decodeConfiguration(content []byte) (*Config, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)

	configuration, decodeErr := decodePrimaryDocument(decoder)
	if decodeErr != nil {
		return nil, fmt.Errorf(decodeErrorFormat, decodeErr)
	}
	if documentErr := rejectAdditionalDocument(decoder); documentErr != nil {
		return nil, fmt.Errorf(decodeErrorFormat, documentErr)
	}

	return configuration, nil
}

func decodePrimaryDocument(decoder *yaml.Decoder) (*Config, error) {
	configuration := new(Config)
	if decodeErr := decoder.Decode(configuration); decodeErr != nil {
		return nil, fmt.Errorf("decode primary document: %w", decodeErr)
	}

	return configuration, nil
}

func readConfiguration(path string) ([]byte, error) {
	//nolint:gosec // The command-line contract intentionally accepts an explicit local path.
	content, readErr := os.ReadFile(path)
	if readErr != nil {
		return nil, fmt.Errorf("read configuration: %w", readErr)
	}

	return content, nil
}

func rejectAdditionalDocument(decoder *yaml.Decoder) error {
	var additionalDocument any
	decodeErr := decoder.Decode(&additionalDocument)

	if decodeErr == nil {
		return errMultipleDocuments
	}
	if !errors.Is(decodeErr, io.EOF) {
		return fmt.Errorf("inspect trailing document: %w", decodeErr)
	}

	return nil
}
