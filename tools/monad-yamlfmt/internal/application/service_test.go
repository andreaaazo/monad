// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package application

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

var (
	errTestBoundaryFailure = errors.New("boundary failure")
	errTestFileCause       = errors.New("cause")
	errTestWriteFailure    = errors.New("write failure")
)

type collectorStub struct {
	paths  []string
	err    error
	inputs []string
}

func (stub *collectorStub) Collect(_ context.Context, inputs []string) ([]string, error) {
	stub.inputs = append([]string(nil), inputs...)

	return append([]string(nil), stub.paths...), stub.err
}

type formatterStub struct {
	format func(context.Context, []byte) ([]byte, error)
}

func (stub formatterStub) Format(ctx context.Context, source []byte) ([]byte, error) {
	result, formatErr := stub.format(ctx, source)
	if formatErr != nil {
		return nil, fmt.Errorf("format fixture: %w", formatErr)
	}

	return result, nil
}

type storeStub struct {
	content  map[string][]byte
	readErr  map[string]error
	writeErr map[string]error
	writes   []pendingChange
}

func (stub *storeStub) Read(_ context.Context, path string) ([]byte, error) {
	if readErr := stub.readErr[path]; readErr != nil {
		return nil, readErr
	}

	return append([]byte(nil), stub.content[path]...), nil
}

func (stub *storeStub) WriteAtomic(_ context.Context, path string, content []byte) error {
	if writeErr := stub.writeErr[path]; writeErr != nil {
		return writeErr
	}
	stub.writes = append(
		stub.writes,
		pendingChange{path: path, content: append([]byte(nil), content...)},
	)

	return nil
}

type verifierStub struct {
	verify func(context.Context, []byte, []byte) error
}

func (stub verifierStub) Verify(ctx context.Context, before, after []byte) error {
	if verifyErr := stub.verify(ctx, before, after); verifyErr != nil {
		return fmt.Errorf("verify fixture: %w", verifyErr)
	}

	return nil
}

func TestNewServiceRejectsEveryMissingDependency(t *testing.T) {
	t.Parallel()

	dependencies := serviceDependencies{}
	validationErr := validateDependencies(dependencies)
	for _, target := range []error{errNilCollector, errNilFormatter, errNilStore, errNilVerifier} {
		if !errors.Is(validationErr, target) {
			t.Errorf("validateDependencies() error = %v, want %v", validationErr, target)
		}
	}

	_, serviceErr := NewService(nil, nil, nil, nil)
	if serviceErr == nil || !strings.Contains(serviceErr.Error(), "create formatting service") {
		t.Errorf("NewService() error = %v", serviceErr)
	}
}

func TestNewServiceAcceptsCompleteDependencies(t *testing.T) {
	t.Parallel()

	service, collector, store := newServiceFixture(t, nil, nil)
	if service == nil || collector == nil || store == nil {
		t.Fatal("NewService() returned an incomplete fixture")
	}
	if missingErr := requireDependency(service.collector, errNilCollector); missingErr != nil {
		t.Errorf("requireDependency() error = %v", missingErr)
	}
}

func TestExecutePersistsOnlyChangedPathsInCollectorOrder(t *testing.T) {
	t.Parallel()

	content := map[string][]byte{"a.yml": []byte("a"), "b.yml": []byte("b")}
	service, collector, store := newServiceFixture(t, []string{"b.yml", "a.yml"}, content)
	request := Request{Inputs: []string{"root"}}
	result, executeErr := service.Execute(context.Background(), request)
	if executeErr != nil {
		t.Fatalf("Execute() error = %v", executeErr)
	}
	if !reflect.DeepEqual(collector.inputs, request.Inputs) {
		t.Errorf("collector inputs = %#v", collector.inputs)
	}
	if !reflect.DeepEqual(result.ChangedPaths, []string{"b.yml", "a.yml"}) {
		t.Errorf("ChangedPaths = %#v", result.ChangedPaths)
	}
	if len(store.writes) != 2 || string(store.writes[0].content) != "b!" {
		t.Errorf("writes = %#v", store.writes)
	}
}

func TestExecuteSkipsUnchangedContent(t *testing.T) {
	t.Parallel()

	service, _, store := newServiceFixture(
		t,
		[]string{"same.yml"},
		map[string][]byte{"same.yml": []byte("same")},
	)
	service.formatter = formatterStub{
		format: func(_ context.Context, source []byte) ([]byte, error) {
			return append([]byte(nil), source...), nil
		},
	}

	result, executeErr := service.Execute(
		context.Background(),
		Request{Inputs: []string{"same.yml"}},
	)
	if executeErr != nil {
		t.Fatalf("Execute() error = %v", executeErr)
	}
	if len(result.ChangedPaths) != 0 || len(store.writes) != 0 {
		t.Errorf("result = %#v, writes = %#v", result, store.writes)
	}
}

func TestExecuteCheckReportsChangesWithoutWriting(t *testing.T) {
	t.Parallel()

	content := map[string][]byte{"a.yml": []byte("a"), "b.yml": []byte("b")}
	service, _, store := newServiceFixture(t, []string{"b.yml", "a.yml"}, content)
	result, executeErr := service.Execute(
		context.Background(),
		Request{Inputs: []string{"root"}, Check: true},
	)
	if executeErr != nil {
		t.Fatalf("Execute() error = %v", executeErr)
	}
	if !reflect.DeepEqual(result.ChangedPaths, []string{"b.yml", "a.yml"}) {
		t.Errorf("ChangedPaths = %#v", result.ChangedPaths)
	}
	if len(store.writes) != 0 {
		t.Errorf("check wrote files: %#v", store.writes)
	}
}

