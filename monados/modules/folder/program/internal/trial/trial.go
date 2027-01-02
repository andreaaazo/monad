// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package trial gives the tests a device: a folder, and an agent that holds its key.
//
//nolint:gosec,maintidx // The tests give the names.
package trial

import (
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
)

const (
	add     = "ssh-add"
	keygen  = "ssh-keygen"
	past    = "history"
	folders = 0o700
	files   = 0o600
)

// Device is one of an owner.
type Device struct {
	tb     testing.TB
	secret string
	Agent  string `json:"agent"`
	Folder string `json:"folder"`
	Key    string `json:"key"`
	State  string `json:"state"`
}

// New is a device with an empty folder and a key of its own.
func New(tb testing.TB) *Device {
	tb.Helper()

	root, err := os.MkdirTemp("", "monad") //nolint:usetesting // A socket needs a short name.
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() {
		if removeErr := os.RemoveAll(root); removeErr != nil {
			tb.Error(removeErr)
		}
	})

	device := &Device{
		Agent: filepath.Join(root, "agent"), Folder: filepath.Join(root, "folder"),
		State: filepath.Join(root, "state"), tb: tb,
	}
	for _, folder := range []string{device.Folder, device.State} {
		if err = os.Mkdir(folder, folders); err != nil {
			tb.Fatal(err)
		}
	}
	device.secret = filepath.Join(root, "key")
	device.hold()

	return device
}

// Ages has the device share all that it did so far in the first second of 1970.
func (device *Device) Ages() {
	device.tb.Helper()

	log := filepath.Join(device.State, past, "logs", history.Shared)
	content, err := os.ReadFile(log)
	if err != nil {
		device.tb.Fatal(err)
	}
	then := regexp.MustCompile(`> \d+ `).ReplaceAllString(string(content), "> 1 ")
	Fill(device.tb, filepath.Dir(log), map[string]string{filepath.Base(log): then})
}

// Delete takes a file or a folder away.
func (device *Device) Delete(place string) {
	device.tb.Helper()

	if err := os.RemoveAll(filepath.Join(device.Folder, place)); err != nil {
		device.tb.Fatal(err)
	}
}

// Forgets takes each key from its agent.
func (device *Device) Forgets() {
	device.tb.Helper()

	forgets := exec.CommandContext(device.tb.Context(), add, "-q", "-D")
	forgets.Env = []string{"SSH_AUTH_SOCK=" + device.Agent}
	if printed, err := forgets.CombinedOutput(); err != nil {
		device.tb.Fatalf("the agent keeps its keys: %v\n%s", err, printed)
	}
}

// Git is what Git answers the owner, who types in their folder. Its maintenance ends with it, so
// that a test may copy the history.
func (device *Device) Git(words ...string) string {
	device.tb.Helper()

	printed, err := device.typed(words...).CombinedOutput()
	if err != nil {
		device.tb.Fatalf("git %v: %v\n%s", words, err, printed)
	}

	return strings.TrimSpace(string(printed))
}

// History is the one of the folder, kept by the given Git for a device of that name.
func (device *Device) History(tb testing.TB, name, git string) *history.History {
	tb.Helper()

	kept, err := history.Open(tb.Context(), device.Settings(name, git))
	if err != nil {
		tb.Fatal(err)
	}

	return kept
}

// Holds gives the agent of this device the key of another.
func (device *Device) Holds(other *Device) {
	device.tb.Helper()

	adds := exec.CommandContext(device.tb.Context(), add, "-q", other.secret)
	adds.Env = []string{"SSH_AUTH_SOCK=" + device.Agent}
	if printed, err := adds.CombinedOutput(); err != nil {
		device.tb.Fatalf("the agent takes no key: %v\n%s", err, printed)
	}
}

// Link puts a link in the folder, whatever is where it leads.
func (device *Device) Link(target, place string) {
	device.tb.Helper()

	if err := os.Symlink(target, filepath.Join(device.Folder, place)); err != nil {
		device.tb.Fatal(err)
	}
}

// Read is a file of the folder.
func (device *Device) Read(place string) string {
	device.tb.Helper()

	content, err := os.ReadFile(filepath.Join(device.Folder, place))
	if err != nil {
		device.tb.Fatal(err)
	}

	return string(content)
}

// Rests lets two hours pass over each object that the history holds.
func (device *Device) Rests() {
	device.tb.Helper()

	then := time.Now().Add(-2 * time.Hour)
	objects := filepath.Join(device.State, past, "objects")
	err := filepath.WalkDir(objects, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		return os.Chtimes(file, then, then)
	})
	if err != nil {
		device.tb.Fatal(err)
	}
}

// Secret is the file of its private key, for a story that no program of the folder tells.
func (device *Device) Secret() string { return device.secret }

// Settings are the ones of its history.
func (device *Device) Settings(name, git string) *history.Settings {
	return &history.Settings{
		Agent: device.Agent, Folder: device.Folder, Git: git, Key: device.Key,
		Keygen: keygen, Name: name, Place: filepath.Join(device.State, past),
	}
}

