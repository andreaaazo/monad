// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; work names the step that failed.
package installation

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"reflect"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/interview"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	flakeFile    = "flake.nix"
	hostFile     = "host.nix"
	hostsFolder  = "hosts"
	keyFile      = "key.pub"
	peopleFolder = "people"
	personFile   = "person.nix"
	encrypted    = ".sops.json"
	publicFile   = 0o644
	publicFolder = 0o755
	redactFile   = "contracts/host/redact.nix"
	reportFile   = "facter.json"
	userSetting  = "user"

	workstationRole = "workstation"
)

//go:embed nix/plan.nix
var planExpression string

//go:embed nix/write.nix
var writeExpression string

var errOtherText = errors.New("an answer has signs that Nix does not keep as they are, so the " +
	"file stays as it was: run this again, and give another one for")

type plan struct {
	Enter       map[string]string `json:"enter"`
	Format      string            `json:"format"`
	Identity    string            `json:"identity"`
	Key         string            `json:"key"`
	KeyMap      string            `json:"keyMap"`
	Keys        *string           `json:"keys"`
	Locked      *locked           `json:"locked"`
	Server      *server           `json:"server"`
	Log         string            `json:"log"`
	MainDisk    string            `json:"mainDisk"`
	Name        string            `json:"name"`
	Network     string            `json:"network"`
	Password    string            `json:"password"`
	Persistence string            `json:"persistence"`
	Readable    string            `json:"readable"`
	Recovery    string            `json:"recovery"`
	Repository  string            `json:"repository"`
	System      string            `json:"system"`
	Disks       []string          `json:"disks"`
	Mounts      []Mount           `json:"mounts"`
	Signers     []string          `json:"signers"`
	Starts      []string          `json:"starts"`
	Reserved    uint64            `json:"reserved"`
	Group       int               `json:"group"`
	User        int               `json:"user"`
	Menu        bool              `json:"menu"`
}

// locked says how the disk of a cloud server is told from others, and the name of what it opens.
type locked struct {
	Name   string `json:"name"`
	Start  string `json:"start"`
	System string `json:"system"`
}

func (todo *job) checkHost(ctx context.Context) error {
	name := path.Join(hostsFolder, todo.host, hostFile)
	host, _, readErr := todo.readFile(ctx, name)
	if errors.Is(readErr, fs.ErrNotExist) {
		return nil
	}
	if readErr != nil {
		return readErr
	}

	if isInvented(host) {
		return fmt.Errorf(
			"%w: %s says placeholder. Write there what is true of this machine,"+
				" then remove that line", errPlaceholder, name,
		)
	}

	role, isGroup := host["role"].(map[string]any)
	if _, named := role[cloudRole]; isGroup && named && !todo.image.Schema.Installs(cloudRole) {
		return fmt.Errorf(
			"%w: %s has the role cloud. Do it from your PC, by the steps on the cloud of"+
				" /etc/installer.md", errElsewhere, name,
		)
	}

	return todo.checkPerson(ctx, name, textOf(host, userSetting))
}

func (todo *job) checkPerson(ctx context.Context, host, user string) error {
	name := path.Join(peopleFolder, user, personFile)
	person, _, readErr := todo.readFile(ctx, name)
	if errors.Is(readErr, fs.ErrNotExist) {
		return nil
	}
	if readErr != nil {
		return readErr
	}
	if isInvented(person) {
		return fmt.Errorf(
			"%w: %s says placeholder, and %s names %s as its user. Write yourself there,"+
				" or remove that line to be asked", errPlaceholder, name, host, user,
		)
	}

	return nil
}

func (todo *job) complete(
	ctx context.Context,
	name string,
	asked *schema.Field,
) (map[string]any, error) {
	current, written, readErr := todo.readAnswers(ctx, name)
	if readErr != nil {
		return nil, readErr
	}
	if current == nil && todo.role != "" {
		current = map[string]any{"role": map[string]any{todo.role: make(map[string]any)}}
	}

	people, listErr := todo.listFolders(peopleFolder)
	if listErr != nil {
		return nil, listErr
	}

	asking := interview.New(
		todo.person, todo.facts, todo.image.Release, todo.image.Folders,
		interview.Others{
			Chosen: todo.image.Choices,
			People: people,
			Real: func(ctx context.Context) ([]interview.Person, error) {
				return todo.realPeople(ctx, people)
			},
		},
	)
	complete, askErr := asking.Complete(ctx, asked, current)
	if askErr != nil {
		return nil, askErr
	}
	if reflect.DeepEqual(current, complete) {
		return complete, todo.person.Say(name + " is complete.")
	}

	answers, encodeErr := todo.encodeAnswers(ctx, complete)
	if encodeErr != nil {
		return nil, encodeErr
	}

	if folderErr := todo.repository.MkdirAll(path.Dir(name), publicFolder); folderErr != nil {
		return nil, folderErr
	}
	content := []byte(header(written) + answers)
	if writeErr := todo.save(name, content); writeErr != nil {
		return nil, writeErr
	}

	return complete, todo.person.Say("\nWrote " + name + ":\n\n" + answers)
}