func TestExecuteRejectsEmptyRequest(t *testing.T) {
	t.Parallel()

	service, collector, store := newServiceFixture(t, nil, nil)
	_, executeErr := service.Execute(context.Background(), Request{})
	if !errors.Is(executeErr, errNoInputs) {
		t.Errorf("Execute() error = %v", executeErr)
	}
	if len(collector.inputs) != 0 || len(store.writes) != 0 {
		t.Errorf(
			"empty request crossed boundaries: inputs = %#v, writes = %#v",
			collector.inputs,
			store.writes,
		)
	}
}

func TestExecutePropagatesBoundaryFailures(t *testing.T) {
	t.Parallel()

	testBoundaryFailures(t)
	testCollectionCancellation(t)
}

func TestPersistChangesStopsAtFirstFailure(t *testing.T) {
	t.Parallel()

	service, _, store := newServiceFixture(t, nil, nil)
	store.writeErr["second.yml"] = errTestWriteFailure
	changes := []pendingChange{
		{path: "first.yml", content: []byte("one")},
		{path: "second.yml", content: []byte("two")},
		{path: "third.yml", content: []byte("three")},
	}
	paths, persistErr := service.persistChanges(context.Background(), changes)
	if !errors.Is(persistErr, errTestWriteFailure) || paths != nil {
		t.Errorf("persistChanges() paths = %#v, error = %v", paths, persistErr)
	}
	if len(store.writes) != 1 || store.writes[0].path != "first.yml" {
		t.Errorf("writes = %#v", store.writes)
	}
}

func TestFileErrorRetainsCauseAndContext(t *testing.T) {
	t.Parallel()

	wrapped := fileError("path.yml", "read", errTestFileCause)
	if !errors.Is(wrapped, errTestFileCause) ||
		!strings.Contains(wrapped.Error(), "path.yml: read") {
		t.Errorf("fileError() = %v", wrapped)
	}
}

func newServiceFixture(
	t *testing.T,
	paths []string,
	content map[string][]byte,
) (*Service, *collectorStub, *storeStub) {
	t.Helper()

	collector := &collectorStub{paths: paths}
	store := &storeStub{
		content:  content,
		readErr:  make(map[string]error),
		writeErr: make(map[string]error),
	}
	formatter := formatterStub{format: func(_ context.Context, source []byte) ([]byte, error) {
		return append(source, '!'), nil
	}}
	verifier := verifierStub{verify: func(context.Context, []byte, []byte) error { return nil }}
	service, serviceErr := NewService(collector, formatter, store, verifier)
	if serviceErr != nil {
		t.Fatalf("NewService() error = %v", serviceErr)
	}

	return service, collector, store
}

type boundaryFailureCase struct {
	configure func(*Service, *collectorStub, *storeStub, error)
	want      string
	name      string
}

func boundaryFailureCases() []boundaryFailureCase {
	return []boundaryFailureCase{
		{
			name: "collector",
			want: "collect files",
			configure: func(_ *Service, collector *collectorStub, _ *storeStub, failure error) {
				collector.err = failure
			},
		},
		{
			name: "read",
			want: "read formatting input",
			configure: func(_ *Service, _ *collectorStub, store *storeStub, failure error) {
				store.readErr["file.yml"] = failure
			},
		},
		{
			name: "formatter",
			want: "transform formatting input",
			configure: func(service *Service, _ *collectorStub, _ *storeStub, failure error) {
				service.formatter = formatterStub{
					format: func(context.Context, []byte) ([]byte, error) { return nil, failure },
				}
			},
		},
		{
			name: "verifier",
			want: "verify formatting result",
			configure: func(service *Service, _ *collectorStub, _ *storeStub, failure error) {
				service.verifier = verifierStub{
					verify: func(context.Context, []byte, []byte) error { return failure },
				}
			},
		},
		{
			name: "store",
			want: "persist formatted files",
			configure: func(_ *Service, _ *collectorStub, store *storeStub, failure error) {
				store.writeErr["file.yml"] = failure
			},
		},
	}
}

func testBoundaryFailures(t *testing.T) {
	t.Helper()

	for _, testCase := range boundaryFailureCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			service, collector, store := newServiceFixture(
				t,
				[]string{"file.yml"},
				map[string][]byte{"file.yml": []byte("value")},
			)
			testCase.configure(service, collector, store, errTestBoundaryFailure)
			_, executeErr := service.Execute(
				context.Background(),
				Request{Inputs: []string{"file.yml"}},
			)
			if !errors.Is(executeErr, errTestBoundaryFailure) ||
				!strings.Contains(executeErr.Error(), testCase.want) {
				t.Errorf("Execute() error = %v, want %q", executeErr, testCase.want)
			}
		})
	}
}

func testCollectionCancellation(t *testing.T) {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	service, collector, store := newServiceFixture(
		t,
		[]string{"file.yml"},
		map[string][]byte{"file.yml": []byte("value")},
	)
	_, executeErr := service.Execute(ctx, Request{Inputs: []string{"file.yml"}})
	if !errors.Is(executeErr, context.Canceled) {
		t.Errorf("Execute() error = %v", executeErr)
	}
	if !reflect.DeepEqual(collector.inputs, []string{"file.yml"}) || len(store.writes) != 0 {
		t.Errorf(
			"cancellation boundaries mismatch: inputs = %#v, writes = %#v",
			collector.inputs,
			store.writes,
		)
	}
}