// Shell is what a line answers that the owner types in a shell, in their folder.
func (device *Device) Shell(line string) string {
	device.tb.Helper()

	//nolint:gosec // It is the line that a test tries.
	typed := exec.CommandContext(device.tb.Context(), "sh", "-c", line)
	typed.Dir = device.Folder
	typed.Env = slices.Concat(device.typed().Env, []string{
		"GIT_AUTHOR_EMAIL=owner@example.org", "GIT_AUTHOR_NAME=owner",
		"GIT_COMMITTER_EMAIL=owner@example.org", "GIT_COMMITTER_NAME=owner",
	})
	printed, err := typed.CombinedOutput()
	if err != nil {
		device.tb.Fatalf("%s: %v\n%s", line, err, printed)
	}

	return string(printed)
}

// Signed says whether the key signed the change.
func (device *Device) Signed(change, key string) bool {
	device.tb.Helper()

	known := filepath.Join(device.tb.TempDir(), "known")
	if err := os.WriteFile(known, []byte(`device namespaces="git" `+key+"\n"), files); err != nil {
		device.tb.Fatal(err)
	}

	return device.typed("-c", "gpg.ssh.allowedSignersFile="+known, "verify-commit", change).
		Run() ==
		nil
}

// Write puts a file in the folder, as an editor does.
func (device *Device) Write(place, content string) {
	device.tb.Helper()

	Fill(device.tb, device.Folder, map[string]string{place: content})
}

// answers says whether the agent hears: its socket is there some moments before it does.
func (device *Device) answers() bool {
	heard, err := (&net.Dialer{}).DialContext(device.tb.Context(), "unix", device.Agent)

	return err == nil && heard.Close() == nil
}

func (device *Device) hold() {
	device.tb.Helper()

	made := exec.CommandContext(device.tb.Context(), keygen, "-q", "-t", "ed25519", "-N", "",
		"-C", "", "-f", device.secret)
	if printed, err := made.CombinedOutput(); err != nil {
		device.tb.Fatalf("no key: %v\n%s", err, printed)
	}
	public, err := os.ReadFile(device.secret + ".pub")
	if err != nil {
		device.tb.Fatal(err)
	}
	device.Key = strings.TrimSpace(string(public))

	device.serve()
	device.Holds(device)
}

// serve starts the agent of the device. It ends with the test, and with a test that is
// killed: the kernel ends it with the thread that started it, so that thread waits for it.
func (device *Device) serve() {
	device.tb.Helper()

	const tries, pause = 1000, 10 * time.Millisecond

	agent := exec.CommandContext(device.tb.Context(), "ssh-agent", "-D", "-a", device.Agent)
	agent.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	started, ended := make(chan error, 1), make(chan error, 1)
	go func() {
		runtime.LockOSThread()

		err := agent.Start()
		started <- err
		if err == nil {
			ended <- agent.Wait()
		}
	}()
	if err := <-started; err != nil {
		device.tb.Fatal(err)
	}
	device.tb.Cleanup(func() {
		if err := <-ended; err == nil {
			device.tb.Error("the agent ended before the test")
		}
	})

	for range tries {
		if device.answers() {
			return
		}
		time.Sleep(pause)
	}
	device.tb.Fatal("the agent does not answer after ten seconds")
}

func (device *Device) typed(words ...string) *exec.Cmd {
	git := exec.CommandContext(device.tb.Context(), "git", append([]string{
		"-C", device.Folder, "-c", "user.name=owner", "-c", "user.email=owner@example.org",
	}, words...)...)
	git.Env = []string{
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=maintenance.autoDetach",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_VALUE_0=false", "HOME=/var/empty",
		"PATH=" + os.Getenv("PATH"),
	}

	return git
}

// Fill writes files in a folder, each at its place.
func Fill(tb testing.TB, folder string, contents map[string]string) {
	tb.Helper()

	for place, content := range contents {
		file := filepath.Join(folder, place)
		if err := os.MkdirAll(filepath.Dir(file), folders); err != nil {
			tb.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), files); err != nil {
			tb.Fatal(err)
		}
	}
}

// Lock is a flake.lock that names a release of monadOS: its commit, and when that was made.
func Lock(revision string, made int64) string {
	return fmt.Sprintf(
		`{"nodes":{"monad":{"locked":{"lastModified":%d,"rev":%q}},"root":{"inputs":`+
			`{"monad":"monad"}}},"root":"root","version":7}`,
		made,
		revision,
	)
}

// Nix is the one of this machine, with a store in its memory and nothing of its settings.
func Nix(tb testing.TB) string {
	tb.Helper()

	const name = "nix"

	nix, err := exec.LookPath(name)
	if err != nil {
		tb.Fatal(err)
	}
	apart := tb.TempDir()
	stand := Stand(tb, name, "../trial/testdata/stand", "NIX_CONF_DIR="+apart+" NIX_STATE_DIR="+
		apart+" NIX_REMOTE='dummy://?read-only=false' exec "+filepath.Dir(nix)+
		"/\"${0##*/}\" \"$@\"\n")
	if err = os.Symlink(name, stand+"-instantiate"); err != nil {
		tb.Fatal(err)
	}

	return stand
}

// Stand is a program of that name that does what the story, in sh, says. The file that
// runs is one of this package: one that a test writes may still be open in another one.
func Stand(tb testing.TB, name, stand, story string) string {
	tb.Helper()

	folder := tb.TempDir()
	stand, err := filepath.Abs(stand)
	if err == nil {
		err = os.Symlink(stand, filepath.Join(folder, name))
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(folder, "story"), []byte(story), files)
	}
	if err != nil {
		tb.Fatal(err)
	}

	return filepath.Join(folder, name)
}