func (todo *job) completeHost(ctx context.Context) error {
	host, completeErr := todo.complete(
		ctx, path.Join(hostsFolder, todo.host, hostFile), todo.image.Schema,
	)
	if role := schema.Role(host); role == workstationRole || role == cloudRole {
		todo.user = textOf(host, userSetting)
	}

	return completeErr
}

func (todo *job) completePerson(ctx context.Context) error {
	if todo.user == "" {
		return nil
	}

	_, completeErr := todo.complete(
		ctx, path.Join(peopleFolder, todo.user, personFile), todo.image.Person,
	)

	return completeErr
}

func (todo *job) evaluate(ctx context.Context) error {
	if sayErr := todo.person.Say("Checking " + todo.host + "."); sayErr != nil {
		return sayErr
	}

	monad := []string{"--no-update-lock-file"}
	if todo.image.Code != "" {
		monad = []string{"--override-input", "monad", todo.image.Code}
	}
	printed, evaluateErr := todo.programs.Read(ctx, "", nixProgram, slices.Concat(
		[]string{"eval", jsonFlag}, monad,
		[]string{
			"path:" + todo.paths.Working + "#nixosConfigurations." + todo.host + ".config",
			"--apply", planExpression,
		},
	)...)
	if evaluateErr != nil {
		return evaluateErr
	}

	todo.plan = &plan{}
	if decodeErr := json.Unmarshal(printed, todo.plan); decodeErr != nil {
		return fmt.Errorf("read the evaluation: %w", decodeErr)
	}

	return nil
}

func (todo *job) encodeAnswers(ctx context.Context, answers map[string]any) (string, error) {
	encoded, encodeErr := json.Marshal(answers)
	if encodeErr != nil {
		return "", fmt.Errorf("encode the answers: %w", encodeErr)
	}

	write := expression(
		writeExpression,
		textFlag, "host", string(encoded),
		textFlag, "nixpkgs", todo.image.Nixpkgs,
	)
	printed, printErr := todo.programs.Read(ctx, "", nixInstantiate, append(write, "--raw")...)
	if printErr != nil {
		return "", fmt.Errorf("write the answers as Nix: %w", printErr)
	}

	return string(printed), todo.readBack(ctx, string(printed), encoded)
}

// readBack stops on a text that Nix would not read as the answers it was made of: it would take the
// place of a file that a person may have written. It compares what they say, since Nix puts the
// names
// of a set in an order of its own.
func (todo *job) readBack(ctx context.Context, text string, answers []byte) error {
	var given, read map[string]any
	if decodeErr := json.Unmarshal(answers, &given); decodeErr != nil {
		return fmt.Errorf("decode the answers: %w", decodeErr)
	}
	if readErr := todo.readNix(ctx, &read, "", expression(text)); readErr != nil {
		return fmt.Errorf("read the answers back: %w", readErr)
	}
	if place := unlike("", given, read); place != "" {
		return fmt.Errorf(aboutFormat, errOtherText, strings.TrimPrefix(place, "."))
	}

	return nil
}

// unlike names the first answer that one of the two does not say as the other, or nothing.
func unlike(place string, given, read any) string {
	ours, areOurs := given.(map[string]any)
	theirs, areTheirs := read.(map[string]any)
	if !areOurs || !areTheirs {
		if reflect.DeepEqual(given, read) {
			return ""
		}

		return place
	}

	names := slices.Collect(maps.Keys(ours))
	names = slices.AppendSeq(names, maps.Keys(theirs))
	slices.Sort(names)
	for _, name := range names {
		mine, isOurs := ours[name]
		other, isTheirs := theirs[name]
		if isOurs != isTheirs {
			return place + "." + name
		}
		if found := unlike(place+"."+name, mine, other); found != "" {
			return found
		}
	}

	return ""
}

func (todo *job) listFolders(parent string) ([]string, error) {
	entries, listErr := fs.ReadDir(todo.repository.FS(), parent)
	if listErr != nil && !errors.Is(listErr, fs.ErrNotExist) {
		return nil, listErr
	}

	folders := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			folders = append(folders, entry.Name())
		}
	}

	return folders, nil
}

func (todo *job) readAnswers(
	ctx context.Context,
	name string,
) (current map[string]any, written string, err error) {
	current, written, err = todo.readFile(ctx, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "", todo.person.Say("\n" + name + " is new.")
	}

	return current, written, err
}

func (todo *job) readFile(
	ctx context.Context,
	name string,
) (current map[string]any, written string, err error) {
	content, readErr := todo.repository.ReadFile(name)
	if readErr != nil {
		return nil, "", readErr
	}

	written = string(content)
	if decodeErr := todo.readNix(ctx, &current, "", expression(written)); decodeErr != nil {
		return nil, "", fmt.Errorf(readFormat, name, decodeErr)
	}

	return current, written, nil
}

func (todo *job) readMachine(ctx context.Context) error {
	facts, readErr := machine.Read(ctx, todo.programs, todo.paths.System, todo.image.Volume)
	if readErr != nil {
		return readErr
	}
	todo.facts = facts

	return nil
}

func (todo *job) writeReport(ctx context.Context) error {
	full, fullErr := todo.programs.Read(ctx, "", "nixos-facter")
	if fullErr != nil {
		return fmt.Errorf("read the hardware: %w", fullErr)
	}

	var filtered struct {
		Public  json.RawMessage `json:"public"`
		Unknown []string        `json:"unknown"`
	}
	filter := expression(todo.image.Redact, "--arg-from-stdin", "report")
	filterErr := todo.readNix(ctx, &filtered, string(full), filter)
	if filterErr != nil {
		return fmt.Errorf("filter: %w", filterErr)
	}

	var indented bytes.Buffer
	if indentErr := json.Indent(&indented, filtered.Public, "", "  "); indentErr != nil {
		return fmt.Errorf("indent: %w", indentErr)
	}

	if saveErr := todo.saveReport(append(indented.Bytes(), '\n')); saveErr != nil {
		return saveErr
	}
	if len(filtered.Unknown) == 0 {
		return nil
	}

	return todo.person.Say(
		"Left out of facter.json, because monadOS does not know whether they name the machine: " +
			strings.Join(filtered.Unknown, ", ") + ". Judge each in " + redactFile +
			" of its code.",
	)
}

func (todo *job) realPeople(
	ctx context.Context, names []string,
) ([]interview.Person, error) {
	people := make([]interview.Person, 0, len(names))
	for _, name := range names {
		file, _, readErr := todo.readFile(ctx, path.Join(peopleFolder, name, personFile))
		if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
			return nil, readErr
		}
		if isInvented(file) {
			continue
		}

		people = append(people, interview.Person{Name: name, Keys: keysOf(file)})
	}

	return people, nil
}

func (todo *job) saveReport(report []byte) error {
	folder := path.Join(hostsFolder, todo.host)
	if folderErr := todo.repository.MkdirAll(folder, publicFolder); folderErr != nil {
		return folderErr
	}

	name := path.Join(folder, reportFile)
	before, readErr := todo.repository.ReadFile(name)
	if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
		return readErr
	}

	if writeErr := todo.save(name, report); writeErr != nil {
		return writeErr
	}

	if readErr != nil {
		return todo.person.Say("Wrote " + name + ".")
	}

	changed, changesErr := changes(before, report)
	if changesErr != nil {
		return fmt.Errorf("compare with the old report: %w", changesErr)
	}
	if len(changed) == 0 {
		return todo.person.Say(
			"Wrote " + name + ": the same hardware as before, by its names and ids.",
		)
	}

	return todo.person.Say(
		"Wrote " + name + ". The hardware changed:\n  " + strings.Join(changed, "\n  "),
	)
}

func isInvented(file map[string]any) bool {
	mark, marked := file["placeholder"]
	invented, isBool := mark.(bool)

	return marked && (invented || !isBool)
}

func keysOf(person map[string]any) map[string]string {
	keys := make(map[string]string)
	if written, isTable := person["sshKeys"].(map[string]any); isTable {
		for name, key := range written {
			keys[name] = fmt.Sprint(key)
		}
	}

	return keys
}

func textOf(host map[string]any, name string) string {
	if text, isText := host[name].(string); isText {
		return text
	}

	return ""
}
